---
outline: deep
---

# API / SinkFile / Конструкторы

::: info **Информация**
На этой странице описан `SinkFile` — приёмник с неблокирующей атомарной ротацией файлов и сжатием `gzip`. Ваш сервис никогда не блокируется во время ротации или сжатия логов.
:::

## NewSinkFile
Атомарная ротация файлов со сжатием `gzip`. Неблокирующая — ваш сервис не зависнет во время ротации.
```go
path := "tmp/app.log"
if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
	fmt.Println("skip:", err)
	return
}
sinkFile, errFile := ulog.NewSinkFile(path,
	ulog.WithFileMaxAge(30),
	ulog.WithFileMaxBackups(10),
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

| Name                                                                              | Description                                                    | Default          | 
|-----------------------------------------------------------------------------------|----------------------------------------------------------------|------------------|
| [`WithFileFlushInterval(interval)`](/ru/sinkfile_params#withfileflushinterval)    | Interval for periodic buffer flush to disk                     | 1s               |
| [`WithFileMaxAge(dayCount)`](/ru/sinkfile_params#withfilemaxage)                  | Maximum days to keep old log files                             | 30               |
| [`WithFileMaxBackups(fileCount)`](/ru/sinkfile_params#withfilemaxbackups)         | Maximum number of old log files to keep                        | 10               |
| [`WithFileMaxSize(fileSize)`](/ru/sinkfile_params#withfilemaxsize)                | Maximum file size (MB) before rotation                         | 100              |
| [`WithFileStatsInstance(stats)`](/ru/sinkfile_params#withfilestatsinstance)       | Attaches custom stats to the file sink                         | (global)         |
| [`WithFileStatsName(statsRegistry, name)`](/ru/sinkfile_params#withfilestatsname) | Register the file sink under a named entry in a stats registry | (not registered) |