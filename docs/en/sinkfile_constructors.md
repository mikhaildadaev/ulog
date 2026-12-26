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
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

| Name                                                                               | Description                                                    | Default          | 
|-----------------------------------------------------------------------------------|----------------------------------------------------------------|------------------|
| [`WithFileContext(ctx)`](/en/sinkfile_options#withfilecontext)                     | Use the given context for file write operations                | (not set)        |
| [`WithFileFlushInterval(interval)`](/en/sinkfile_options#withfileflushinterval)    | Interval for periodic buffer flush to disk                     | 1s               |
| [`WithFileMaxAge(dayCount)`](/en/sinkfile_options#withfilemaxage)                  | Maximum days to keep old log files                             | 30               |
| [`WithFileMaxBackups(fileCount)`](/en/sinkfile_options#withfilemaxbackups)         | Maximum number of old log files to keep                        | 10               |
| [`WithFileMaxSize(fileSize)`](/en/sinkfile_options#withfilemaxsize)                | Maximum file size (MB) before rotation                         | 100              |
| [`WithFileStatsInstance(stats)`](/en/sinkfile_options#withfilestatsinstance)       | Attaches custom stats to the file sink                         | (global)         |
| [`WithFileStatsName(statsRegistry, name)`](/en/sinkfile_options#withfilestatsname) | Register the file sink under a named entry in a stats registry | (not registered) |