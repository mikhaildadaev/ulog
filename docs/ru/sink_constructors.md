---
outline: deep
---

# API / Sink / Конструкторы

::: info **Информация**
На этой странице описаны конструкторы встроенных приёмников. Каждый конструктор возвращает экземпляр приёмника и `error`; некорректная конфигурация (в том числе несовместимые пары «кулдаун circuit breaker'а и клиентский таймаут») приводит к ошибке при конструировании, а не к молчаливой корректировке. Опции каждого приёмника описаны на соответствующих страницах опций.
:::

## NewTeeSink
Объединяет несколько приёмников в один: один вызов записи доставляет запись во все обёрнутые приёмники, при этом каждый приёмник сохраняет собственную политику фильтрации, батчинга и доставки. Так одна запись может одновременно попасть и в файл, и в S3, и в HTTP-эндпоинт.
```go
fileEndpoint := os.Getenv("PATH_ENDPOINT")
if fileEndpoint == "" {
	fileEndpoint = "tmp/teesink-constructor/exam.log"
	if err := os.MkdirAll(filepath.Dir(fileEndpoint), 0o755); err != nil {
		return
	}
}
filePath := filepath.Join(filepath.Dir(fileEndpoint), "all", "exam-all.log")
if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(fileEndpoint,
	ulog.WithFileMaxAge(30),
	ulog.WithFileMaxBackups(10),
	ulog.WithFileMaxSize(100),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
httpEndpoint := os.Getenv("HOST_ENDPOINT")
if httpEndpoint == "" {
	return
}
sinkHTTP, errHTTP := ulog.NewSinkHttp(httpEndpoint,
	ulog.WithHttpBatch(100, 5*time.Second),
)
if errHTTP != nil {
	fmt.Println("skip:", errHTTP)
	return
}
s3Bucket := os.Getenv("S3_SUPABASE_BUCKET")
s3Endpoint := os.Getenv("S3_SUPABASE_ENDPOINT")
s3Region := os.Getenv("S3_SUPABASE_REGION")
s3AccessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
s3SecretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
if s3Endpoint == "" || s3Region == "" || s3Bucket == "" || s3AccessKey == "" || s3SecretKey == "" {
	return
}
sinkS3, errS3 := ulog.NewSinkS3(s3Endpoint, s3Region, s3Bucket, s3AccessKey, s3SecretKey,
	ulog.WithS3Batch(100, 5*time.Second),
)
if errS3 != nil {
	fmt.Println("skip:", errS3)
	return
}
tee := ulog.NewTeeSink(sinkFile, sinkHTTP, sinkS3)
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, tee, 1000),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-tee"),
	ulog.String("message", "test"),
)
```
