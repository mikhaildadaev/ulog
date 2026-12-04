---
outline: deep
---

# API / SinkHTTP / Фабрики

::: info **Информация**
На этой странице описаны готовые к использованию фабрики для `Discord`, `Kafka`, `Loki`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeChat`. Каждая фабрика — это предварительно настроенный `SinkHttp` с правильным форматером, заголовками и фильтрами. Отдельно доступна фабрика NewSinksOTLP: она создаёт комплект из трёх sink’ов (`Logs`, `Metrics`, `Traces`) для отправки данных в OTLP JSON формате по протоколу OTLP/HTTP в совместимый бэкенд.
:::

## NewSinkDiscord
Отправляет логи ошибок в канал Discord через вебхук.
```go
webhookURL := os.Getenv("DISCORD_WEBHOOK")
name := "MyBot"
avatar := "https://myDomain.tld/avatar.png"
tts := true
sinkDiscord := ulog.NewSinkDiscord(webhookURL, name, avatar, tts)
defer sinkDiscord.Close()
```

## NewSinkKafka
Отправляет логи в Apache Kafka через REST Proxy для потоковой обработки.
```go
endPoint := os.Getenv("KAFKA_ENDPOINT")
sinkKafka := ulog.NewSinkKafka(endPoint)
defer sinkKafka.Close()
```
## NewSinkLoki
Отправляет логи в Grafana Loki для хранения и запросов.
```go
endPoint := os.Getenv("LOKI_ENDPOINT")
token := os.Getenv("LOKI_TOKEN")
sinkLoki := ulog.NewSinkLoki(endPoint,
    ulog.WithHttpHeader("Authorization", "Basic "+token),
	ulog.WithHttpDisabledBatch()
)
defer sinkLoki.Close()
```

## NewSinkPrometheus
Отправляет метрики в Prometheus в формате exposition.
```go
endPoint := os.Getenv("PROMETHEUS_ENDPOINT")
token := os.Getenv("PROMETHEUS_TOKEN")
sinkPrometheus := ulog.NewSinkPrometheus(endPoint,
    ulog.WithHttpHeader("Authorization", "Basic "+token),
	ulog.WithHttpDisabledBatch()
)
defer sinkPrometheus.Close()
```

## NewSinkSlack
Отправляет логи ошибок в канал Slack через вебхук.
```go
webhookURL := os.Getenv("SLACK_WEBHOOK")
name := "MyBot"
emoji := ":robot_face:"
avatar := "https://myDomain.tld/avatar.png"
channel := "#alerts"
sinkDiscord := ulog.NewSinkSlack(webhookURL, name, emoji, avatar, channel)
defer sinkDiscord.Close()
```

## NewSinkTelegram
Отправляет логи ошибок в чат Telegram через Bot API.
```go
webhookURL := os.Getenv("TELEGRAM_WEBHOOK")
chatID := os.Getenv("TELEGRAM_CHATID")
sinkTelegram := ulog.NewSinkTelegram(webhookURL, chatID)
defer sinkTelegram.Close()
```

## NewSinkTempo
Отправляет трейсы в Grafana Tempo для распределённой трассировки.
```go
endPoint := os.Getenv("TEMPO_ENDPOINT")
token := os.Getenv("TEMPO_TOKEN")
sinkTempo := ulog.NewSinkTempo(endPoint,
    ulog.WithHttpHeader("Authorization", "Basic "+token),
	ulog.WithHttpDisabledBatch()
)
defer sinkTempo.Close()
```

## NewSinkWechat
Отправляет логи ошибок в WeChat Work через вебхук.
```go
webhookURL := os.Getenv("WECHAT_WEBHOOK")
sinkWechat := ulog.NewSinkWechat(webhookURL)
defer sinkWechat.Close()
```

## NewSinksOTLP
Создаёт набор из трёх OTLP/HTTP (JSON) sink'ов — логи (Loki), метрики (Prometheus) и трейсы (Tempo) — из одного базового эндпоинта.
```go
endPoint := os.Getenv("OTLP_ENDPOINT")
token := os.Getenv("OTLP_TOKEN")
sinksOTLP := ulog.NewSinksOTLP(endPoint,
    ulog.WithHttpHeader("Authorization", "Basic "+token)
)
defer sinksOTLP.Close()
```
