---
outline: deep
---

# API / SinkS3 / Constructors

::: info **Info**
This page documents `SinkS3`, a production-ready S3-compatible sink with batching, SigV4 signing, gzip compression, circuit breaker, and retry. Your service never blocks during network delivery — records are batched in memory and flushed asynchronously. 
:::

## NewSinkHttp
Creates an S3 sink for sending logs to a remote endpoint with `Batch`, `Gzip`, `Retry`, `Timeout` built in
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
defer sinkS3.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkS3),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

| Name                                                                                    | Description                                                                             | Default          |
|----------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|------------------|
| [`WithS3Batch(size, flushInterval)`](/en/sinks3_options#withs3batch)                    | Batch messages: send up to `size` messages or every `flushInterval`                     | `1000, 5s`       |
| [`WithS3BatchBytes(maxBytes)`](/en/sinks3_options#withs3batchbytes)                     | Maximum batch payload size in bytes                                                     | `4MB`            |
| [`WithS3BatchMerger(fn)`](/en/sinks3_options#withs3batchmerger)                         | Custom merger for combining formatted messages into one batch                           | (newline‑sep)    |
| [`WithS3CircuitBreaker(maxFailures, timeout)`](/en/sinks3_options#withs3circuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                 | `5, 30s`         |
| [`WithS3Context(ctx)`](/en/sinks3_options#withs3context)                                | Use the given context for S3 upload requests                                            | (not set)        |
| [`WithS3DisabledBatch()`](/en/sinks3_options#withs3disabledbatch)                       | Disable message batching (send immediately)                                             | `false`          |
| [`WithS3DisabledCircuit()`](/en/sinks3_options#withs3disabledcircuit)                   | Disable Circuit Breaker                                                                 | `false`          |
| [`WithS3DisabledKeepAlive()`](/en/sinks3_options#withs3disabledkeepalive)               | Disable HTTP Keep-Alive connections                                                     | `false`          |
| [`WithS3FilterLevel(level)`](/en/sinks3_options#withs3filterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn` | `LevelInfo`      |
| [`WithS3FilterType(type)`](/en/sinks3_options#withs3filtertype)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                               | `DataLog`        |
| [`WithS3Formatter(fn)`](/en/sinks3_options#withs3formatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                    | (JSON format)    |
| [`WithS3Gzip(bool)`](/en/sinks3_options#withs3gzip)                                     | Compress objects with gzip before upload                                                | `true`           |
| [`WithS3Header(key, value)`](/en/sinks3_options#withs3header)                           | Add custom HTTP header to S3 upload requests                                            |                  |
| [`WithS3PathStyle(bool)`](/en/sinks3_options#withs3pathstyle)                           | Use path-style addressing (endpoint/bucket) instead of virtual-hosted (bucket.endpoint) | `true`           |
| [`WithS3Prefix(prefix)`](/en/sinks3_options#withs3prefix)                               | Prefix for object keys (slashes trimmed)                                                | (empty)          |
| [`WithS3Retry(maxRetries, backoff)`](/en/sinks3_options#withs3retry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`               | `3, 200ms`       |
| [`WithS3SessionToken(token)`](/en/sinks3_options#withs3sessiontoken)                    | Temporary credentials session token (STS), added as X-Amz-Security-Token                | (empty)          |
| [`WithS3StatsInstance(stats)`](/en/sinks3_options#withs3statsinstance)                  | Attach custom stats to the sink                                                         | (global)         | 
| [`WithS3StatsName(statsRegistry, name)`](/en/sinks3_options#withs3statsname)            | Register the sink under a named entry in a stats registry                               | (not registered) |
| [`WithS3Timeout(timeout)`](/en/sinks3_options#withs3timeout)                            | HTTP client timeout                                                                     | `10s`            |
