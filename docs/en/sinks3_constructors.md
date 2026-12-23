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
received := make(chan string, 1)
server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	received <- string(body)
}))
defer server.Close()
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Batch(100, 5*time.Second),
	ulog.WithS3Gzip(false),
	ulog.WithS3Retry(1, 100*time.Millisecond),
	ulog.WithS3Timeout(2*time.Second),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Print(formatOutput(body))
	case <-time.After(2 * time.Second):
		fmt.Println("skip: no request received")
	}
}()
defer sinkS3.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
)
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("message", "payment failed"),
	ulog.String("service", "billing"),
)
```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

| Name                                                                                   | Description                                                                             | Default          |
|----------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|------------------|
| [`WithS3Batch(size, flushInterval)`](/en/sinks3_params#withs3batch)                    | Batch messages: send up to `size` messages or every `flushInterval`                     | `1000, 5s`       |
| [`WithS3BatchBytes(maxBytes)`](/en/sinks3_params#withs3batchbytes)                     | Maximum batch payload size in bytes                                                     | `4MB`            |
| [`WithS3BatchMerger(fn)`](/en/sinks3_params#withs3batchmerger)                         | Custom merger for combining formatted messages into one batch                           | (newline‑sep)    |
| [`WithS3CircuitBreaker(maxFailures, timeout)`](/en/sinks3_params#withs3circuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                 | `5, 30s`         |
| [`WithS3DisabledBatch()`](/en/sinks3_params#withs3disabledbatch)                       | Disable message batching (send immediately)                                             | `false`          |
| [`WithS3DisabledCircuit()`](/en/sinks3_params#withs3disabledcircuit)                   | Disable Circuit Breaker                                                                 | `false`          |
| [`WithS3DisabledKeepAlive()`](/en/sinks3_params#withs3disabledkeepalive)               | Disable HTTP Keep-Alive connections                                                     | `false`          |
| [`WithS3FilterLevel(level)`](/en/sinks3_params#withs3filterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn` | `LevelInfo`      |
| [`WithS3FilterType(type)`](/en/sinks3_params#withs3filtertype)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                               | `DataLog`        |
| [`WithS3Formatter(fn)`](/en/sinks3_params#withs3formatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                    | (JSON format)    |
| [`WithS3Gzip(bool)`](/en/sinks3_params#withs3gzip)                                     | Compress objects with gzip before upload                                                | `true`           |
| [`WithS3PathStyle(bool)`](/en/sinks3_params#withs3pathstyle)                           | Use path-style addressing (endpoint/bucket) instead of virtual-hosted (bucket.endpoint) | `true`           |
| [`WithS3Prefix(prefix)`](/en/sinks3_params#withs3prefix)                               | Prefix for object keys (slashes trimmed)                                                | (empty)          |
| [`WithS3Retry(maxRetries, backoff)`](/en/sinks3_params#withs3retry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`               | `3, 200ms`       |
| [`WithS3SessionToken(token)`](/en/sinks3_params#withs3sessiontoken)                    | Temporary credentials session token (STS), added as X-Amz-Security-Token                | (empty)          |
| [`WithS3StatsInstance(stats)`](/en/sinks3_params#withs3statsinstance)                  | Attach custom stats to the sink                                                         | (global)         | 
| [`WithS3StatsName(statsRegistry, name)`](/en/sinks3_params#withs3statsname)            | Register the sink under a named entry in a stats registry                               | (not registered) |
| [`WithS3Timeout(timeout)`](/en/sinks3_params#withs3timeout)                            | HTTP client timeout                                                                     | `10s`            |
