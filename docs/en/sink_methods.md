---
outline: deep
---

# API / Sink / Methods

::: info **Info**
This page covers the `TeeSink` runtime methods: `Add`, `Remove`, `Replace`, `Len`, `Flush` and `Close`.
:::

## Add
Appends a writer to the list at runtime. The new writer starts receiving records immediately; previously buffered content of existing writers is untouched.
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
Propagates to every writer implementing `io.Closer`, recovering per-writer panics and reporting them as errors. Idempotent: the first call closes all children, every subsequent call returns the same result without touching writers again.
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
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeclose","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

## Flush
Propagates to every writer implementing `Flush() error`; writers that do not are silently skipped. Errors are joined per writer (`tee[1]: ...`) under a single tee error, and every writer is always attempted, exactly once.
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
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeflush","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

::: warning **Warning**
`Flush` and `Close` iterate the writer list sequentially: a slow or panicking writer delays the rest until its own call returns (panics are recovered, but only after the writer returns). Errors do not stop the loop — every writer is always attempted, exactly once.
:::

## Len
Returns the current number of writers. The count is read from the same lock-free snapshot the write path uses, so it always reflects the live list.
```go
buf1 := &bytes.Buffer{}
buf2 := &bytes.Buffer{}
buf3 := &bytes.Buffer{}
tee := ulog.NewTeeSink(buf1, buf2)
fmt.Println(tee.Len())
tee.Add(buf3)
fmt.Println(tee.Len())
if err := tee.Remove(0); err != nil {
	fmt.Println("skip:", err)
	return
}
fmt.Println(tee.Len())
```
**Result:**
```text
2
3
2
```

## Remove
Removes a writer by index. An out-of-range index returns an error; the list itself and the remaining writers are unaffected.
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
fmt.Println(ulog.NormalizeOutput(buf1.String()))
fmt.Println(ulog.NormalizeOutput(buf2.String()))
fmt.Println(tee.Remove(5))
```
**Result:**
```json
{"level":"info","type":"log","service":"exam-service","namespace":"exam-teeremove","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```
```text
skip: ulog: tee index out of range: 5
```

## Replace
Swaps a writer by index. The detached writer is never closed — it keeps everything written to it before the swap, which makes `Replace` usable for draining one destination and switching to another without data loss.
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

::: tip **Note**
`Replace` and `Remove` never close the writer they detach — even if it implements `io.Closer`. Close it manually if it owns resources (file handles, network connections).
:::
