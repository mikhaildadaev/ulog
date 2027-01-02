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
	endPoint = "tmp/sinkfile-constructor/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-file"),
	ulog.String("message", "test"),
)
```

| Name                                                                               | Description                                                                             | Default          | 
|------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|------------------|
| [`WithFileContext(ctx)`](/zh/sinkfile_options#withfilecontext)                     | Use the given context for file write operations                                         | (not set)        |
| [`WithFileFilterLevel(level)`](/zh/sinkfile_options#withfilefilterlevel)           | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn` | `LevelInfo`      |
| [`WithFileFilterType(type)`](/zh/sinkfile_options#withfilefiltertype)              | Filter by data type: `DataAll`, `DataLog`, `DataMetric`, `DataTrace`                    | `DataAll`        |
| [`WithFileFormatter(fn)`](/zh/sinkfile_options#withfileformatter)                  | Custom formatter function `func(attributes, fields) ([]byte, error)`                    | (JSON format)    |
| [`WithFileFlushInterval(interval)`](/zh/sinkfile_options#withfileflushinterval)    | Interval for periodic buffer flush to disk                                              | 1s               |
| [`WithFileMaxAge(dayCount)`](/zh/sinkfile_options#withfilemaxage)                  | Maximum days to keep old log files                                                      | 30               |
| [`WithFileMaxBackups(fileCount)`](/zh/sinkfile_options#withfilemaxbackups)         | Maximum number of old log files to keep                                                 | 10               |
| [`WithFileMaxSize(fileSize)`](/zh/sinkfile_options#withfilemaxsize)                | Maximum file size (MB) before rotation                                                  | 100              |
| [`WithFileStatsInstance(stats)`](/zh/sinkfile_options#withfilestatsinstance)       | Attaches custom stats to the file sink                                                  | (global)         |
| [`WithFileStatsName(statsRegistry, name)`](/zh/sinkfile_options#withfilestatsname) | Register the file sink under a named entry in a stats registry                          | (not registered) |