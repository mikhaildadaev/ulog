---
outline: deep
---

# API / SinkFile / Params

::: info **Info**
This page covers all configuration options for `SinkFile`: maximum file age, backup count, and file size before rotation. Each option is shown with a working code example and expected behavior.
:::

## WithFileFlushInterval
Sets the interval for periodic buffer flush to disk.
```go
path := "tmp/app.log"
if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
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
	fmt.Print(formatOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("message", "critical error"),
	ulog.String("service", "billing"),
)
```
**Result:**
```json
{"level":"error","type":"log","message":"critical error","service":"billing"}
```

## WithFileMaxAge
Sets the maximum number of days to keep old log files. Files older than this will be automatically deleted during rotation.
```go
path := "tmp/app.log"
if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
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
	fmt.Print(formatOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("message", "critical error"),
	ulog.String("service", "billing"),
)
```
**Result:**
```json
{"level":"error","type":"log","message":"critical error","service":"billing"}
```

## WithFileMaxBackups
Sets the maximum number of old log files to keep. When this limit is exceeded, the oldest backup files are deleted during rotation.
```go
path := "tmp/app.log"
if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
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
	fmt.Print(formatOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("message", "critical error"),
	ulog.String("service", "billing"),
)
```
**Result:**
```json
{"level":"error","type":"log","message":"critical error","service":"billing"}
```

## WithFileMaxSize
Sets the maximum file size in megabytes before rotation is triggered. When the current log file exceeds this size, it is renamed, compressed, and a new file is started.
```go
path := "tmp/app.log"
if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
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
	fmt.Print(formatOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("message", "critical error"),
	ulog.String("service", "billing"),
)
```
**Result:**
```json
{"level":"error","type":"log","message":"critical error","service":"billing"}
```

## WithFileStats
Attaches a custom `Stats` instance to the sink.
```go
stats := ulog.NewStats()
path := "tmp/app.log"
if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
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
	fmt.Print(formatOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("message", "critical error"),
	ulog.String("service", "billing"),
)
```
**Result:**
```json
{"level":"error","type":"log","message":"critical error","service":"billing"}
```

## WithFileStatsName
Registers the sink in the `StatsRegistry` under the given `name`.
```go
reg := ulog.NewStatsRegistry()
stats := ulog.NewStats()
path := "tmp/app.log"
if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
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
	fmt.Print(formatOutput(string(data)))
}()
defer telemetry.Close()
telemetry.Error(ulog.DataLog,
	ulog.String("message", "critical error"),
	ulog.String("service", "billing"),
)
```
**Result:**
```json
{"level":"error","type":"log","message":"critical error","service":"billing"}
```
