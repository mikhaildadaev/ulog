---
outline: deep
---

# API / Core / Конструкторы

::: info **Информация**
На этой странице описано, как создать экземпляр телеметрии, настроить все параметры и разобраться в каждом типе данных и конструкторе полей.
:::

## NewTelemetry
Создание экземпляра телеметрии со всеми параметрами конфигурации
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatText),
	ulog.WithLevel(ulog.LevelDebug),
	ulog.WithMode(ulog.ModeAsync, buf, 1000),
	ulog.WithTheme(ulog.ThemeDark),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-telemetry"),
	ulog.String("message", "test"),
)
telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-telemetry"),
	ulog.String("name", "http_requests_total"),
	ulog.String("type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-telemetry"),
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
telemetry.SetExtractor("environment", "host_id", "instance_id", "version", "trace_id")
telemetry.SetFormat(ulog.FormatJson)
telemetry.SetLevel(ulog.LevelDebug)
telemetry.SetMode(ulog.ModeSync, buf)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-telemetry"),
	ulog.String("message", "test"),
)
telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-telemetry"),
	ulog.String("name", "http_requests_total"),
	ulog.String("type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-telemetry"),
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
```text
[INFO] type="log" service="exam-service" namespace="exam-telemetry" message="test"
[INFO] type="metric" service="exam-service" namespace="exam-telemetry" name="http_requests_total" type="counter" value=42.0 method="GET" path="/api/users"
[INFO] type="trace" service="exam-service" namespace="exam-telemetry" name="test" kind=2 parent_span_id="AAA19B7E-C3C1-B100" duration="150ms" start_time="2026-12-25T13:15:00.000000+03:00" status="OK" status_message="everything is fine" links=["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"] http.method="GET" http.url="/api/users" http.status_code=200
```
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-telemetry","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"metric","service":"exam-service","namespace":"exam-telemetry","name":"http_requests_total","type":"counter","value":42.0,"method":"GET","path":"/api/users","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"trace","service":"exam-service","namespace":"exam-telemetry","name":"test","kind":2,"parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

::: tip **Примечание**
Вызов `SetExtractor()` без аргументов очищает все ключи извлечения: ранее настроенные ключи теряются, и записи перестают обогащаться данными из `context.Context`. Передавать контекст в `InfoWithContext` и подобные методы по-прежнему можно — он просто больше не разворачивается в поля. Чтобы восстановить извлечение, вызовите `SetExtractor(keys...)` заново.
:::

| Name                                                                         | Description                                                                     | Values                                                             | Default          |
|------------------------------------------------------------------------------|---------------------------------------------------------------------------------|--------------------------------------------------------------------|------------------|
| [`WithExtractor()`](/ru/core_options#withextractor-setextractor)             | Auto-extract fields from `context.Context` by key names                         | `keys ...string`                                                   |                  |
| [`WithFormat()`](/ru/core_options#withformat-setformat)                      | Output format: structured JSON or human-readable TEXT with optional ANSI colors | `FormatJson`, `FormatText`                                         | `FormatJson`     |
| [`WithLevel()`](/ru/core_options#withlevel-setlevel)                         | Minimum log severity. Only messages at or above this level are written          | `LevelDebug`, `LevelError`, `LevelFatal`, `LevelInfo`, `LevelWarn` | `LevelInfo`      |
| [`WithMode()`](/ru/core_options#withmode-setmode)                            | Write mode: non-blocking `ModeAsync` with buffer or blocking `ModeSync`         | `ModeAsync`, `ModeSync`                                            | `ModeSync`       |
| [`WithStatsInstance()`](/ru/core_options#withstatsinstance-setstatsinstance) | Collects ulog's own operational counters                                        | `*Stats`                                                           | (global)         |
| [`WithStatsName()`](/ru/core_options#withstatsname-setstatsname)             | Registers stats in a registry under a name                                      | `*StatsRegistry`, `string`                                         | (not registered) |
| [`WithTheme()`](/ru/core_options#withtheme-settheme)                         | ANSI color theme for TEXT output: optimized for dark or light terminals         | `ThemeDark`, `ThemeLight`                                          | `ThemeDark`      |

| Name                                | Description                                    | Values                                                                                                                                                     |
|-------------------------------------|------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [`TypeData`](/ru/core_types#data)   | Log messages, Prometheus metrics, Tempo traces | `DataLog`, `DataMetric`, `DataTrace`                                                                                                                       |
| [`TypeField`](/ru/core_types#field) | 16 type-safe field constructors                | `Bool`, `Bools`, `Duration`, `Durations`, `Error`, `Errors`, `Float64`, `Floats64`, `Int`, `Ints`, `Int64`, `Ints64`, `String`, `Strings`, `Time`, `Times` |

## NewTelemetryLog
Адаптер для стандартного `log.Logger`
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, buf),
	ulog.WithFormat(ulog.FormatText),
)
defer telemetry.Close()
telemetryLogger := ulog.NewTelemetryLogger(ulog.LevelError, telemetry)
telemetryLogger.Println("this will be logged as ERROR")
telemetryLogger.Printf("user %s failed to login", "john")
telemetryLogger.Println("another error message")
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```text
[ERROR] type="log" message="this will be logged as ERROR"
[ERROR] type="log" message="user john failed to login"
[ERROR] type="log" message="another error message"
```
