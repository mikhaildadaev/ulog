---
outline: deep
---

# API / Core / 选项

::: info **关于**
本页涵盖所有配置选项：`Extractor`、`Format`、`Level`、`Mode`、`Stats`、`Theme`。每个选项都附有可运行的代码示例和预期输出。
:::

## WithExtractor/SetExtractor
自动上下文提取。来自 `context.Context` 的字段会自动添加到每条日志、指标和追踪中
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-extractor"),
	ulog.String("name", "http_requests_total"),
	ulog.String("metric_type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
telemetry.SetExtractor()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-extractor"),
	ulog.String("message", "test"),
)
telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-extractor"),
	ulog.String("name", "test"),
	ulog.Kind(ulog.KindServer),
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
{"level":"info","type":"metric","service":"exam-service","namespace":"exam-extractor","name":"http_requests_total","metric_type":"counter","value":42.0,"method":"GET","path":"/api/users","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"log","service":"exam-service","namespace":"exam-extractor","message":"test"}
{"level":"info","type":"trace","service":"exam-service","namespace":"exam-extractor","name":"test","kind":2,"parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200}
```

::: tip **注意**
传入遥测方法（`InfoWithContext`、`ErrorWithContext` 等）的 `context.Context` **仅用于数据提取** —— `WithExtractor` 会从中提取 `trace_id`、`node_id` 等字段，并将其添加到每条记录中。它**不会**控制 sink 的传输：每个 sink 的取消、超时和网络 I/O 由各自的上下文（`WithFileContext`、`WithHttpContext`、`WithS3Context`）管理。在 `ModeAsync` 模式下，这是设计使然：记录先进入缓冲区，稍后才投递 —— 远在请求上下文可能已被取消之后。不存在按单条记录中止投递的机制：采样仅在 HTTP sink 层面可用（`WithHttpSampleRate`），其他 sink 请使用级别过滤器或去重代替。
:::

## WithFormat/SetFormat
在 TEXT 和 JSON 输出之间动态切换
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-format"),
	ulog.String("message", "test-json"),
)
telemetry.SetFormat(ulog.FormatText)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-format"),
	ulog.String("message", "test-text"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-format","message":"test-json","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```
```text
[INFO] type="log" service="exam-service" namespace="exam-format" message="test-text" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" version="1.0.0" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700"
```

## WithLevel/SetLevel
按严重程度过滤日志。仅写入达到或超过配置级别的消息
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithLevel(ulog.LevelDebug),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Debug(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-level"),
	ulog.String("message", "test-debug"),
)
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-level"),
	ulog.String("message", "test-debug"),
)
telemetry.SetLevel(ulog.LevelInfo)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-level"),
	ulog.String("message", "test-info"),
)
telemetry.Warn(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-level"),
	ulog.String("message", "test-info"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"debug","type":"log","service":"exam-service","namespace":"exam-level","message":"test-debug","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"error","type":"log","service":"exam-service","namespace":"exam-level","message":"test-debug","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"log","service":"exam-service","namespace":"exam-level","message":"test-info","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"warn","type":"log","service":"exam-service","namespace":"exam-level","message":"test-info","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

## WithMode/SetMode
动态切换同步和异步写入模式
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeAsync, buf, 1000),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-mode"),
	ulog.String("message", "test-async"),
)
telemetry.SetMode(ulog.ModeSync, buf)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-mode"),
	ulog.String("message", "test-sync"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-mode","message":"test-async","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"log","service":"exam-service","namespace":"exam-mode","message":"test-sync","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

## WithStatsInstance/SetStatsInstance
附加一个 `Stats` 实例，用于收集 ulog 自身的运行计数器：已发送与被丢弃的条目、批处理统计、熔断器状态、去重命中以及采样。该实例同时会接入异步写入器，因此计数器在同步与异步模式下均可正常工作。默认情况下，每个 `Telemetry` 都使用通过 `ulog.StatsGet()` 获取的全局实例。`SetStatsInstance(nil)` 不执行任何操作（no-op）。可通过 `ulog.StatsHandler(stats)` 以 Prometheus 格式导出计数器——这是读取它们的推荐方式。
```go
stats1 := ulog.NewStats()
stats2 := ulog.NewStats()
// Alternative: expose both instances as Prometheus endpoints
// http.Handle("/stats1", ulog.StatsHandler(stats1))
// http.Handle("/stats2", ulog.StatsHandler(stats2))
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithStatsInstance(stats1),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-statsInstance"),
	ulog.String("message", "test-stats1"),
)
telemetry.SetStatsInstance(stats2)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-statsInstance"),
	ulog.String("message", "test-stats2"),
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
将遥测当前的 `Stats` 实例以名称注册到 `StatsRegistry` 中，从而可以把多个遥测的计数器一起暴露出来——例如通过单个 HTTP 端点 ulog.`StatsRegistryHandler(registry)`。该选项注册遥测已持有的指标：在 `WithStatsInstance()` 之后传递它以注册自定义实例，或在它之前传递——此时注册会被随后的 `WithStatsInstance()` 覆盖。空名称会跳过注册；nil 注册表会回退到全局注册表。`SetStatsName(reg, "")` 只注销当前名称而不影响指标本身；`SetStatsInstance()` 会在保留现有名称的前提下重新注册新实例，因此注册表暴露的始终是活跃的计数器。
```go
reg := ulog.NewStatsRegistry()
// Alternative: expose the whole registry as one Prometheus endpoint
// http.Handle("/appStats", ulog.StatsRegistryHandler(reg))
stats := ulog.NewStats()
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithStatsInstance(stats),
	ulog.WithStatsName(reg, "oldName"),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-statsname"),
	ulog.String("message", "test-oldName"),
)
telemetry.SetStatsName(reg, "newName")
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-statsname"),
	ulog.String("message", "test-newName"),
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
在深色和浅色主题之间切换文本输出。
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatText),
	ulog.WithMode(ulog.ModeSync, buf),
	ulog.WithTheme(ulog.ThemeDark),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-theme"),
	ulog.String("message", "test-dark"),
)
telemetry.SetTheme(ulog.ThemeLight)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-theme"),
	ulog.String("message", "test-light"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```text
[INFO] type="log" service="exam-service" namespace="exam-theme" message="test-dark" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" version="1.0.0" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700"
[INFO] type="log" service="exam-service" namespace="exam-theme" message="test-light" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" version="1.0.0" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700"
```
