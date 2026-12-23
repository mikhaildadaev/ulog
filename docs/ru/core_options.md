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
{"level":"info","type":"log","message":"user login","node_id":"123-abc"}
{"level":"info","type":"metric","name":"logins","value":1.0,"node_id":"123-abc"}
{"level":"info","type":"trace","span_id":"def","name":"login","duration":150,"node_id":"123-abc"}
{"level":"info","type":"log","message":"user login","trace_id":"abc-123"}
{"level":"info","type":"metric","name":"logins","value":1.0,"trace_id":"abc-123"}
{"level":"info","type":"trace","span_id":"def","name":"login","duration":150,"trace_id":"abc-123"}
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

## WithStatsInstance/SetStatsInstance
Подключает экземпляр `Stats`, который собирает собственные операционные счётчики ulog: количество отправленных и потерянных записей, статистику батчей, состояние circuit breaker, попадания дедупликации и сэмплинг. Экземпляр также подключён к асинхронному писателю, поэтому счётчики работают и в синхронном, и в асинхронном режимах. По умолчанию каждый `Telemetry` использует глобальный экземпляр. `SetStatsInstance(nil)` — пустая операция (no-op). Счётчики отдаются в формате Prometheus через `ulog.StatsHandler(stats)` — это предусмотренный способ их читать.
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
    ulog.String("message", "first"),
)
telemetry.SetStatsInstance(stats2)
telemetry.Info(ulog.DataLog,
    ulog.String("message", "second"),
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
Регистрирует текущий экземпляр `Stats` телеметрии в `StatsRegistry` под именем, чтобы счётчики нескольких телеметрий можно было отдавать вместе — например, через один HTTP-эндпоинт с `ulog.StatsRegistryHandler(registry)`. Опция регистрирует те метрики, которые у телеметрии уже есть: передайте её после `WithStatsInstance()`, чтобы зарегистрировать свой экземпляр, или до него — тогда регистрация будет заменена последующим вызовом `WithStatsInstance()`. Пустое имя пропускает регистрацию. nil-реестр означает фолбэк на глобальный реестр. `SetStatsName(reg, "")` снимает текущее имя, не затрагивая сами метрики, а `SetStatsInstance()` перерегистрирует новый экземпляр под прежним именем — так реестр всегда отдаёт живые счётчики.
```go
reg := ulog.NewStatsRegistry()
// Alternative: expose the whole registry as one Prometheus endpoint
// http.Handle("/appStats", ulog.StatsRegistryHandler(reg))
stats := ulog.NewStats()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithStatsInstance(stats),
	ulog.WithStatsName(reg, "oldname"),
)
defer telemetry.Close()
telemetry.Info(ulog.DataLog,
	ulog.String("message", "first"),
)
telemetry.SetStatsName(reg, "newname")
telemetry.Info(ulog.DataLog,
	ulog.String("message", "second"),
)
fmt.Println(reg.Len())
statsOld, okOld := reg.Get("oldname")
fmt.Println(okOld && statsOld == stats)
statsNew, okNew := reg.Get("newname")
fmt.Println(okNew && statsNew == stats)
```
**Result:**
```text
1
false
true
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
