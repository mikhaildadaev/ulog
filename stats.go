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
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Public structures
type Stats struct {
	noCopy
	asyncDroppedTotal  atomic.Int64
	asyncFallbackTotal atomic.Int64
	failedTotal        atomic.Int64
	rateLimitedTotal   atomic.Int64
	retriedTotal       atomic.Int64
	sentBytes          atomic.Int64
	sentTotal          atomic.Int64
	startTime          atomic.Int64
	// Batch
	batchBufferSize           atomic.Int64
	batchFlushesTotal         atomic.Int64
	batchMergeFailedTotal     atomic.Int64
	batchOverflowDroppedTotal atomic.Int64
	batchSizeMax              atomic.Int64
	batchSizeMin              atomic.Int64
	batchSizeTotal            atomic.Int64
	// Circuit breaker
	circuitBlockedTotal atomic.Int64
	circuitClosesTotal  atomic.Int64
	circuitOpensTotal   atomic.Int64
	circuitState        atomic.Int32
	// Dedup
	dedupCacheSize      atomic.Int64
	dedupEvictionsTotal atomic.Int64
	dedupHitsTotal      atomic.Int64
	dedupMissesTotal    atomic.Int64
	// Dropped
	droppedMergeTotal     atomic.Int64
	droppedPermanentTotal atomic.Int64
	// Filtering
	filteredLevelTotal atomic.Int64
	filteredTypeTotal  atomic.Int64
	// Formatting
	formatterRejectedTotal atomic.Int64
	// Sampling
	sampledOutTotal atomic.Int64
	sampledTotal    atomic.Int64
}
type StatsRegistry struct {
	mu    sync.RWMutex
	stats map[string]*Stats
}
type StatsSnapshot struct {
	AsyncDroppedTotal  int64
	AsyncFallbackTotal int64
	FailedTotal        int64
	RateLimitedTotal   int64
	RetriedTotal       int64
	SentBytes          int64
	SentTotal          int64
	StartTime          time.Time
	// Batch
	BatchBufferSize           int64
	BatchFlushesTotal         int64
	BatchMergeFailedTotal     int64
	BatchOverflowDroppedTotal int64
	BatchSizeMax              int64
	BatchSizeMin              int64
	BatchSizeTotal            int64
	// Circuit breaker
	CircuitBlockedTotal int64
	CircuitClosesTotal  int64
	CircuitOpensTotal   int64
	CircuitState        int32
	// Dedup
	DedupCacheSize      int64
	DedupEvictionsTotal int64
	DedupHitsTotal      int64
	DedupMissesTotal    int64
	// Dropped
	DroppedMergeTotal     int64
	DroppedPermanentTotal int64
	// Filtering
	FilteredLevelTotal int64
	FilteredTypeTotal  int64
	// Formatting
	FormatterRejectedTotal int64
	// Sampling
	SampledOutTotal int64
	SampledTotal    int64
}

// Public constructors
func NewStats() *Stats {
	stats := &Stats{}
	stats.resetStartTime()
	stats.batchSizeMin.Store(batchSizeMinInit)
	return stats
}
func NewStatsRegistry() *StatsRegistry {
	return &StatsRegistry{
		stats: make(map[string]*Stats),
	}
}

// Public functions
func DefaultStats() *Stats {
	return defaultStats
}
func DefaultStatsRegistry() *StatsRegistry {
	return defaultStatsRegistry
}
func StatsHandler(stats *Stats) http.Handler {
	if stats == nil {
		stats = DefaultStats()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		stats.Write(w)
	})
}
func StatsRegistryHandler(statsRegistry *StatsRegistry) http.Handler {
	if statsRegistry == nil {
		statsRegistry = DefaultStatsRegistry()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		statsRegistry.Write(w)
	})
}

// Public methods
func (stats *Stats) AsyncDroppedTotal() int64         { return stats.asyncDroppedTotal.Load() }
func (stats *Stats) AsyncFallbackTotal() int64        { return stats.asyncFallbackTotal.Load() }
func (stats *Stats) FailedTotal() int64               { return stats.failedTotal.Load() }
func (stats *Stats) RateLimitedTotal() int64          { return stats.rateLimitedTotal.Load() }
func (stats *Stats) RetriedTotal() int64              { return stats.retriedTotal.Load() }
func (stats *Stats) SentBytes() int64                 { return stats.sentBytes.Load() }
func (stats *Stats) SentTotal() int64                 { return stats.sentTotal.Load() }
func (stats *Stats) StartTime() time.Time             { return time.Unix(0, stats.startTime.Load()) }
func (stats *Stats) BatchBufferSize() int64           { return stats.batchBufferSize.Load() }
func (stats *Stats) BatchFlushesTotal() int64         { return stats.batchFlushesTotal.Load() }
func (stats *Stats) BatchMergeFailedTotal() int64     { return stats.batchMergeFailedTotal.Load() }
func (stats *Stats) BatchOverflowDroppedTotal() int64 { return stats.batchOverflowDroppedTotal.Load() }
func (stats *Stats) BatchSizeMax() int64              { return stats.batchSizeMax.Load() }
func (stats *Stats) BatchSizeMin() int64              { return stats.batchSizeMinValue() }
func (stats *Stats) BatchSizeTotal() int64            { return stats.batchSizeTotal.Load() }
func (stats *Stats) CircuitBlockedTotal() int64       { return stats.circuitBlockedTotal.Load() }
func (stats *Stats) CircuitClosesTotal() int64        { return stats.circuitClosesTotal.Load() }
func (stats *Stats) CircuitOpensTotal() int64         { return stats.circuitOpensTotal.Load() }
func (stats *Stats) CircuitState() int32              { return stats.circuitState.Load() }
func (stats *Stats) DedupCacheSize() int64            { return stats.dedupCacheSize.Load() }
func (stats *Stats) DedupEvictionsTotal() int64       { return stats.dedupEvictionsTotal.Load() }
func (stats *Stats) DedupHitsTotal() int64            { return stats.dedupHitsTotal.Load() }
func (stats *Stats) DedupMissesTotal() int64          { return stats.dedupMissesTotal.Load() }
func (stats *Stats) DroppedMergeTotal() int64         { return stats.droppedMergeTotal.Load() }
func (stats *Stats) DroppedPermanentTotal() int64     { return stats.droppedPermanentTotal.Load() }
func (stats *Stats) FilteredLevelTotal() int64        { return stats.filteredLevelTotal.Load() }
func (stats *Stats) FilteredTypeTotal() int64         { return stats.filteredTypeTotal.Load() }
func (stats *Stats) FormatterRejectedTotal() int64    { return stats.formatterRejectedTotal.Load() }
func (stats *Stats) SampledOutTotal() int64           { return stats.sampledOutTotal.Load() }
func (stats *Stats) SampledTotal() int64              { return stats.sampledTotal.Load() }
func (stats *Stats) Snapshot() StatsSnapshot {
	return StatsSnapshot{
		AsyncDroppedTotal:  stats.asyncDroppedTotal.Load(),
		AsyncFallbackTotal: stats.asyncFallbackTotal.Load(),
		FailedTotal:        stats.failedTotal.Load(),
		RateLimitedTotal:   stats.rateLimitedTotal.Load(),
		RetriedTotal:       stats.retriedTotal.Load(),
		SentBytes:          stats.sentBytes.Load(),
		SentTotal:          stats.sentTotal.Load(),
		StartTime:          stats.StartTime(),
		// Batch
		BatchBufferSize:           stats.batchBufferSize.Load(),
		BatchFlushesTotal:         stats.batchFlushesTotal.Load(),
		BatchMergeFailedTotal:     stats.batchMergeFailedTotal.Load(),
		BatchOverflowDroppedTotal: stats.batchOverflowDroppedTotal.Load(),
		BatchSizeMax:              stats.batchSizeMax.Load(),
		BatchSizeMin:              stats.batchSizeMinValue(),
		BatchSizeTotal:            stats.batchSizeTotal.Load(),
		// Circuit breaker
		CircuitBlockedTotal: stats.circuitBlockedTotal.Load(),
		CircuitClosesTotal:  stats.circuitClosesTotal.Load(),
		CircuitOpensTotal:   stats.circuitOpensTotal.Load(),
		CircuitState:        stats.circuitState.Load(),
		// Dedup
		DedupCacheSize:      stats.dedupCacheSize.Load(),
		DedupEvictionsTotal: stats.dedupEvictionsTotal.Load(),
		DedupHitsTotal:      stats.dedupHitsTotal.Load(),
		DedupMissesTotal:    stats.dedupMissesTotal.Load(),
		// Dropped
		DroppedMergeTotal:     stats.droppedMergeTotal.Load(),
		DroppedPermanentTotal: stats.droppedPermanentTotal.Load(),
		// Filtering
		FilteredLevelTotal: stats.filteredLevelTotal.Load(),
		FilteredTypeTotal:  stats.filteredTypeTotal.Load(),
		// Formatting
		FormatterRejectedTotal: stats.formatterRejectedTotal.Load(),
		// Sampling
		SampledOutTotal: stats.sampledOutTotal.Load(),
		SampledTotal:    stats.sampledTotal.Load(),
	}
}
func (stats *Stats) Write(w io.Writer) {
	buf := make([]byte, 0, 8192)
	for i := range statsDescriptions {
		d := &statsDescriptions[i]
		buf = append(buf, "# HELP "...)
		buf = append(buf, d.name...)
		buf = append(buf, ' ')
		buf = append(buf, d.help...)
		buf = append(buf, '\n', '#', ' ', 'T', 'Y', 'P', 'E', ' ')
		buf = append(buf, d.name...)
		buf = append(buf, ' ')
		buf = append(buf, d.format...)
		buf = append(buf, '\n')
		buf = append(buf, d.name...)
		buf = append(buf, ' ')
		buf = strconv.AppendInt(buf, d.value(stats), 10)
		buf = append(buf, '\n')
	}
	if _, err := w.Write(buf); err != nil {
		fmt.Fprintf(DefaultWriterErr, "ulog: stats write error: %v\n", err)
	}
}
func (statsRegistry *StatsRegistry) Get(name string) (*Stats, bool) {
	statsRegistry.mu.RLock()
	defer statsRegistry.mu.RUnlock()
	stats, ok := statsRegistry.stats[name]
	return stats, ok
}
func (statsRegistry *StatsRegistry) Len() int {
	statsRegistry.mu.RLock()
	defer statsRegistry.mu.RUnlock()
	return len(statsRegistry.stats)
}
func (statsRegistry *StatsRegistry) Register(name string, stats *Stats) {
	if name == "" || stats == nil {
		return
	}
	statsRegistry.mu.Lock()
	defer statsRegistry.mu.Unlock()
	statsRegistry.stats[name] = stats
}
func (statsRegistry *StatsRegistry) Unregister(name string) {
	statsRegistry.mu.Lock()
	defer statsRegistry.mu.Unlock()
	delete(statsRegistry.stats, name)
}
func (statsRegistry *StatsRegistry) Write(w io.Writer) {
	statsRegistry.mu.RLock()
	names := make([]string, 0, len(statsRegistry.stats))
	snapshot := make(map[string]*Stats, len(statsRegistry.stats))
	for name, m := range statsRegistry.stats {
		names = append(names, name)
		snapshot[name] = m
	}
	statsRegistry.mu.RUnlock()
	if len(snapshot) == 0 {
		return
	}
	sort.Strings(names)
	buf := make([]byte, 0, 8192)
	for i := range statsDescriptions {
		d := &statsDescriptions[i]
		buf = append(buf, "# HELP "...)
		buf = append(buf, d.name...)
		buf = append(buf, ' ')
		buf = append(buf, d.help...)
		buf = append(buf, "\n# TYPE "...)
		buf = append(buf, d.name...)
		buf = append(buf, ' ')
		buf = append(buf, d.format...)
		buf = append(buf, '\n')
		for _, name := range names {
			buf = append(buf, d.name...)
			buf = append(buf, "{sink=\""...)
			buf = append(buf, escapeLabelValue(name)...)
			buf = append(buf, "\"} "...)
			buf = strconv.AppendInt(buf, d.value(snapshot[name]), 10)
			buf = append(buf, '\n')
		}
	}
	if _, err := w.Write(buf); err != nil {
		fmt.Fprintf(DefaultWriterErr, "ulog: stats registry write error: %v\n", err)
	}
}

// Private constants
const batchSizeMinInit int64 = math.MaxInt64

// Private variables
var defaultStats = NewStats()
var defaultStatsRegistry = NewStatsRegistry()
var labelValueReplacer = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
var statsDescriptions = []statsDescription{
	{"ulog_async_dropped_total", "Total records irreversibly lost in async writer (writer closed, fallback unavailable).", "counter", func(stats *Stats) int64 { return stats.asyncDroppedTotal.Load() }},
	{"ulog_async_fallback_total", "Total records rerouted to synchronous delivery (async buffer full).", "counter", func(stats *Stats) int64 { return stats.asyncFallbackTotal.Load() }},
	{"ulog_failed_total", "Total send failures.", "counter", func(stats *Stats) int64 { return stats.failedTotal.Load() }},
	{"ulog_rate_limited_total", "Total rate-limit responses.", "counter", func(stats *Stats) int64 { return stats.rateLimitedTotal.Load() }},
	{"ulog_retried_total", "Total retries.", "counter", func(stats *Stats) int64 { return stats.retriedTotal.Load() }},
	{"ulog_sent_bytes_total", "Total bytes sent.", "counter", func(stats *Stats) int64 { return stats.sentBytes.Load() }},
	{"ulog_sent_total", "Total records sent.", "counter", func(stats *Stats) int64 { return stats.sentTotal.Load() }},
	{"ulog_uptime_seconds", "Uptime in seconds.", "gauge", func(stats *Stats) int64 {
		return int64(time.Since(time.Unix(0, stats.startTime.Load())).Seconds())
	}},
	// Batch
	{"ulog_batch_buffer_size", "Current batch buffer size.", "gauge", func(stats *Stats) int64 { return stats.batchBufferSize.Load() }},
	{"ulog_batch_flushes_total", "Total batch flushes.", "counter", func(stats *Stats) int64 { return stats.batchFlushesTotal.Load() }},
	{"ulog_batch_merge_failed_total", "Total batch merge failures.", "counter", func(stats *Stats) int64 { return stats.batchMergeFailedTotal.Load() }},
	{"ulog_batch_overflow_dropped_total", "Total records dropped due to batch buffer overflow.", "counter", func(stats *Stats) int64 { return stats.batchOverflowDroppedTotal.Load() }},
	{"ulog_batch_size_max", "Max batch size seen.", "gauge", func(stats *Stats) int64 { return stats.batchSizeMax.Load() }},
	{"ulog_batch_size_min", "Min batch size seen.", "gauge", func(stats *Stats) int64 { return stats.batchSizeMinValue() }},
	{"ulog_batch_size_total", "Total records in batches.", "counter", func(stats *Stats) int64 { return stats.batchSizeTotal.Load() }},
	// Circuit breaker
	{"ulog_circuit_blocked_total", "Total blocked by circuit.", "counter", func(stats *Stats) int64 { return stats.circuitBlockedTotal.Load() }},
	{"ulog_circuit_closes_total", "Total circuit closes.", "counter", func(stats *Stats) int64 { return stats.circuitClosesTotal.Load() }},
	{"ulog_circuit_opens_total", "Total circuit opens.", "counter", func(stats *Stats) int64 { return stats.circuitOpensTotal.Load() }},
	{"ulog_circuit_state", "Circuit state (0=closed, 1=open, 2=half-open).", "gauge", func(stats *Stats) int64 { return int64(stats.circuitState.Load()) }},
	// Dedup
	{"ulog_dedup_cache_size", "Current dedup cache size.", "gauge", func(stats *Stats) int64 { return stats.dedupCacheSize.Load() }},
	{"ulog_dedup_evictions_total", "Total dedup evictions.", "counter", func(stats *Stats) int64 { return stats.dedupEvictionsTotal.Load() }},
	{"ulog_dedup_hits_total", "Total dedup hits.", "counter", func(stats *Stats) int64 { return stats.dedupHitsTotal.Load() }},
	{"ulog_dedup_misses_total", "Total dedup misses.", "counter", func(stats *Stats) int64 { return stats.dedupMissesTotal.Load() }},
	// Dropped
	{"ulog_dropped_merge_total", "Total records irreversibly lost due to batch merge or size failures.", "counter", func(stats *Stats) int64 { return stats.droppedMergeTotal.Load() }},
	{"ulog_dropped_permanent_total", "Total records dropped due to permanent send errors (4xx, unauthorized, closed).", "counter", func(stats *Stats) int64 { return stats.droppedPermanentTotal.Load() }},
	// Filtering
	{"ulog_filtered_level_total", "Total records filtered by level.", "counter", func(stats *Stats) int64 { return stats.filteredLevelTotal.Load() }},
	{"ulog_filtered_type_total", "Total records filtered by type.", "counter", func(stats *Stats) int64 { return stats.filteredTypeTotal.Load() }},
	// Formatting
	{"ulog_formatter_rejected_total", "Total fields rejected by field parsers.", "counter", func(stats *Stats) int64 { return stats.formatterRejectedTotal.Load() }},
	// Sampling
	{"ulog_sampled_out_total", "Total records sampled out.", "counter", func(stats *Stats) int64 { return stats.sampledOutTotal.Load() }},
	{"ulog_sampled_total", "Total records that passed the sampling stage (error and fatal records bypass sampling).", "counter", func(stats *Stats) int64 { return stats.sampledTotal.Load() }},
}

// Private structures
type noCopy struct{}
type statsDescription struct {
	name   string
	help   string
	format string
	value  func(stats *Stats) int64
}

// Private functions
func atomicMaxInt64(target *atomic.Int64, value int64) int64 {
	for {
		cur := target.Load()
		if value <= cur {
			return cur
		}
		if target.CompareAndSwap(cur, value) {
			return value
		}
	}
}
func atomicMinInt64(target *atomic.Int64, value int64) int64 {
	for {
		cur := target.Load()
		if value >= cur {
			return cur
		}
		if target.CompareAndSwap(cur, value) {
			return value
		}
	}
}
func escapeLabelValue(v string) string {
	return labelValueReplacer.Replace(v)
}

// Private methods
func (*noCopy) Lock()                                      {}
func (*noCopy) Unlock()                                    {}
func (stats *Stats) incAsyncDropped()                      { stats.asyncDroppedTotal.Add(1) }
func (stats *Stats) incAsyncFallback()                     { stats.asyncFallbackTotal.Add(1) }
func (stats *Stats) incFailed()                            { stats.failedTotal.Add(1) }
func (stats *Stats) incRateLimited()                       { stats.rateLimitedTotal.Add(1) }
func (stats *Stats) incRetried()                           { stats.retriedTotal.Add(1) }
func (stats *Stats) addSentBytes(n int64)                  { stats.sentBytes.Add(n) }
func (stats *Stats) incSent()                              { stats.sentTotal.Add(1) }
func (stats *Stats) incSentN(n int64)                      { stats.sentTotal.Add(n) }
func (stats *Stats) setBatchBufferSize(n int64)            { stats.batchBufferSize.Store(n) }
func (stats *Stats) incBatchFlushes()                      { stats.batchFlushesTotal.Add(1) }
func (stats *Stats) incBatchMergeFailed()                  { stats.batchMergeFailedTotal.Add(1) }
func (stats *Stats) incBatchOverflowDroppedTotal()         { stats.batchOverflowDroppedTotal.Add(1) }
func (stats *Stats) incBatchOverflowDroppedTotalN(n int64) { stats.batchOverflowDroppedTotal.Add(n) }
func (stats *Stats) addBatchSizeTotal(n int64)             { stats.batchSizeTotal.Add(n) }
func (stats *Stats) batchSizeMinValue() int64 {
	v := stats.batchSizeMin.Load()
	if v == batchSizeMinInit {
		return 0
	}
	return v
}
func (stats *Stats) incCircuitBlocked()           { stats.circuitBlockedTotal.Add(1) }
func (stats *Stats) incCircuitCloses()            { stats.circuitClosesTotal.Add(1) }
func (stats *Stats) incCircuitOpens()             { stats.circuitOpensTotal.Add(1) }
func (stats *Stats) setCircuitState(s int32)      { stats.circuitState.Store(s) }
func (stats *Stats) setDedupCacheSize(n int64)    { stats.dedupCacheSize.Store(n) }
func (stats *Stats) incDedupEvictions()           { stats.dedupEvictionsTotal.Add(1) }
func (stats *Stats) incDedupHits()                { stats.dedupHitsTotal.Add(1) }
func (stats *Stats) incDedupMisses()              { stats.dedupMissesTotal.Add(1) }
func (stats *Stats) incDedupMissesN(n int64)      { stats.dedupMissesTotal.Add(n) }
func (stats *Stats) incDroppedMergeN(n int64)     { stats.droppedMergeTotal.Add(n) }
func (stats *Stats) incDroppedPermanentN(n int64) { stats.droppedPermanentTotal.Add(n) }
func (stats *Stats) incFilteredLevel()            { stats.filteredLevelTotal.Add(1) }
func (stats *Stats) incFilteredType()             { stats.filteredTypeTotal.Add(1) }
func (stats *Stats) incFormatterRejected()        { stats.formatterRejectedTotal.Add(1) }
func (stats *Stats) incSampledOut()               { stats.sampledOutTotal.Add(1) }
func (stats *Stats) incSampled()                  { stats.sampledTotal.Add(1) }
func (stats *Stats) incSampledN(n int64)          { stats.sampledTotal.Add(n) }
func (stats *Stats) reset() {
	stats.asyncDroppedTotal.Store(0)
	stats.asyncFallbackTotal.Store(0)
	stats.failedTotal.Store(0)
	stats.rateLimitedTotal.Store(0)
	stats.retriedTotal.Store(0)
	stats.sentBytes.Store(0)
	stats.sentTotal.Store(0)
	stats.resetStartTime()
	// Batch
	stats.batchBufferSize.Store(0)
	stats.batchFlushesTotal.Store(0)
	stats.batchMergeFailedTotal.Store(0)
	stats.batchOverflowDroppedTotal.Store(0)
	stats.batchSizeMax.Store(0)
	stats.batchSizeMin.Store(batchSizeMinInit)
	stats.batchSizeTotal.Store(0)
	// Circuit breaker
	stats.circuitBlockedTotal.Store(0)
	stats.circuitClosesTotal.Store(0)
	stats.circuitOpensTotal.Store(0)
	stats.circuitState.Store(0)
	// Dedup
	stats.dedupCacheSize.Store(0)
	stats.dedupEvictionsTotal.Store(0)
	stats.dedupHitsTotal.Store(0)
	stats.dedupMissesTotal.Store(0)
	// Dropped
	stats.droppedMergeTotal.Store(0)
	stats.droppedPermanentTotal.Store(0)
	// Filtering
	stats.filteredLevelTotal.Store(0)
	stats.filteredTypeTotal.Store(0)
	// Formatting
	stats.formatterRejectedTotal.Store(0)
	// Sampling
	stats.sampledOutTotal.Store(0)
	stats.sampledTotal.Store(0)
}
func (stats *Stats) resetStartTime() {
	stats.startTime.Store(time.Now().UnixNano())
}
