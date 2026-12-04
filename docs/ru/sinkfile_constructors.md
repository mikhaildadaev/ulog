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
var writer io.Writer = ulog.DefaultWriterOut
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMaxAge(30),
    ulog.WithFileMaxBackups(10),
    ulog.WithFileMaxSize(100),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v — using stdout instead\n", err)
} else {
    defer sinkFile.Close()
    writer = sinkFile
}
telemetry := ulog.NewTelemetry(
    ulog.WithFormat(ulog.FormatJson),
    ulog.WithMode(ulog.ModeAsync, writer, 10000),
)
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
    ulog.String("message", "critical error"),
    ulog.String("service", "billing"),
)
```

| Name                                                                                    | Description                                                      | Default | 
|-----------------------------------------------------------------------------------------|------------------------------------------------------------------|---------|
| [`WithFileFlushInterval(interval)`](/en/sinkfile_params#withfileflushinterval)          | Interval for periodic buffer flush to disk                       | 1s      |
| [`WithFileMaxAge(dayCount)`](/en/sinkfile_params#withfilemaxage)                        | Maximum days to keep old log files                               | 30      |
| [`WithFileMaxBackups(fileCount)`](/en/sinkfile_params#withfilemaxbackups)               | Maximum number of old log files to keep                          | 10      |
| [`WithFileMaxSize(fileSize)`](/en/sinkfile_params#withfilemaxsize)                      | Maximum file size (MB) before rotation                           | 100     |
| [`WithFileMetrics(metrics)`](/en/sinkfile_params#withfilemetrics)                       | Attaches custom metrics to the file sink                         | nil     |
| [`WithFileMetricsName(metricsRegistry, name)`](/en/sinkfile_params#withfilemetricsname) | Register the file sink under a named entry in a metrics registry | —       |