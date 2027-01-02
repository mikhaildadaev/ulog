---
outline: deep
---

# API / SinkFile / Конструкторы

::: info **Информация**
На этой странице описан `SinkFile` — приёмник с неблокирующей атомарной ротацией файлов и сжатием `gzip`. Ваш сервис никогда не блокируется во время ротации или сжатия логов.
:::

## NewSinkFile
Атомарная ротация файлов со сжатием `gzip`. Неблокирующая — ваш сервис не зависнет во время ротации.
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
| [`WithFileContext(ctx)`](/ru/sinkfile_options#withfilecontext)                     | Use the given context for file write operations                                         | (not set)        |
| [`WithFileFilterLevel(level)`](/ru/sinkfile_options#withfilefilterlevel)           | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn` | `LevelInfo`      |
| [`WithFileFilterType(type)`](/ru/sinkfile_options#withfilefiltertype)              | Filter by data type: `DataAll`, `DataLog`, `DataMetric`, `DataTrace`                    | `DataAll`        |
| [`WithFileFormatter(fn)`](/ru/sinkfile_options#withfileformatter)                  | Custom formatter function `func(attributes, fields) ([]byte, error)`                    | (JSON format)    |
| [`WithFileFlushInterval(interval)`](/ru/sinkfile_options#withfileflushinterval)    | Interval for periodic buffer flush to disk                                              | 1s               |
| [`WithFileMaxAge(dayCount)`](/ru/sinkfile_options#withfilemaxage)                  | Maximum days to keep old log files                                                      | 30               |
| [`WithFileMaxBackups(fileCount)`](/ru/sinkfile_options#withfilemaxbackups)         | Maximum number of old log files to keep                                                 | 10               |
| [`WithFileMaxSize(fileSize)`](/ru/sinkfile_options#withfilemaxsize)                | Maximum file size (MB) before rotation                                                  | 100              |
| [`WithFileStatsInstance(stats)`](/ru/sinkfile_options#withfilestatsinstance)       | Attaches custom stats to the file sink                                                  | (global)         |
| [`WithFileStatsName(statsRegistry, name)`](/ru/sinkfile_options#withfilestatsname) | Register the file sink under a named entry in a stats registry                          | (not registered) |