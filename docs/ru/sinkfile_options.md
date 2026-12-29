---
outline: deep
---

# API / SinkFile / Опции

::: info **Информация**
На этой странице описаны все параметры конфигурации **SinkFile**: максимальный возраст файлов, количество резервных копий и размер файла перед ротацией. Каждый параметр показан с рабочим примером кода.
:::

## WithFileContext
Использует переданный контекст для операций записи в файл. Когда задан, каждая запись учитывает его отмену и дедлайн. Если не задан, используется `context.Background()`.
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
Пользовательская функция форматирования `func(attributes, fields) ([]byte, error)`.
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
Задаёт интервал периодического сброса буфера на диск.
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
Устанавливает максимальное количество дней хранения старых лог-файлов. Файлы старше этого срока будут автоматически удалены при ротации.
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
Устанавливает максимальное количество старых лог-файлов. При превышении этого лимита самые старые файлы удаляются при ротации.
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
Устанавливает максимальный размер файла в мегабайтах перед ротацией. Когда текущий лог-файл превышает этот размер, он переименовывается, сжимается, и создаётся новый файл.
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
Подключение собственного экземпляра `Stats` к sink'у.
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
Регистрация sink'а в `StatsRegistry` под именем `name`.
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
