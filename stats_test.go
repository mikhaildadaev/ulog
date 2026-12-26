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
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func Test_Stats(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	if sta == nil {
		t.Fatal("NewStats() returned nil")
	}
	if sta.StartTime().IsZero() {
		t.Error("StartTime should be set")
	}
	if got := sta.batchSizeMin.Load(); got != batchSizeMinInit {
		t.Errorf("BatchSizeMin = %d, want %d (sentinel)", got, batchSizeMinInit)
	}
}
func Test_Stats_AtomicMaxInt64(t *testing.T) {
	t.Parallel()
	var target atomic.Int64
	target.Store(10)
	if got := atomicMaxInt64(&target, 5); got != 10 {
		t.Errorf("atomicMaxInt64(5) = %d, want 10", got)
	}
	if got := atomicMaxInt64(&target, 20); got != 20 {
		t.Errorf("atomicMaxInt64(20) = %d, want 20", got)
	}
	if target.Load() != 20 {
		t.Errorf("target = %d, want 20", target.Load())
	}
}
func Test_Stats_AtomicMaxInt64_MaxValue(t *testing.T) {
	t.Parallel()
	var target atomic.Int64
	target.Store(math.MaxInt64)
	if got := atomicMaxInt64(&target, math.MaxInt64); got != math.MaxInt64 {
		t.Errorf("got %d, want MaxInt64", got)
	}
}
func Test_Stats_AtomicMinInt64(t *testing.T) {
	t.Parallel()
	var target atomic.Int64
	target.Store(batchSizeMinInit)
	if got := atomicMinInt64(&target, 100); got != 100 {
		t.Errorf("atomicMinInt64(100) = %d, want 100", got)
	}
	if got := atomicMinInt64(&target, 50); got != 50 {
		t.Errorf("atomicMinInt64(50) = %d, want 50", got)
	}
	if got := atomicMinInt64(&target, 200); got != 50 {
		t.Errorf("atomicMinInt64(200) = %d, want 50", got)
	}
	if target.Load() != 50 {
		t.Errorf("target = %d, want 50", target.Load())
	}
}
func Test_Stats_Concurrent(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	var wg sync.WaitGroup
	const workers = 32
	const iterations = 1000
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				sta.sentTotal.Add(1)
				sta.failedTotal.Add(1)
				sta.asyncDroppedTotal.Add(1)
				_ = sta.Snapshot()
			}
		}()
	}
	wg.Wait()
	snap := sta.Snapshot()
	want := int64(workers * iterations)
	if snap.SentTotal != want {
		t.Errorf("SentTotal = %d, want %d", snap.SentTotal, want)
	}
	if snap.FailedTotal != want {
		t.Errorf("FailedTotal = %d, want %d", snap.FailedTotal, want)
	}
	if snap.AsyncDroppedTotal != want {
		t.Errorf("AsyncDroppedTotal = %d, want %d", snap.AsyncDroppedTotal, want)
	}
}
func Test_Stats_Default(t *testing.T) {
	t.Parallel()
	m := DefaultStats()
	if m == nil {
		t.Fatal("DefaultStats() returned nil")
	}
	if m != defaultStats {
		t.Error("DefaultStats() should return defaultStats")
	}
}
func Test_Stats_Handler(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	sta.sentTotal.Store(999)
	sta.circuitState.Store(1)
	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()
	StatsHandler(sta).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("Content-Type = %q, want prefix text/plain", ct)
	}
	if !strings.Contains(ct, "version=0.0.4") {
		t.Errorf("Content-Type = %q, want version=0.0.4", ct)
	}
	out := rec.Body.String()
	if !strings.Contains(out, "ulog_sent_total 999\n") {
		t.Errorf("body did not reflect injected stats: %s", out)
	}
	if !strings.Contains(out, "ulog_circuit_state 1\n") {
		t.Errorf("body missing injected circuit_state: %s", out)
	}
}
func Test_Stats_Handler_Concurrent(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	sta.sentTotal.Store(42)
	var wg sync.WaitGroup
	var failures atomic.Int32
	const workers = 16
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				req := httptest.NewRequest(http.MethodGet, "/stats", nil)
				rec := httptest.NewRecorder()
				StatsHandler(sta).ServeHTTP(rec, req)
				if !strings.Contains(rec.Body.String(), "ulog_sent_total") {
					failures.Add(1)
					return
				}
			}
		}()
	}
	wg.Wait()
	if n := failures.Load(); n != 0 {
		t.Errorf("%d goroutines failed to find ulog_sent_total", n)
	}
}
func Test_Stats_Handler_Custom(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()
	StatsHandler(sta).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "ulog_sent_total") {
		t.Errorf("body missing ulog_sent_total, got %q", rec.Body.String())
	}
}
func Test_Stats_Handler_Default(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()
	StatsHandler(nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain; version=0.0.4; charset=utf-8" {
		t.Errorf("Content-Type = %q, want Prometheus text format", ct)
	}
	if rec.Body.Len() == 0 {
		t.Error("body is empty")
	}
}
func Test_Stats_Handler_Isolation(t *testing.T) {
	t.Parallel()
	sta1 := NewStats()
	sta2 := NewStats()
	sta1.sentTotal.Store(111)
	sta2.sentTotal.Store(222)
	req1 := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec1 := httptest.NewRecorder()
	StatsHandler(sta1).ServeHTTP(rec1, req1)
	req2 := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec2 := httptest.NewRecorder()
	StatsHandler(sta2).ServeHTTP(rec2, req2)
	if !strings.Contains(rec1.Body.String(), "ulog_sent_total 111\n") {
		t.Errorf("m1 output wrong: %s", rec1.Body.String())
	}
	if !strings.Contains(rec2.Body.String(), "ulog_sent_total 222\n") {
		t.Errorf("m2 output wrong: %s", rec2.Body.String())
	}
}
func Test_Stats_Isolation(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	requests1 := 0
	requests2 := 0
	server1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests1++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server1.Close()
	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests2++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server2.Close()
	sta1 := NewStats()
	sta2 := NewStats()
	sinkHttp1, errHttp1 := NewSinkHttp(server1.URL,
		WithHttpDisabledBatch(),
		WithHttpDisabledCircuit(),
		WithHttpFilterLevel(LevelDebug),
		WithHttpStatsInstance(sta1),
	)
	if errHttp1 != nil {
		t.Fatal(errHttp1)
	}
	defer sinkHttp1.Close()
	sinkHttp2, errHttp2 := NewSinkHttp(server2.URL,
		WithHttpDisabledBatch(),
		WithHttpDisabledCircuit(),
		WithHttpFilterLevel(LevelDebug),
		WithHttpStatsInstance(sta2),
	)
	if errHttp2 != nil {
		t.Fatal(errHttp2)
	}
	defer sinkHttp2.Close()
	attrs := WriteAttributes{typeData: DataLog, typeLevel: LevelInfo}
	fields := []Field{String("message", "test")}
	for i := 0; i < 3; i++ {
		sinkHttp1.WriteWithAttributes(attrs, fields)
	}
	sinkHttp2.WriteWithAttributes(attrs, fields)
	if got := sta1.sentTotal.Load(); got != 3 {
		t.Errorf("sta1.SentTotal = %d, want 3", got)
	}
	if got := sta2.sentTotal.Load(); got != 1 {
		t.Errorf("sta2.SentTotal = %d, want 1", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if requests1 != 3 {
		t.Errorf("server1 got %d requests, want 3", requests1)
	}
	if requests2 != 1 {
		t.Errorf("server2 got %d requests, want 1", requests2)
	}
}
func Test_Stats_OTLP_Cloud(t *testing.T) {
	endPoint := strings.TrimRight(os.Getenv("OTLP_GRAFANA_ENDPOINT"), "/")
	token := os.Getenv("OTLP_GRAFANA_TOKEN")
	apiEndPoint := strings.TrimRight(os.Getenv("OTLP_GRAFANA_API_ENDPOINT"), "/")
	apiToken := os.Getenv("OTLP_GRAFANA_API_TOKEN")
	if endPoint == "" || token == "" {
		t.Skip("OTLP_GRAFANA_ENDPOINT or OTLP_GRAFANA_TOKEN not set — skipping integration test")
	}
	if apiEndPoint == "" || apiToken == "" {
		t.Skip("OTLP_GRAFANA_API_ENDPOINT or OTLP_GRAFANA_API_TOKEN not set — read-back skipped")
	}
	probeClient := &http.Client{Timeout: 2 * time.Second}
	probe, err := probeClient.Get(endPoint + "/")
	if err != nil {
		t.Skipf("gateway unreachable: %v", err)
	}
	io.Copy(io.Discard, probe.Body)
	probe.Body.Close()
	if probe.StatusCode == http.StatusForbidden {
		t.Skip("gateway geo-restricted — skipping whole test")
	}
	sta := NewStats()
	sinkOTLP, errOTLP := NewSinkOTLP(endPoint,
		WithHttpHeader("Authorization", "Basic "+token),
		WithHttpStatsInstance(sta),
		WithHttpDisabledBatch(),
	)
	if errOTLP != nil {
		t.Fatal(errOTLP)
	}
	defer sinkOTLP.Close()
	teeSink := NewTeeSink(sinkOTLP.Logs, sinkOTLP.Metrics, sinkOTLP.Traces)
	telemetry := NewTelemetry(
		WithMode(ModeSync, teeSink),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	name := "ulog_it_metric_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	value := 42.5
	telemetry.Error(DataMetric,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", name),
		String("type", "gauge"),
		Float64("value", value),
		String("method", "GET"),
		String("path", "/api/users"),
	)
	snap := sta.Snapshot()
	if snap.FailedTotal != 0 {
		t.Errorf("FailedTotal = %d, want 0 — gateway rejected the record", snap.FailedTotal)
	}
	if snap.SentTotal != 1 {
		t.Errorf("SentTotal = %d, want 1", snap.SentTotal)
	}
	if snap.RateLimitedTotal != 0 {
		t.Errorf("RateLimitedTotal = %d, want 0", snap.RateLimitedTotal)
	}
	uid := func() string {
		req, err := http.NewRequest(http.MethodGet, apiEndPoint+"/api/datasources", nil)
		if err != nil {
			t.Fatalf("datasource request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+apiToken)
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("datasource list failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			if resp.StatusCode == http.StatusForbidden {
				t.Skip("datasource list forbidden (likely geo-restriction) — read-back skipped")
			}
			t.Fatalf("datasource list status = %d", resp.StatusCode)
		}
		var list []struct {
			UID  string `json:"uid"`
			Type string `json:"type"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			t.Fatalf("datasource decode failed: %v", err)
		}
		for _, ds := range list {
			if ds.Type == "prometheus" && ds.UID == "grafanacloud-prom" {
				return ds.UID
			}
		}
		for _, ds := range list {
			if ds.Type == "prometheus" &&
				!strings.Contains(ds.UID, "ml") && !strings.Contains(ds.UID, "use") {
				return ds.UID
			}
		}
		t.Skip("no usable prometheus datasource in stack — read-back skipped")
		return ""
	}()
	expr := fmt.Sprintf(`{__name__=%q, job=~".+"}`, name)
	waitFor := func(timeout time.Duration, what string, check func() bool) {
		t.Helper()
		for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
			if check() {
				return
			}
		}
		t.Fatalf("%s not found within %v", what, timeout)
	}
	waitFor(5*time.Second, "metric "+name+" in Prometheus", func() bool {
		u := fmt.Sprintf("%s/api/datasources/proxy/uid/%s/api/v1/query?query=%s",
			apiEndPoint, uid, url.QueryEscape(expr))
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return false
		}
		req.Header.Set("Authorization", "Bearer "+apiToken)
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		out := string(raw)
		if resp.StatusCode != http.StatusOK {
			return false
		}
		return strings.Contains(out, name) && strings.Contains(out, "42.5")
	})
}
func Test_Stats_Reset(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	sta.asyncDroppedTotal.Store(1)
	sta.failedTotal.Store(2)
	sta.rateLimitedTotal.Store(3)
	sta.retriedTotal.Store(4)
	sta.sentBytes.Store(5)
	sta.sentTotal.Store(6)
	sta.batchBufferSize.Store(7)
	sta.batchFlushesTotal.Store(8)
	sta.batchMergeFailedTotal.Store(9)
	sta.batchOverflowDroppedTotal.Store(10)
	sta.batchSizeMax.Store(11)
	sta.batchSizeMin.Store(12)
	sta.batchSizeTotal.Store(13)
	sta.circuitBlockedTotal.Store(14)
	sta.circuitClosesTotal.Store(15)
	sta.circuitOpensTotal.Store(16)
	sta.circuitState.Store(17)
	sta.dedupCacheSize.Store(18)
	sta.dedupEvictionsTotal.Store(19)
	sta.dedupHitsTotal.Store(20)
	sta.dedupMissesTotal.Store(21)
	sta.filteredDataTotal.Store(22)
	sta.sampledOutTotal.Store(23)
	sta.sampledTotal.Store(24)
	sta.reset()
	snap := sta.Snapshot()
	checks := []struct {
		name string
		got  int64
	}{
		{"AsyncDroppedTotal", snap.AsyncDroppedTotal},
		{"FailedTotal", snap.FailedTotal},
		{"RateLimitedTotal", snap.RateLimitedTotal},
		{"RetriedTotal", snap.RetriedTotal},
		{"SentBytes", snap.SentBytes},
		{"SentTotal", snap.SentTotal},
		{"BatchBufferSize", snap.BatchBufferSize},
		{"BatchFlushesTotal", snap.BatchFlushesTotal},
		{"BatchMergeFailedTotal", snap.BatchMergeFailedTotal},
		{"BatchOverflowDroppedTotal", snap.BatchOverflowDroppedTotal},
		{"BatchSizeMax", snap.BatchSizeMax},
		{"BatchSizeTotal", snap.BatchSizeTotal},
		{"CircuitBlockedTotal", snap.CircuitBlockedTotal},
		{"CircuitClosesTotal", snap.CircuitClosesTotal},
		{"CircuitOpensTotal", snap.CircuitOpensTotal},
		{"CircuitState", int64(snap.CircuitState)},
		{"DedupCacheSize", snap.DedupCacheSize},
		{"DedupEvictionsTotal", snap.DedupEvictionsTotal},
		{"DedupHitsTotal", snap.DedupHitsTotal},
		{"DedupMissesTotal", snap.DedupMissesTotal},
		{"FilteredDataTotal", snap.FilteredDataTotal},
		{"SampledOutTotal", snap.SampledOutTotal},
		{"SampledTotal", snap.SampledTotal},
	}
	for _, c := range checks {
		if c.got != 0 {
			t.Errorf("%s = %d, want 0", c.name, c.got)
		}
	}
	if got := sta.batchSizeMin.Load(); got != batchSizeMinInit {
		t.Errorf("BatchSizeMin = %d, want sentinel %d", got, batchSizeMinInit)
	}
}
func Test_Stats_ResetStartTime(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	sta.startTime.Store(old.UnixNano())
	sta.resetStartTime()
	got := sta.StartTime()
	if got.IsZero() {
		t.Fatal("StartTime is zero after ResetStartTime")
	}
	if !got.After(old) {
		t.Errorf("StartTime was not updated: old=%v new=%v", old, got)
	}
	if got.Year() < 2020 {
		t.Errorf("StartTime looks wrong: %v", got)
	}
}
func Test_Stats_Snapshot(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	sta.asyncDroppedTotal.Store(1)
	sta.failedTotal.Store(2)
	sta.rateLimitedTotal.Store(3)
	sta.retriedTotal.Store(4)
	sta.sentBytes.Store(5)
	sta.sentTotal.Store(6)
	sta.batchBufferSize.Store(7)
	sta.batchFlushesTotal.Store(8)
	sta.batchMergeFailedTotal.Store(9)
	sta.batchOverflowDroppedTotal.Store(10)
	sta.batchSizeMax.Store(11)
	sta.batchSizeMin.Store(12)
	sta.batchSizeTotal.Store(13)
	sta.circuitBlockedTotal.Store(14)
	sta.circuitClosesTotal.Store(15)
	sta.circuitOpensTotal.Store(16)
	sta.circuitState.Store(17)
	sta.dedupCacheSize.Store(18)
	sta.dedupEvictionsTotal.Store(19)
	sta.dedupHitsTotal.Store(20)
	sta.dedupMissesTotal.Store(21)
	sta.filteredDataTotal.Store(22)
	sta.sampledOutTotal.Store(23)
	sta.sampledTotal.Store(24)
	start := sta.StartTime()
	snap := sta.Snapshot()
	want := StatsSnapshot{
		AsyncDroppedTotal:         1,
		FailedTotal:               2,
		RateLimitedTotal:          3,
		RetriedTotal:              4,
		SentBytes:                 5,
		SentTotal:                 6,
		BatchBufferSize:           7,
		BatchFlushesTotal:         8,
		BatchMergeFailedTotal:     9,
		BatchOverflowDroppedTotal: 10,
		BatchSizeMax:              11,
		BatchSizeMin:              12,
		BatchSizeTotal:            13,
		CircuitBlockedTotal:       14,
		CircuitClosesTotal:        15,
		CircuitOpensTotal:         16,
		CircuitState:              17,
		DedupCacheSize:            18,
		DedupEvictionsTotal:       19,
		DedupHitsTotal:            20,
		DedupMissesTotal:          21,
		FilteredDataTotal:         22,
		SampledOutTotal:           23,
		SampledTotal:              24,
	}
	if !snap.StartTime.Equal(start) {
		t.Errorf("Snapshot StartTime mismatch:\n got: %v\nwant: %v", snap.StartTime, start)
	}
	snap.StartTime = time.Time{}
	if snap != want {
		t.Errorf("Snapshot mismatch:\n got: %+v\nwant: %+v", snap, want)
	}
}
func Test_Stats_Write_AllNames(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	sta.asyncDroppedTotal.Store(1)
	sta.failedTotal.Store(2)
	sta.rateLimitedTotal.Store(3)
	sta.retriedTotal.Store(4)
	sta.sentBytes.Store(5)
	sta.sentTotal.Store(6)
	sta.batchBufferSize.Store(7)
	sta.batchFlushesTotal.Store(8)
	sta.batchMergeFailedTotal.Store(9)
	sta.batchOverflowDroppedTotal.Store(10)
	sta.batchSizeMax.Store(11)
	sta.batchSizeMin.Store(12)
	sta.batchSizeTotal.Store(13)
	sta.circuitBlockedTotal.Store(14)
	sta.circuitClosesTotal.Store(15)
	sta.circuitOpensTotal.Store(16)
	sta.circuitState.Store(17)
	sta.dedupCacheSize.Store(18)
	sta.dedupEvictionsTotal.Store(19)
	sta.dedupHitsTotal.Store(20)
	sta.dedupMissesTotal.Store(21)
	sta.filteredDataTotal.Store(22)
	sta.sampledOutTotal.Store(23)
	sta.sampledTotal.Store(24)
	var sb strings.Builder
	sta.Write(&sb)
	out := sb.String()
	checks := []struct {
		name string
		want int64
	}{
		{"ulog_async_dropped_total", 1},
		{"ulog_failed_total", 2},
		{"ulog_rate_limited_total", 3},
		{"ulog_retried_total", 4},
		{"ulog_sent_bytes_total", 5},
		{"ulog_sent_total", 6},
		{"ulog_batch_buffer_size", 7},
		{"ulog_batch_flushes_total", 8},
		{"ulog_batch_merge_failed_total", 9},
		{"ulog_batch_overflow_dropped_total", 10},
		{"ulog_batch_size_max", 11},
		{"ulog_batch_size_min", 12},
		{"ulog_batch_size_total", 13},
		{"ulog_circuit_blocked_total", 14},
		{"ulog_circuit_closes_total", 15},
		{"ulog_circuit_opens_total", 16},
		{"ulog_circuit_state", 17},
		{"ulog_dedup_cache_size", 18},
		{"ulog_dedup_evictions_total", 19},
		{"ulog_dedup_hits_total", 20},
		{"ulog_dedup_misses_total", 21},
		{"ulog_filtered_data_total", 22},
		{"ulog_sampled_out_total", 23},
		{"ulog_sampled_total", 24},
	}
	for _, c := range checks {
		expected := c.name + " " + strconv.FormatInt(c.want, 10) + "\n"
		if !strings.Contains(out, expected) {
			t.Errorf("missing or wrong value: %q\noutput:\n%s", expected, out)
		}
	}
	if !strings.Contains(out, "# HELP ulog_sent_total") {
		t.Error("missing HELP for ulog_sent_total")
	}
	if !strings.Contains(out, "# TYPE ulog_sent_total counter") {
		t.Error("missing TYPE counter for ulog_sent_total")
	}
	if !strings.Contains(out, "# TYPE ulog_uptime_seconds gauge") {
		t.Error("missing TYPE gauge for ulog_uptime_seconds")
	}
	if !strings.Contains(out, "# TYPE ulog_circuit_state gauge") {
		t.Error("missing TYPE gauge for ulog_circuit_state")
	}
}
func Test_Stats_Write_BatchSizeMinSentinel(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	var sb strings.Builder
	sta.Write(&sb)
	out := sb.String()
	sentinel := strconv.FormatInt(batchSizeMinInit, 10)
	if strings.Contains(out, "ulog_batch_size_min "+sentinel) {
		t.Errorf("sentinel value %d leaked into output", batchSizeMinInit)
	}
	if !strings.Contains(out, "ulog_batch_size_min 0\n") {
		t.Errorf("expected ulog_batch_size_min to be 0 when uninitialized; output:\n%s", out)
	}
}
func Test_Stats_Write_BatchSizeMinRealValue(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	sta.batchSizeMin.Store(42)
	var sb strings.Builder
	sta.Write(&sb)
	if !strings.Contains(sb.String(), "ulog_batch_size_min 42\n") {
		t.Errorf("expected ulog_batch_size_min 42; output:\n%s", sb.String())
	}
}
func Test_StatsRegistry_Concurrent(t *testing.T) {
	t.Parallel()
	reg := NewStatsRegistry()
	var wg sync.WaitGroup
	const workers = 16
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				name := "sink" + strconv.Itoa(id)
				sta := NewStats()
				sta.sentTotal.Store(int64(j))
				reg.Register(name, sta)
				if n := reg.Len(); n > workers {
					t.Errorf("Len = %d, want <= %d", n, workers)
				}
				if _, ok := reg.Get(name); !ok {
					t.Errorf("Get(%q) after Register: not found", name)
				}
				reg.Unregister(name)
			}
		}(i)
	}
	wg.Wait()
	if reg.Len() != 0 {
		t.Errorf("Len = %d, want 0 after all unregister", reg.Len())
	}
}
func Test_StatsRegistry_Default(t *testing.T) {
	t.Parallel()
	r := DefaultStatsRegistry()
	if r == nil {
		t.Fatal("DefaultStatsRegistry() returned nil")
	}
	if r != defaultStatsRegistry {
		t.Error("DefaultStatsRegistry() should return defaultStatsRegistry")
	}
}
func Test_StatsRegistry_Handler(t *testing.T) {
	t.Parallel()
	reg := NewStatsRegistry()
	sta := NewStats()
	sta.sentTotal.Store(42)
	reg.Register("test", sta)
	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()
	StatsRegistryHandler(reg).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `ulog_sent_total{sink="test"} 42`) {
		t.Errorf("missing labeled series: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "# HELP ulog_sent_total") {
		t.Error("missing HELP header")
	}
	if !strings.Contains(rec.Body.String(), "# TYPE ulog_sent_total counter") {
		t.Error("missing TYPE header")
	}
}
func Test_StatsRegistry_Handler_Concurrent(t *testing.T) {
	t.Parallel()
	reg := NewStatsRegistry()
	sta := NewStats()
	sta.sentTotal.Store(42)
	reg.Register("base", sta)
	var wg sync.WaitGroup
	var failures atomic.Int32
	const workers = 16
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				req := httptest.NewRequest(http.MethodGet, "/stats", nil)
				rec := httptest.NewRecorder()
				StatsRegistryHandler(reg).ServeHTTP(rec, req)
				if !strings.Contains(rec.Body.String(), `ulog_sent_total{sink="base"}`) {
					failures.Add(1)
					return
				}
			}
		}()
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			name := "churn" + strconv.Itoa(id)
			for j := 0; j < 50; j++ {
				nsta := NewStats()
				nsta.sentTotal.Store(int64(j))
				reg.Register(name, nsta)
				reg.Unregister(name)
			}
		}(i)
	}
	wg.Wait()
	if n := failures.Load(); n != 0 {
		t.Errorf("%d goroutines failed to find base series", n)
	}
	got, ok := reg.Get("base")
	if !ok {
		t.Fatal("base series disappeared after churn")
	}
	if got != sta {
		t.Error("base series pointer changed: corrupted by concurrent churn")
	}
	if reg.Len() != 1 {
		t.Errorf("Len = %d, want 1 after churn", reg.Len())
	}
}
func Test_StatsRegistry_Handler_Custom(t *testing.T) {
	t.Parallel()
	reg := NewStatsRegistry()
	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()
	StatsRegistryHandler(reg).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain; version=0.0.4; charset=utf-8" {
		t.Errorf("Content-Type = %q, want Prometheus text format", ct)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body should be empty for empty registry, got %q", rec.Body.String())
	}
}
func Test_StatsRegistry_HandlerDefault(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()
	StatsRegistryHandler(nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain; version=0.0.4; charset=utf-8" {
		t.Errorf("Content-Type = %q, want Prometheus text format", ct)
	}
}
func Test_StatsRegistry_Register(t *testing.T) {
	t.Parallel()
	reg := NewStatsRegistry()
	sta1 := NewStats()
	sta2 := NewStats()
	reg.Register("a", sta1)
	reg.Register("b", sta2)
	if reg.Len() != 2 {
		t.Errorf("Len = %d, want 2", reg.Len())
	}
	if got, ok := reg.Get("a"); !ok || got != sta1 {
		t.Error("Get(a) missing or != sta1")
	}
	reg.Unregister("a")
	if reg.Len() != 1 {
		t.Errorf("Len = %d, want 1", reg.Len())
	}
	if _, ok := reg.Get("a"); ok {
		t.Error("Get(a) should not be registered")
	}
}
func Test_StatsRegistry_SinkFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sta := NewStats()
	reg := NewStatsRegistry()
	sinkFile, errFile := NewSinkFile(
		filepath.Join(dir, "test.log"),
		WithFileStatsInstance(sta),
		WithFileStatsName(reg, "file"),
	)
	if errFile != nil {
		t.Fatal(errFile)
	}
	defer sinkFile.Close()
	if reg.Len() != 1 {
		t.Errorf("registry.Len = %d, want 1", reg.Len())
	}
	got, ok := reg.Get("file")
	if !ok {
		t.Fatal("registry.Get(file): not registered after NewSinkFile")
	}
	if got != sta {
		t.Error("registry.Get(file): wrong pointer, want sta")
	}
	attrs := WriteAttributes{typeData: DataLog, typeLevel: LevelInfo}
	fields := []Field{String("message", "test")}
	sinkFile.WriteWithAttributes(attrs, fields)
	if sta.SentTotal() != 1 {
		t.Errorf("SentTotal = %d, want 1", sta.SentTotal())
	}
}
func Test_StatsRegistry_SinkHttp(t *testing.T) {
	t.Parallel()
	sta := NewStats()
	reg := NewStatsRegistry()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	sinkHttp, errHttp := NewSinkHttp(srv.URL,
		WithHttpStatsInstance(sta),
		WithHttpStatsName(reg, "test"),
		WithHttpDisabledBatch(),
		WithHttpDisabledCircuit(),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	if reg.Len() != 1 {
		t.Errorf("registry.Len = %d, want 1", reg.Len())
	}
	got, ok := reg.Get("test")
	if !ok {
		t.Fatal("registry.Get(test): not registered after NewSinkHttp")
	}
	if got != sta {
		t.Error("registry.Get(test): wrong pointer, want sta")
	}
	attrs := WriteAttributes{typeData: DataLog, typeLevel: LevelInfo}
	fields := []Field{String("message", "test")}
	sinkHttp.WriteWithAttributes(attrs, fields)
	if sta.SentTotal() != 1 {
		t.Errorf("SentTotal = %d, want 1", sta.SentTotal())
	}
}
func Test_StatsRegistry_Write(t *testing.T) {
	t.Parallel()
	reg := NewStatsRegistry()
	sta1 := NewStats()
	sta1.sentTotal.Store(100)
	sta2 := NewStats()
	sta2.sentTotal.Store(200)
	reg.Register("discord", sta1)
	reg.Register("slack", sta2)
	var sb strings.Builder
	reg.Write(&sb)
	out := sb.String()
	if !strings.Contains(out, `ulog_sent_total{sink="discord"} 100`) {
		t.Errorf("missing discord series: %s", out)
	}
	if !strings.Contains(out, `ulog_sent_total{sink="slack"} 200`) {
		t.Errorf("missing slack series: %s", out)
	}
	if strings.Count(out, "# HELP ulog_sent_total ") != 1 {
		t.Errorf("HELP for ulog_sent_total written %d times, want 1", strings.Count(out, "# HELP ulog_sent_total "))
	}
}
