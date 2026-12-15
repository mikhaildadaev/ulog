---
outline: deep
---

# API / Core / Options

::: info **Info**
This page covers all configuration options: `Extractor`, `Format`, `Level`, `Mode`, `Theme`. Each option is shown with a working code example and expected output.
:::

## WithExtractor/SetExtractor
Automatic context extraction. Fields from `context.Context` are added to every log, metric, and trace automatically
```go
ctx := context.Background()
ctx = context.WithValue(ctx, "node_id", "123-abc")
ctx = context.WithValue(ctx, "trace_id", "abc-123")
telemetry := ulog.NewTelemetry(
    ulog.WithExtractor("node_id")
)
defer telemetry.Close()
telemetry.InfoWithContext(ctx, ulog.DataLog, 
    ulog.String("message", "user login"),
)
telemetry.InfoWithContext(ctx, ulog.DataMetric,
    ulog.String("name", "logins"),
    ulog.Float64("value", 1.0),
)
telemetry.InfoWithContext(ctx, ulog.DataTrace,
    ulog.String("span_id", "def"),
    ulog.String("name", "login"),
    ulog.Int64("duration", 150),
)
telemetry.SetExtractor("trace_id")
telemetry.InfoWithContext(ctx, ulog.DataLog, 
    ulog.String("message", "user login"),
)
telemetry.InfoWithContext(ctx, ulog.DataMetric,
    ulog.String("name", "logins"),
    ulog.Float64("value", 1.0),
)
telemetry.InfoWithContext(ctx, ulog.DataTrace,
    ulog.String("span_id", "def"),
    ulog.String("name", "login"),
    ulog.Int64("duration", 150),
)
```
**Result:**
```json
{
    "level":"info",
    "type":"log",
    "message":"user login",
    "node_id":"123-abc"
}
{
    "level":"info",
    "type":"metric",
    "name":"logins",
    "value":1.0,
    "node_id":"123-abc"
}
{
    "level":"info",
    "type":"trace",
    "span_id":"def",
    "name":"login",
    "duration":150,
    "node_id":"123-abc"
}
{
    "level":"info",
    "type":"log",
    "message":"user login",
    "trace_id":"abc-123"
}
{
    "level":"info",
    "type":"metric",
    "name":"logins",
    "value":1.0,
    "trace_id":"abc-123"
}
{
    "level":"info",
    "type":"trace",
    "span_id":"def",
    "name":"login",
    "duration":150,
    "trace_id":"abc-123"
}
```

## WithFormat/SetFormat
Switch between Text and JSON output on the fly
```go
telemetry := ulog.NewTelemetry(
    ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
    ulog.String("message", "json message"),
)
telemetry.SetFormat(ulog.FormatText)
telemetry.Info(ulog.DataLog,
    ulog.String("message", "text message"),
)
```
**Result:**
```json
{"level":"info","type":"log","message":"json message"}
```
```text
[INFO] type="log" message="text message"
```

## WithLevel/SetLevel
Filter logs by severity. Only messages at or above the configured level are written
```go
telemetry := ulog.NewTelemetry(
    ulog.WithLevel(ulog.LevelDebug),
)
defer telemetry.Close()
telemetry.Debug(ulog.DataLog,
    ulog.String("message", "debug message"),
)
telemetry.Error(ulog.DataLog,
    ulog.String("message", "error message"),
)
telemetry.SetLevel(ulog.LevelInfo)
telemetry.Info(ulog.DataLog,
    ulog.String("message", "info message"),
)
telemetry.Warn(ulog.DataLog,
    ulog.String("message", "warn message"),
)
```
**Result:**
```json
{"level":"debug","type":"log","message":"debug message"}
{"level":"error","type":"log","message":"error message"}
{"level":"info","type":"log","message":"info message"}
{"level":"warn","type":"log","message":"warn message"}
```

## WithMetrics/SetMetrics
Attach a `Metrics` instance that collects ulog's own operational counters: sent and dropped entries, batch statistics, circuit breaker state, dedup hits and sampling. The instance is also wired into the async writer, so the counters work in both sync and async modes. By default every `Telemetry` uses the global instance available via `ulog.MetricsGet()`. `SetMetrics(nil)` is a no-op. Expose the counters in Prometheus format with `ulog.MetricsHandler(metrics)` — this is the intended way to read them.
```go
metric1 := ulog.NewMetrics()
metric2 := ulog.NewMetrics()
// Alternative: expose both instances as Prometheus endpoints
// http.Handle("/metrics1", ulog.MetricsHandler(metric1))
// http.Handle("/metrics2", ulog.MetricsHandler(metric2))
telemetry := ulog.NewTelemetry(
    ulog.WithFormat(ulog.FormatJson),
    ulog.WithMetrics(metric1),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
    ulog.String("message", "first"),
)
telemetry.SetMetrics(metric2)
telemetry.Info(ulog.DataLog,
    ulog.String("message", "second"),
)
fmt.Println(metric1.SentTotal())
fmt.Println(metric2.SentTotal())
```
**Result:**
```text
1
1
```

## WithMetricsName/SetMetricsName
Register the telemetry's current `Metrics` instance in a `MetricsRegistry` under a name, so that counters of many telemetries can be exposed together — for example through a single HTTP endpoint with `ulog.MetricsRegistryHandler(registry)`. The option registers whichever metrics the telemetry already has: pass it after `WithMetrics()` to register the custom instance, or before it — the registration is then replaced by the later `WithMetrics()`. An empty name skips registration. A `nil` registry falls back to the global registry. `SetMetricsName(reg, "")` unregisters the current name without affecting the metrics themselves, and `SetMetrics()` re-registers the new instance under the existing name, so the registry always exposes live counters.
```go
reg := ulog.NewMetricsRegistry()
// Alternative: expose the whole registry as one Prometheus endpoint
// http.Handle("/appMetrics", ulog.MetricsRegistryHandler(reg))
coreMetrics := ulog.NewMetrics()
fileMetrics := ulog.NewMetrics()
telemetry := ulog.NewTelemetry(
    ulog.WithFormat(ulog.FormatJson),
    ulog.WithMetrics(coreMetrics),
    ulog.WithMetricsName(reg, "core"),
)
defer telemetry.Close()
sinkFile, err := ulog.NewSinkFile("logs/app.log",
    ulog.WithFileMetrics(fileMetrics),
    ulog.WithFileMetricsName(reg, "file"),
)
if err != nil {
    log.Fatalf("ulog: cannot open log file: %v", err)
}
defer sinkFile.Close()
telemetry.Info(ulog.DataLog,
    ulog.String("message", "first"),
)
telemetry.SetMetricsName(reg, "renamed")
telemetry.Info(ulog.DataLog,
    ulog.String("message", "second"),
)
fmt.Println(reg.Get("core") == nil)
fmt.Println(reg.Get("renamed") == coreMetrics)
fmt.Println(reg.Len())
```
**Result:**
```text
true
true
2
```

## WithMode/SetMode
Switch between synchronous and asynchronous writing on the fly
```go
telemetry := ulog.NewTelemetry(
    ulog.WithMode(ulog.ModeAsync, ulog.DefaultWriterOut, 1000),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
    ulog.String("message", "async message"),
)
telemetry.SetMode(ulog.ModeSync, ulog.DefaultWriterOut)
telemetry.Info(ulog.DataLog,
    ulog.String("message", "sync message"),
)
```
**Result:**
```json
{"level":"info","type":"log","message":"async message"}
{"level":"info","type":"log","message":"sync message"}
```

## WithTheme/SetTheme
Switch between Dark and Light color themes for Text output.
```go
telemetry := ulog.NewTelemetry(
    ulog.WithFormat(ulog.FormatText),
    ulog.WithTheme(ulog.ThemeDark),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
    ulog.String("message", "dark message"),
)
telemetry.SetTheme(ulog.ThemeLight)
telemetry.Info(ulog.DataLog,
    ulog.String("message", "light message"),
)
```
**Result:**
```text
[INFO] type="log" message="dark message"
[INFO] type="log" message="light message"
```
