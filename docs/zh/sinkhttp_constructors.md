---
outline: deep
---

# API / SinkHTTP / 构造函数

::: info **关于**
本页记录了 `SinkHttp`，一个生产就绪的 HTTP 接收器，内置批处理、断路器、去重、重试和采样功能。您的服务在网络传输期间永远不会被阻塞。
:::

## NewSinkHttp
创建一个 HTTP 接收器，用于将日志发送到远程端点，内置 `Batch`, `Retry`, `Timeout`。
```go
endPoint := os.Getenv("HOST_ENDPOINT")
if endPoint == "" {
	return
}
sinkHttp, errHttp := ulog.NewSinkHttp(endPoint,
	ulog.WithHttpBatch(100, 5*time.Second),
	ulog.WithHttpRetry(1, 100*time.Millisecond),
	ulog.WithHttpTimeout(2*time.Second),
)
if errHttp != nil {
	fmt.Println("skip:", errHttp)
	return
}
defer sinkHttp.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
)
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-http"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

| Name                                                                                          | Description                                                                            | Default          |
|----------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------|------------------|
| [`WithHttpBatch(size, flushInterval)`](/zh/sinkhttp_options#withhttpbatch)                    | Batch messages: send up to `size` messages or every `flushInterval`                    | `100, 5s`        |
| [`WithHttpBatchBytes(maxBytes)`](/zh/sinkhttp_options#withhttpbatchbytes)                     | Maximum batch payload size in bytes                                                    | `1MB`            |
| [`WithHttpBatchMerger(fn)`](/zh/sinkhttp_options#withhttpbatchmerger)                         | Custom merger for combining formatted messages into one batch                          | (newline‑sep)    |
| [`WithHttpCircuitBreaker(maxFailures, timeout)`](/zh/sinkhttp_options#withhttpcircuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                | `10, 10s`        |
| [`WithHttpContext(ctx)`](/zh/sinkhttp_options#withhttpcontext)                                | Use the given context for HTTP upload requests                                         | (not set).       |
| [`WithHttpDedupWindow(window)`](/zh/sinkhttp_options#withhttpdedupwindow)                     | Ignore duplicate messages within `window` time                                         | `0`              |
| [`WithHttpDedupWindowMaxSize(size)`](/zh/sinkhttp_options#withhttpdedupwindowmaxsize)         | Maximum number of entries kept in the deduplication cache                              | `100000`         |
| [`WithHttpDisabledBatch()`](/zh/sinkhttp_options#withhttpdisabledbatch)                       | Disable message batching (send immediately)                                            | `false`          |
| [`WithHttpDisabledCircuit()`](/zh/sinkhttp_options#withhttpdisabledcircuit)                   | Disable Circuit Breaker                                                                | `false`          |
| [`WithHttpDisabledKeepAlive()`](/zh/sinkhttp_options#withhttpdisabledkeepalive)               | Disable HTTP Keep-Alive connections                                                    | `false`          |
| [`WithHttpFilterLevel(level)`](/zh/sinkhttp_options#withhttpfilterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn`| `LevelInfo`      |
| [`WithHttpFilterType(type)`](/zh/sinkhttp_options#withhttpfiltertype)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                              | `DataLog`        |
| [`WithHttpFormatter(fn)`](/zh/sinkhttp_options#withhttpformatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                   | (JSON format)    |
| [`WithHttpGzip(bool)`](/zh/sinkhttp_options#withhttpgzip)                                     | Compress request bodies with gzip (`Content-Encoding: gzip`)                           | `true`           |
| [`WithHttpHeader(key, value)`](/zh/sinkhttp_options#withhttpheader)                           | Add custom HTTP header                                                                 |                  |
| [`WithHttpMethod(method)`](/zh/sinkhttp_options#withhttpmethod)                               | HTTP method: `POST`, `PUT`, etc.                                                       | `POST`           |
| [`WithHttpRetry(maxRetries, backoff)`](/zh/sinkhttp_options#withhttpretry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`              | `3, 1s`          |
| [`WithHttpSampleRate(rate)`](/zh/sinkhttp_options#withhttpsamplerate)                         | Sample 1 out of `rate` messages for non-error levels                                   | `1`              |
| [`WithHttpSampleWindow(window)`](/zh/sinkhttp_options#withhttpsamplewindow)                   | Reset sample counter every `window`                                                    | `0`              |
| [`WithHttpStatsInstance(stats)`](/zh/sinkhttp_options#withhttpstatsinstance)                  | Attach custom stats to the sink                                                        | (global)         | 
| [`WithHttpStatsName(statsRegistry, name)`](/zh/sinkhttp_options#withhttpstatsname)            | Register the sink under a named entry in a stats registry                              | (not registered) |
| [`WithHttpTimeout(timeout)`](/zh/sinkhttp_options#withhttptimeout)                            | HTTP client timeout                                                                    | `10s`            |
