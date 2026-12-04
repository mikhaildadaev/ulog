---
outline: deep
---

# API / SinkHTTP / Factories

::: info **Info**
This page documents ready-to-use factories for `Discord`, `Kafka`, `Loki`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeChat`. Each factory is a pre-configured `SinkHttp` with the right formatter, headers, and filters. A separate factory `NewSinksOTLP` is available: it creates a set of three sinks (`Logs`, `Metrics`, `Traces`) to send data in OTLP JSON format over the OTLP/HTTP protocol to a compatible backend.
:::

## NewSinkDiscord
Sends error logs to a Discord channel via webhook.
```go
webhookURL := os.Getenv("DISCORD_WEBHOOK")
name := "MyBot"
avatar := "https://myDomain.tld/avatar.png"
tts := true
sinkDiscord := ulog.NewSinkDiscord(webhookURL, name, avatar, tts)
defer sinkDiscord.Close()
```

## NewSinkKafka
Sends logs to Apache Kafka via REST Proxy for stream processing.
```go
endPoint := os.Getenv("KAFKA_ENDPOINT")
sinkKafka := ulog.NewSinkKafka(endPoint)
defer sinkKafka.Close()
```

## NewSinkLoki
Sends logs to Grafana Loki for storage and querying.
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
Sends metrics to Prometheus in exposition format.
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
Sends error logs to a Slack channel via webhook.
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
Sends error logs to a Telegram chat via bot API.
```go
webhookURL := os.Getenv("TELEGRAM_WEBHOOK")
chatID := os.Getenv("TELEGRAM_CHATID")
sinkTelegram := ulog.NewSinkTelegram(webhookURL, chatID)
defer sinkTelegram.Close()
```

## NewSinkTempo
Sends traces to Grafana Tempo for distributed tracing.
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
Sends error logs to WeChat Work via webhook.
```go
webhookURL := os.Getenv("WECHAT_WEBHOOK")
sinkWechat := ulog.NewSinkWechat(webhookURL)
defer sinkWechat.Close()
```

## NewSinksOTLP
Creates a set of three OTLP/HTTP (JSON) sinks — logs (Loki), metrics (Prometheus), and traces (Tempo) — from a single base endpoint.
```go
endPoint := os.Getenv("OTLP_ENDPOINT")
token := os.Getenv("OTLP_TOKEN")
sinksOTLP := ulog.NewSinksOTLP(endPoint,
    ulog.WithHttpHeader("Authorization", "Basic "+token)
)
defer sinksOTLP.Close()
```
