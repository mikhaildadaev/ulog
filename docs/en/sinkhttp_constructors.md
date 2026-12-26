---
outline: deep
---

# API / SinkHTTP / Constructors

::: info **Info**
This page documents `SinkHttp`, a production-ready HTTP sink with batching, circuit breaker, deduplication, retry, and sampling. Your service never blocks during network delivery.
:::

## NewSinkHttp
Creates an HTTP sink for sending logs to a remote endpoint with `Batch`, `Retry`, `Timeout` built in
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
| [`WithHttpBatch(size, flushInterval)`](/en/sinkhttp_options#withhttpbatch)                    | Batch messages: send up to `size` messages or every `flushInterval`                    | `100, 5s`        |
| [`WithHttpBatchBytes(maxBytes)`](/en/sinkhttp_options#withhttpbatchbytes)                     | Maximum batch payload size in bytes                                                    | `1MB`            |
| [`WithHttpBatchMerger(fn)`](/en/sinkhttp_options#withhttpbatchmerger)                         | Custom merger for combining formatted messages into one batch                          | (newline‑sep)    |
| [`WithHttpCircuitBreaker(maxFailures, timeout)`](/en/sinkhttp_options#withhttpcircuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                | `10, 10s`        |
| [`WithHttpContext(ctx)`](/en/sinkhttp_options#withhttpcontext)                                | Use the given context for HTTP upload requests                                         | (not set).       |
| [`WithHttpDedupWindow(window)`](/en/sinkhttp_options#withhttpdedupwindow)                     | Ignore duplicate messages within `window` time                                         | `0`              |
| [`WithHttpDedupWindowMaxSize(size)`](/en/sinkhttp_options#withhttpdedupwindowmaxsize)         | Maximum number of entries kept in the deduplication cache                              | `100000`         |
| [`WithHttpDisabledBatch()`](/en/sinkhttp_options#withhttpdisabledbatch)                       | Disable message batching (send immediately)                                            | `false`          |
| [`WithHttpDisabledCircuit()`](/en/sinkhttp_options#withhttpdisabledcircuit)                   | Disable Circuit Breaker                                                                | `false`          |
| [`WithHttpDisabledKeepAlive()`](/en/sinkhttp_options#withhttpdisabledkeepalive)               | Disable HTTP Keep-Alive connections                                                    | `false`          |
| [`WithHttpFilterLevel(level)`](/en/sinkhttp_options#withhttpfilterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn`| `LevelInfo`      |
| [`WithHttpFilterType(type)`](/en/sinkhttp_options#withhttpfiltertype)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                              | `DataLog`        |
| [`WithHttpFormatter(fn)`](/en/sinkhttp_options#withhttpformatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                   | (JSON format)    |
| [`WithHttpGzip(bool)`](/en/sinkhttp_options#withhttpgzip)                                     | Compress request bodies with gzip (`Content-Encoding: gzip`)                           | `true`           |
| [`WithHttpHeader(key, value)`](/en/sinkhttp_options#withhttpheader)                           | Add custom HTTP header                                                                 |                  |
| [`WithHttpMethod(method)`](/en/sinkhttp_options#withhttpmethod)                               | HTTP method: `POST`, `PUT`, etc.                                                       | `POST`           |
| [`WithHttpRetry(maxRetries, backoff)`](/en/sinkhttp_options#withhttpretry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`              | `3, 1s`          |
| [`WithHttpSampleRate(rate)`](/en/sinkhttp_options#withhttpsamplerate)                         | Sample 1 out of `rate` messages for non-error levels                                   | `1`              |
| [`WithHttpSampleWindow(window)`](/en/sinkhttp_options#withhttpsamplewindow)                   | Reset sample counter every `window`                                                    | `0`              |
| [`WithHttpStatsInstance(stats)`](/en/sinkhttp_options#withhttpstatsinstance)                  | Attach custom stats to the sink                                                        | (global)         | 
| [`WithHttpStatsName(statsRegistry, name)`](/en/sinkhttp_options#withhttpstatsname)            | Register the sink under a named entry in a stats registry                              | (not registered) |
| [`WithHttpTimeout(timeout)`](/en/sinkhttp_options#withhttptimeout)                            | HTTP client timeout                                                                    | `10s`            |
