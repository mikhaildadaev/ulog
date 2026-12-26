---
outline: deep
---

# API / Core / Опции

::: info **Информация**
На этой странице описаны все параметры конфигурации: `Extractor`, `Format`, `Level`, `Mode`, `Stats`, `Theme`. Каждая опция показана с рабочим примером кода и ожидаемым выводом.
:::

## WithExtractor/SetExtractor
Автоматическое извлечение контекста. Поля из `context.Context` автоматически добавляются в каждый лог, метрику и трейс.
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
output := ulog.NormalizeOutput(buf.String())
fmt.Println(output)
```
**Result:**
```json
{"level":"info","type":"metric","environment":"production","namespace":"exam-extractor","service":"payments","name":"http_requests_total","type":"counter","value":42.0,"method":"GET","path":"/api/users","node_id":"123-abc"}
{"level":"info","type":"log","environment":"production","namespace":"exam-extractor","service":"payments","message":"test","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"trace","environment":"production","namespace":"exam-extractor","service":"payments","name":"test","kind":2,"span_id":"EEE19B7E-C3C1-B100","parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

::: tip **Примечание**
`context.Context`, передаваемый в методы телеметрии (`InfoWithContext`, `ErrorWithContext` и т.д.), используется **только для извлечения данных** — `WithExtractor` достаёт из него поля вроде `trace_id` или `node_id` и добавляет их в каждую запись. Он **не** управляет транспортом синка: отмена, дедлайны и сетевой ввод-вывод каждого синка регулируются его собственным контекстом (`WithFileContext`, `WithHttpContext`, `WithS3Context`). В `ModeAsync` это заложено в саму архитектуру: записи сначала буферизуются и доставляются позже — задолго после того, как контекст запроса мог быть отменён. Механизма отмены доставки отдельной записи нет: сэмплирование доступно только на уровне SinkHttp (`WithHttpSampleRate`), для остальных синков используйте фильтры уровня или дедуп.
:::

## WithFormat/SetFormat
Переключение между TEXT и JSON выводом на лету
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
output := ulog.NormalizeOutput(buf.String())
fmt.Println(output)
```
**Result:**
```json
{"level":"info","type":"log","environment":"production","namespace":"exam-format","service":"payments","message":"test-json","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```
```text
[INFO] type="log" environment="production" namespace="exam-format" service="payments" message="test-text" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
```

## WithLevel/SetLevel
Фильтрация логов по важности. Записываются только сообщения с уровнем не ниже настроенного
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
output := ulog.NormalizeOutput(buf.String())
fmt.Println(output)
```
**Result:**
```json
{"level":"debug","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-debug","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"error","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-debug","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"info","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-info","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"warn","type":"log","environment":"production","namespace":"exam-level","service":"payments","message":"test-info","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithMode/SetMode
Переключение между синхронной и асинхронной записью на лету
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
output := ulog.NormalizeOutput(buf.String())
fmt.Println(output)
```
**Result:**
```json
{"level":"info","type":"log","environment":"production","namespace":"exam-mode","service":"payments","message":"test-async","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"info","type":"log","environment":"production","namespace":"exam-mode","service":"payments","message":"test-sync","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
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
Регистрирует текущий экземпляр `Stats` телеметрии в `StatsRegistry` под именем, чтобы счётчики нескольких телеметрий можно было отдавать вместе — например, через один HTTP-эндпоинт с `ulog.StatsRegistryHandler(registry)`. Опция регистрирует те метрики, которые у телеметрии уже есть: передайте её после `WithStatsInstance()`, чтобы зарегистрировать свой экземпляр, или до него — тогда регистрация будет заменена последующим вызовом `WithStatsInstance()`. Пустое имя пропускает регистрацию. nil-реестр означает фолбэк на глобальный реестр. `SetStatsName(reg, "")` снимает текущее имя, не затрагивая сами метрики, а `SetStatsInstance()` перерегистрирует новый экземпляр под прежним именем — так реестр всегда отдаёт живые счётчики.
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
Переключение между тёмной и светлой цветовыми темами для TEXT вывода.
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
output := ulog.NormalizeOutput(buf.String())
fmt.Println(output)
```
**Result:**
```text
[INFO] type="log" environment="production" namespace="exam-theme" service="payments" message="test-dark" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
[INFO] type="log" environment="production" namespace="exam-theme" service="payments" message="test-light" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
```
