---
outline: deep
---

# API / SinkFile / 参数

::: info **关于**
本页涵盖了 `SinkFile` 的所有配置选项：最大文件保留天数、备份文件数量和文件大小限制。每个选项都附有可运行的代码示例。
:::

## WithFileFlushInterval
设置缓冲区定期刷写到磁盘的时间间隔。
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileFlushInterval(2*time.Second),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileMaxAge
设置旧日志文件的最大保留天数。超过此期限的文件将在轮换时自动删除。
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMaxAge(30),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileMaxBackups
设置旧日志文件的最大保留数量。超过此限制时，最旧的备份文件将在轮换时删除。
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMaxBackups(10),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileMaxSize
设置触发轮换的最大文件大小（以兆字节为单位）。当前日志文件超过此大小时，将被重命名、压缩，并创建新文件。
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMaxSize(100),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileMetrics
将自定义指标 `ulog.Metrics` 附加到文件 sink。该 sink 的所有计数器（写入、轮转、错误）都将上报到指定的指标对象，而不是默认的 `ulog.Metrics`。如果传入 `nil`，该参数将被忽略，sink 会继续使用默认的 `ulog.Metrics`。
```go
metrics := ulog.NewMetrics()
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMetrics(metrics),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithHttpMetrics
将自定义的 `Metrics` 实例连接到 sink。
```go
custom := ulog.NewMetrics()
sinkFile, err := ulog.NewSinkFile("http://localhost:8080/logs",
    ulog.WithHttpMetrics(custom),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithHttpMetricsName
在 `MetricsRegistry` 中以指定名称注册 sink。
```go
reg := ulog.NewMetricsRegistry()
sinkFile, err := ulog.NewSinkFile("http://localhost:8080/logs",
    ulog.WithHttpMetricsName(reg, "logs-sink"),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```