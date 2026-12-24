---
outline: deep
---

# API / SinkFile / 构造函数

::: info **关于**
本页记录了 `SinkHttp`，一个生产就绪的 HTTP 接收器，支持批处理、断路器、去重、重试和采样。您的服务在网络传输期间永远不会被阻塞。
:::

## NewSinkFile
原子文件轮转，支持 `gzip` 压缩。完全非阻塞 — 您的服务在轮转期间不会停顿。
```go
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(endPoint,
	ulog.WithFileMaxAge(30),
	ulog.WithFileMaxBackups(10),
	ulog.WithFileMaxSize(100),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetryLog := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer telemetryLog.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

| Name                                                                              | Description                                                    | Default          | 
|-----------------------------------------------------------------------------------|----------------------------------------------------------------|------------------|
| [`WithFileFlushInterval(interval)`](/zh/sinkfile_params#withfileflushinterval)    | Interval for periodic buffer flush to disk                     | 1s               |
| [`WithFileMaxAge(dayCount)`](/zh/sinkfile_params#withfilemaxage)                  | Maximum days to keep old log files                             | 30               |
| [`WithFileMaxBackups(fileCount)`](/zh/sinkfile_params#withfilemaxbackups)         | Maximum number of old log files to keep                        | 10               |
| [`WithFileMaxSize(fileSize)`](/zh/sinkfile_params#withfilemaxsize)                | Maximum file size (MB) before rotation                         | 100              |
| [`WithFileStatsInstance(stats)`](/zh/sinkfile_params#withfilestatsinstance)       | Attaches custom stats to the file sink                         | (global)         |
| [`WithFileStatsName(statsRegistry, name)`](/zh/sinkfile_params#withfilestatsname) | Register the file sink under a named entry in a stats registry | (not registered) |