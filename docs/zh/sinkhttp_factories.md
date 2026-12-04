---
outline: deep
---

# API / SinkHTTP / 工厂

::: info **关于**
本页记录了 `Discord`、`Kafka`、`Loki`、`Prometheus`、`Slack`、`Telegram`、`Tempo`、`WeChat` 工厂。每个工厂都是一个预配置的 `SinkHttp`，具有正确的格式化器、请求头和过滤器。另提供工厂函数 NewSinksOTLP：它会创建一组三个 sink（`Logs`、`Metrics`、`Traces`），以 OTLP JSON 格式通过 OTLP/HTTP 协议向兼容的后端发送数据。
:::

## NewSinkDiscord
通过 Webhook 将错误日志发送到 Discord 频道。
```go
webhookURL := os.Getenv("DISCORD_WEBHOOK")
name := "MyBot"
avatar := "https://myDomain.tld/avatar.png"
tts := true
sinkDiscord := ulog.NewSinkDiscord(webhookURL, name, avatar, tts)
defer sinkDiscord.Close()
```

## NewSinkKafka
通过 REST Proxy 将日志发送到 Apache Kafka 进行流处理。
```go
endPoint := os.Getenv("KAFKA_ENDPOINT")
sinkKafka := ulog.NewSinkKafka(endPoint)
defer sinkKafka.Close()
```

## NewSinkLoki
将日志发送到 Grafana Loki 进行存储和查询。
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
以 Exposition 格式将指标发送到 Prometheus。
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
通过 Webhook 将错误日志发送到 Slack 频道。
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
通过 Bot API 将错误日志发送到 Telegram 聊天。
```go
webhookURL := os.Getenv("TELEGRAM_WEBHOOK")
chatID := os.Getenv("TELEGRAM_CHATID")
sinkTelegram := ulog.NewSinkTelegram(webhookURL, chatID)
defer sinkTelegram.Close()
```

## NewSinkTempo
将追踪数据发送到 Grafana Tempo 进行分布式追踪。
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
通过 Webhook 将错误日志发送到企业微信。
```go
webhookURL := os.Getenv("WECHAT_WEBHOOK")
sinkWechat := ulog.NewSinkWechat(webhookURL)
defer sinkWechat.Close()
```

## NewSinksOTLP
基于同一个基础端点创建三个 OTLP/HTTP（JSON）sink——日志（Loki）、指标（Prometheus）和链路追踪（Tempo）。
```go
endPoint := os.Getenv("OTLP_ENDPOINT")
token := os.Getenv("OTLP_TOKEN")
sinksOTLP := ulog.NewSinksOTLP(endPoint,
    ulog.WithHttpHeader("Authorization", "Basic "+token)
)
defer sinksOTLP.Close()
```
