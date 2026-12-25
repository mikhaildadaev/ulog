---
outline: deep
---

# API / SinkS3 / Параметры

::: info **Информация**
На этой странице описаны все параметры конфигурации `SinkS3`: пакетная обработка, Circuit Breaker, дедупликация, повторные попытки, семплирование и другое.
:::

## WithS3Batch
Пакетная отправка: до `size` сообщений или каждые `flushInterval`.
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
Ограничение размера батча: отправка, когда батч достигает `maxBytes` (дополнительно к лимитам `WithS3Batch`).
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
Слияние пакета в одно тело запроса пользовательской логикой.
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
Размыкание цепи после `maxFailures` ошибок, ожидание `timeout` перед восстановлением.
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
Использует переданный контекст для запросов загрузки в S3. Когда задан, каждая загрузка учитывает его отмену и дедлайн. Если не задан, используется `context.Background()`.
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
Отключение пакетной отправки (отправлять немедленно).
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
Отключение Circuit Breaker.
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
Отключение HTTP Keep-Alive соединений.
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
Фильтрация по минимальному уровню: `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`.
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
Фильтрация по типу данных: `DataLog`, `DataMetric`, `DataTrace`.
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
Пользовательская функция форматирования `func(attributes, fields) ([]byte, error)`.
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
Сжимать объекты с помощью gzip перед загрузкой. Когда включено, ключ объекта получает суффикс `.gz`, а запрос отправляется с заголовком `Content-Encoding: gzip`. Действует как на батчированные, так и на одиночные записи.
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
Добавление пользовательского HTTP-заголовка.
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
Использовать path-style адресацию (`endpoint/bucket`) вместо virtual-hosted (`bucket.endpoint`). Path-style требуется для большинства S3-совместимых хранилищ (MinIO, S3-совместимые эндпоинты Yandex Object Storage, on-prem-развёртывания), virtual-hosted — классический формат AWS S3.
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
Префикс для ключей объектов. Слэши в начале и в конце обрезаются, поэтому `myapp` и `/myapp/` дают одинаковые ключи. Все объекты (и батчированные, и одиночные записи, с суффиксом `.gz` или без него) размещаются под этим префиксом, что делает структуру бакета предсказуемой и позволяет ограничивать правила жизненного цикла (lifecycle rules), политики бакета или префиксы отдельных сервисов.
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
Повтор неудачных запросов до `maxRetries` раз с экспоненциальной задержкой `backoff`.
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
Токен сессии для временных учётных данных (STS). Добавляется в каждый запрос как заголовок `X-Amz-Security-Token` и включается в подписанные заголовки AWS SigV4, поэтому работает с временными учётными данными (AWS STS, IRSA, MinIO STS), требующими все три части: access key, secret key и session token.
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
Подключение собственного экземпляра `Stats` к sink'у.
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
Регистрация sink'а в `StatsRegistry` под именем `name`.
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
Таймаут HTTP-клиента: общее время на выполнение запроса, включая чтение тела ответа.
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
