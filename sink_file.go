// ULOG (Universal Logger Observability Gateway)
// Copyright (C) 2026 Mikhail Dadaev
//
// SPDX-License-Identifier: AGPL-3.0-only
//
// This program is dual-licensed: you may redistribute it and/or modify
// it under the terms of the GNU Affero General Public License, version 3
// only, as published by the Free Software Foundation, or obtain a separate
// commercial license — see the LICENSE and README files for details.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package ulog

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Public structures
type SinkFile struct {
	bufWriter     *bufio.Writer
	closed        atomic.Bool
	closeErr      error
	ctx           context.Context
	currentSize   int64
	file          *os.File
	filename      string
	flushDone     chan struct{}
	flushInterval time.Duration
	flushTicker   *time.Ticker
	formatter     func(attributes WriteAttributes, fields []Field) ([]byte, error)
	maxAge        int
	maxBackups    int
	maxSize       int64
	mutex         sync.Mutex
	once          sync.Once
	rotating      atomic.Bool
	rotateSeq     atomic.Int64
	stats         *Stats
	statsName     string
	statsRegistry *StatsRegistry
	wg            sync.WaitGroup
}

// Public constructors
func NewSinkFile(filename string, options ...fileOptions) (*SinkFile, error) {
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("ulog: SinkFile failed to create log directory: %w", err)
	}
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("ulog: SinkFile failed to open log file: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("ulog: SinkFile failed to get file info: %w", err)
	}
	sinkFile := &SinkFile{
		bufWriter:     bufio.NewWriterSize(file, 64*1024),
		currentSize:   info.Size(),
		ctx:           context.Background(),
		file:          file,
		filename:      filename,
		flushInterval: 1 * time.Second,
		formatter:     defaultFormatter,
		maxAge:        30,
		maxBackups:    10,
		maxSize:       100 * 1024 * 1024,
		stats:         DefaultStats(),
	}
	for _, option := range options {
		option(sinkFile)
	}
	if sinkFile.ctx == nil {
		sinkFile.ctx = context.Background()
	}
	if sinkFile.statsRegistry != nil && sinkFile.statsName != "" {
		sinkFile.statsRegistry.Register(sinkFile.statsName, sinkFile.stats)
	}
	if sinkFile.flushInterval > 0 {
		sinkFile.flushDone = make(chan struct{})
		sinkFile.flushTicker = time.NewTicker(sinkFile.flushInterval)
		sinkFile.wg.Add(1)
		go func() {
			defer sinkFile.wg.Done()
			sinkFile.flushLoop()
		}()
	}
	return sinkFile, nil
}

// Public functions
func WithFileContext(ctx context.Context) fileOptions {
	return func(sinkFile *SinkFile) {
		if ctx != nil {
			sinkFile.ctx = ctx
		}
	}
}
func WithFileFlushInterval(interval time.Duration) fileOptions {
	return func(sinkFile *SinkFile) {
		sinkFile.flushInterval = interval
	}
}
func WithFileFormatter(formatter func(attributes WriteAttributes, fields []Field) ([]byte, error)) fileOptions {
	return func(sinkFile *SinkFile) {
		if formatter != nil {
			sinkFile.formatter = formatter
		}
	}
}
func WithFileMaxAge(days int) fileOptions {
	return func(sinkFile *SinkFile) {
		sinkFile.maxAge = days
	}
}
func WithFileMaxBackups(count int) fileOptions {
	return func(sinkFile *SinkFile) {
		sinkFile.maxBackups = count
	}
}
func WithFileMaxSize(sizeMB int) fileOptions {
	return func(sinkFile *SinkFile) {
		sinkFile.maxSize = int64(sizeMB) * 1024 * 1024
	}
}
func WithFileStatsInstance(stats *Stats) fileOptions {
	return func(sinkFile *SinkFile) {
		if stats != nil {
			sinkFile.stats = stats
		}
	}
}
func WithFileStatsName(statsRegistry *StatsRegistry, statsName string) fileOptions {
	return func(sinkFile *SinkFile) {
		if statsName == "" {
			return
		}
		if statsRegistry == nil {
			statsRegistry = DefaultStatsRegistry()
		}
		sinkFile.statsName = statsName
		sinkFile.statsRegistry = statsRegistry
	}
}

// Public methods
func (sinkFile *SinkFile) Close() error {
	sinkFile.once.Do(func() {
		sinkFile.closed.Store(true)
		sinkFile.mutex.Lock()
		if sinkFile.flushTicker != nil {
			sinkFile.flushTicker.Stop()
		}
		if sinkFile.flushDone != nil {
			close(sinkFile.flushDone)
		}
		sinkFile.mutex.Unlock()
		done := make(chan struct{})
		go func() {
			sinkFile.wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(maxWaitFile):
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile.Close() timeout waiting for background tasks \n")
		}
		sinkFile.mutex.Lock()
		defer sinkFile.mutex.Unlock()
		var errs []error
		if sinkFile.bufWriter != nil {
			if flushErr := sinkFile.bufWriter.Flush(); flushErr != nil {
				errs = append(errs, fmt.Errorf("flush: %w", flushErr))
			}
			sinkFile.bufWriter = nil
		}
		if sinkFile.file != nil {
			if closeErr := sinkFile.file.Close(); closeErr != nil {
				errs = append(errs, fmt.Errorf("close file: %w", closeErr))
			}
			sinkFile.file = nil
		}
		if sinkFile.statsRegistry != nil && sinkFile.statsName != "" {
			sinkFile.statsRegistry.Unregister(sinkFile.statsName)
		}
		sinkFile.closeErr = errors.Join(errs...)
	})
	return sinkFile.closeErr
}
func (sinkFile *SinkFile) Flush() error {
	sinkFile.mutex.Lock()
	defer sinkFile.mutex.Unlock()
	if sinkFile.bufWriter == nil {
		return nil
	}
	return sinkFile.bufWriter.Flush()
}
func (sinkFile *SinkFile) Write(p []byte) (int, error) {
	return sinkFile.writeData(p)
}
func (sinkFile *SinkFile) WriteWithAttributes(attributes WriteAttributes, fields []Field) (int, error) {
	if sinkFile.closed.Load() {
		return 0, errSinkFileClosed
	}
	if sinkFile.formatter != nil {
		body, err := sinkFile.formatter(attributes, fields)
		if err != nil {
			return 0, fmt.Errorf("ulog: formatter error: %w", err)
		}
		return sinkFile.writeData(body)
	}
	buf := dataPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer dataPool.Put(buf)
	if err := formatAttributes(buf, attributes, fields); err != nil {
		return 0, err
	}
	return sinkFile.writeData(buf.Bytes())
}

// Private variables
var (
	_ SinkWriter = (*SinkFile)(nil)
)
var (
	errSinkFileClosed = errors.New("ulog: SinkFile is closed")
)

// Private structures
type backupInfo struct {
	path    string
	modTime time.Time
	statted bool
}
type fileOptions func(*SinkFile)

// Private methods
func (sinkFile *SinkFile) cleanup() error {
	files, err := filepath.Glob(sinkFile.getBackupPattern())
	if err != nil {
		return err
	}
	kept := files[:0]
	for _, file := range files {
		if !strings.HasSuffix(file, ".tmp") {
			kept = append(kept, file)
		}
	}
	files = kept
	if len(files) == 0 {
		return nil
	}
	infos := make([]backupInfo, 0, len(files))
	for _, file := range files {
		info, statErr := os.Stat(file)
		if statErr != nil {
			infos = append(infos, backupInfo{path: file, statted: false})
			continue
		}
		infos = append(infos, backupInfo{path: file, modTime: info.ModTime(), statted: true})
	}
	sort.Slice(infos, func(i, j int) bool {
		if infos[i].statted != infos[j].statted {
			return infos[i].statted
		}
		if !infos[i].statted {
			return false
		}
		return infos[i].modTime.After(infos[j].modTime)
	})
	for i := range infos {
		files[i] = infos[i].path
	}
	if sinkFile.maxBackups > 0 && len(files) > sinkFile.maxBackups {
		for _, file := range files[sinkFile.maxBackups:] {
			if err := os.Remove(file); err != nil {
				fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile failed to remove old backup %s: %v \n", file, err)
			}
		}
		files = files[:sinkFile.maxBackups]
	}
	if sinkFile.maxAge > 0 {
		cutoff := time.Now().AddDate(0, 0, -sinkFile.maxAge)
		for _, file := range files {
			info, err := os.Stat(file)
			if err != nil {
				continue
			}
			if info.ModTime().Before(cutoff) {
				if err := os.Remove(file); err != nil {
					fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile failed to remove old backup %s: %v \n", file, err)
				}
			}
		}
	}
	return nil
}
func (fileSink *SinkFile) compress(filename string) error {
	src, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer src.Close()
	var origModTime time.Time
	if info, statErr := src.Stat(); statErr == nil {
		origModTime = info.ModTime()
	}
	tmpName := filename + ".gz.tmp"
	dst, err := os.Create(tmpName)
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(dst)
	if _, err = io.Copy(gz, src); err != nil {
		gz.Close()
		dst.Close()
		os.Remove(tmpName)
		return err
	}
	if err = gz.Close(); err != nil {
		dst.Close()
		os.Remove(tmpName)
		return err
	}
	if err = dst.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	gzName := filename + ".gz"
	if _, statErr := os.Stat(gzName); statErr == nil {
		if err = os.Remove(gzName); err != nil {
			return err
		}
	}
	if err = os.Rename(tmpName, gzName); err != nil {
		os.Remove(tmpName)
		return err
	}
	if !origModTime.IsZero() {
		if chErr := os.Chtimes(gzName, origModTime, origModTime); chErr != nil {
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile failed to preserve mtime for %s: %v\n", gzName, chErr)
		}
	}
	err = os.Remove(filename)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
func (sinkFile *SinkFile) flushLoop() {
	ticker := sinkFile.flushTicker
	for {
		select {
		case <-ticker.C:
			if err := sinkFile.Flush(); err != nil {
				fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile periodic flush failed, %v \n", err)
			}
		case <-sinkFile.flushDone:
			return
		case <-sinkFile.ctx.Done():
			if err := sinkFile.Flush(); err != nil {
				fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile flush on context cancel failed, %v \n", err)
			}
			return
		}
	}
}
func (sinkFile *SinkFile) formatEntry(attributes WriteAttributes, fields []Field) ([]byte, error) {
	return formatRecord(sinkFile.formatter, attributes, fields)
}
func (sinkFile *SinkFile) getBackupName(timestamp string) string {
	ext := filepath.Ext(sinkFile.filename)
	if ext == "" {
		return fmt.Sprintf("%s-%s.log", sinkFile.filename, timestamp)
	}
	nameWithoutExt := sinkFile.filename[:len(sinkFile.filename)-len(ext)]
	return fmt.Sprintf("%s-%s%s", nameWithoutExt, timestamp, ext)
}
func (sinkFile *SinkFile) getBackupPattern() string {
	base := filepath.Base(sinkFile.filename)
	dir := filepath.Dir(sinkFile.filename)
	ext := filepath.Ext(sinkFile.filename)
	nameWithoutExt := base[:len(base)-len(ext)]
	return filepath.Join(dir, nameWithoutExt+"-*"+ext+"*")
}
func (sinkFile *SinkFile) rotate() error {
	if !sinkFile.rotating.CompareAndSwap(false, true) {
		return nil
	}
	defer sinkFile.rotating.Store(false)
	if sinkFile.closed.Load() {
		return nil
	}
	sinkFile.mutex.Lock()
	defer sinkFile.mutex.Unlock()
	if sinkFile.closed.Load() {
		return nil
	}
	if sinkFile.bufWriter != nil {
		if err := sinkFile.bufWriter.Flush(); err != nil {
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile failed to flush before rotation: %v \n", err)
		}
	}
	if sinkFile.file != nil {
		if closeErr := sinkFile.file.Close(); closeErr != nil {
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile failed to close file before rotation: %v \n", closeErr)
		}
		sinkFile.file = nil
	}
	backupName := sinkFile.getBackupName(fmt.Sprintf("%d-%s",
		sinkFile.rotateSeq.Add(1),
		time.Now().Format("20060102-150405.000000"),
	))
	if err := os.Rename(sinkFile.filename, backupName); err != nil {
		fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile rotate failed (%v), continuing in current file \n", err)
		newFile, openErr := os.OpenFile(sinkFile.filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if openErr != nil {
			return fmt.Errorf("ulog: SinkFile rotate failed and reopen failed: %w (original: %v)", openErr, err)
		}
		sinkFile.file = newFile
		sinkFile.bufWriter = bufio.NewWriterSize(newFile, 64*1024)
		if info, statErr := newFile.Stat(); statErr == nil {
			sinkFile.currentSize = info.Size()
		}
		return nil
	}
	newFile, err := os.OpenFile(sinkFile.filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	sinkFile.file = newFile
	sinkFile.bufWriter = bufio.NewWriterSize(newFile, 64*1024)
	sinkFile.currentSize = 0
	if sinkFile.closed.Load() {
		return nil
	}
	sinkFile.wg.Add(1)
	go func() {
		defer sinkFile.wg.Done()
		if err := sinkFile.compress(backupName); err != nil {
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile failed to compress %s: %v \n", backupName, err)
		}
		if err := sinkFile.cleanup(); err != nil {
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkFile failed to cleanup backups: %v \n", err)
		}

	}()
	return nil
}
func (sinkFile *SinkFile) writeData(data []byte) (int, error) {
	sinkFile.mutex.Lock()
	needRotate := sinkFile.currentSize+int64(len(data)) > sinkFile.maxSize
	sinkFile.mutex.Unlock()
	if needRotate {
		if err := sinkFile.rotate(); err != nil {
			sinkFile.stats.incFailed()
			return 0, err
		}
	}
	sinkFile.mutex.Lock()
	if sinkFile.file == nil || sinkFile.bufWriter == nil {
		sinkFile.mutex.Unlock()
		sinkFile.stats.incFailed()
		return 0, errSinkFileClosed
	}
	n, err := sinkFile.bufWriter.Write(data)
	if err == nil {
		sinkFile.currentSize += int64(n)
		sinkFile.stats.incSent()
		sinkFile.stats.addSentBytes(int64(n))
	} else {
		sinkFile.stats.incFailed()
	}
	sinkFile.mutex.Unlock()
	return n, err
}
