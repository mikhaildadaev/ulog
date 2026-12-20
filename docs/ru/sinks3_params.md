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

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3BatchBytes
Ограничение размера батча: отправка, когда батч достигает `maxBytes` (дополнительно к лимитам `WithS3Batch`).
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3BatchMerger
Слияние пакета в одно тело запроса пользовательской логикой.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3CircuitBreaker
Размыкание цепи после `maxFailures` ошибок, ожидание `timeout` перед восстановлением.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledBatch
Отключение пакетной отправки (отправлять немедленно).
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledCircuit
Отключение Circuit Breaker.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledKeepAlive
Отключение HTTP Keep-Alive соединений.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3FilterLevel
Фильтрация по минимальному уровню: `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3FilterType
Фильтрация по типу данных: `DataLog`, `DataMetric`, `DataTrace`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Formatter
Пользовательская функция форматирования `func(attributes, fields) ([]byte, error)`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Gzip
Сжимать объекты с помощью gzip перед загрузкой. Когда включено, ключ объекта получает суффикс `.gz`, а запрос отправляется с заголовком `Content-Encoding: gzip`. Действует как на батчированные, так и на одиночные записи.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3PathStyle
Использовать path-style адресацию (`endpoint/bucket`) вместо virtual-hosted (`bucket.endpoint`). Path-style требуется для большинства S3-совместимых хранилищ (MinIO, S3-совместимые эндпоинты Yandex Object Storage, on-prem-развёртывания), virtual-hosted — классический формат AWS S3.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Prefix
Префикс для ключей объектов. Слэши в начале и в конце обрезаются, поэтому `myapp` и `/myapp/` дают одинаковые ключи. Все объекты (и батчированные, и одиночные записи, с суффиксом `.gz` или без него) размещаются под этим префиксом, что делает структуру бакета предсказуемой и позволяет ограничивать правила жизненного цикла (lifecycle rules), политики бакета или префиксы отдельных сервисов.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Retry
Повтор неудачных запросов до `maxRetries` раз с экспоненциальной задержкой `backoff`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3SessionToken
Токен сессии для временных учётных данных (STS). Добавляется в каждый запрос как заголовок `X-Amz-Security-Token` и включается в подписанные заголовки AWS SigV4, поэтому работает с временными учётными данными (AWS STS, IRSA, MinIO STS), требующими все три части: access key, secret key и session token.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Stats
Подключение собственного экземпляра `Stats` к sink'у.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3StatsName
Регистрация sink'а в `StatsRegistry` под именем `name`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Timeout
Таймаут HTTP-клиента: общее время на выполнение запроса, включая чтение тела ответа.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```
