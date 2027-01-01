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

::: tip **Примечание**
`context.Context`, передаваемый в методы телеметрии (`InfoWithContext`, `ErrorWithContext` и т.д.), используется **только для извлечения данных** — `WithExtractor` достаёт из него поля вроде `trace_id` или `node_id` и добавляет их в каждую запись. Он **не** управляет транспортом синка: отмена, дедлайны и сетевой ввод-вывод каждого синка регулируются его собственным контекстом (`WithFileContext`, `WithHttpContext`, `WithS3Context`). В `ModeAsync` это заложено в саму архитектуру: записи сначала буферизуются и доставляются позже — задолго после того, как контекст запроса мог быть отменён. Механизма отмены доставки отдельной записи нет: сэмплирование доступно только на уровне SinkHttp (`WithHttpSampleRate`), для остальных синков используйте фильтры уровня или дедуп.
:::

## WithFormat/SetFormat
Переключение между TEXT и JSON выводом на лету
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
Фильтрация логов по важности. Записываются только сообщения с уровнем не ниже настроенного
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
Переключение между синхронной и асинхронной записью на лету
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
Подключает экземпляр `Stats`, который собирает собственные операционные счётчики ulog: количество отправленных и потерянных записей, статистику батчей, состояние circuit breaker, попадания дедупликации и сэмплинг. Экземпляр также подключён к асинхронному писателю, поэтому счётчики работают и в синхронном, и в асинхронном режимах. По умолчанию каждый `Telemetry` использует глобальный экземпляр. `SetStatsInstance(nil)` — пустая операция (no-op). Счётчики отдаются в формате Prometheus через `ulog.StatsHandler(stats)` — это предусмотренный способ их читать.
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
Регистрирует текущий экземпляр `Stats` телеметрии в `StatsRegistry` под именем, чтобы счётчики нескольких телеметрий можно было отдавать вместе — например, через один HTTP-эндпоинт с `ulog.StatsRegistryHandler(registry)`. Опция регистрирует те метрики, которые у телеметрии уже есть: передайте её после `WithStatsInstance()`, чтобы зарегистрировать свой экземпляр, или до него — тогда регистрация будет заменена последующим вызовом `WithStatsInstance()`. Пустое имя пропускает регистрацию. nil-реестр означает фолбэк на глобальный реестр. `SetStatsName(reg, "")` снимает текущее имя, не затрагивая сами метрики, а `SetStatsInstance()` перерегистрирует новый экземпляр под прежним именем — так реестр всегда отдаёт живые счётчики.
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
Переключение между тёмной и светлой цветовыми темами для TEXT вывода.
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
