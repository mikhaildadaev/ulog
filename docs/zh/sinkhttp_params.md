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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpBatchBytes
批量大小限制：当批量达到 `maxBytes` 时发送（在 `WithHttpBatch` 的限制之外额外生效）。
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
    ulog.WithHttpBatchBytes(1024 * 1024),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpBatchMerger
使用自定义逻辑将一批数据合并为单个请求体。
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
    ulog.WithHttpBatchMerger(func(batch [][]byte) ([]byte, error) {
        // 用户自定义合并逻辑
        return bytes.Join(batch, []byte("\n")), nil
    }),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpCircuitBreaker
在 `maxFailures` 次错误后断开电路，等待 `timeout` 后恢复。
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
    ulog.WithHttpCircuitBreaker(10, 10*time.Second),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpDedupWindow
在 `window` 时间内忽略重复消息。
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
    ulog.WithHttpDedupWindow(5*time.Second),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpDedupWindowMaxSize
去重缓存中的最大条目数。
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
    ulog.WithHttpDedupWindow(5*time.Second),
    ulog.WithHttpDedupWindowMaxSize(50000),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpDisabledBatch
禁用消息批处理（立即发送）。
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
    ulog.WithHttpDisabledBatch(),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpDisabledCircuit
禁用断路器。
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
    ulog.WithHttpDisabledCircuit(),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpDisabledKeepAlive
禁用 HTTP Keep-Alive 连接。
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
    ulog.WithHttpDisabledKeepAlive(),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpFilterLevel
按最低级别过滤：`LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`。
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
    ulog.WithHttpFilterLevel(ulog.LevelError),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpFilterType
按数据类型过滤：`DataLog`、`DataMetric`、`DataTrace`。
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
    ulog.WithHttpFilterType(ulog.DataLog),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpFormatter
自定义格式化函数 `func(attributes, fields) ([]byte, error)`。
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
    ulog.WithHttpFormatter(func(attributes writeAttributes, fields []Field) ([]byte, error) {
        // 自定义格式化逻辑
        return json.Marshal(fields)
    }),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpHeader
添加自定义 HTTP 头。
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
    ulog.WithHttpHeader("Authorization", "Bearer token"),
    ulog.WithHttpHeader("X-Custom", "value"),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpMethod
HTTP 方法：`POST`、`PUT` 等。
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
    ulog.WithHttpMethod("POST"),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpRetry
重试失败的请求，最多 `maxRetries` 次，采用指数退避 `backoff`。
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
    ulog.WithHttpRetry(3, time.Second),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpSampleRate
对非错误级别的消息进行采样，采样率为 1/`rate`。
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
    ulog.WithHttpSampleRate(100),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpSampleWindow
每 `window` 重置采样计数器。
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
    ulog.WithHttpSampleWindow(1*time.Minute),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpStatsInstance
将自定义的 `Stats` 实例连接到 sink。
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
stats := ulog.NewStats()
sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
    ulog.WithHttpStatsInstance(stats),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpStatsName
在 `StatsRegistry` 中注册名为 `name` 的接收器（sink）。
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
reg := ulog.NewStatsRegistry()
stats := ulog.NewStats()
sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
    ulog.WithHttpStatsInstance(stats),
    ulog.WithHttpStatsName(reg, "logs-sink"),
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
		fmt.Print(ulog.NormalizeOutput(body))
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

## WithHttpTimeout
HTTP 客户端超时：允许完成请求的总时间，包括读取响应体。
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
    ulog.WithHttpTimeout(30*time.Second),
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
		fmt.Print(ulog.NormalizeOutput(body))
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
