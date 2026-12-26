---
outline: deep
---

# API / SinkS3 / 选项

::: info **关于**
本页涵盖了 `SinkS3` 的所有配置选项：批处理、断路器、去重、重试、采样等。
:::

## WithS3Batch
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Batch(100, 5*time.Second),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3BatchBytes
批量大小限制：当批量达到 `maxBytes` 时发送（在 `WithS3Batch` 的限制之外额外生效）。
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
	ulog.WithS3BatchBytes(1024*1024),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3BatchMerger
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
sinkS3, errS3 := ulog.NewSinkS3("http://"+server.Listener.Addr().String(), "us-east-1", "test-bucket", "AKID", "SECRET",
	ulog.WithS3BatchMerger(func(batch [][]byte) ([]byte, error) {
		// Custom merge logic
		return bytes.Join(batch, []byte("\n")), nil
	}),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer server.Close()
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
	case <-time.After(2 * time.Second):
		fmt.Println("skip: no request received")
	}
}()
defer sinkS3.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, sinkS3),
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
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "refund test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"refund test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3CircuitBreaker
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3CircuitBreaker(10, 10*time.Second),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3Context
为 S3 上传请求使用给定的上下文。设置后，每次上传都会遵循其取消和超时限制。未设置时，使用 `context.Background()`。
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
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Context(ctx),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer sinkS3.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
)
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
	case <-time.After(2 * time.Second):
		fmt.Println("skip: no request received")
	}
}()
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
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3DisabledBatch
禁用消息批处理（立即发送）。
```go
received := make(chan string, 2)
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
	ulog.WithS3DisabledBatch(),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer sinkS3.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
)
defer func() {
	for i := 0; i < 2; i++ {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
			return
		}
	}
}()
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
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "retry test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"retry test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3DisabledCircuit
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3DisabledCircuit(),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3DisabledKeepAlive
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3DisabledKeepAlive(),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3FilterLevel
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3FilterLevel(ulog.LevelError),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3FilterType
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3FilterType(ulog.DataLog),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3Formatter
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
sinkS3, errS3 := ulog.NewSinkS3("http://"+server.Listener.Addr().String(), "us-east-1", "test-bucket", "AKID", "SECRET",
	ulog.WithS3Formatter(func(attributes ulog.WriteAttributes, fields []ulog.Field) ([]byte, error) {
		// Custom formatting logic
		return json.Marshal(fields)
	}),
	ulog.WithS3Gzip(false),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer server.Close()
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3Gzip
上传前使用 gzip 压缩对象。启用后，对象键会添加 `.gz` 后缀，并且请求会附带 `Content-Encoding: gzip` 请求头发送。同时适用于批量上传和单条记录上传。
```go
received := make(chan string, 1)
server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if r.Header.Get("Content-Encoding") == "gzip" {
		zr, zerr := gzip.NewReader(strings.NewReader(string(body)))
		if zerr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		decoded, derr := io.ReadAll(zr)
		if derr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		body = decoded
	}
	received <- string(body)
}))
defer server.Close()
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Gzip(true),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3Header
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Gzip(false),
	ulog.WithS3Header("Authorization", "Bearer token"),
	ulog.WithS3Header("X-Custom", "value"),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer sinkS3.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
)
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
	case <-time.After(2 * time.Second):
		fmt.Println("skip: no request received")
	}
}()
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
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3PathStyle
使用 path-style 寻址（`endpoint/bucket`）而非 virtual-hosted（`bucket.endpoint`）。大多数兼容 S3 的存储（MinIO、兼容 S3 的 Yandex Object Storage 端点、自建部署）要求使用 path-style，而 virtual-hosted 是 AWS S3 的传统形式。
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
	ulog.WithS3Gzip(false),
	ulog.WithS3PathStyle(true),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3Prefix
对象键的前缀。首尾的斜杠会被裁剪，因此 `myapp` 和 `/myapp/` 生成相同的键。所有对象（无论是批量上传还是单条记录上传，带 `.gz` 后缀或不带后缀）都会放置在该前缀下，这使存储桶的结构可预测，并便于你按前缀划分生命周期规则（lifecycle rules）、存储桶策略或各服务的前缀。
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
	ulog.WithS3Gzip(false),
	ulog.WithS3Prefix("logs/app"),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3Retry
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Gzip(false),
	ulog.WithS3Retry(3, time.Second),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3SessionToken
临时凭证会话令牌（STS）。它作为 `X-Amz-Security-Token` 请求头添加到每个请求中，并包含在 AWS SigV4 的已签名请求头内，因此适用于需要完整三部分凭证的临时凭证场景（AWS STS、IRSA、MinIO STS）：access key、secret key 和 session token。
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
	ulog.WithS3Gzip(false),
	ulog.WithS3SessionToken("test-token"),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3StatsInstance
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Batch(100, 5*time.Second),
	ulog.WithS3Gzip(false),
	ulog.WithS3StatsInstance(stats),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3StatsName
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Batch(100, 5*time.Second),
	ulog.WithS3Gzip(false),
	ulog.WithS3StatsInstance(stats),
	ulog.WithS3StatsName(reg, "logs-sink"),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithS3Timeout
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
sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
	ulog.WithS3Gzip(false),
	ulog.WithS3Timeout(30*time.Second),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
defer func() {
	select {
	case body := <-received:
		fmt.Println(ulog.NormalizeOutput(body))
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
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-s3"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```
