---
outline: deep
---

# API / SinkHTTP / 参数

::: info **关于**
本页涵盖了 `SinkHttp` 的所有配置选项：批处理、断路器、去重、重试、采样等。
:::

## WithHttpBatch
批量发送消息：最多 `size` 条消息或每 `flushInterval` 发送一次。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpBatch(100, 5*time.Second),
)
defer sinkHttp.Close()
```

## WithHttpBatchBytes
批量大小限制：当批量达到 `maxBytes` 时发送（在 `WithHttpBatch` 的限制之外额外生效）。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpBatch(100, 5*time.Second),
    ulog.WithHttpBatchBytes(1024 * 1024),
)
defer sinkHttp.Close()
```

## WithHttpBatchMerger
使用自定义逻辑将一批数据合并为单个请求体。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpBatch(100, 5*time.Second),
    ulog.WithHttpBatchMerger(func(batch [][]byte) ([]byte, error) {
        // 用户自定义合并逻辑
        return bytes.Join(batch, []byte("\n")), nil
    }),
)
defer sinkHttp.Close()
```

## WithHttpCircuitBreaker
在 `maxFailures` 次错误后断开电路，等待 `timeout` 后恢复。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpCircuitBreaker(10, 10*time.Second),
)
defer sinkHttp.Close()
```

## WithHttpDedupWindow
在 `window` 时间内忽略重复消息。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDedupWindow(5*time.Second),
)
defer sinkHttp.Close()
```

## WithHttpDedupWindowMaxSize
去重缓存中的最大条目数。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDedupWindow(5*time.Second),
    ulog.WithHttpDedupWindowMaxSize(50000),
)
defer sinkHttp.Close()
```

## WithHttpDisabledBatch
禁用消息批处理（立即发送）。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDisabledBatch(),
)
defer sinkHttp.Close()
```

## WithHttpDisabledCircuit
禁用断路器。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDisabledCircuit(),
)
defer sinkHttp.Close()
```

## WithHttpDisabledKeepAlive
禁用 HTTP Keep-Alive 连接。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDisabledKeepAlive(),
)
defer sinkHttp.Close()
```

## WithHttpFilterData
按数据类型过滤：`DataLog`、`DataMetric`、`DataTrace`。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpFilterData(ulog.DataLog),
)
defer sinkHttp.Close()
```

## WithHttpFilterLevel
按最低级别过滤：`LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpFilterLevel(ulog.LevelError),
)
defer sinkHttp.Close()
```

## WithHttpFormatter
自定义格式化函数 `func(attributes, fields) ([]byte, error)`。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpFormatter(func(attributes writeAttributes, fields []Field) ([]byte, error) {
        // 自定义格式化逻辑
        return json.Marshal(fields)
    }),
)
defer sinkHttp.Close()
```

## WithHttpHeader
添加自定义 HTTP 头。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpHeader("Authorization", "Bearer token"),
    ulog.WithHttpHeader("X-Custom", "value"),
)
defer sinkHttp.Close()
```

## WithHttpMethod
HTTP 方法：`POST`、`PUT` 等。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpMethod("POST"),
)
defer sinkHttp.Close()
```

## WithHttpRetry
重试失败的请求，最多 `maxRetries` 次，采用指数退避 `backoff`。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpRetry(3, time.Second),
)
defer sinkHttp.Close()
```

## WithHttpSampleRate
对非错误级别的消息进行采样，采样率为 1/`rate`。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpSampleRate(100),
)
defer sinkHttp.Close()
```

## WithHttpSampleWindow
每 `window` 重置采样计数器。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpSampleWindow(1*time.Minute),
)
defer sinkHttp.Close()
```

## WithHttpStats
将自定义的 `Stats` 实例连接到 sink。
```go
stats := ulog.NewStats()
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpStats(stats),
)
defer sinkHttp.Close()
```

## WithHttpStatsName
在 `StatsRegistry` 中注册名为 `name` 的接收器（sink）。
```go
reg := ulog.NewStatsRegistry()
stats := ulog.NewStats()
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpStats(stats),
    ulog.WithHttpStatsName(reg, "logs-sink"),
)
defer sinkHttp.Close()
```

## WithHttpTimeout
HTTP 客户端超时：允许完成请求的总时间，包括读取响应体。
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpTimeout(30*time.Second),
)
defer sinkHttp.Close()
```
