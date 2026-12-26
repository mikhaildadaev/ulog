---
outline: deep
---

# API / Core / Options

::: info **Info**
This page covers all configuration options: `Extractor`, `Format`, `Level`, `Mode`, `Stats`, `Theme`. Each option is shown with a working code example and expected output.
:::

## WithExtractor/SetExtractor
Automatic context extraction. Fields from `context.Context` are added to every log, metric, and trace automatically
```go
buf := &bytes.Buffer{}
ctx := context.Background()
ctx = context.WithValue(ctx, "node_id", "123-abc")
ctx = context.WithValue(ctx, "trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700")
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("node_id"),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithContext(ctx, ulog.DataMetric,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-extractor"),
	ulog.String("service", "payments"),
	ulog.String("name", "http_requests_total"),
	ulog.String("type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
telemetry.SetExtractor("trace_id")
telemetry.InfoWithContext(ctx, ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-extractor"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.InfoWithContext(ctx, ulog.DataTrace,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-extractor"),
	ulog.String("service", "payments"),
	ulog.String("name", "test"),
	ulog.Kind(ulog.KindServer),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
	ulog.Duration("duration", 150*time.Millisecond),
	ulog.Time("start_time", time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))),
	ulog.String("status", "OK"),
	ulog.String("status_message", "everything is fine"),
	ulog.Strings("links", []string{
		"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
	}),
	ulog.String("http.method", "GET"),
	ulog.String("http.url", "/api/users"),
	ulog.Int("http.status_code", 200),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"metric","environment":"production","namespace":"exam-extractor","service":"payments","name":"http_requests_total","type":"counter","value":42.0,"method":"GET","path":"/api/users","node_id":"123-abc"}
{"level":"info","type":"log","environment":"production","namespace":"exam-extractor","service":"payments","message":"test","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"trace","environment":"production","namespace":"exam-extractor","service":"payments","name":"test","kind":2,"span_id":"EEE19B7E-C3C1-B100","parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

::: tip **Note**
The `context.Context` passed to telemetry methods (`InfoWithContext`, `ErrorWithContext`, etc.) is used **only for data extraction** — `WithExtractor` pulls fields like `trace_id` or `node_id` from it and adds them to every record. It does **not** control the sink's transport: cancellation, deadlines, and network I/O of each sink are governed by the sink's own context (`WithFileContext`, `WithHttpContext`, `WithS3Context`). In `ModeAsync` this is inherent to the design: records are buffered first and delivered later, long after the request context may have been canceled. There is no per-record abort mechanism: sampling exists only at the HTTP sink level (`WithHttpSampleRate`), for other sinks use level filters or dedup instead.
:::

## WithFormat/SetFormat
Switch between Text and JSON output on the fly
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-format"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-json"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.SetFormat(ulog.FormatText)
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-format"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-text"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","environment":"production","namespace":"exam-format","service":"payments","message":"test-json","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```
```text
[INFO] type="log" environment="production" namespace="exam-format" service="payments" message="test-text" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
```

## WithLevel/SetLevel
Filter logs by severity. Only messages at or above the configured level are written
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithLevel(ulog.LevelDebug),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Debug(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-level"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-debug"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-level"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-debug"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.SetLevel(ulog.LevelInfo)
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-level"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-info"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.Warn(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-level"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-info"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"debug","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-debug","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"error","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-debug","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"info","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-info","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"warn","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-info","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithMode/SetMode
Switch between synchronous and asynchronous writing on the fly
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeAsync, buf, 1000),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-mode"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-async"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.SetMode(ulog.ModeSync, buf)
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-mode"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-sync"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","environment":"production","namespace":"exam-mode","service":"payments","message":"test-async","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"info","type":"log","environment":"production","namespace":"exam-mode","service":"payments","message":"test-sync","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithStatsInstance/SetStatsInstance
Attach a `Stats` instance that collects ulog's own operational counters: sent and dropped entries, batch statistics, circuit breaker state, dedup hits and sampling. The instance is also wired into the async writer, so the counters work in both sync and async modes. By default every `Telemetry` uses the global instance. `SetStatsInstance(nil)` is a no-op. Expose the counters in Prometheus format with `ulog.StatsHandler(stats)` — this is the intended way to read them.
```go
stats1 := ulog.NewStats()
stats2 := ulog.NewStats()
// Alternative: expose both instances as Prometheus endpoints
// http.Handle("/stats1", ulog.StatsHandler(stats1))
// http.Handle("/stats2", ulog.StatsHandler(stats2))
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithStatsInstance(stats1),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-statsInstance"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-stats1"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.SetStatsInstance(stats2)
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-statsInstance"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-stats2"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
fmt.Println(stats1.SentTotal())
fmt.Println(stats2.SentTotal())
```
**Result:**
```text
1
1
```

## WithStatsName/SetStatsName
Register the telemetry's current `Stats` instance in a `StatsRegistry` under a name, so that counters of many telemetries can be exposed together — for example through a single HTTP endpoint with `ulog.StatsRegistryHandler(registry)`. The option registers whichever stats the telemetry already has: pass it after `WithStatsInstance()` to register the custom instance, or before it — the registration is then replaced by the later `WithStatsInstance()`. An empty name skips registration. A `nil` registry falls back to the global registry. `SetStatsName(reg, "")` unregisters the current name without affecting the stats themselves, and `SetStatsInstance()` re-registers the new instance under the existing name, so the registry always exposes live counters.
```go
reg := ulog.NewStatsRegistry()
// Alternative: expose the whole registry as one Prometheus endpoint
// http.Handle("/appStats", ulog.StatsRegistryHandler(reg))
stats := ulog.NewStats()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithStatsInstance(stats),
	ulog.WithStatsName(reg, "oldName"),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-statsname"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-oldName"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.SetStatsName(reg, "newName")
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-statsname"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-newName"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
fmt.Println(reg.Len())
statsOld, okOld := reg.Get("oldName")
fmt.Println(okOld && statsOld == stats)
statsNew, okNew := reg.Get("newName")
fmt.Println(okNew && statsNew == stats)
```
**Result:**
```text
1
false
true
```

## WithTheme/SetTheme
Switch between Dark and Light color themes for Text output.
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatText),
	ulog.WithMode(ulog.ModeSync, buf),
	ulog.WithTheme(ulog.ThemeDark),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-theme"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-dark"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetry.SetTheme(ulog.ThemeLight)
telemetry.Info(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-theme"),
	ulog.String("service", "payments"),
	ulog.String("message", "test-light"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```text
[INFO] type="log" environment="production" namespace="exam-theme" service="payments" message="test-dark" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
[INFO] type="log" environment="production" namespace="exam-theme" service="payments" message="test-light" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
```
