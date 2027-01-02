---
outline: deep
---

# API / Core / Factories

::: info **Info**
This page documents ready-to-use factories for `Discord`, `Kafka`, `Loki`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeCom`. Each factory is a pre-configured `SinkHttp` with the right formatter, headers, and filters. A separate factory `NewSinkOTLP` is available: it creates a set of three sinks (`Logs`, `Metrics`, `Traces`) to send data in OTLP format over the OTLP/HTTP protocol to a compatible backend.
:::

## NewSinkDiscord
Sends error logs to a Discord channel via webhook.
```go
webhookURL := os.Getenv("DISCORD_WEBHOOK")
if webhookURL == "" {
	return
}
sinkDiscord, errDiscord := ulog.NewSinkDiscord(webhookURL, "ULOG Test Bot", "", true)
if errDiscord != nil {
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sinkDiscord),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-discord"),
	ulog.String("message", "test"),
)
```

## NewSinkKafka
Sends logs to Apache Kafka via REST Proxy for stream processing.
```go
endPoint := os.Getenv("KAFKA_ENDPOINT")
instance := os.Getenv("KAFKA_INSTANCE")
token := os.Getenv("KAFKA_TOKEN")
topic := os.Getenv("KAFKA_TOPIC")
if endPoint == "" || instance == "" || token == "" || topic == "" {
	return
}
authorization := ulog.Base64Auth(instance, token)
sinkKafka, errKafka := ulog.NewSinkKafka(endPoint, topic,
	ulog.WithHttpHeader("Authorization", authorization),
	ulog.WithHttpDisabledBatch(),
)
if errKafka != nil {
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sinkKafka),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-kafka"),
	ulog.String("message", "test"),
)
```

## NewSinkLoki
Sends logs to Grafana Loki for storage and querying.
```go
endPoint := os.Getenv("LOKI_ENDPOINT")
instance := os.Getenv("LOKI_INSTANCE")
token := os.Getenv("LOKI_TOKEN")
if endPoint == "" || instance == "" || token == "" {
	return
}
authorization := ulog.Base64Auth(instance, token)
sinkLoki, errLoki := ulog.NewSinkLoki(endPoint,
	ulog.WithHttpHeader("Authorization", authorization),
	ulog.WithHttpDisabledBatch(),
)
if errLoki != nil {
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sinkLoki),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-loki"),
	ulog.String("message", "test"),
)
```

## NewSinkOTLP
Creates a set of three OTLP/HTTP (JSON) sinks — logs (Loki), metrics (Prometheus), and traces (Tempo) — from a single base endpoint.
```go
endPoint := os.Getenv("OTLP_GRAFANA_ENDPOINT")
instance := os.Getenv("OTLP_GRAFANA_INSTANCE")
token := os.Getenv("OTLP_GRAFANA_TOKEN")
if endPoint == "" || instance == "" || token == "" {
	return
}
authorization := ulog.Base64Auth(instance, token)
sinkOTLP, errOTLP := ulog.NewSinkOTLP(endPoint,
	ulog.WithHttpHeader("Authorization", authorization),
	ulog.WithHttpDisabledBatch(),
)
if errOTLP != nil {
	return
}
teeSink := ulog.NewTeeSink(sinkOTLP)
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
	ulog.WithMode(ulog.ModeSync, teeSink),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-otlp"),
	ulog.String("message", "test"),
)
telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-otlp"),
	ulog.String("name", "http_requests_total"),
	ulog.String("metric_type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
telemetry.Error(ulog.DefaultExamContext, ulog.DataTrace,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-otlp"),
	ulog.String("name", "test"),
	ulog.Kind(ulog.KindServer),
	ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
	ulog.Duration("duration", 150*time.Millisecond),
	ulog.Time("start_time", time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))),
	ulog.String("status", "OK"),
	ulog.String("status_message", "everything is fine"),
	ulog.Strings("links", []string{
		"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
	}),
	ulog.String("http.method", "GET"),
	ulog.String("http.url", "/api/users"),
	ulog.Int("http.status_code", 200),
)
```

## NewSinkPrometheus
Sends metrics to Prometheus in exposition format.
```go
endPoint := os.Getenv("PROMETHEUS_ENDPOINT")
instance := os.Getenv("PROMETHEUS_INSTANCE")
token := os.Getenv("PROMETHEUS_TOKEN")
if endPoint == "" || instance == "" || token == "" {
	return
}
authorization := ulog.Base64Auth(instance, token)
sendMetric := func(fields ...ulog.Field) {
	sinkPrometheus, err := ulog.NewSinkPrometheus(endPoint,
		ulog.WithHttpHeader("Authorization", authorization),
		ulog.WithHttpDisabledBatch(),
	)
	if err != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkPrometheus),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric, fields...)
}
sendMetric(
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-prometheus"),
	ulog.String("name", "http_requests_total"),
	ulog.String("metric_type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
sendMetric(
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-prometheus"),
	ulog.String("name", "cpu_usage_ratio"),
	ulog.String("metric_type", "gauge"),
	ulog.Float64("value", 0.75),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
sendMetric(
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-prometheus"),
	ulog.String("name", "http_request_duration_seconds"),
	ulog.String("metric_type", "histogram"),
	ulog.Int64("count", 150),
	ulog.Float64("sum", 12.5),
	ulog.Ints64("bucket_counts", []int64{10, 40, 70, 30, 0}),
	ulog.Floats64("explicit_bounds", []float64{0.1, 0.5, 1.0, 5.0}),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
```

## NewSinkSlack
Sends error logs to a Slack channel via webhook.
```go
webhookURL := os.Getenv("SLACK_WEBHOOK")
if webhookURL == "" {
	return
}
sink, errSlack := ulog.NewSinkSlack(webhookURL, "ULOG Test Bot", "", "", "#alert")
if errSlack != nil {
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sink),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-slack"),
	ulog.String("message", "test"),
)
```

## NewSinkTelegram
Sends error logs to a Telegram chat via bot API.
```go
webhookURL := os.Getenv("TELEGRAM_WEBHOOK")
chatID := os.Getenv("TELEGRAM_CHATID")
if webhookURL == "" || chatID == "" {
	return
}
sinkTelegram, errTelegram := ulog.NewSinkTelegram(webhookURL, chatID)
if errTelegram != nil {
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sinkTelegram),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-telegram"),
	ulog.String("message", "test"),
)
```

## NewSinkTempo
Sends traces to Grafana Tempo for distributed tracing.
```go
endPoint := os.Getenv("TEMPO_ENDPOINT")
instance := os.Getenv("TEMPO_INSTANCE")
token := os.Getenv("TEMPO_TOKEN")
if endPoint == "" || instance == "" || token == "" {
	return
}
authorization := ulog.Base64Auth(instance, token)
sinkTempo, errTempo := ulog.NewSinkTempo(endPoint,
	ulog.WithHttpHeader("Authorization", authorization),
	ulog.WithHttpDisabledBatch(),
)
if errTempo != nil {
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sinkTempo),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataTrace,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-tempo"),
	ulog.String("name", "test"),
	ulog.Kind(ulog.KindServer),
	ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
	ulog.Duration("duration", 150*time.Millisecond),
	ulog.Time("start_time", time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))),
	ulog.String("status", "OK"),
	ulog.String("status_message", "everything is fine"),
	ulog.Strings("links", []string{
		"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
	}),
	ulog.String("http.method", "GET"),
	ulog.String("http.url", "/api/users"),
	ulog.Int("http.status_code", 200),
)
```

## NewSinkWeCom
Sends error logs to WeCom via webhook.
```go
webhookURL := os.Getenv("WECOM_WEBHOOK")
if webhookURL == "" {
	return
}
sinkWeCom, errWeCom := ulog.NewSinkWeCom(webhookURL)
if errWeCom != nil {
	return
}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
	ulog.WithMode(ulog.ModeSync, sinkWeCom),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetry.Close()
telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
	ulog.String("service", "exam-service"),
	ulog.String("namespace", "exam-wecom"),
	ulog.String("message", "test"),
)
```
