---
outline: deep
---

# API / Sink / Методы

::: info **Информация**
На этой странице описаны runtime-методы `TeeSink`: `Add`, `Close`, `Flush`, `Len`, `Remove` и `Replace`.
:::

## Add
Добавляет writer в список во время выполнения. Новый writer начинает получать записи немедленно; ранее накопленное содержимое существующих writers не затрагивается.
```go
buf1 := &bytes.Buffer{}
buf2 := &bytes.Buffer{}
tee := ulog.NewTeeSink(buf1)
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, tee),
)
defer telemetry.Close()
tee.Add(buf2)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-teeadd"),
	ulog.String("message", "test"),
)
fmt.Println(ulog.NormalizeOutput(buf1.String()))
fmt.Println(ulog.NormalizeOutput(buf2.String()))
```
**Result:**
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeadd","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeadd","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

## Close
Передаёт вызов каждому writer, реализующему `io.Closer`, перехватывая panic каждого writer и превращая их в ошибки. Идемпотентен: первый вызов закрывает всех потомков, каждый последующий возвращает тот же результат, не затрагивая writers.
```go
buf := &bytes.Buffer{}
tee := ulog.NewTeeSink(buf)
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, tee),
)
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-teeclose"),
	ulog.String("message", "test"),
)
fmt.Println(telemetry.Close())
fmt.Println(tee.Close())
fmt.Println(tee.Close())
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```text
<nil>
<nil>
<nil>
```
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeclose","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

## Flush
Передаёт вызов каждому writer, реализующему `Flush() error`; у кого его нет — молча пропускается. Ошибки группируются по writer'ам (`tee[1]: ...`) под одной общей ошибкой tee, и каждый writer всегда обрабатывается ровно один раз.
```go
buf := &bytes.Buffer{}
tee := ulog.NewTeeSink(buf)
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, tee),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-teeflush"),
	ulog.String("message", "test"),
)
fmt.Println(tee.Flush())
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```text
<nil>
```
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeflush","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

::: warning **Внимание**
`Close` и `Flush` обходят список writers последовательно: медленный или паникующий writer задерживает остальные до возврата собственного вызова (panic перехватывается, но только после возврата writer'а). Ошибки не прерывают цикл — каждый writer всегда обрабатывается ровно один раз.
:::

## Len
Возвращает текущее число writers. Счётчик читается из того же lock-free снапшота, которым пользуется путь записи, поэтому всегда отражает живой список.
```go
buf1 := &bytes.Buffer{}
buf2 := &bytes.Buffer{}
buf3 := &bytes.Buffer{}
tee := ulog.NewTeeSink(buf1, buf2)
fmt.Println(tee.Len())
tee.Add(buf3)
fmt.Println(tee.Len())
```
**Result:**
```text
2
3
```

## Remove
Удаляет writer по индексу. Индекс вне диапазона возвращает ошибку; сам список и оставшиеся writers не затрагиваются.
```go
buf1 := &bytes.Buffer{}
buf2 := &bytes.Buffer{}
tee := ulog.NewTeeSink(buf1, buf2)
if err := tee.Remove(0); err != nil {
	fmt.Println("skip:", err)
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, tee),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-teeremove"),
	ulog.String("message", "test"),
)
fmt.Println(tee.Remove(5))
fmt.Println(ulog.NormalizeOutput(buf2.String()))
```
**Result:**
```text
ulog: TeeSink index out of range: 5
```
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeremove","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

## Replace
Заменяет writer по индексу. Отвязанный writer никогда не закрывается — он сохраняет всё записанное в него до замены, что позволяет использовать `Replace` для опустошения одного адресата и переключения на другой без потери данных.
```go
buf1 := &bytes.Buffer{}
buf2 := &bytes.Buffer{}
tee := ulog.NewTeeSink(buf1)
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, tee),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-teereplace"),
	ulog.String("message", "test-before"),
)
if err := tee.Replace(0, buf2); err != nil {
	fmt.Println("skip:", err)
	return
}
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-teereplace"),
	ulog.String("message", "test-after"),
)
fmt.Println(ulog.NormalizeOutput(buf1.String()))
fmt.Println(ulog.NormalizeOutput(buf2.String()))
```
**Result:**
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teereplace","message":"test-before","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teereplace","message":"test-after","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

::: tip **Примечание**
`Remove` и `Replace` никогда не закрывают отвязываемый writer — даже если он реализует `io.Closer`. Если он владеет ресурсами (файловые дескрипторы, сетевые соединения), закройте его вручную.
:::
