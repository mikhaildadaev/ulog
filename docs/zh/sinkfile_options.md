---
outline: deep
---

# API / SinkFile / 选项

::: info **关于**
本页涵盖了 `SinkFile` 的所有配置选项：最大文件保留天数、备份文件数量和文件大小限制。每个选项都附有可运行的代码示例。
:::

## WithFileContext
为文件写入操作使用给定的上下文。设置后，每次写入都会遵循其取消和超时限制。未设置时，使用 `context.Background()`。
```go
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
sinkFile, errFile := ulog.NewSinkFile(endPoint,
	ulog.WithFileContext(ctx),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(endPoint)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithFileFormatter
自定义格式化函数 `func(attributes, fields) ([]byte, error)`。
```go
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(endPoint,
	ulog.WithFileFormatter(func(attributes ulog.WriteAttributes, fields []ulog.Field) ([]byte, error) {
		// Custom formatting logic
		var b strings.Builder
		for i, field := range fields {
			if i > 0 {
				b.WriteString(" ")
			}
			b.WriteString("(")
			b.WriteString(field.Key())
			b.WriteString("=")
			b.WriteString(fmt.Sprintf("%v", field.Value()))
			b.WriteString(")")
		}
		b.WriteString("\n")
		return []byte(b.String()), nil
	}),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(endPoint)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("namespace", "exam-file"),
	ulog.String("message", "test"),
)
```
**Result:**
```text
(namespace=exam-file) (message=test) (environment=production) (host_id=exam-host-1) (instance_id=exam-instance-id) (service=service-name) (version=1.0.0) (trace_id=5B8EFFF7-9803-8103-D269-B633813FC700)
```

## WithFileFlushInterval
设置缓冲区定期刷写到磁盘的时间间隔。
```go
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(path,
    ulog.WithFileFlushInterval(2*time.Second),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithFileMaxAge
设置旧日志文件的最大保留天数。超过此期限的文件将在轮换时自动删除。
```go
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(path,
    ulog.WithFileMaxAge(30),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithFileMaxBackups
设置旧日志文件的最大保留数量。超过此限制时，最旧的备份文件将在轮换时删除。
```go
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(path,
    ulog.WithFileMaxBackups(10),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithFileMaxSize
设置触发轮换的最大文件大小（以兆字节为单位）。当前日志文件超过此大小时，将被重命名、压缩，并创建新文件。
```go
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(path,
    ulog.WithFileMaxSize(100),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithFileStats
将自定义指标 `Stats` 附加到文件 sink。该 sink 的所有计数器（写入、轮转、错误）都将上报到指定的指标对象，而不是默认的 `Stats`。如果传入 `nil`，该参数将被忽略，sink 会继续使用默认的 `Stats`。
```go
stats := ulog.NewStats()
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(path,
    ulog.WithFileStatsInstance(stats),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```

## WithFileStatsName
在 `StatsRegistry` 中注册名为 `name` 的接收器（sink）。
```go
reg := ulog.NewStatsRegistry()
stats := ulog.NewStats()
endPoint := os.Getenv("PATH_ENDPOINT")
if endPoint == "" {
	endPoint = "tmp/exam.log"
	if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
		return
	}
}
if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(path,
    ulog.WithFileStatsInstance(stats),
    ulog.WithFileStatsName(reg, "logs-sink"),
)
if errFile != nil {
	fmt.Println("skip:", errFile)
	return
}
defer sinkFile.Close()
telemetry := ulog.NewTelemetry(
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
)
defer func() {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("skip: cannot read file")
		return
	}
	fmt.Println(ulog.NormalizeOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-file"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
**Result:**
```json
{"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
```
