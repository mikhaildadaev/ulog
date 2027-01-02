---
outline: deep
---

# API / Sink / 方法

::: info **关于**
本页面介绍 `TeeSink` 的运行时方法：`Add`、`Close`、`Flush`、`Len`、`Remove` 和 `Replace`。
:::

## Add
在运行时向列表末尾追加一个 writer。新 writer 立即开始接收记录；现有 writer 中已缓冲的内容不受影响。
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
传播到每个实现了 `io.Closer` 的 writer，逐个恢复 panic 并将其作为错误上报。具有幂等性：第一次调用关闭所有子 writer，后续每次调用返回相同结果，不再触碰 writer。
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
传播到每个实现了 `Flush() error` 的 writer；未实现的会被静默跳过。错误按 writer 逐个聚合（`tee[1]: ...`），最终合并为一个 tee 错误；每个 writer 总是恰好被调用一次。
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

::: warning **注意**
`Close` 和 `Flush` 顺序遍历 writer 列表：缓慢或 panic 的 writer 会阻塞其余 writer，直到它自身返回（panic 会被恢复，但仅在 writer 返回之后）。错误不会中断循环——每个 writer 总是被执行，且恰好一次。
:::

## Len
返回当前 writer 的数量。计数从与写入路径相同的无锁快照中读取，因此始终反映实时列表。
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
按索引移除一个 writer。越界的索引会返回错误；列表本身和其余 writer 不受影响。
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
按索引替换一个 writer。被移除的 writer 永远不会被关闭——它在替换之前收到的所有内容都保留在它那里，这使得 `Replace` 可以在不丢失数据的情况下将一个目的地排空并切换到另一个。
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

::: tip **注意**
`Replace` 和 `Remove` 永远不会关闭被移除的 writer——即使它实现了 `io.Closer`。如果它持有资源（文件句柄、网络连接），请手动关闭。
:::
