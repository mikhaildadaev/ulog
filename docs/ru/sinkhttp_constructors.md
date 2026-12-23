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
sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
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
defer func() {
	select {
	case body := <-received:
		fmt.Print(formatOutput(body))
	case <-time.After(2 * time.Second):
		fmt.Println("skip: no request received")
	}
}()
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

| Name                                                                                         | Description                                                                            | Default          |
|----------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------|------------------|
| [`WithHttpBatch(size, flushInterval)`](/ru/sinkhttp_params#withhttpbatch)                    | Batch messages: send up to `size` messages or every `flushInterval`                    | `100, 5s`        |
| [`WithHttpBatchBytes(maxBytes)`](/ru/sinkhttp_params#withhttpbatchbytes)                     | Maximum batch payload size in bytes                                                    | `1MB`            |
| [`WithHttpBatchMerger(fn)`](/ru/sinkhttp_params#withhttpbatchmerger)                         | Custom merger for combining formatted messages into one batch                          | (newline‑sep)    |
| [`WithHttpCircuitBreaker(maxFailures, timeout)`](/ru/sinkhttp_params#withhttpcircuitbreaker) | Open circuit after `maxFailures` errors, wait `timeout` before recovery                | `10, 10s`        |
| [`WithHttpDedupWindow(window)`](/ru/sinkhttp_params#withhttpdedupwindow)                     | Ignore duplicate messages within `window` time                                         | `0`              |
| [`WithHttpDedupWindowMaxSize(size)`](/ru/sinkhttp_params#withhttpdedupwindowmaxsize)         | Maximum number of entries kept in the deduplication cache                              | `100000`         |
| [`WithHttpDisabledBatch()`](/ru/sinkhttp_params#withhttpdisabledbatch)                       | Disable message batching (send immediately)                                            | `false`          |
| [`WithHttpDisabledCircuit()`](/ru/sinkhttp_params#withhttpdisabledcircuit)                   | Disable Circuit Breaker                                                                | `false`          |
| [`WithHttpDisabledKeepAlive()`](/ru/sinkhttp_params#withhttpdisabledkeepalive)               | Disable HTTP Keep-Alive connections                                                    | `false`          |
| [`WithHttpFilterLevel(level)`](/ru/sinkhttp_params#withhttpfilterlevel)                      | Filter by minimum level: `LevelDebug`,`LevelError`,`LevelFatal`,`LevelInfo`,`LevelWarn`| `LevelInfo`      |
| [`WithHttpFilterType(type)`](/ru/sinkhttp_params#withhttpfiltertype)                         | Filter by data type: `DataLog`, `DataMetric`, `DataTrace`                              | `DataLog`        |
| [`WithHttpFormatter(fn)`](/ru/sinkhttp_params#withhttpformatter)                             | Custom formatter function `func(attributes, fields) ([]byte, error)`                   | (JSON format)    |
| [`WithHttpHeader(key, value)`](/ru/sinkhttp_params#withhttpheader)                           | Add custom HTTP header                                                                 |                  |
| [`WithHttpMethod(method)`](/ru/sinkhttp_params#withhttpmethod)                               | HTTP method: `POST`, `PUT`, etc.                                                       | `POST`           |
| [`WithHttpRetry(maxRetries, backoff)`](/ru/sinkhttp_params#withhttpretry)                    | Retry failed requests up to `maxRetries` times with exponential `backoff`              | `3, 1s`          |
| [`WithHttpSampleRate(rate)`](/ru/sinkhttp_params#withhttpsamplerate)                         | Sample 1 out of `rate` messages for non-error levels                                   | `1`              |
| [`WithHttpSampleWindow(window)`](/ru/sinkhttp_params#withhttpsamplewindow)                   | Reset sample counter every `window`                                                    | `0`              |
| [`WithHttpStatsInstance(stats)`](/ru/sinkhttp_params#withhttpstatsinstance)                  | Attach custom stats to the sink                                                        | (global)         | 
| [`WithHttpStatsName(statsRegistry, name)`](/ru/sinkhttp_params#withhttpstatsname)            | Register the sink under a named entry in a stats registry                              | (not registered) |
| [`WithHttpTimeout(timeout)`](/ru/sinkhttp_params#withhttptimeout)                            | HTTP client timeout                                                                    | `10s`            |
