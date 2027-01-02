---
outline: deep
---

# API / Sink / 构造函数

::: info **关于**
本页面介绍内置接收器的构造函数。每个构造函数返回接收器实例和一个 `error`；无效的配置（包括不兼容的熔断器超时与客户端超时的组合）会导致构造失败，而不会被静默修正。每个接收器的选项请参阅相应的选项页面。
:::

## NewTeeSink
将多个接收器合并为一个：一次写入调用会将记录传递给每个被包装的接收器，而每个接收器保留自己的过滤、批处理和发送策略。这样，一条记录就可以同时发送到文件、S3 和 HTTP 端点。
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
