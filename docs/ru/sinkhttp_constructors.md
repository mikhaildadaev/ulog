---
outline: deep
---

# API / SinkHTTP / Конструкторы

::: info **Информация**
На этой странице описан `SinkHttp` — готовый к промышленной эксплуатации HTTP-приёмник с пакетной обработкой, Circuit Breaker, дедупликацией, повторными попытками и семплированием. Ваш сервис никогда не блокируется во время сетевой доставки.
:::

## NewSinkHttp
Создаёт HTTP-синк для отправки логов на удалённый сервер со встроенными `Batch`, `Retry`, `Timeout`.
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
| [`WithHttpBatch(size, flushInterval)`](/ru/sinkhttp_options#withhttpbatch)                    | Batch messages: send up to `size` messages or every `flushInterval`                    | `100, 5s`        |
| [`WithHttpBatchBytes(maxBytes)`](/ru/sinkhttp_options#withhttpbatchbytes)                     | Maximum batch payload size in bytes                                                    | `1MB`            |
| [`WithHttpBatchMerger(fn)`](/ru/sinkhttp_options#withhttpbatchmerger)                         | Custom merger for combining formatted messages into one batch                          | (newline‑sep)    |
| [`WithHttpCircuitBreaker(maxFailures, timeout)`](/ru/sinkhttp_options#withhttpcircuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                | `10, 10s`        |
| [`WithHttpContext(ctx)`](/ru/sinkhttp_options#withhttpcontext)                                | Use the given context for HTTP upload requests                                         | (not set).       |
| [`WithHttpDedupWindow(window)`](/ru/sinkhttp_options#withhttpdedupwindow)                     | Ignore duplicate messages within `window` time                                         | `0`              |
| [`WithHttpDedupWindowMaxSize(size)`](/ru/sinkhttp_options#withhttpdedupwindowmaxsize)         | Maximum number of entries kept in the deduplication cache                              | `100000`         |
| [`WithHttpDisabledBatch()`](/ru/sinkhttp_options#withhttpdisabledbatch)                       | Disable message batching (send immediately)                                            | `false`          |
| [`WithHttpDisabledCircuit()`](/ru/sinkhttp_options#withhttpdisabledcircuit)                   | Disable Circuit Breaker                                                                | `false`          |
| [`WithHttpDisabledKeepAlive()`](/ru/sinkhttp_options#withhttpdisabledkeepalive)               | Disable HTTP Keep-Alive connections                                                    | `false`          |
| [`WithHttpFilterLevel(level)`](/ru/sinkhttp_options#withhttpfilterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn`| `LevelInfo`      |
| [`WithHttpFilterType(type)`](/ru/sinkhttp_options#withhttpfiltertype)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                              | `DataLog`        |
| [`WithHttpFormatter(fn)`](/ru/sinkhttp_options#withhttpformatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                   | (JSON format)    |
| [`WithHttpGzip(bool)`](/ru/sinkhttp_options#withhttpgzip)                                     | Compress request bodies with gzip (`Content-Encoding: gzip`)                           | `true`           |
| [`WithHttpHeader(key, value)`](/ru/sinkhttp_options#withhttpheader)                           | Add custom HTTP header                                                                 |                  |
| [`WithHttpMethod(method)`](/ru/sinkhttp_options#withhttpmethod)                               | HTTP method: `POST`, `PUT`, etc.                                                       | `POST`           |
| [`WithHttpRetry(maxRetries, backoff)`](/ru/sinkhttp_options#withhttpretry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`              | `3, 1s`          |
| [`WithHttpSampleRate(rate)`](/ru/sinkhttp_options#withhttpsamplerate)                         | Sample 1 out of `rate` messages for non-error levels                                   | `1`              |
| [`WithHttpSampleWindow(window)`](/ru/sinkhttp_options#withhttpsamplewindow)                   | Reset sample counter every `window`                                                    | `0`              |
| [`WithHttpStatsInstance(stats)`](/ru/sinkhttp_options#withhttpstatsinstance)                  | Attach custom stats to the sink                                                        | (global)         | 
| [`WithHttpStatsName(statsRegistry, name)`](/ru/sinkhttp_options#withhttpstatsname)            | Register the sink under a named entry in a stats registry                              | (not registered) |
| [`WithHttpTimeout(timeout)`](/ru/sinkhttp_options#withhttptimeout)                            | HTTP client timeout                                                                    | `10s`            |
