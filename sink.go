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
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// Public structures
type TeeSink struct {
	closeErr  error
	closeOnce sync.Once
	mutex     sync.Mutex
	pointer   atomic.Pointer[[]Sink]
}
type Sink = io.Writer

// Public constructors
func NewTeeSink(writers ...Sink) *TeeSink {
	teeSink := &TeeSink{}
	teeSink.pointer.Store(&writers)
	return teeSink
}

// Public methods
func (teeSink *TeeSink) Add(sink Sink) {
	teeSink.mutex.Lock()
	defer teeSink.mutex.Unlock()
	current := teeSink.snapshot()
	next := make([]Sink, len(current)+1)
	copy(next, current)
	next[len(current)] = sink
	teeSink.pointer.Store(&next)
}
func (teeSink *TeeSink) Close() error {
	teeSink.closeOnce.Do(func() {
		writers := teeSink.snapshot()
		var errs []error
		for i, w := range writers {
			closer, ok := w.(io.Closer)
			if !ok {
				continue
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						errs = append(errs, fmt.Errorf("tee[%d]: panic during Close(): %v", i, r))
					}
				}()
				if err := closer.Close(); err != nil {
					errs = append(errs, fmt.Errorf("tee[%d]: %w", i, err))
				}
			}()
		}
		if len(errs) > 0 {
			teeSink.closeErr = errors.Join(append([]error{errTeeSinkClose}, errs...)...)
		}
	})
	return teeSink.closeErr
}
func (teeSink *TeeSink) Flush() error {
	writers := teeSink.snapshot()
	var errs []error
	for i, w := range writers {
		flusher, ok := w.(interface{ Flush() error })
		if !ok {
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					errs = append(errs, fmt.Errorf("tee[%d]: panic during Flush(): %v", i, r))
				}
			}()
			if err := flusher.Flush(); err != nil {
				errs = append(errs, fmt.Errorf("tee[%d]: %w", i, err))
			}
		}()
	}
	if len(errs) > 0 {
		return errors.Join(append([]error{errTeeSinkFlush}, errs...)...)
	}
	return nil
}
func (teeSink *TeeSink) Len() int {
	return len(teeSink.snapshot())
}
func (teeSink *TeeSink) Remove(index int) error {
	teeSink.mutex.Lock()
	defer teeSink.mutex.Unlock()
	current := teeSink.snapshot()
	if index < 0 || index >= len(current) {
		return fmt.Errorf("%w: %d", errTeeSinkIndex, index)
	}
	next := make([]Sink, len(current)-1)
	copy(next, current[:index])
	copy(next[index:], current[index+1:])
	teeSink.pointer.Store(&next)
	return nil
}
func (teeSink *TeeSink) Replace(index int, sink Sink) error {
	teeSink.mutex.Lock()
	defer teeSink.mutex.Unlock()
	current := teeSink.snapshot()
	if index < 0 || index >= len(current) {
		return fmt.Errorf("%w: %d", errTeeSinkIndex, index)
	}
	next := make([]Sink, len(current))
	copy(next, current)
	next[index] = sink
	teeSink.pointer.Store(&next)
	return nil
}
func (teeSink *TeeSink) Write(p []byte) (n int, err error) {
	writers := teeSink.snapshot()
	if len(writers) == 0 {
		return len(p), nil
	}
	var errs []error
	for i, w := range writers {
		if _, err := w.Write(p); err != nil {
			errs = append(errs, fmt.Errorf("tee[%d]: %w", i, err))
		}
	}
	if len(errs) > 0 {
		return len(p), errors.Join(append([]error{errTeeSinkWrite}, errs...)...)
	}
	return len(p), nil
}
func (teeSink *TeeSink) WriteWithAttributes(attributes WriteAttributes, fields []Field) (n int, err error) {
	writers := teeSink.snapshot()
	if len(writers) == 0 {
		return 0, nil
	}
	var formatted []byte
	var buf *bytes.Buffer
	for _, writer := range writers {
		if _, ok := writer.(SinkWriter); !ok {
			buf = dataPool.Get().(*bytes.Buffer)
			buf.Reset()
			if err := formatAttributes(buf, attributes, fields); err != nil {
				dataPool.Put(buf)
				return 0, fmt.Errorf("tee: %w", err)
			}
			formatted = buf.Bytes()
			break
		}
	}
	defer func() {
		if buf != nil {
			dataPool.Put(buf)
		}
	}()
	var errs []error
	total := 0
	for i, writer := range writers {
		if sink, ok := writer.(SinkWriter); ok {
			w, err := sink.WriteWithAttributes(attributes, fields)
			total += w
			if err != nil {
				errs = append(errs, fmt.Errorf("tee[%d]: %w", i, err))
			}
			continue
		}
		if formatted == nil {
			continue
		}
		w, err := writer.Write(formatted)
		total += w
		if err != nil {
			errs = append(errs, fmt.Errorf("tee[%d]: %w", i, err))
		}
	}
	if len(errs) > 0 {
		return total, errors.Join(append([]error{errTeeSinkWrite}, errs...)...)
	}
	return total, nil
}

// Private constants
const (
	circuitStateClosed = iota
	circuitStateOpen
	circuitStateHalfOpen
)
const (
	maxBackoffSleep    = 30 * time.Second
	maxBatchBufferSize = 10000
)

// Private variables
var (
	_ SinkWriter = (*TeeSink)(nil)
)
var (
	errTeeSinkClose = errors.New("ulog: TeeSink close errors")
	errTeeSinkFlush = errors.New("ulog: TeeSink flush errors")
	errTeeSinkIndex = errors.New("ulog: TeeSink index out of range")
	errTeeSinkWrite = errors.New("ulog: TeeSink write errors")
)
var fieldExtractor = map[TypeField]func(Field) any{
	FieldString:   func(field Field) any { return field.valueString },
	FieldInt:      func(field Field) any { return field.valueInt },
	FieldInt64:    func(field Field) any { return field.valueInt64 },
	FieldFloat64:  func(field Field) any { return field.valueFloat64 },
	FieldBool:     func(field Field) any { return field.valueBool },
	FieldDuration: func(field Field) any { return field.valueDuration.String() },
	FieldTime:     func(field Field) any { return field.valueTime.Format(time.RFC3339Nano) },
	FieldStrings:  func(field Field) any { return field.valueStrings },
	FieldInts:     func(field Field) any { return field.valueInts },
	FieldInts64:   func(field Field) any { return field.valueInts64 },
	FieldFloats64: func(field Field) any { return field.valueFloats64 },
	FieldBools:    func(field Field) any { return field.valueBools },
	FieldDurations: func(field Field) any {
		result := make([]string, len(field.valueDurations))
		for i, d := range field.valueDurations {
			result[i] = d.String()
		}
		return result
	},
	FieldTimes: func(field Field) any {
		result := make([]string, len(field.valueTimes))
		for i, t := range field.valueTimes {
			result[i] = t.Format(time.RFC3339Nano)
		}
		return result
	},
}

// Private structures
type entryData struct {
	body        []byte
	dedupMisses bool
	sampled     bool
	typeData    TypeData
}
type rateLimitError struct {
	retryAfter time.Duration
}

// Private functions
func defaultFormatter(attributes WriteAttributes, fields []Field) ([]byte, error) {
	buf := dataPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer dataPool.Put(buf)
	if err := formatAttributes(buf, attributes, fields); err != nil {
		return nil, err
	}
	out := make([]byte, buf.Len())
	copy(out, buf.Bytes())
	return out, nil
}
func gzipCompress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.ModTime = time.Now()
	zw.OS = 3
	if _, err := zw.Write(data); err != nil {
		return nil, fmt.Errorf("ulog: gzip compress failed: %w", err)
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("ulog: gzip close failed: %w", err)
	}
	return buf.Bytes(), nil
}
func groupPrefixWithinLimit(group []entryData, limit int64) int {
	if limit <= 0 || len(group) <= 1 {
		return len(group)
	}
	size := 0
	for i, entry := range group {
		if int64(size+len(entry.body)) > limit {
			return max(i, 1)
		}
		size += len(entry.body)
	}
	return len(group)
}

// Private methods
func (teeSink *TeeSink) snapshot() []Sink {
	if snap := teeSink.pointer.Load(); snap != nil {
		return *snap
	}
	return nil
}
func (teeSink *TeeSink) routeAttributes(attributes WriteAttributes, fields []Field) (int, error) {
	return teeSink.WriteWithAttributes(attributes, fields)
}
func (rateLimitError *rateLimitError) Error() string {
	return fmt.Sprintf("rate limited, retry after %v", rateLimitError.retryAfter)
}
