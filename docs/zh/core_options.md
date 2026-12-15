---
outline: deep
---

# API / Core / 选项

::: info **关于**
本页涵盖所有配置选项：`Extractor`、`Format`、`Level`、`Mode`、`Theme`。每个选项都附有可运行的代码示例和预期输出。
:::

## WithExtractor/SetExtractor
自动上下文提取。来自 `context.Context` 的字段会自动添加到每条日志、指标和追踪中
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
在 TEXT 和 JSON 输出之间动态切换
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
按严重程度过滤日志。仅写入达到或超过配置级别的消息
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
附加一个 `Metrics` 实例，用于收集 ulog 自身的运行计数器：已发送与被丢弃的条目、批处理统计、熔断器状态、去重命中以及采样。该实例同时会接入异步写入器，因此计数器在同步与异步模式下均可正常工作。默认情况下，每个 `Telemetry` 都使用通过 `ulog.MetricsGet()` 获取的全局实例。`SetMetrics(nil)` 不执行任何操作（no-op）。可通过 `ulog.MetricsHandler(metrics)` 以 Prometheus 格式导出计数器——这是读取它们的推荐方式。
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
将遥测当前的 `Metrics` 实例以名称注册到 `MetricsRegistry` 中，从而可以把多个遥测的计数器一起暴露出来——例如通过单个 HTTP 端点 ulog.`MetricsRegistryHandler(registry)`。该选项注册遥测已持有的指标：在 `WithMetrics()` 之后传递它以注册自定义实例，或在它之前传递——此时注册会被随后的 `WithMetrics()` 覆盖。空名称会跳过注册；nil 注册表会回退到全局注册表。`SetMetricsName(reg, "")` 只注销当前名称而不影响指标本身；`SetMetrics()` 会在保留现有名称的前提下重新注册新实例，因此注册表暴露的始终是活跃的计数器。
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
动态切换同步和异步写入模式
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
在深色和浅色主题之间切换文本输出。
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
