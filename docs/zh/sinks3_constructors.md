---
outline: deep
---

# API / SinkS3 / 构造函数

::: info **关于**
信息 本页面介绍 `SinkS3` —— 一个可用于生产环境的 S3 兼容接收器（sink），支持批处理、SigV4 签名、gzip 压缩、熔断器（circuit breaker）和重试机制。在网络发送期间您的服务不会阻塞 —— 日志记录会先缓存在内存中，然后以批处理方式异步发送
:::

## NewSinkHttp
创建一个 S3 接收器，用于将日志发送到远程端点，内置 `Batch`, `Gzip`, `Retry`, `Timeout`。
```go
bucket := os.Getenv("S3_SUPABASE_BUCKET")
endPoint := os.Getenv("S3_SUPABASE_ENDPOINT")
region := os.Getenv("S3_SUPABASE_REGION")
accessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
secretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
if endPoint == "" || bucket == "" || accessKey == "" || secretKey == "" || region == "" {
	return
}
sinkS3, errS3 := ulog.NewSinkS3(endPoint, region, bucket, accessKey, secretKey,
	ulog.WithS3Batch(1, 0),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sinkS3),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("message", "test"),
)
```

| Name                                                                                    | Description                                                                             | Default          |
|-----------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|------------------|
| [`WithS3Batch(size, flushInterval)`](/zh/sinks3_options#withs3batch)                    | Batch messages: send up to `size` messages or every `flushInterval`                     | `1000, 5s`       |
| [`WithS3BatchBytes(maxBytes)`](/zh/sinks3_options#withs3batchbytes)                     | Maximum batch payload size in bytes                                                     | `4MB`            |
| [`WithS3BatchMerger(fn)`](/zh/sinks3_options#withs3batchmerger)                         | Custom merger for combining formatted messages into one batch                           | (newline‑sep)    |
| [`WithS3CircuitBreaker(maxFailures, timeout)`](/zh/sinks3_options#withs3circuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                 | `5, 30s`         |
| [`WithS3Context(ctx)`](/zh/sinks3_options#withs3context)                                | Use the given context for S3 upload requests                                            | (not set)        |
| [`WithS3DedupWindow(window)`](/zh/sinks3_options#withs3dedupwindow)                     | Ignore duplicate messages within `window` time                                          | `0`              |
| [`WithS3DedupWindowMaxSize(size)`](/zh/sinks3_options#withs3dedupwindowmaxsize)         | Maximum number of entries kept in the deduplication cache                               | `100000`         |
| [`WithS3DisabledBatch()`](/zh/sinks3_options#withs3disabledbatch)                       | Disable message batching (send immediately)                                             | `false`          |
| [`WithS3DisabledCircuit()`](/zh/sinks3_options#withs3disabledcircuit)                   | Disable Circuit Breaker                                                                 | `false`          |
| [`WithS3DisabledKeepAlive()`](/zh/sinks3_options#withs3disabledkeepalive)               | Disable HTTP Keep-Alive connections                                                     | `false`          |
| [`WithS3FilterLevel(level)`](/zh/sinks3_options#withs3filterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn` | `LevelInfo`      |
| [`WithS3FilterType(type)`](/zh/sinks3_options#withs3filtertype)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                               | `DataLog`        |
| [`WithS3Formatter(fn)`](/zh/sinks3_options#withs3formatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                    | (JSON format)    |
| [`WithS3Gzip(bool)`](/zh/sinks3_options#withs3gzip)                                     | Compress objects with gzip before upload                                                | `true`           |
| [`WithS3Header(key, value)`](/zh/sinks3_options#withs3header)                           | Add custom HTTP header to S3 upload requests                                            |                  |
| [`WithS3PathStyle(bool)`](/zh/sinks3_options#withs3pathstyle)                           | Use path-style addressing (endpoint/bucket) instead of virtual-hosted (bucket.endpoint) | `true`           |
| [`WithS3Prefix(prefix)`](/zh/sinks3_options#withs3prefix)                               | Prefix for object keys (slashes trimmed)                                                | (empty)          |
| [`WithS3Retry(maxRetries, backoff)`](/zh/sinks3_options#withs3retry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`               | `3, 200ms`       |
| [`WithS3SampleRate(rate)`](/zh/sinks3_options#withs3samplerate)                         | Sample 1 out of `rate` messages for non-error levels                                    | `1`              |
| [`WithS3SampleWindow(window)`](/zh/sinks3_options#withs3samplewindow)                   | Reset sample counter every `window`                                                     | `0`              |
| [`WithS3SessionToken(token)`](/zh/sinks3_options#withs3sessiontoken)                    | Temporary credentials session token (STS), added as X-Amz-Security-Token                | (empty)          |
| [`WithS3StatsInstance(stats)`](/zh/sinks3_options#withs3statsinstance)                  | Attach custom stats to the sink                                                         | (global)         | 
| [`WithS3StatsName(statsRegistry, name)`](/zh/sinks3_options#withs3statsname)            | Register the sink under a named entry in a stats registry                               | (not registered) |
| [`WithS3Timeout(timeout)`](/zh/sinks3_options#withs3timeout)                            | HTTP client timeout                                                                     | `10s`            |
