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
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Public structures
type SinkS3 struct {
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
	cfgS3                        *s3Data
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
	fileExtension                string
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
func NewSinkS3(endpoint, region, bucket, accessKey, secretKey string, options ...s3Options) (*SinkS3, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("%w: endpoint is required", errSinkS3Config)
	}
	if region == "" {
		return nil, fmt.Errorf("%w: region is required", errSinkS3Config)
	}
	if bucket == "" {
		return nil, fmt.Errorf("%w: bucket is required", errSinkS3Config)
	}
	if accessKey == "" {
		return nil, fmt.Errorf("%w: accessKey is required", errSinkS3Config)
	}
	if secretKey == "" {
		return nil, fmt.Errorf("%w: secretKey is required", errSinkS3Config)
	}
	endpoint = strings.TrimRight(endpoint, "/")
	sinkS3 := &SinkS3{
		batchChan:         make(chan struct{}),
		batchFlushChan:    make(chan struct{}, 1),
		batchTicker:       time.NewTicker(5 * time.Second),
		batchTickerUpdate: make(chan *time.Ticker, 1),
		cfgS3: &s3Data{
			accessKey: accessKey,
			bucket:    bucket,
			endpoint:  endpoint,
			pathStyle: true,
			region:    region,
			secretKey: secretKey,
		},
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:          100,
				MaxIdleConnsPerHost:   100,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   5 * time.Second,
				ResponseHeaderTimeout: 15 * time.Second,
			},
		},
		ctx:               context.Background(),
		dedupCacheMaxSize: 100000,
		dedupStopChan:     make(chan struct{}),
		filterLevel:       defaultLevel,
		filterType:        defaultType,
		formatter:         defaultFormatter,
		gzipEnabled:       true,
		headers:           make(map[string]string),
		method:            http.MethodPut,
		retryBackoff:      200 * time.Millisecond,
		retryMax:          3,
		stats:             DefaultStats(),
	}
	sinkS3.batchBytes.Store(4 * 1024 * 1024)
	sinkS3.batchSize.Store(1000)
	sinkS3.circuitEnabled.Store(true)
	sinkS3.circuitFailures.Store(0)
	sinkS3.circuitFailuresMax.Store(5)
	sinkS3.circuitHalfOpenProbeInFlight.Store(false)
	sinkS3.circuitHalfOpenProbeStart.Store(0)
	sinkS3.circuitState.Store(circuitStateClosed)
	sinkS3.circuitTimeout.Store(int64(20 * time.Second))
	sinkS3.sampleRate.Store(1)
	for _, option := range options {
		option(sinkS3)
	}
	if timeout := time.Duration(sinkS3.circuitTimeout.Load()); timeout <= sinkS3.client.Timeout {
		raised := int64(2 * sinkS3.client.Timeout)
		sinkS3.circuitTimeout.Store(raised)
		fmt.Fprintf(DefaultWriterErr, "ulog: SinkS3 circuit timeout %v is not greater than client timeout %v, raised to %v\n", timeout, sinkS3.client.Timeout, time.Duration(raised))
	}
	if sinkS3.ctx == nil {
		sinkS3.ctx = context.Background()
	}
	if sinkS3.statsRegistry != nil && sinkS3.statsName != "" {
		sinkS3.statsRegistry.Register(sinkS3.statsName, sinkS3.stats)
	}
	if sinkS3.dedupWindow > 0 {
		sinkS3.wg.Add(1)
		stopChan := sinkS3.dedupStopChan
		go func() {
			defer sinkS3.wg.Done()
			sinkS3.cleanupDedupCache(stopChan)
		}()
	}
	if sinkS3.circuitEnabled.Load() {
		sinkS3.wg.Add(1)
		go func() {
			defer sinkS3.wg.Done()
			sinkS3.circuitProbeWatchdog()
		}()
	}
	sinkS3.wg.Add(1)
	go func() {
		defer sinkS3.wg.Done()
		sinkS3.batchLoop()
	}()
	sinkS3.started.Store(true)
	return sinkS3, nil
}

// Public functions
func WithS3Batch(size int, flushInterval time.Duration) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.batchMutex.Lock()
		oldTicker := sinkS3.batchTicker
		var newTicker *time.Ticker
		if flushInterval > 0 {
			newTicker = time.NewTicker(flushInterval)
			sinkS3.batchTicker = newTicker
		}
		if size > 0 {
			sinkS3.batchSize.Store(int32(size))
		}
		hasBuffered := len(sinkS3.batchBuffer) > 0
		sinkS3.batchMutex.Unlock()
		if oldTicker != nil && newTicker != nil {
			oldTicker.Stop()
		}
		if hasBuffered {
			select {
			case sinkS3.batchFlushChan <- struct{}{}:
			default:
			}
		}
		if !sinkS3.started.Load() || newTicker == nil {
			return
		}
		select {
		case sinkS3.batchTickerUpdate <- newTicker:
		case <-sinkS3.batchChan:
			newTicker.Stop()
		}
	}
}
func WithS3BatchBytes(bytes int) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.batchBytes.Store(int64(bytes))
	}
}
func WithS3BatchMerger(merger func([][]byte) ([]byte, error)) s3Options {
	return func(sinkS3 *SinkS3) {
		if merger != nil {
			sinkS3.batchMerger = merger
		}
	}
}
func WithS3CircuitBreaker(failuresMax int, timeout time.Duration) s3Options {
	return func(sinkS3 *SinkS3) {
		if failuresMax > 0 {
			sinkS3.circuitFailuresMax.Store(int32(failuresMax))
		}
		if timeout > 0 {
			sinkS3.circuitTimeout.Store(int64(timeout))
		}
		sinkS3.circuitEnabled.Store(true)
		sinkS3.circuitState.Store(circuitStateClosed)
		sinkS3.circuitHalfOpenProbeInFlight.Store(false)
		sinkS3.circuitHalfOpenProbeStart.Store(0)
		sinkS3.stats.setCircuitState(circuitStateClosed)
	}
}
func WithS3Context(ctx context.Context) s3Options {
	return func(sinkS3 *SinkS3) {
		if ctx != nil {
			sinkS3.ctx = ctx
		}
	}
}
func WithS3DedupWindow(window time.Duration) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.dedupWindow = window
	}
}
func WithS3DedupWindowMaxSize(size int64) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.dedupCacheMaxSize = size
	}
}
func WithS3DisabledBatch() s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.batchMutex.Lock()
		oldTicker := sinkS3.batchTicker
		sinkS3.batchTicker = nil
		sinkS3.batchSize.Store(0)
		sinkS3.batchMutex.Unlock()
		if oldTicker != nil {
			oldTicker.Stop()
		}
		if !sinkS3.started.Load() {
			return
		}
		select {
		case sinkS3.batchTickerUpdate <- nil:
		case <-sinkS3.batchChan:
		}
	}
}
func WithS3DisabledCircuit() s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.circuitMutex.Lock()
		defer sinkS3.circuitMutex.Unlock()
		sinkS3.circuitEnabled.Store(false)
		sinkS3.circuitState.Store(circuitStateClosed)
		sinkS3.stats.setCircuitState(circuitStateClosed)
		sinkS3.circuitFailures.Store(0)
		sinkS3.circuitHalfOpenProbeInFlight.Store(false)
		sinkS3.circuitHalfOpenProbeStart.Store(0)
	}
}
func WithS3DisabledKeepAlive() s3Options {
	return func(sinkS3 *SinkS3) {
		if transport, ok := sinkS3.client.Transport.(*http.Transport); ok {
			transport.DisableKeepAlives = true
		}
	}
}
func WithS3FileExtension(fileExtension string) s3Options {
	return func(sinkS3 *SinkS3) {
		fileExtension = strings.TrimSpace(fileExtension)
		if fileExtension == "" {
			return
		}
		if !strings.HasPrefix(fileExtension, ".") {
			fileExtension = "." + fileExtension
		}
		sinkS3.fileExtension = fileExtension
	}
}
func WithS3FilterLevel(level TypeLevel) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.filterLevel = level
	}
}
func WithS3FilterType(typeData TypeData) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.filterType = typeData
	}
}
func WithS3Formatter(formatter func(attributes WriteAttributes, fields []Field) ([]byte, error)) s3Options {
	return func(sinkS3 *SinkS3) {
		if formatter != nil {
			sinkS3.formatter = formatter
		}
	}
}
func WithS3Gzip(v bool) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.gzipEnabled = v
	}
}
func WithS3Header(key, value string) s3Options {
	return func(sinkS3 *SinkS3) {
		switch strings.ToLower(key) {
		case "content-encoding":
			return
		case "authorization", "host", "x-amz-content-sha256", "x-amz-date", "x-amz-security-token":
			return
		}
		sinkS3.headers[key] = value
	}
}
func WithS3PathStyle(v bool) s3Options {
	return func(sinkS3 *SinkS3) {
		if sinkS3.cfgS3 == nil {
			sinkS3.cfgS3 = &s3Data{}
		}
		sinkS3.cfgS3.pathStyle = v
	}
}
func WithS3Prefix(prefix string) s3Options {
	return func(sinkS3 *SinkS3) {
		if sinkS3.cfgS3 == nil {
			sinkS3.cfgS3 = &s3Data{}
		}
		sinkS3.cfgS3.prefix = strings.Trim(prefix, "/")
	}
}
func WithS3Retry(maxRetries int, backoff time.Duration) s3Options {
	return func(sinkS3 *SinkS3) {
		if maxRetries >= 0 {
			sinkS3.retryMax = maxRetries
		}
		if backoff > 0 {
			sinkS3.retryBackoff = backoff
		}
	}
}
func WithS3SampleRate(rate int32) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.sampleCounter.Store(0)
		sinkS3.sampleRate.Store(rate)
		if sinkS3.sampleWindow > 0 {
			sinkS3.sampleWindowStart.Store(time.Now().UnixNano())
		}
	}
}
func WithS3SampleWindow(window time.Duration) s3Options {
	return func(sinkS3 *SinkS3) {
		sinkS3.sampleWindow = window
		if window > 0 {
			sinkS3.sampleWindowStart.Store(time.Now().UnixNano())
			sinkS3.sampleCounter.Store(0)
		}
	}
}
func WithS3SessionToken(token string) s3Options {
	return func(sinkS3 *SinkS3) {
		if sinkS3.cfgS3 == nil {
			sinkS3.cfgS3 = &s3Data{}
		}
		sinkS3.cfgS3.sessionToken = token
	}
}
func WithS3StatsInstance(stats *Stats) s3Options {
	return func(sinkS3 *SinkS3) {
		if stats != nil {
			sinkS3.stats = stats
		}
	}
}
func WithS3StatsName(statsRegistry *StatsRegistry, statsName string) s3Options {
	return func(sinkS3 *SinkS3) {
		if statsName == "" {
			return
		}
		if statsRegistry == nil {
			statsRegistry = DefaultStatsRegistry()
		}
		sinkS3.statsName = statsName
		sinkS3.statsRegistry = statsRegistry
	}
}
func WithS3Timeout(timeout time.Duration) s3Options {
	return func(sinkS3 *SinkS3) {
		if timeout > 0 {
			sinkS3.client.Timeout = timeout
		}
	}
}

// Public methods
func (sinkS3 *SinkS3) Close() error {
	sinkS3.once.Do(func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), maxWaitHttp)
		defer cancel()
		var errs []error
		if flushErr := sinkS3.flush(flushCtx); flushErr != nil {
			errs = append(errs, fmt.Errorf("flush: %w", flushErr))
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkS3 Close flush failed, %v \n", flushErr)
		}
		sinkS3.closed.Store(true)
		sinkS3.mutex.Lock()
		dedupStopChan := sinkS3.dedupStopChan
		sinkS3.dedupStopChan = nil
		sinkS3.mutex.Unlock()
		if dedupStopChan != nil {
			close(dedupStopChan)
		}
		sinkS3.batchMutex.Lock()
		ticker := sinkS3.batchTicker
		sinkS3.batchTicker = nil
		sinkS3.batchMutex.Unlock()
		if ticker != nil {
			ticker.Stop()
		}
		close(sinkS3.batchChan)
		done := make(chan struct{})
		go func() {
			sinkS3.wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(maxWaitHttp):
			fmt.Fprintf(DefaultWriterErr, "ulog: SinkS3.Close() timeout waiting for wg \n")
		}
		sinkS3.client.CloseIdleConnections()
		if sinkS3.statsRegistry != nil && sinkS3.statsName != "" {
			sinkS3.statsRegistry.Unregister(sinkS3.statsName)
		}
		sinkS3.closeErr = errors.Join(errs...)
	})
	return sinkS3.closeErr
}
func (sinkS3 *SinkS3) Write(body []byte) (n int, err error) {
	return sinkS3.writeBody(sinkS3.ctx, defaultType, body, true, false, false)
}
func (sinkS3 *SinkS3) WriteWithAttributes(attributes WriteAttributes, fields []Field) (n int, err error) {
	if sinkS3.closed.Load() {
		return 0, errSinkS3Closed
	}
	body, keep, meta, err := sinkS3.prepareEntry(attributes, fields)
	if err != nil {
		return 0, err
	}
	if !keep {
		return 0, nil
	}
	return sinkS3.writeBody(sinkS3.ctx, attributes.typeData, body, false, meta.dedupMisses, meta.sampled)
}

// Private variables
var (
	_ SinkWriter = (*SinkS3)(nil)
)
var (
	errSinkS3CircuitBreakerOpen = errors.New("ulog: SinkS3 circuit breaker is open")
	errSinkS3Closed             = errors.New("ulog: SinkS3 is closed")
	errSinkS3Config             = errors.New("ulog: SinkS3 invalid config")
	errSinkS3NotFound           = errors.New("ulog: SinkS3 not found")
	errSinkS3Permanent          = errors.New("ulog: SinkS3 permanent error")
	errSinkS3Unauthorized       = errors.New("ulog: SinkS3 unauthorized")
)

// Private structures
type s3Data struct {
	accessKey    string
	bucket       string
	endpoint     string
	pathStyle    bool
	prefix       string
	region       string
	secretKey    string
	sessionToken string
}
type s3Options func(*SinkS3)

// Private functions
func canonicalHeaders(req *http.Request) (string, string) {
	headers := map[string]string{
		"host":                 req.URL.Host,
		"x-amz-content-sha256": req.Header.Get("X-Amz-Content-Sha256"),
		"x-amz-date":           req.Header.Get("X-Amz-Date"),
	}
	if t := req.Header.Get("X-Amz-Security-Token"); t != "" {
		headers["x-amz-security-token"] = t
	}
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(":")
		b.WriteString(strings.TrimSpace(headers[k]))
		b.WriteString("\n")
	}
	return b.String(), strings.Join(keys, ";")
}
func escapeS3FileName(key string) string {
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}
func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}
func signS3Request(req *http.Request, payload []byte, cfg *s3Data) {
	if cfg == nil {
		return
	}
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	date := now.Format("20060102")
	payloadHash := sha256Hex(payload)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	if cfg.sessionToken != "" {
		req.Header.Set("X-Amz-Security-Token", cfg.sessionToken)
	}
	canonicalURI := req.URL.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}
	canonicalQuery := req.URL.Query().Encode()
	canonicalHeaders, signedHeaders := canonicalHeaders(req)
	canonicalRequest := strings.Join([]string{
		req.Method, canonicalURI, canonicalQuery, canonicalHeaders, signedHeaders, payloadHash,
	}, "\n")
	credentialScope := date + "/" + cfg.region + "/s3/aws4_request"
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256", amzDate, credentialScope, sha256Hex([]byte(canonicalRequest)),
	}, "\n")
	signingKey := hmacSHA256(
		hmacSHA256(hmacSHA256(hmacSHA256([]byte("AWS4"+cfg.secretKey), date), cfg.region), "s3"),
		"aws4_request")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))
	auth := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		cfg.accessKey, credentialScope, signedHeaders, signature)
	req.Header.Set("Authorization", auth)
}
func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Private methods
func (sinkS3 *SinkS3) batchLoop() {
	sinkS3.batchMutex.Lock()
	ticker := sinkS3.batchTicker
	sinkS3.batchMutex.Unlock()
	for {
		select {
		case <-sinkS3.batchChan:
			sinkS3.flushLogged()
			return
		default:
		}
		var tickerC <-chan time.Time
		if ticker != nil {
			tickerC = ticker.C
		}
		select {
		case <-tickerC:
			sinkS3.flushLogged()
		case <-sinkS3.batchFlushChan:
			sinkS3.flushLogged()
		case newTicker := <-sinkS3.batchTickerUpdate:
			ticker = newTicker
		case <-sinkS3.batchChan:
			sinkS3.flushLogged()
			return
		}
	}
}
func (sinkS3 *SinkS3) circuitAllow() bool {
	if !sinkS3.circuitEnabled.Load() {
		return true
	}
	state := sinkS3.circuitState.Load()
	switch state {
	case circuitStateClosed:
		return true
	case circuitStateOpen:
		lastFailure := sinkS3.circuitLastFailure.Load()
		if time.Now().UnixNano()-lastFailure <= sinkS3.circuitTimeout.Load() {
			return false
		}
		sinkS3.circuitMutex.Lock()
		defer sinkS3.circuitMutex.Unlock()
		if sinkS3.circuitState.Load() != circuitStateOpen {
			return false
		}
		sinkS3.circuitState.Store(circuitStateHalfOpen)
		sinkS3.stats.setCircuitState(circuitStateHalfOpen)
		sinkS3.circuitHalfOpenProbeInFlight.Store(false)
		sinkS3.circuitHalfOpenProbeStart.Store(0)
		return sinkS3.tryStartProbe()
	case circuitStateHalfOpen:
		sinkS3.circuitMutex.Lock()
		defer sinkS3.circuitMutex.Unlock()
		if sinkS3.circuitState.Load() != circuitStateHalfOpen {
			return false
		}
		if sinkS3.circuitHalfOpenProbeInFlight.Load() {
			probeStart := sinkS3.circuitHalfOpenProbeStart.Load()
			if probeStart > 0 && time.Now().UnixNano()-probeStart > sinkS3.circuitTimeout.Load() {
				sinkS3.circuitHalfOpenProbeInFlight.Store(false)
				fmt.Fprintf(DefaultWriterErr, "ulog: SinkS3 circuit half-open probe timed out, resetting \n")
			} else {
				return false
			}
		}
		return sinkS3.tryStartProbe()
	default:
		return true
	}
}
func (sinkS3 *SinkS3) circuitSkipFlush() bool {
	if !sinkS3.circuitEnabled.Load() {
		return false
	}
	if sinkS3.circuitState.Load() != circuitStateOpen {
		return false
	}
	return time.Now().UnixNano()-sinkS3.circuitLastFailure.Load() <= sinkS3.circuitTimeout.Load()
}
func (sinkS3 *SinkS3) circuitProbeWatchdog() {
	interval := time.Duration(sinkS3.circuitTimeout.Load()) / 2
	if interval < 10*time.Millisecond {
		interval = 10 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if !sinkS3.circuitEnabled.Load() {
				continue
			}
			if sinkS3.circuitState.Load() != circuitStateHalfOpen {
				continue
			}
			if !sinkS3.circuitHalfOpenProbeInFlight.Load() {
				continue
			}
			probeStart := sinkS3.circuitHalfOpenProbeStart.Load()
			if probeStart == 0 {
				continue
			}
			if time.Now().UnixNano()-probeStart <= sinkS3.circuitTimeout.Load() {
				continue
			}
			sinkS3.circuitMutex.Lock()
			if sinkS3.circuitState.Load() == circuitStateHalfOpen {
				sinkS3.circuitHalfOpenProbeInFlight.Store(false)
				fmt.Fprintf(DefaultWriterErr, "ulog: SinkS3 circuit half-open probe timed out, resetting \n")
			}
			sinkS3.circuitMutex.Unlock()
		case <-sinkS3.batchChan:
			return
		}
	}
}
func (sinkS3 *SinkS3) circuitRecord(success bool) {
	if !sinkS3.circuitEnabled.Load() {
		return
	}
	state := sinkS3.circuitState.Load()
	switch state {
	case circuitStateClosed:
		if !success {
			failures := sinkS3.circuitFailures.Add(1)
			sinkS3.circuitLastFailure.Store(time.Now().UnixNano())
			if failures >= sinkS3.circuitFailuresMax.Load() {
				sinkS3.circuitMutex.Lock()
				if sinkS3.circuitState.Load() == circuitStateClosed {
					sinkS3.circuitState.Store(circuitStateOpen)
					sinkS3.circuitFailures.Store(0)
					sinkS3.stats.incCircuitOpens()
					sinkS3.stats.setCircuitState(circuitStateOpen)
				}
				sinkS3.circuitMutex.Unlock()
			}
		} else {
			sinkS3.circuitMutex.Lock()
			if sinkS3.circuitState.Load() == circuitStateClosed {
				sinkS3.circuitFailures.Store(0)
			}
			sinkS3.circuitMutex.Unlock()
		}
	case circuitStateHalfOpen:
		sinkS3.circuitMutex.Lock()
		defer sinkS3.circuitMutex.Unlock()
		if sinkS3.circuitState.Load() != circuitStateHalfOpen {
			return
		}
		sinkS3.circuitHalfOpenProbeInFlight.Store(false)
		sinkS3.circuitHalfOpenProbeStart.Store(0)
		if success {
			sinkS3.circuitState.Store(circuitStateClosed)
			sinkS3.circuitFailures.Store(0)
			sinkS3.circuitLastFailure.Store(0)
			sinkS3.stats.incCircuitCloses()
			sinkS3.stats.setCircuitState(circuitStateClosed)
		} else {
			sinkS3.circuitState.Store(circuitStateOpen)
			sinkS3.circuitLastFailure.Store(time.Now().UnixNano())
			sinkS3.stats.incCircuitOpens()
			sinkS3.stats.setCircuitState(circuitStateOpen)
		}
	case circuitStateOpen:
	}
}
func (sinkS3 *SinkS3) cleanupDedupCache(stopChan chan struct{}) {
	ttlInterval := sinkS3.dedupWindow / 10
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
			sinkS3.evictDedupTTL()
		case <-sizeTicker.C:
			sinkS3.evictDedupSize()
		case <-stopChan:
			return
		}
	}
}
func (sinkS3 *SinkS3) evictDedupTTL() {
	sinkS3.dedupEvictMutex.Lock()
	defer sinkS3.dedupEvictMutex.Unlock()
	now := time.Now()
	sinkS3.dedupCache.Range(func(key, value any) bool {
		if now.Sub(value.(time.Time)) > sinkS3.dedupWindow {
			if _, loaded := sinkS3.dedupCache.LoadAndDelete(key); loaded {
				sinkS3.dedupCacheCount.Add(-1)
				sinkS3.stats.incDedupEvictions()
				sinkS3.stats.setDedupCacheSize(sinkS3.dedupCacheCount.Load())
			}
		}
		return true
	})
}
func (sinkS3 *SinkS3) evictDedupSize() {
	sinkS3.dedupEvictMutex.Lock()
	defer sinkS3.dedupEvictMutex.Unlock()
	if sinkS3.dedupCacheMaxSize <= 0 {
		return
	}
	count := sinkS3.dedupCacheCount.Load()
	if count <= sinkS3.dedupCacheMaxSize {
		return
	}
	type entry struct {
		key      any
		lastSeen time.Time
	}
	entries := make([]entry, 0, count)
	sinkS3.dedupCache.Range(func(key, value any) bool {
		entries = append(entries, entry{key: key, lastSeen: value.(time.Time)})
		return true
	})
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].lastSeen.Before(entries[j].lastSeen)
	})
	remove := int64(len(entries)) - sinkS3.dedupCacheMaxSize
	if remove <= 0 {
		return
	}
	for i := int64(0); i < remove; i++ {
		if _, loaded := sinkS3.dedupCache.LoadAndDelete(entries[i].key); loaded {
			sinkS3.dedupCacheCount.Add(-1)
			sinkS3.stats.incDedupEvictions()
			sinkS3.stats.setDedupCacheSize(sinkS3.dedupCacheCount.Load())
		}
	}
}
func (sinkS3 *SinkS3) flush(ctx context.Context) error {
	sinkS3.batchMutex.Lock()
	if len(sinkS3.batchBuffer) == 0 {
		sinkS3.batchMutex.Unlock()
		return nil
	}
	batch := make([]entryData, len(sinkS3.batchBuffer))
	copy(batch, sinkS3.batchBuffer)
	sinkS3.batchBuffer = sinkS3.batchBuffer[:0]
	sinkS3.batchBytesCurrent = 0
	sinkS3.stats.setBatchBufferSize(0)
	sinkS3.batchMutex.Unlock()
	groups := make(map[TypeData][]entryData, 4)
	for _, entry := range batch {
		groups[entry.typeData] = append(groups[entry.typeData], entry)
	}
	var errs error
	for typeData, group := range groups {
		if sinkS3.circuitSkipFlush() {
			sinkS3.stats.incCircuitBlocked()
			sinkS3.restoreBatch(group)
			continue
		}
		chunksTotal := 0
		for i := 0; i < len(group); {
			chunksTotal++
			i += groupPrefixWithinLimit(group[i:], sinkS3.batchBytes.Load())
		}
		chunkIndex := 0
		start := 0
		for start < len(group) {
			take := groupPrefixWithinLimit(group[start:], sinkS3.batchBytes.Load())
			chunk := group[start : start+take]
			chunkIndex++
			body, transient, err := sinkS3.rebuildBatchBody(chunk)
			if err != nil {
				sinkS3.stats.incBatchMergeFailed()
				if transient {
					sinkS3.restoreBatch(group[start:])
				} else {
					sinkS3.stats.incDroppedMergeN(int64(take))
					fmt.Fprintf(DefaultWriterErr,
						"ulog: SinkS3 dropped %d records: %v \n", take, err)
				}
				if errs == nil {
					errs = err
				}
				start += take
				continue
			}
			sentBytes, err := sinkS3.sendWithRetry(ctx, typeData, len(chunk), chunkIndex, chunksTotal, body)
			if err != nil {
				if errors.Is(err, errSinkS3Unauthorized) || errors.Is(err, errSinkS3NotFound) || errors.Is(err, errSinkS3Permanent) || errors.Is(err, errSinkS3Closed) {
					sinkS3.stats.incDroppedPermanentN(int64(len(group) - start))
				} else {
					sinkS3.restoreBatch(group[start:])
				}
				if errs == nil {
					errs = err
				}
				break
			}
			start += take
			sinkS3.stats.addBatchSizeTotal(int64(len(chunk)))
			atomicMaxInt64(&sinkS3.stats.batchSizeMax, int64(len(chunk)))
			atomicMinInt64(&sinkS3.stats.batchSizeMin, int64(len(chunk)))
			sinkS3.stats.incSentN(int64(len(chunk)))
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
				sinkS3.stats.incDedupMissesN(dedupMiss)
			}
			if sampled > 0 {
				sinkS3.stats.incSampledN(sampled)
			}
			sinkS3.stats.addSentBytes(int64(sentBytes))
			sinkS3.stats.incBatchFlushes()
		}
	}
	return errs
}
func (sinkS3 *SinkS3) flushLogged() {
	err := sinkS3.flush(sinkS3.ctx)
	if err == nil || errors.Is(err, errSinkS3CircuitBreakerOpen) || sinkS3.isClosed() || sinkS3.ctx.Err() != nil {
		return
	}
	fmt.Fprintf(DefaultWriterErr, "ulog: SinkS3 flush failed, %v \n", err)
}
func (sinkS3 *SinkS3) isClosed() bool {
	return sinkS3.closed.Load()
}
func (sinkS3 *SinkS3) isDuplicate(typeData TypeData, typeLevel TypeLevel, fields []Field) bool {
	if sinkS3.dedupWindow <= 0 || len(fields) == 0 {
		return false
	}
	hash := sinkS3.hashFields(typeData, typeLevel, fields)
	now := time.Now()
	if lastSeen, ok := sinkS3.dedupCache.Load(hash); ok {
		if time.Since(lastSeen.(time.Time)) < sinkS3.dedupWindow {
			sinkS3.dedupCache.Store(hash, now)
			return true
		}
	}
	if _, loaded := sinkS3.dedupCache.LoadOrStore(hash, time.Now()); !loaded {
		sinkS3.dedupCacheCount.Add(1)
		sinkS3.stats.setDedupCacheSize(sinkS3.dedupCacheCount.Load())
	}
	return false
}
func (sinkS3 *SinkS3) hashFields(typeData TypeData, typeLevel TypeLevel, fields []Field) uint64 {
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
func (sinkS3 *SinkS3) objectFileExtension() string {
	if sinkS3.fileExtension != "" {
		return sinkS3.fileExtension
	}
	return ".jsonl"
}
func (sinkS3 *SinkS3) objectFileName(typeData TypeData, entries, chunkIndex, chunksTotal int) string {
	now := time.Now().UTC()
	var rnd [4]byte
	_, _ = rand.Read(rnd[:])
	ext := sinkS3.objectFileExtension()
	if sinkS3.gzipEnabled {
		ext += ".gz"
	}
	folderSegment := nameTypeData(sinkS3.filterType)
	fileSegment := nameTypeData(typeData)
	base := fmt.Sprintf("%04d/%02d/%02d/%02d/%s-%d-%d-of%d-%d-%x%s", now.Year(), now.Month(), now.Day(), now.Hour(), fileSegment, now.UnixNano(), entries, chunksTotal, chunkIndex, rnd, ext)
	if sinkS3.cfgS3 != nil && sinkS3.cfgS3.prefix != "" {
		return sinkS3.cfgS3.prefix + "/" + folderSegment + "/" + base
	}
	return folderSegment + "/" + base
}
func (sinkS3 *SinkS3) objectFileURL(fileName string) string {
	escapedFileName := escapeS3FileName(fileName)
	if sinkS3.cfgS3 != nil && sinkS3.cfgS3.pathStyle {
		return fmt.Sprintf("%s/%s/%s", sinkS3.cfgS3.endpoint, sinkS3.cfgS3.bucket, escapedFileName)
	}
	if sinkS3.cfgS3 == nil {
		return escapedFileName
	}
	u, _ := url.Parse(sinkS3.cfgS3.endpoint)
	u.Host = sinkS3.cfgS3.bucket + "." + u.Host
	return fmt.Sprintf("%s/%s", strings.TrimRight(u.String(), "/"), escapedFileName)
}
func (sinkS3 *SinkS3) prepareEntry(attributes WriteAttributes, fields []Field) ([]byte, bool, entryMeta, error) {
	if attributes.typeLevel < sinkS3.filterLevel {
		sinkS3.stats.incFilteredLevel()
		return nil, false, entryMeta{}, nil
	}
	if attributes.typeData != sinkS3.filterType && defaultType != sinkS3.filterType {
		sinkS3.stats.incFilteredType()
		return nil, false, entryMeta{}, nil
	}
	meta := entryMeta{sampled: true}
	if attributes.typeLevel != LevelError && attributes.typeLevel != LevelFatal {
		if !sinkS3.shouldSample() {
			sinkS3.stats.incSampledOut()
			return nil, false, entryMeta{}, nil
		}
		if sinkS3.dedupWindow > 0 {
			if sinkS3.isDuplicate(attributes.typeData, attributes.typeLevel, fields) {
				sinkS3.stats.incDedupHits()
				return nil, false, entryMeta{}, nil
			}
			meta.dedupMisses = true
		}
	}
	body, err := formatRecord(sinkS3.formatter, attributes, fields)
	if err != nil {
		return nil, false, entryMeta{}, err
	}
	return body, true, meta, nil
}
func (sinkS3 *SinkS3) rebuildBatchBody(batch []entryData) (body []byte, transient bool, err error) {
	if limit := sinkS3.batchBytes.Load(); limit > 0 {
		size := 0
		for _, entry := range batch {
			size += len(entry.body)
		}
		if int64(size) > limit {
			return nil, false, fmt.Errorf("batch size %d exceeds limit %d", size, limit)
		}
	}
	if sinkS3.batchMerger != nil {
		bodies := make([][]byte, len(batch))
		for i, entry := range batch {
			bodies[i] = entry.body
		}
		merged, err := sinkS3.batchMerger(bodies)
		if err != nil {
			return nil, false, fmt.Errorf("batch merge failed: %w", err)
		}
		return merged, false, nil
	}
	if len(batch) == 1 {
		return bytes.TrimRight(batch[0].body, "\n"), true, nil
	}
	parts := make([][]byte, len(batch))
	for i, entry := range batch {
		parts[i] = bytes.TrimRight(entry.body, "\n")
	}
	return bytes.Join(parts, []byte{'\n'}), true, nil
}
func (sinkS3 *SinkS3) restoreBatch(batch []entryData) {
	total := 0
	for _, entry := range batch {
		total += len(entry.body)
	}
	sinkS3.batchMutex.Lock()
	defer sinkS3.batchMutex.Unlock()
	free := maxBatchBufferSize - len(sinkS3.batchBuffer)
	if len(batch) > free {
		overflow := len(batch) - free
		sinkS3.stats.incBatchOverflowDroppedTotalN(int64(overflow))
		batch = batch[overflow:]
		total = 0
		for _, entry := range batch {
			total += len(entry.body)
		}
	}
	merged := make([]entryData, 0, len(batch)+len(sinkS3.batchBuffer))
	merged = append(merged, batch...)
	merged = append(merged, sinkS3.batchBuffer...)
	sinkS3.batchBuffer = merged
	sinkS3.batchBytesCurrent += total
	sinkS3.stats.setBatchBufferSize(int64(len(sinkS3.batchBuffer)))
}
func (sinkS3 *SinkS3) send(ctx context.Context, fileName string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, sinkS3.method, sinkS3.objectFileURL(fileName), bytes.NewReader(body))
	if err != nil {
		return err
	}
	for k, v := range sinkS3.headers {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	if sinkS3.gzipEnabled {
		req.Header.Set("Content-Encoding", "gzip")
	}
	signS3Request(req, body, sinkS3.cfgS3)
	resp, err := sinkS3.client.Do(req)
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
		return errSinkS3Unauthorized
	case resp.StatusCode == http.StatusNotFound:
		return errSinkS3NotFound
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%w: %s %s: %s", errSinkS3Permanent, sinkS3.cfgS3.endpoint, resp.Status, strings.TrimSpace(string(respBody)))
	default:
		return fmt.Errorf("ulog: SinkS3 HTTP error: %s", resp.Status)
	}
}
func (sinkS3 *SinkS3) sendWithRetry(ctx context.Context, typeData TypeData, entries int, chunkIndex, chunksTotal int, body []byte) (int, error) {
	if sinkS3.isClosed() {
		return 0, errSinkS3Closed
	}
	fileName := sinkS3.objectFileName(typeData, entries, chunkIndex, chunksTotal)
	if sinkS3.gzipEnabled {
		compressed, err := gzipCompress(body)
		if err != nil {
			return 0, err
		}
		body = compressed
	}
	var lastErr error
	for i := 0; i <= sinkS3.retryMax; i++ {
		if err := ctx.Err(); err != nil {
			return 0, fmt.Errorf("ulog: SinkS3 send cancelled: %w", errSinkS3Closed)
		}
		if sinkS3.isClosed() {
			return 0, errSinkS3Closed
		}
		if !sinkS3.circuitAllow() {
			sinkS3.stats.incCircuitBlocked()
			return 0, errSinkS3CircuitBreakerOpen
		}
		var sendErr error
		func() {
			defer func() {
				if r := recover(); r != nil {
					sendErr = fmt.Errorf("ulog: SinkS3 panic in send: %v", r)
				}
			}()
			sendErr = sinkS3.send(ctx, fileName, body)
		}()
		if errors.Is(sendErr, errSinkS3Closed) {
			return 0, sendErr
		}
		permanent := errors.Is(sendErr, errSinkS3Permanent) || errors.Is(sendErr, errSinkS3Unauthorized) || errors.Is(sendErr, errSinkS3NotFound)
		sinkS3.circuitRecord(sendErr == nil || permanent)
		if sendErr == nil {
			return len(body), nil
		}
		if permanent {
			return 0, sendErr
		}
		lastErr = sendErr
		sinkS3.stats.incFailed()
		var rateErr *rateLimitError
		if errors.As(sendErr, &rateErr) {
			sinkS3.stats.incRateLimited()
		}
		if i == sinkS3.retryMax {
			break
		}
		sinkS3.stats.incRetried()
		var sleepDuration time.Duration
		if rateErr != nil {
			sleepDuration = rateErr.retryAfter
		} else {
			shift := min(i, 30)
			sleepDuration = sinkS3.retryBackoff * time.Duration(1<<shift)
		}
		if sleepDuration > maxBackoffSleep {
			sleepDuration = maxBackoffSleep
		}
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("ulog: SinkS3 send cancelled: %w", errSinkS3Closed)
		case <-time.After(sleepDuration):
		}
	}
	return 0, fmt.Errorf("ulog: SinkS3 send failed after %d attempts (%d retries): %w", sinkS3.retryMax+1, sinkS3.retryMax, lastErr)
}
func (sinkS3 *SinkS3) shouldSample() bool {
	rate := sinkS3.sampleRate.Load()
	if rate <= 1 {
		return true
	}
	if sinkS3.sampleWindow > 0 {
		now := time.Now().UnixNano()
		start := sinkS3.sampleWindowStart.Load()
		if start == 0 || now-start >= sinkS3.sampleWindow.Nanoseconds() {
			if sinkS3.sampleWindowStart.CompareAndSwap(start, now) {
				sinkS3.sampleCounter.Store(0)
			}
		}
	}
	counter := sinkS3.sampleCounter.Add(1)
	return counter%int64(rate) == 0
}
func (sinkS3 *SinkS3) tryStartProbe() bool {
	if sinkS3.circuitHalfOpenProbeInFlight.CompareAndSwap(false, true) {
		sinkS3.circuitHalfOpenProbeStart.Store(time.Now().UnixNano())
		return true
	}
	return false
}
func (sinkS3 *SinkS3) writeBody(ctx context.Context, typeData TypeData, body []byte, copyBody, dedupMisses, sampled bool) (int, error) {
	if sinkS3.batchSize.Load() == 0 {
		n, err := sinkS3.sendWithRetry(ctx, typeData, 1, 1, 1, body)
		if err == nil {
			sinkS3.stats.incSentN(1)
			sinkS3.stats.addSentBytes(int64(n))
			if dedupMisses {
				sinkS3.stats.incDedupMisses()
			}
			if sampled {
				sinkS3.stats.incSampled()
			}
		}
		return n, err
	}
	sinkS3.batchMutex.Lock()
	if len(sinkS3.batchBuffer) >= maxBatchBufferSize {
		sinkS3.batchBytesCurrent -= len(sinkS3.batchBuffer[0].body)
		sinkS3.batchBuffer = sinkS3.batchBuffer[1:]
		sinkS3.stats.incBatchOverflowDroppedTotal()
	}
	if copyBody {
		batchBody := make([]byte, len(body))
		copy(batchBody, body)
		body = batchBody
	}
	sinkS3.batchBuffer = append(sinkS3.batchBuffer, entryData{
		body:        body,
		dedupMisses: dedupMisses,
		sampled:     sampled,
		typeData:    typeData,
	})
	sinkS3.batchBytesCurrent += len(body)
	needFlush := false
	if limit := sinkS3.batchBytes.Load(); limit > 0 && int64(sinkS3.batchBytesCurrent) >= limit {
		needFlush = true
	}
	if !needFlush && len(sinkS3.batchBuffer) >= int(sinkS3.batchSize.Load()) {
		needFlush = true
	}
	sinkS3.stats.setBatchBufferSize(int64(len(sinkS3.batchBuffer)))
	sinkS3.batchMutex.Unlock()
	if needFlush {
		select {
		case sinkS3.batchFlushChan <- struct{}{}:
		default:
		}
	}
	return len(body), nil
}
