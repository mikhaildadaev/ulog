---
outline: deep
---

# API / SinkFile / Параметры

::: info **Информация**
На этой странице описаны все параметры конфигурации **SinkFile**: максимальный возраст файлов, количество резервных копий и размер файла перед ротацией. Каждый параметр показан с рабочим примером кода.
:::

## WithFileFlushInterval
Задаёт интервал периодического сброса буфера на диск.
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileFlushInterval(2*time.Second),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileMaxAge
Устанавливает максимальное количество дней хранения старых лог-файлов. Файлы старше этого срока будут автоматически удалены при ротации.
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMaxAge(30),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileMaxBackups
Устанавливает максимальное количество старых лог-файлов. При превышении этого лимита самые старые файлы удаляются при ротации.
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMaxBackups(10),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileMaxSize
Устанавливает максимальный размер файла в мегабайтах перед ротацией. Когда текущий лог-файл превышает этот размер, он переименовывается, сжимается, и создаётся новый файл.
```go
sinkFile, err := ulog.NewSinkFile("app.log",
    ulog.WithFileMaxSize(100),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileStats
Подключение собственного экземпляра `Stats` к sink'у.
```go
stats := ulog.NewStats()
sinkFile, err := ulog.NewSinkFile("http://localhost:8080/logs",
    ulog.WithFileStats(stats),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```

## WithFileStatsName
Регистрация sink'а в `StatsRegistry` под именем `name`.
```go
stats := ulog.NewStats()
reg := ulog.NewStatsRegistry()
sinkFile, err := ulog.NewSinkFile("http://localhost:8080/logs",
    ulog.WithFileStats(stats),
    ulog.WithFileStatsName(reg, "logs-sink"),
)
if err != nil {
    fmt.Fprintf(ulog.DefaultWriterErr, "ulog: %v\n", err)
}
defer sinkFile.Close()
```
