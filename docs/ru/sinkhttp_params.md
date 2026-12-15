---
outline: deep
---

# API / SinkHTTP / Параметры

::: info **Информация**
На этой странице описаны все параметры конфигурации `SinkHttp`: пакетная обработка, Circuit Breaker, дедупликация, повторные попытки, семплирование и другое.
:::

## WithHttpBatch
Пакетная отправка: до `size` сообщений или каждые `flushInterval`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpBatch(100, 5*time.Second),
)
defer sinkHttp.Close()
```

## WithHttpBatchBytes
Ограничение размера батча: отправка, когда батч достигает `maxBytes` (дополнительно к лимитам `WithHttpBatch`).
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpBatch(100, 5*time.Second),
    ulog.WithHttpBatchBytes(1024 * 1024),
)
defer sinkHttp.Close()
```

## WithHttpBatchMerger
Слияние пакета в одно тело запроса пользовательской логикой.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpBatch(100, 5*time.Second),
    ulog.WithHttpBatchMerger(func(batch [][]byte) ([]byte, error) {
        // Пользовательская логика слияния
        return bytes.Join(batch, []byte("\n")), nil
    }),
)
defer sinkHttp.Close()
```

## WithHttpCircuitBreaker
Размыкание цепи после `maxFailures` ошибок, ожидание `timeout` перед восстановлением.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpCircuitBreaker(10, 10*time.Second),
)
defer sinkHttp.Close()
```

## WithHttpDedupWindow
Игнорирование повторяющихся сообщений в течение `window`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDedupWindow(5*time.Second),
)
defer sinkHttp.Close()
```

## WithHttpDedupWindowMaxSize
Максимальное количество записей в кэше дедупликации.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDedupWindow(5*time.Second),
    ulog.WithHttpDedupWindowMaxSize(50000),
)
defer sinkHttp.Close()
```

## WithHttpDisabledBatch
Отключение пакетной отправки (отправлять немедленно).
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDisabledBatch(),
)
defer sinkHttp.Close()
```

## WithHttpDisabledCircuit
Отключение Circuit Breaker.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDisabledCircuit(),
)
defer sinkHttp.Close()
```

## WithHttpDisabledKeepAlive
Отключение HTTP Keep-Alive соединений.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpDisabledKeepAlive(),
)
defer sinkHttp.Close()
```

## WithHttpFilterData
Фильтрация по типу данных: `DataLog`, `DataMetric`, `DataTrace`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpFilterData(ulog.DataLog),
)
defer sinkHttp.Close()
```

## WithHttpFilterLevel
Фильтрация по минимальному уровню: `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpFilterLevel(ulog.LevelError),
)
defer sinkHttp.Close()
```

## WithHttpFormatter
Пользовательская функция форматирования `func(attributes, fields) ([]byte, error)`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpFormatter(func(attributes writeAttributes, fields []Field) ([]byte, error) {
        // Пользовательская логика форматирования
        return json.Marshal(fields)
    }),
)
defer sinkHttp.Close()
```

## WithHttpHeader
Добавление пользовательского HTTP-заголовка.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpHeader("Authorization", "Bearer token"),
    ulog.WithHttpHeader("X-Custom", "value"),
)
defer sinkHttp.Close()
```

## WithHttpMethod
HTTP-метод: `POST`, `PUT` и др.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpMethod("POST"),
)
defer sinkHttp.Close()
```

## WithHttpRetry
Повтор неудачных запросов до `maxRetries` раз с экспоненциальной задержкой `backoff`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpRetry(3, time.Second),
)
defer sinkHttp.Close()
```

## WithHttpSampleRate
Семплирование 1 из `rate` сообщений для не-ошибочных уровней.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpSampleRate(100),
)
defer sinkHttp.Close()
```

## WithHttpSampleWindow
Сброс счётчика семплирования каждые `window`.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpSampleWindow(1*time.Minute),
)
defer sinkHttp.Close()
```

## WithHttpStats
Подключение собственного экземпляра `Stats` к sink'у.
```go
stats := ulog.NewStats()
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpStats(stats),
)
defer sinkHttp.Close()
```

## WithHttpStatsName
Регистрация sink'а в `StatsRegistry` под именем `name`.
```go
stats := ulog.NewStats()
reg := ulog.NewStatsRegistry()
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpStats(stats),
    ulog.WithHttpStatsName(reg, "logs-sink"),
)
defer sinkHttp.Close()
```

## WithHttpTimeout
Таймаут HTTP-клиента: общее время на выполнение запроса, включая чтение тела ответа.
```go
sinkHttp := ulog.NewSinkHttp("http://localhost:8080/logs",
    ulog.WithHttpTimeout(30*time.Second),
)
defer sinkHttp.Close()
```
