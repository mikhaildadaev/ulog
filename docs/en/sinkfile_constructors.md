---
outline: deep
---

# API / SinkFile / Constructors

::: info **Info**
This page documents `SinkFile`, which provides non-blocking atomic file rotation with `gzip` compression. Your service never blocks during log rotation or compression.
:::

## NewSinkFile
Atomic file rotation with `gzip` compression. Non-blocking — your service won't stall during rotation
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
| [`WithFileContext(ctx)`](/en/sinkfile_options#withfilecontext)                     | Use the given context for file write operations                                         | (not set)        |
| [`WithFileFilterLevel(level)`](/en/sinkfile_options#withfilefilterlevel)           | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn` | `LevelInfo`      |
| [`WithFileFilterType(type)`](/en/sinkfile_options#withfilefiltertype)              | Filter by data type: `DataAll`, `DataLog`, `DataMetric`, `DataTrace`                    | `DataAll`        |
| [`WithFileFormatter(fn)`](/en/sinkfile_options#withfileformatter)                  | Custom formatter function `func(attributes, fields) ([]byte, error)`                    | (JSON format)    |
| [`WithFileFlushInterval(interval)`](/en/sinkfile_options#withfileflushinterval)    | Interval for periodic buffer flush to disk                                              | 1s               |
| [`WithFileMaxAge(dayCount)`](/en/sinkfile_options#withfilemaxage)                  | Maximum days to keep old log files                                                      | 30               |
| [`WithFileMaxBackups(fileCount)`](/en/sinkfile_options#withfilemaxbackups)         | Maximum number of old log files to keep                                                 | 10               |
| [`WithFileMaxSize(fileSize)`](/en/sinkfile_options#withfilemaxsize)                | Maximum file size (MB) before rotation                                                  | 100              |
| [`WithFileStatsInstance(stats)`](/en/sinkfile_options#withfilestatsinstance)       | Attaches custom stats to the file sink                                                  | (global)         |
| [`WithFileStatsName(statsRegistry, name)`](/en/sinkfile_options#withfilestatsname) | Register the file sink under a named entry in a stats registry                          | (not registered) |