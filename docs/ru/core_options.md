---
outline: deep
---

# API / Core / Опции

::: info **Информация**
На этой странице описаны все параметры конфигурации: `Extractor`, `Format`, `Level`, `Mode`, `Theme`. Каждая опция показана с рабочим примером кода и ожидаемым выводом.
:::

## WithExtractor/SetExtractor
Автоматическое извлечение контекста. Поля из `context.Context` автоматически добавляются в каждый лог, метрику и трейс.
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
Переключение между TEXT и JSON выводом на лету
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
Фильтрация логов по важности. Записываются только сообщения с уровнем не ниже настроенного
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
Подключает экземпляр `Metrics`, который собирает собственные операционные счётчики ulog: отправленные и отброшенные записи, статистику батчей, состояние circuit breaker, попадания дедупликации и сэмплинг. Экземпляр также протягивается в async-райтер, поэтому счётчики работают и в синхронном, и в асинхронном режимах. По умолчанию каждый `Telemetry` использует глобальный экземпляр, доступный через `ulog.MetricsGet()`. `SetMetrics(nil)` — no-op. Экспортируйте счётчики в формате Prometheus через `ulog.MetricsHandler(metrics)` — это основной способ их читать.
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
Регистрирует текущий экземпляр `Metrics` телеметрии в `MetricsRegistr`y под именем, чтобы счётчики нескольких телеметрий можно было отдавать вместе — например, через один HTTP-эндпоинт с `ulog.MetricsRegistryHandler(registry)`. Опция регистрирует те метрики, которые у телеметрии уже есть: передайте её после `WithMetrics()`, чтобы зарегистрировать свой экземпляр, или до него — тогда регистрация будет заменена последующим вызовом `WithMetrics()`. Пустое имя пропускает регистрацию. nil-реестр означает фолбэк на глобальный реестр. `SetMetricsName(reg, "")` снимает текущее имя, не затрагивая сами метрики, а `SetMetrics()` перерегистрирует новый экземпляр под прежним именем — так реестр всегда отдаёт живые счётчики.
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
Переключение между синхронной и асинхронной записью на лету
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
Переключение между тёмной и светлой цветовыми темами для TEXT вывода.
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
