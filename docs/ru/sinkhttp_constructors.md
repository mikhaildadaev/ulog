---
outline: deep
---

# API / SinkHTTP / Конструкторы

::: info **Информация**
На этой странице описан `SinkHttp` — готовый к промышленной эксплуатации HTTP-приёмник с пакетной обработкой, Circuit Breaker, дедупликацией, повторными попытками и семплированием. Ваш сервис никогда не блокируется во время сетевой доставки.
:::

## NewSinkHttp
Создаёт HTTP-синк для отправки логов на удалённый сервер со встроенными `Batching`, `Circuit Breaker`, `Deduplication`, `Retry`, `Sampling`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpBatch(100, 5*time.Second),
    ulog.WithHttpCircuitBreaker(10, 10*time.Second),
    ulog.WithHttpDedupWindow(5*time.Second),
    ulog.WithHttpHeader("Authorization", "Bearer token"),
    ulog.WithHttpRetry(3, time.Second),
    ulog.WithHttpSampleRate(100),
    ulog.WithHttpTimeout(30*time.Second),
)
defer sinkHttp.Close()
telemetry := ulog.NewTelemetry(
    ulog.WithFormat(ulog.FormatJson),
    ulog.WithMode(ulog.ModeAsync, sinkHttp, 10000),
)
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
    ulog.String("message", "payment failed"),
    ulog.String("service", "billing"),
)
```

| Name                                                                                         | Description                                                                            | Default       |
|----------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------|---------------|
| [`WithHttpBatch(size, flushInterval)`](/en/sinkhttp_params#withhttpbatch)                    | Batch messages: send up to `size` messages or every `flushInterval`                    | `100, 5s`     |
| [`WithHttpBatchBytes(maxBytes)`](/en/sinkhttp_params#withhttpbatchbytes)                     | Maximum batch payload size in bytes                                                    | `0`           |
| [`WithHttpBatchMerger(fn)`](/en/sinkhttp_params#withhttpbatchmerger)                         | Custom merger for combining formatted messages into one batch                          | (newline‑sep) |
| [`WithHttpCircuitBreaker(maxFailures, timeout)`](/en/sinkhttp_params#withhttpcircuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                | `10, 10s`     |
| [`WithHttpDedupWindow(window)`](/en/sinkhttp_params#withhttpdedupwindow)                     | Ignore duplicate messages within `window` time                                         | `0`           |
| [`WithHttpDedupWindowMaxSize(size)`](/en/sinkhttp_params#withhttpdedupwindowmaxsize)         | Maximum number of entries kept in the deduplication cache                              | `100000`      |
| [`WithHttpDisabledBatch()`](/en/sinkhttp_params#withhttpdisabledbatch)                       | Disable message batching (send immediately)                                            | `false`       |
| [`WithHttpDisabledCircuit()`](/en/sinkhttp_params#withhttpdisabledcircuit)                   | Disable Circuit Breaker                                                                | `false`       |
| [`WithHttpDisabledKeepAlive()`](/en/sinkhttp_params#withhttpdisabledkeepalive)               | Disable HTTP Keep-Alive connections                                                    | `false`       |
| [`WithHttpFilterData(type)`](/en/sinkhttp_params#withhttpfilterdata)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                              | (all)         |
| [`WithHttpFilterLevel(level)`](/en/sinkhttp_params#withhttpfilterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn`| `LevelError`  |
| [`WithHttpFormatter(fn)`](/en/sinkhttp_params#withhttpformatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                   | (JSON format) |
| [`WithHttpHeader(key, value)`](/en/sinkhttp_params#withhttpheader)                           | Add custom HTTP header                                                                 |               |
| [`WithHttpMethod(method)`](/en/sinkhttp_params#withhttpmethod)                               | HTTP method: `POST`, `PUT`, etc.                                                       | `POST`        |
| [`WithHttpMetrics(metrics)`](/en/sinkhttp_params#withhttpmetrics)                            | Attach custom metrics to the sink                                                      | (global)      | 
| [`WithHttpMetricsName(metricsRegistry, name)`](/en/sinkhttp_params#withhttpmetricsname)      | Register the sink under a named entry in a metrics registry                            | —             |
| [`WithHttpRetry(maxRetries, backoff)`](/en/sinkhttp_params#withhttpretry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`              | `0, 1s`       |
| [`WithHttpSampleRate(rate)`](/en/sinkhttp_params#withhttpsamplerate)                         | Sample 1 out of `rate` messages for non-error levels                                   | `0`           |
| [`WithHttpSampleWindow(window)`](/en/sinkhttp_params#withhttpsamplewindow)                   | Reset sample counter every `window`                                                    | `0`           |
| [`WithHttpTimeout(timeout)`](/en/sinkhttp_params#withhttptimeout)                            | HTTP client timeout                                                                    | `10s`         |
