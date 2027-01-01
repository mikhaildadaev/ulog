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
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Public structures
type SinkHttp struct {
	batchBuffer                  []entryData
	batchBytes                   atomic.Int64
	batchBytesCurrent            int
	batchChan                    chan struct{}
	batchFlushChan               chan struct{}
	batchMerger                  func([][]byte) ([]byte, error)
	batchMutex                   sync.Mutex
	batchSize                    atomic.Int32
	batchTicker                  *time.Ticker
	batchTickerUpdate            chan *time.Ticker
	circuitEnabled               atomic.Bool
	circuitFailures              atomic.Int32
	circuitFailuresMax           atomic.Int32
	circuitHalfOpenProbeInFlight atomic.Bool
	circuitHalfOpenProbeStart    atomic.Int64
	circuitLastFailure           atomic.Int64
	circuitMutex                 sync.Mutex
	circuitState                 atomic.Int32
	circuitTimeout               atomic.Int64
	cfgHttp                      *httpData
	client                       *http.Client
	closed                       atomic.Bool
	closeErr                     error
	ctx                          context.Context
	dedupCache                   sync.Map
	dedupCacheCount              atomic.Int64
	dedupCacheMaxSize            int64
	dedupEvictMutex              sync.Mutex
	dedupStopChan                chan struct{}
	dedupWindow                  time.Duration
	filterLevel                  TypeLevel
	filterType                   TypeData
	formatter                    func(attributes WriteAttributes, fields []Field) ([]byte, error)
	gzipEnabled                  bool
	headers                      map[string]string
	method                       string
	mutex                        sync.Mutex
	once                         sync.Once
	retryBackoff                 time.Duration
	retryMax                     int
	sampleCounter                atomic.Int64
	sampleRate                   atomic.Int32
	sampleWindow                 time.Duration
	sampleWindowStart            atomic.Int64
	started                      atomic.Bool
	stats                        *Stats
	statsName                    string
	statsRegistry                *StatsRegistry
	wg                           sync.WaitGroup
}

// Public constructors
func NewSinkHttp(endpoint string, options ...httpOptions) (*SinkHttp, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("%w: endpoint is required", errSinkHttpConfig)
	}
	endpoint = strings.TrimRight(endpoint, "/")
	sinkHttp := &SinkHttp{
		batchChan:         make(chan struct{}),
		batchFlushChan:    make(chan struct{}, 1),
		batchTicker:       time.NewTicker(5 * time.Second),
		batchTickerUpdate: make(chan *time.Ticker, 1),
		cfgHttp: &httpData{
			endpoint: endpoint,
		},
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 5 * time.Second,
			},
		},
		ctx:               context.Background(),
		dedupCacheMaxSize: 100000,
		dedupStopChan:     make(chan struct{}),
		filterLevel:       defaultLevel,
		filterType:        defaultType,
		formatter:         defaultFormatter,
		gzipEnabled:       false,
		headers:           make(map[string]string),
		method:            http.MethodPost,
		retryBackoff:      1 * time.Second,
		retryMax:          3,
		stats:             DefaultStats(),
	}
	sinkHttp.batchBytes.Store(1 * 1024 * 1024)
	sinkHttp.batchSize.Store(100)
	sinkHttp.circuitEnabled.Store(true)
	sinkHttp.circuitFailures.Store(0)
	sinkHttp.circuitFailuresMax.Store(10)
	sinkHttp.circuitHalfOpenProbeInFlight.Store(false)
	sinkHttp.circuitHalfOpenProbeStart.Store(0)
	sinkHttp.circuitState.Store(circuitStateClosed)
	sinkHttp.circuitTimeout.Store(int64(20 * time.Second))
	sinkHttp.sampleRate.Store(1)
	for _, option := range options {
		option(sinkHttp)
	}
	if timeout := time.Duration(sinkHttp.circuitTimeout.Load()); timeout <= sinkHttp.client.Timeout {
		raised := int64(2 * sinkHttp.client.Timeout)
		sinkHttp.circuitTimeout.Store(raised)
		fmt.Fprintf(DefaultWriterErr, "ulog: SinkHttp circuit timeout %v is not greater than client timeout %v, raised to %v\n", timeout, sinkHttp.client.Timeout, time.Duration(raised))
	}
	if sinkHttp.ctx == nil {
		sinkHttp.ctx = context.Background()
	}
	if sinkHttp.statsRegistry != nil && sinkHttp.statsName != "" {
		sinkHttp.statsRegistry.Register(sinkHttp.statsName, sinkHttp.stats)
	}
	if sinkHttp.dedupWindow > 0 {
		sinkHttp.wg.Add(1)
		stopChan := sinkHttp.dedupStopChan
		go func() {
			defer sinkHttp.wg.Done()
			sinkHttp.cleanupDedupCache(stopChan)
		}()
	}
	if sinkHttp.circuitEnabled.Load() {
		sinkHttp.wg.Add(1)
		go func() {
			defer sinkHttp.wg.Done()
			sinkHttp.circuitProbeWatchdog()
		}()
	}
	sinkHttp.wg.Add(1)
	go func() {
		defer sinkHttp.wg.Done()
		sinkHttp.batchLoop()
	}()
	sinkHttp.started.Store(true)
	return sinkHttp, nil
}

// Public functions
func WithHttpBatch(size int, flushInterval time.Duration) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.batchMutex.Lock()
		oldTicker := sinkHttp.batchTicker
		var newTicker *time.Ticker
		if flushInterval > 0 {
			newTicker = time.NewTicker(flushInterval)
			sinkHttp.batchTicker = newTicker
		}
		if size > 0 {
			sinkHttp.batchSize.Store(int32(size))
		}
		hasBuffered := len(sinkHttp.batchBuffer) > 0
		sinkHttp.batchMutex.Unlock()
		if oldTicker != nil && newTicker != nil {
			oldTicker.Stop()
		}
		if hasBuffered {
			select {
			case sinkHttp.batchFlushChan <- struct{}{}:
			default:
			}
		}
		if !sinkHttp.started.Load() || newTicker == nil {
			return
		}
		select {
		case sinkHttp.batchTickerUpdate <- newTicker:
		case <-sinkHttp.batchChan:
			newTicker.Stop()
		}
	}
}
func WithHttpBatchBytes(bytes int) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.batchBytes.Store(int64(bytes))
	}
}
func WithHttpBatchMerger(merger func(batch [][]byte) ([]byte, error)) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if merger != nil {
			sinkHttp.batchMerger = merger
		}
	}
}
func WithHttpCircuitBreaker(failuresMax int, timeout time.Duration) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if failuresMax > 0 {
			sinkHttp.circuitFailuresMax.Store(int32(failuresMax))
		}
		if timeout > 0 {
			sinkHttp.circuitTimeout.Store(int64(timeout))
		}
		sinkHttp.circuitEnabled.Store(true)
		sinkHttp.circuitState.Store(circuitStateClosed)
		sinkHttp.circuitHalfOpenProbeInFlight.Store(false)
		sinkHttp.circuitHalfOpenProbeStart.Store(0)
		sinkHttp.stats.setCircuitState(circuitStateClosed)
	}
}
func WithHttpContext(ctx context.Context) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if ctx != nil {
			sinkHttp.ctx = ctx
		}
	}
}
func WithHttpDedupWindow(window time.Duration) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.dedupWindow = window
	}
}
func WithHttpDedupWindowMaxSize(size int64) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.dedupCacheMaxSize = size
	}
}
func WithHttpDisabledBatch() httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.batchMutex.Lock()
		oldTicker := sinkHttp.batchTicker
		sinkHttp.batchTicker = nil
		sinkHttp.batchSize.Store(0)
		sinkHttp.batchMutex.Unlock()
		if oldTicker != nil {
			oldTicker.Stop()
		}
		if !sinkHttp.started.Load() {
			return
		}
		select {
		case sinkHttp.batchTickerUpdate <- nil:
		case <-sinkHttp.batchChan:
		}
	}
}
func WithHttpDisabledCircuit() httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.circuitMutex.Lock()
		defer sinkHttp.circuitMutex.Unlock()
		sinkHttp.circuitEnabled.Store(false)
		sinkHttp.circuitState.Store(circuitStateClosed)
		sinkHttp.stats.setCircuitState(circuitStateClosed)
		sinkHttp.circuitFailures.Store(0)
		sinkHttp.circuitHalfOpenProbeInFlight.Store(false)
		sinkHttp.circuitHalfOpenProbeStart.Store(0)
	}
}
func WithHttpDisabledKeepAlive() httpOptions {
	return func(sinkHttp *SinkHttp) {
		if transport, ok := sinkHttp.client.Transport.(*http.Transport); ok {
			transport.DisableKeepAlives = true
		}
	}
}
func WithHttpFilterLevel(level TypeLevel) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.filterLevel = level
	}
}
func WithHttpFilterType(typeData TypeData) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.filterType = typeData
	}
}
func WithHttpFormatter(formatter func(attributes WriteAttributes, fields []Field) ([]byte, error)) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if formatter != nil {
			sinkHttp.formatter = formatter
		}
	}
}
func WithHttpGzip(v bool) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.gzipEnabled = v
	}
}
func WithHttpHeader(key, value string) httpOptions {
	return func(sinkHttp *SinkHttp) {
		switch strings.ToLower(key) {
		case "content-encoding", "content-length":
			return
		}
		sinkHttp.headers[key] = value
	}
}
func WithHttpMethod(method string) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.method = method
	}
}
func WithHttpRetry(maxRetries int, backoff time.Duration) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if maxRetries >= 0 {
			sinkHttp.retryMax = maxRetries
		}
		if backoff > 0 {
			sinkHttp.retryBackoff = backoff
		}
	}
}
func WithHttpSampleRate(rate int32) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.sampleCounter.Store(0)
		sinkHttp.sampleRate.Store(rate)
		if sinkHttp.sampleWindow > 0 {
			sinkHttp.sampleWindowStart.Store(time.Now().UnixNano())
		}
	}
}
func WithHttpSampleWindow(window time.Duration) httpOptions {
	return func(sinkHttp *SinkHttp) {
		sinkHttp.sampleWindow = window
		if window > 0 {
			sinkHttp.sampleWindowStart.Store(time.Now().UnixNano())
			sinkHttp.sampleCounter.Store(0)
		}
	}
}
func WithHttpStatsInstance(stats *Stats) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if stats != nil {
			sinkHttp.stats = stats
		}
	}
}
func WithHttpStatsName(statsRegistry *StatsRegistry, statsName string) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if statsName == "" {
			return
		}
		if statsRegistry == nil {
			statsRegistry = DefaultStatsRegistry()
		}
		sinkHttp.statsName = statsName
		sinkHttp.statsRegistry = statsRegistry
	}
}
func WithHttpTimeout(timeout time.Duration) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if timeout > 0 {
			sinkHttp.client.Timeout = timeout
		}
	}
}

// Public methods
func (sinkHttp *SinkHttp) Close() error {
	sinkHttp.once.Do(func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), maxWaitHttp)
		defer cancel()
		var errs []error
		if flushErr := sinkHttp.flush(flushCtx); flushErr != nil {
			errs = append(errs, fmt.Errorf("flush: %w", flushErr))
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkHttp Close flush failed, %v \n", flushErr)
		}
		sinkHttp.closed.Store(true)
		sinkHttp.mutex.Lock()
		dedupStopChan := sinkHttp.dedupStopChan
		sinkHttp.dedupStopChan = nil
		sinkHttp.mutex.Unlock()
		if dedupStopChan != nil {
			close(dedupStopChan)
		}
		sinkHttp.batchMutex.Lock()
		ticker := sinkHttp.batchTicker
		sinkHttp.batchTicker = nil
		sinkHttp.batchMutex.Unlock()
		if ticker != nil {
			ticker.Stop()
		}
		close(sinkHttp.batchChan)
		done := make(chan struct{})
		go func() {
			sinkHttp.wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(maxWaitHttp):
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkHttp.Close() timeout waiting for wg \n")
		}
		sinkHttp.client.CloseIdleConnections()
		if sinkHttp.statsRegistry != nil && sinkHttp.statsName != "" {
			sinkHttp.statsRegistry.Unregister(sinkHttp.statsName)
		}
		sinkHttp.closeErr = errors.Join(errs...)
	})
	return sinkHttp.closeErr
}
func (sinkHttp *SinkHttp) Write(body []byte) (n int, err error) {
	return sinkHttp.writeBody(sinkHttp.ctx, defaultType, body, true, false, false)
}
func (sinkHttp *SinkHttp) WriteWithAttributes(attributes WriteAttributes, fields []Field) (n int, err error) {
	if sinkHttp.closed.Load() {
		return 0, errSinkHttpClosed
	}
	body, keep, meta, err := sinkHttp.prepareEntry(attributes, fields)
	if err != nil {
		return 0, err
	}
	if !keep {
		return 0, nil
	}
	return sinkHttp.writeBody(sinkHttp.ctx, attributes.typeData, body, false, meta.dedupMisses, meta.sampled)
}

// Private variables
var (
	_ SinkWriter = (*SinkHttp)(nil)
)
var (
	errSinkHttpCircuitBreakerOpen = errors.New("ulog: SinkHttp circuit breaker is open")
	errSinkHttpClosed             = errors.New("ulog: SinkHttp is closed")
	errSinkHttpConfig             = errors.New("ulog: SinkHttp invalid config")
	errSinkHttpNotFound           = errors.New("ulog: SinkHttp not found")
	errSinkHttpPermanent          = errors.New("ulog: SinkHttp permanent error")
	errSinkHttpUnauthorized       = errors.New("ulog: SinkHttp unauthorized")
)

// Private structures
type httpData struct {
	endpoint string
}
type httpOptions func(*SinkHttp)

// Private functions
func withHttpStatsSuffix(suffix string) httpOptions {
	return func(sinkHttp *SinkHttp) {
		if sinkHttp.statsName != "" {
			sinkHttp.statsName += suffix
		}
	}
}

// Private methods
func (sinkHttp *SinkHttp) batchLoop() {
	sinkHttp.batchMutex.Lock()
	ticker := sinkHttp.batchTicker
	sinkHttp.batchMutex.Unlock()
	for {
		select {
		case <-sinkHttp.batchChan:
			sinkHttp.flushLogged()
			return
		default:
		}
		var tickerC <-chan time.Time
		if ticker != nil {
			tickerC = ticker.C
		}
		select {
		case <-tickerC:
			sinkHttp.flushLogged()
		case <-sinkHttp.batchFlushChan:
			sinkHttp.flushLogged()
		case newTicker := <-sinkHttp.batchTickerUpdate:
			ticker = newTicker
		case <-sinkHttp.batchChan:
			sinkHttp.flushLogged()
			return
		}
	}
}
func (sinkHttp *SinkHttp) circuitAllow() bool {
	if !sinkHttp.circuitEnabled.Load() {
		return true
	}
	state := sinkHttp.circuitState.Load()
	switch state {
	case circuitStateClosed:
		return true
	case circuitStateOpen:
		lastFailure := sinkHttp.circuitLastFailure.Load()
		if time.Now().UnixNano()-lastFailure <= sinkHttp.circuitTimeout.Load() {
			return false
		}
		sinkHttp.circuitMutex.Lock()
		defer sinkHttp.circuitMutex.Unlock()
		if sinkHttp.circuitState.Load() != circuitStateOpen {
			return false
		}
		sinkHttp.circuitState.Store(circuitStateHalfOpen)
		sinkHttp.stats.setCircuitState(circuitStateHalfOpen)
		sinkHttp.circuitHalfOpenProbeInFlight.Store(false)
		sinkHttp.circuitHalfOpenProbeStart.Store(0)
		return sinkHttp.tryStartProbe()
	case circuitStateHalfOpen:
		sinkHttp.circuitMutex.Lock()
		defer sinkHttp.circuitMutex.Unlock()
		if sinkHttp.circuitState.Load() != circuitStateHalfOpen {
			return false
		}
		if sinkHttp.circuitHalfOpenProbeInFlight.Load() {
			probeStart := sinkHttp.circuitHalfOpenProbeStart.Load()
			if probeStart > 0 && time.Now().UnixNano()-probeStart > sinkHttp.circuitTimeout.Load() {
				sinkHttp.circuitHalfOpenProbeInFlight.Store(false)
				fmt.Fprintf(DefaultWriterErr, "ulog: SinkHttp circuit half-open probe timed out, resetting \n")
			} else {
				return false
			}
		}
		return sinkHttp.tryStartProbe()
	default:
		return true
	}
}
func (sinkHttp *SinkHttp) circuitSkipFlush() bool {
	if !sinkHttp.circuitEnabled.Load() {
		return false
	}
	if sinkHttp.circuitState.Load() != circuitStateOpen {
		return false
	}
	return time.Now().UnixNano()-sinkHttp.circuitLastFailure.Load() <= sinkHttp.circuitTimeout.Load()
}
func (sinkHttp *SinkHttp) circuitProbeWatchdog() {
	interval := time.Duration(sinkHttp.circuitTimeout.Load()) / 2
	if interval < 10*time.Millisecond {
		interval = 10 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if !sinkHttp.circuitEnabled.Load() {
				continue
			}
			if sinkHttp.circuitState.Load() != circuitStateHalfOpen {
				continue
			}
			if !sinkHttp.circuitHalfOpenProbeInFlight.Load() {
				continue
			}
			probeStart := sinkHttp.circuitHalfOpenProbeStart.Load()
			if probeStart == 0 {
				continue
			}
			if time.Now().UnixNano()-probeStart <= sinkHttp.circuitTimeout.Load() {
				continue
			}
			sinkHttp.circuitMutex.Lock()
			if sinkHttp.circuitState.Load() == circuitStateHalfOpen {
				sinkHttp.circuitHalfOpenProbeInFlight.Store(false)
				fmt.Fprintf(DefaultWriterErr, "ulog: SinkHttp circuit half-open probe timed out, resetting \n")
			}
			sinkHttp.circuitMutex.Unlock()
		case <-sinkHttp.batchChan:
			return
		}
	}
}
func (sinkHttp *SinkHttp) circuitRecord(success bool) {
	if !sinkHttp.circuitEnabled.Load() {
		return
	}
	state := sinkHttp.circuitState.Load()
	switch state {
	case circuitStateClosed:
		if !success {
			failures := sinkHttp.circuitFailures.Add(1)
			sinkHttp.circuitLastFailure.Store(time.Now().UnixNano())
			if failures >= sinkHttp.circuitFailuresMax.Load() {
				sinkHttp.circuitMutex.Lock()
				if sinkHttp.circuitState.Load() == circuitStateClosed {
					sinkHttp.circuitState.Store(circuitStateOpen)
					sinkHttp.circuitFailures.Store(0)
					sinkHttp.stats.incCircuitOpens()
					sinkHttp.stats.setCircuitState(circuitStateOpen)
				}
				sinkHttp.circuitMutex.Unlock()
			}
		} else {
			sinkHttp.circuitMutex.Lock()
			if sinkHttp.circuitState.Load() == circuitStateClosed {
				sinkHttp.circuitFailures.Store(0)
			}
			sinkHttp.circuitMutex.Unlock()
		}
	case circuitStateHalfOpen:
		sinkHttp.circuitMutex.Lock()
		defer sinkHttp.circuitMutex.Unlock()
		if sinkHttp.circuitState.Load() != circuitStateHalfOpen {
			return
		}
		sinkHttp.circuitHalfOpenProbeInFlight.Store(false)
		sinkHttp.circuitHalfOpenProbeStart.Store(0)
		if success {
			sinkHttp.circuitState.Store(circuitStateClosed)
			sinkHttp.circuitFailures.Store(0)
			sinkHttp.circuitLastFailure.Store(0)
			sinkHttp.stats.incCircuitCloses()
			sinkHttp.stats.setCircuitState(circuitStateClosed)
		} else {
			sinkHttp.circuitState.Store(circuitStateOpen)
			sinkHttp.circuitLastFailure.Store(time.Now().UnixNano())
			sinkHttp.stats.incCircuitOpens()
			sinkHttp.stats.setCircuitState(circuitStateOpen)
		}
	case circuitStateOpen:
	}
}
func (sinkHttp *SinkHttp) cleanupDedupCache(stopChan chan struct{}) {
	ttlInterval := sinkHttp.dedupWindow / 10
	if ttlInterval < 100*time.Millisecond {
		ttlInterval = 100 * time.Millisecond
	}
	sizeInterval := 1 * time.Second
	if sizeInterval > ttlInterval {
		sizeInterval = ttlInterval
	}
	ttlTicker := time.NewTicker(ttlInterval)
	defer ttlTicker.Stop()
	sizeTicker := time.NewTicker(sizeInterval)
	defer sizeTicker.Stop()
	for {
		select {
		case <-ttlTicker.C:
			sinkHttp.evictDedupTTL()
		case <-sizeTicker.C:
			sinkHttp.evictDedupSize()
		case <-stopChan:
			return
		}
	}
}
func (sinkHttp *SinkHttp) evictDedupTTL() {
	sinkHttp.dedupEvictMutex.Lock()
	defer sinkHttp.dedupEvictMutex.Unlock()
	now := time.Now()
	sinkHttp.dedupCache.Range(func(key, value any) bool {
		if now.Sub(value.(time.Time)) > sinkHttp.dedupWindow {
			if _, loaded := sinkHttp.dedupCache.LoadAndDelete(key); loaded {
				sinkHttp.dedupCacheCount.Add(-1)
				sinkHttp.stats.incDedupEvictions()
				sinkHttp.stats.setDedupCacheSize(sinkHttp.dedupCacheCount.Load())
			}
		}
		return true
	})
}
func (sinkHttp *SinkHttp) evictDedupSize() {
	sinkHttp.dedupEvictMutex.Lock()
	defer sinkHttp.dedupEvictMutex.Unlock()
	if sinkHttp.dedupCacheMaxSize <= 0 {
		return
	}
	count := sinkHttp.dedupCacheCount.Load()
	if count <= sinkHttp.dedupCacheMaxSize {
		return
	}
	type entry struct {
		key      any
		lastSeen time.Time
	}
	entries := make([]entry, 0, count)
	sinkHttp.dedupCache.Range(func(key, value any) bool {
		entries = append(entries, entry{key: key, lastSeen: value.(time.Time)})
		return true
	})
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].lastSeen.Before(entries[j].lastSeen)
	})
	remove := int64(len(entries)) - sinkHttp.dedupCacheMaxSize
	if remove <= 0 {
		return
	}
	for i := int64(0); i < remove; i++ {
		if _, loaded := sinkHttp.dedupCache.LoadAndDelete(entries[i].key); loaded {
			sinkHttp.dedupCacheCount.Add(-1)
			sinkHttp.stats.incDedupEvictions()
			sinkHttp.stats.setDedupCacheSize(sinkHttp.dedupCacheCount.Load())
		}
	}
}
func (sinkHttp *SinkHttp) flush(ctx context.Context) error {
	sinkHttp.batchMutex.Lock()
	if len(sinkHttp.batchBuffer) == 0 {
		sinkHttp.batchMutex.Unlock()
		return nil
	}
	batch := make([]entryData, len(sinkHttp.batchBuffer))
	copy(batch, sinkHttp.batchBuffer)
	sinkHttp.batchBuffer = sinkHttp.batchBuffer[:0]
	sinkHttp.batchBytesCurrent = 0
	sinkHttp.stats.setBatchBufferSize(0)
	sinkHttp.batchMutex.Unlock()
	groups := make(map[TypeData][]entryData, 4)
	for _, entry := range batch {
		groups[entry.typeData] = append(groups[entry.typeData], entry)
	}
	var errs error
	for typeData, group := range groups {
		if sinkHttp.circuitSkipFlush() {
			sinkHttp.stats.incCircuitBlocked()
			sinkHttp.restoreBatch(group)
			continue
		}
		start := 0
		for start < len(group) {
			take := groupPrefixWithinLimit(group[start:], sinkHttp.batchBytes.Load())
			chunk := group[start : start+take]
			body, transient, err := sinkHttp.rebuildBatchBody(chunk)
			if err != nil {
				sinkHttp.stats.incBatchMergeFailed()
				if transient {
					sinkHttp.restoreBatch(group[start:])
				} else {
					sinkHttp.stats.incDroppedMergeN(int64(take))
					fmt.Fprintf(DefaultWriterErr,
						"ulog: SinkHttp dropped %d records: %v \n", take, err)
				}
				if errs == nil {
					errs = err
				}
				start += take
				continue
			}
			sentBytes, err := sinkHttp.sendWithRetry(ctx, typeData, body)
			if err != nil {
				if errors.Is(err, errSinkHttpUnauthorized) || errors.Is(err, errSinkHttpNotFound) || errors.Is(err, errSinkHttpPermanent) || errors.Is(err, errSinkHttpClosed) {
					sinkHttp.stats.incDroppedPermanentN(int64(len(group) - start))
				} else {
					sinkHttp.restoreBatch(group[start:])
				}
				if errs == nil {
					errs = err
				}
				break
			}
			start += take
			sinkHttp.stats.addBatchSizeTotal(int64(len(chunk)))
			atomicMaxInt64(&sinkHttp.stats.batchSizeMax, int64(len(chunk)))
			atomicMinInt64(&sinkHttp.stats.batchSizeMin, int64(len(chunk)))
			sinkHttp.stats.incSentN(int64(len(chunk)))
			var dedupMiss, sampled int64
			for _, entry := range chunk {
				if entry.dedupMisses {
					dedupMiss++
				}
				if entry.sampled {
					sampled++
				}
			}
			if dedupMiss > 0 {
				sinkHttp.stats.incDedupMissesN(dedupMiss)
			}
			if sampled > 0 {
				sinkHttp.stats.incSampledN(sampled)
			}
			sinkHttp.stats.addSentBytes(int64(sentBytes))
			sinkHttp.stats.incBatchFlushes()
		}
	}
	return errs
}
func (sinkHttp *SinkHttp) flushLogged() {
	err := sinkHttp.flush(sinkHttp.ctx)
	if err == nil || errors.Is(err, errSinkHttpCircuitBreakerOpen) || sinkHttp.isClosed() || sinkHttp.ctx.Err() != nil {
		return
	}
	fmt.Fprintf(DefaultWriterErr, "ulog: SinkHttp flush failed, %v \n", err)
}
func (sinkHttp *SinkHttp) isClosed() bool {
	return sinkHttp.closed.Load()
}
func (sinkHttp *SinkHttp) isDuplicate(typeData TypeData, typeLevel TypeLevel, fields []Field) bool {
	if sinkHttp.dedupWindow <= 0 || len(fields) == 0 {
		return false
	}
	hash := sinkHttp.hashFields(typeData, typeLevel, fields)
	now := time.Now()
	if lastSeen, ok := sinkHttp.dedupCache.Load(hash); ok {
		if time.Since(lastSeen.(time.Time)) < sinkHttp.dedupWindow {
			sinkHttp.dedupCache.Store(hash, now)
			return true
		}
	}
	if _, loaded := sinkHttp.dedupCache.LoadOrStore(hash, time.Now()); !loaded {
		sinkHttp.dedupCacheCount.Add(1)
		sinkHttp.stats.setDedupCacheSize(sinkHttp.dedupCacheCount.Load())
	}
	return false
}
func (sinkHttp *SinkHttp) hashFields(typeData TypeData, typeLevel TypeLevel, fields []Field) uint64 {
	sorted := make([]Field, len(fields))
	copy(sorted, fields)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].nameKey != sorted[j].nameKey {
			return sorted[i].nameKey < sorted[j].nameKey
		}
		return sorted[i].typeValue < sorted[j].typeValue
	})
	hash := fnv.New64a()
	hash.Write([]byte{byte(typeData), byte(typeLevel)})
	var buf [32]byte
	for _, v := range sorted {
		hash.Write([]byte(v.nameKey))
		hash.Write([]byte{0})
		switch v.typeValue {
		case FieldString:
			hash.Write([]byte(v.valueString))
		case FieldInt:
			hash.Write(strconv.AppendInt(buf[:0], int64(v.valueInt), 10))
		case FieldInt64:
			hash.Write(strconv.AppendInt(buf[:0], v.valueInt64, 10))
		case FieldFloat64:
			hash.Write(strconv.AppendFloat(buf[:0], v.valueFloat64, 'f', -1, 64))
		case FieldBool:
			if v.valueBool {
				hash.Write([]byte("1"))
			} else {
				hash.Write([]byte("0"))
			}
		case FieldDuration:
			hash.Write(strconv.AppendInt(buf[:0], int64(v.valueDuration), 10))
		case FieldTime:
			hash.Write(strconv.AppendInt(buf[:0], v.valueTime.UnixNano(), 10))
		case FieldStrings:
			for _, s := range v.valueStrings {
				hash.Write([]byte(s))
				hash.Write([]byte{0})
			}
		case FieldInts:
			for _, i := range v.valueInts {
				hash.Write(strconv.AppendInt(buf[:0], int64(i), 10))
				hash.Write([]byte{0})
			}
		case FieldInts64:
			for _, i := range v.valueInts64 {
				hash.Write(strconv.AppendInt(buf[:0], i, 10))
				hash.Write([]byte{0})
			}
		case FieldFloats64:
			for _, f := range v.valueFloats64 {
				hash.Write(strconv.AppendFloat(buf[:0], f, 'f', -1, 64))
				hash.Write([]byte{0})
			}
		case FieldBools:
			for _, b := range v.valueBools {
				if b {
					hash.Write([]byte("1"))
				} else {
					hash.Write([]byte("0"))
				}
				hash.Write([]byte{0})
			}
		case FieldDurations:
			for _, d := range v.valueDurations {
				hash.Write(strconv.AppendInt(buf[:0], int64(d), 10))
				hash.Write([]byte{0})
			}
		case FieldTimes:
			for _, t := range v.valueTimes {
				hash.Write(strconv.AppendInt(buf[:0], t.UnixNano(), 10))
				hash.Write([]byte{0})
			}
		}
		hash.Write([]byte{0})
	}
	return hash.Sum64()
}
func (sinkHttp *SinkHttp) prepareEntry(attributes WriteAttributes, fields []Field) ([]byte, bool, entryMeta, error) {
	if attributes.typeLevel < sinkHttp.filterLevel {
		sinkHttp.stats.incFilteredLevel()
		return nil, false, entryMeta{}, nil
	}
	if attributes.typeData != sinkHttp.filterType && defaultType != sinkHttp.filterType {
		sinkHttp.stats.incFilteredType()
		return nil, false, entryMeta{}, nil
	}
	meta := entryMeta{sampled: true}
	if attributes.typeLevel != LevelError && attributes.typeLevel != LevelFatal {
		if !sinkHttp.shouldSample() {
			sinkHttp.stats.incSampledOut()
			return nil, false, entryMeta{}, nil
		}
		if sinkHttp.dedupWindow > 0 {
			if sinkHttp.isDuplicate(attributes.typeData, attributes.typeLevel, fields) {
				sinkHttp.stats.incDedupHits()
				return nil, false, entryMeta{}, nil
			}
			meta.dedupMisses = true
		}
	}
	body, err := formatRecord(sinkHttp.formatter, attributes, fields)
	if err != nil {
		return nil, false, entryMeta{}, err
	}
	return body, true, meta, nil
}
func (sinkHttp *SinkHttp) rebuildBatchBody(batch []entryData) (body []byte, transient bool, err error) {
	if limit := sinkHttp.batchBytes.Load(); limit > 0 {
		size := 0
		for _, entry := range batch {
			size += len(entry.body)
		}
		if int64(size) > limit {
			return nil, false, fmt.Errorf("batch size %d exceeds limit %d", size, limit)
		}
	}
	if sinkHttp.batchMerger != nil {
		bodies := make([][]byte, len(batch))
		for i, entry := range batch {
			bodies[i] = entry.body
		}
		merged, err := sinkHttp.batchMerger(bodies)
		if err != nil {
			return nil, false, fmt.Errorf("batch merge failed: %w", err)
		}
		return merged, false, nil
	}
	if len(batch) == 1 {
		return append(bytes.TrimRight(batch[0].body, "\n"), '\n'), true, nil
	}
	parts := make([][]byte, len(batch))
	for i, entry := range batch {
		parts[i] = bytes.TrimRight(entry.body, "\n")
	}
	return append(bytes.Join(parts, []byte{'\n'}), '\n'), true, nil
}
func (sinkHttp *SinkHttp) restoreBatch(batch []entryData) {
	total := 0
	for _, entry := range batch {
		total += len(entry.body)
	}
	sinkHttp.batchMutex.Lock()
	defer sinkHttp.batchMutex.Unlock()
	free := maxBatchBufferSize - len(sinkHttp.batchBuffer)
	if len(batch) > free {
		overflow := len(batch) - free
		sinkHttp.stats.incBatchOverflowDroppedTotalN(int64(overflow))
		batch = batch[overflow:]
		total = 0
		for _, entry := range batch {
			total += len(entry.body)
		}
	}
	merged := make([]entryData, 0, len(batch)+len(sinkHttp.batchBuffer))
	merged = append(merged, batch...)
	merged = append(merged, sinkHttp.batchBuffer...)
	sinkHttp.batchBuffer = merged
	sinkHttp.batchBytesCurrent += total
	sinkHttp.stats.setBatchBufferSize(int64(len(sinkHttp.batchBuffer)))
}
func (sinkHttp *SinkHttp) send(ctx context.Context, typeData TypeData, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, sinkHttp.method, sinkHttp.cfgHttp.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("X-Ulog-Type", nameTypeData(typeData))
	for k, v := range sinkHttp.headers {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	if sinkHttp.gzipEnabled {
		req.Header.Set("Content-Encoding", "gzip")
	}
	resp, err := sinkHttp.client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusTooManyRequests:
		var retryAfter time.Duration
		if retryAfterHeader := resp.Header.Get("Retry-After"); retryAfterHeader != "" {
			if seconds, err := strconv.Atoi(retryAfterHeader); err == nil {
				retryAfter = time.Duration(seconds) * time.Second
			} else if t, err := http.ParseTime(retryAfterHeader); err == nil {
				retryAfter = time.Until(t)
			}
		}
		if retryAfter <= 0 {
			retryAfter = 5 * time.Second
		}
		return &rateLimitError{retryAfter: retryAfter}
	case resp.StatusCode == http.StatusUnauthorized:
		return errSinkHttpUnauthorized
	case resp.StatusCode == http.StatusNotFound:
		return errSinkHttpNotFound
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%w: %s %s: %s", errSinkHttpPermanent, sinkHttp.cfgHttp.endpoint, resp.Status, strings.TrimSpace(string(respBody)))
	default:
		return fmt.Errorf("ulog: SinkHttp HTTP error: %s", resp.Status)
	}
}
func (sinkHttp *SinkHttp) sendWithRetry(ctx context.Context, typeData TypeData, body []byte) (n int, err error) {
	if sinkHttp.isClosed() {
		return 0, errSinkHttpClosed
	}
	if sinkHttp.gzipEnabled {
		compressed, err := gzipCompress(body)
		if err != nil {
			return 0, err
		}
		body = compressed
	}
	var lastErr error
	for i := 0; i <= sinkHttp.retryMax; i++ {
		if err := ctx.Err(); err != nil {
			return 0, fmt.Errorf("ulog: SinkHttp send cancelled: %w", errSinkHttpClosed)
		}
		if sinkHttp.isClosed() {
			return 0, errSinkHttpClosed
		}
		if !sinkHttp.circuitAllow() {
			sinkHttp.stats.incCircuitBlocked()
			return 0, errSinkHttpCircuitBreakerOpen
		}
		var sendErr error
		func() {
			defer func() {
				if r := recover(); r != nil {
					sendErr = fmt.Errorf("ulog: SinkHttp panic in send: %v", r)
				}
			}()
			sendErr = sinkHttp.send(ctx, typeData, body)
		}()
		if errors.Is(sendErr, errSinkHttpClosed) {
			return 0, sendErr
		}
		permanent := errors.Is(sendErr, errSinkHttpPermanent) || errors.Is(sendErr, errSinkHttpUnauthorized) || errors.Is(sendErr, errSinkHttpNotFound)
		sinkHttp.circuitRecord(sendErr == nil || permanent)
		if sendErr == nil {
			return len(body), nil
		}
		if permanent {
			return 0, sendErr
		}
		lastErr = sendErr
		sinkHttp.stats.incFailed()
		var rateErr *rateLimitError
		if errors.As(sendErr, &rateErr) {
			sinkHttp.stats.incRateLimited()
		}
		if i == sinkHttp.retryMax {
			break
		}
		sinkHttp.stats.incRetried()
		var sleepDuration time.Duration
		if rateErr != nil {
			sleepDuration = rateErr.retryAfter
		} else {
			shift := min(i, 30)
			sleepDuration = sinkHttp.retryBackoff * time.Duration(1<<shift)
		}
		if sleepDuration > maxBackoffSleep {
			sleepDuration = maxBackoffSleep
		}
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("ulog: SinkHttp send cancelled: %w", errSinkHttpClosed)
		case <-time.After(sleepDuration):
		}
	}
	return 0, fmt.Errorf("ulog: SinkHttp send failed after %d attempts (%d retries): %w", sinkHttp.retryMax+1, sinkHttp.retryMax, lastErr)
}
func (sinkHttp *SinkHttp) shouldSample() bool {
	rate := sinkHttp.sampleRate.Load()
	if rate <= 1 {
		return true
	}
	if sinkHttp.sampleWindow > 0 {
		now := time.Now().UnixNano()
		start := sinkHttp.sampleWindowStart.Load()
		if start == 0 || now-start >= sinkHttp.sampleWindow.Nanoseconds() {
			if sinkHttp.sampleWindowStart.CompareAndSwap(start, now) {
				sinkHttp.sampleCounter.Store(0)
			}
		}
	}
	counter := sinkHttp.sampleCounter.Add(1)
	return counter%int64(rate) == 0
}
func (sinkHttp *SinkHttp) tryStartProbe() bool {
	if sinkHttp.circuitHalfOpenProbeInFlight.CompareAndSwap(false, true) {
		sinkHttp.circuitHalfOpenProbeStart.Store(time.Now().UnixNano())
		return true
	}
	return false
}
func (sinkHttp *SinkHttp) writeBody(ctx context.Context, typeData TypeData, body []byte, copyBody, dedupMisses, sampled bool) (int, error) {
	if sinkHttp.batchSize.Load() == 0 {
		n, err := sinkHttp.sendWithRetry(ctx, typeData, body)
		if err == nil {
			sinkHttp.stats.incSentN(1)
			sinkHttp.stats.addSentBytes(int64(n))
			if dedupMisses {
				sinkHttp.stats.incDedupMisses()
			}
			if sampled {
				sinkHttp.stats.incSampled()
			}
		}
		return n, err
	}
	sinkHttp.batchMutex.Lock()
	if len(sinkHttp.batchBuffer) >= maxBatchBufferSize {
		sinkHttp.batchBytesCurrent -= len(sinkHttp.batchBuffer[0].body)
		sinkHttp.batchBuffer = sinkHttp.batchBuffer[1:]
		sinkHttp.stats.incBatchOverflowDroppedTotal()
	}
	if copyBody {
		batchBody := make([]byte, len(body))
		copy(batchBody, body)
		body = batchBody
	}
	sinkHttp.batchBuffer = append(sinkHttp.batchBuffer, entryData{
		body:        body,
		dedupMisses: dedupMisses,
		sampled:     sampled,
		typeData:    typeData,
	})
	sinkHttp.batchBytesCurrent += len(body)
	needFlush := false
	if limit := sinkHttp.batchBytes.Load(); limit > 0 && int64(sinkHttp.batchBytesCurrent) >= limit {
		needFlush = true
	}
	if !needFlush && len(sinkHttp.batchBuffer) >= int(sinkHttp.batchSize.Load()) {
		needFlush = true
	}
	sinkHttp.stats.setBatchBufferSize(int64(len(sinkHttp.batchBuffer)))
	sinkHttp.batchMutex.Unlock()
	if needFlush {
		select {
		case sinkHttp.batchFlushChan <- struct{}{}:
		default:
		}
	}
	return len(body), nil
}
