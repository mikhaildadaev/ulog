---
outline: deep
---

# API / SinkHTTP / Фабрики

::: info **Информация**
На этой странице описаны готовые к использованию фабрики для `Discord`, `Kafka`, `Loki`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeCom`. Каждая фабрика — это предварительно настроенный `SinkHttp` с правильным форматером, заголовками и фильтрами. Отдельно доступна фабрика NewSinkOTLP: она создаёт комплект из трёх sink’ов (`Logs`, `Metrics`, `Traces`) для отправки данных в OTLP JSON формате по протоколу OTLP/HTTP в совместимый бэкенд.
:::

## NewSinkDiscord
Отправляет логи ошибок в канал Discord через вебхук.
```go
webhookURL := os.Getenv("DISCORD_WEBHOOK")
if webhookURL == "" {
	return
}
sinkDiscord, errDiscord := ulog.NewSinkDiscord(webhookURL, "ULOG Test Bot", "", true)
if errDiscord != nil {
	return
}
defer sinkDiscord.Close()
telemetryLog := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkDiscord),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryLog.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-discord"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

## NewSinkKafka
Отправляет логи в Apache Kafka через REST Proxy для потоковой обработки.
```go
endPoint := os.Getenv("KAFKA_ENDPOINT")
instance := os.Getenv("KAFKA_INSTANCE")
token := os.Getenv("KAFKA_TOKEN")
topic := os.Getenv("KAFKA_TOPIC")
if endPoint == "" || instance == "" || token == "" || topic == ""  {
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
defer sinkKafka.Close()
telemetryLog := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkKafka),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryLog.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-kafka"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

## NewSinkLoki
Отправляет логи в Grafana Loki для хранения и запросов.
```go
endPoint := os.Getenv("LOKI_ENDPOINT")
instance := os.Getenv("LOKI_INSTANCE")
token := os.Getenv("LOKI_TOKEN")
if endPoint == "" || token == "" {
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
defer sinkLoki.Close()
telemetryLog := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkLoki),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryLog.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-loki"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

## NewSinkOTLP
Создаёт набор из трёх OTLP/HTTP (JSON) sink'ов — логи (Loki), метрики (Prometheus) и трейсы (Tempo) — из одного базового эндпоинта.
```go
endPoint := os.Getenv("OTLP_GRAFANA_ENDPOINT")
instance := os.Getenv("OTLP_GRAFANA_INSTANCE")
token := os.Getenv("OTLP_GRAFANA_TOKEN")
if endPoint == "" || token == "" {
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
defer sinkOTLP.Close()
telemetryLogs := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkOTLP.Logs),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryLogs.Close()
telemetryMetrics := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkOTLP.Metrics),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryMetrics.Close()
telemetryTraces := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkOTLP.Traces),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryTraces.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-otlp"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
telemetryMetrics.Error(ulog.DataMetric,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-otlp"),
	ulog.String("service", "payments"),
	ulog.String("name", "http_requests_total"),
	ulog.String("type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
telemetryTraces.Error(ulog.DataTrace,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-otlp"),
	ulog.String("service", "payments"),
	ulog.String("name", "test"),
	ulog.Kind(ulog.KindServer),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
	ulog.Duration("duration", 150*time.Millisecond),
	ulog.Time("start_time", time.Now().Add(-5*time.Second)),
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
Отправляет метрики в Prometheus в формате exposition.
```go
endPoint := os.Getenv("PROMETHEUS_ENDPOINT")
instance := os.Getenv("PROMETHEUS_INSTANCE")
token := os.Getenv("PROMETHEUS_TOKEN")
if endPoint == "" || token == "" {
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
	defer sinkPrometheus.Close()
	telemetryMetrics := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkPrometheus),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryMetrics.Close()
	telemetryMetrics.Error(ulog.DataMetric, fields...)
}
// Counter
sendMetric(
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-prometheus"),
	ulog.String("service", "payments"),
	ulog.String("name", "http_requests_total"),
	ulog.String("type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
// Gauge
sendMetric(
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-prometheus"),
	ulog.String("service", "payments"),
	ulog.String("name", "cpu_usage_ratio"),
	ulog.String("type", "gauge"),
	ulog.Float64("value", 0.75),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
// Histogram
sendMetric(
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-prometheus"),
	ulog.String("service", "payments"),
	ulog.String("name", "http_request_duration_seconds"),
	ulog.String("type", "histogram"),
	ulog.Int64("count", 150),
	ulog.Float64("sum", 12.5),
	ulog.Ints64("bucket_counts", []int64{10, 40, 70, 30, 0}),
	ulog.Floats64("explicit_bounds", []float64{0.1, 0.5, 1.0, 5.0}),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
```

## NewSinkSlack
Отправляет логи ошибок в канал Slack через вебхук.
```go
webhookURL := os.Getenv("SLACK_WEBHOOK")
if webhookURL == "" {
	return
}
sink, errSlack := ulog.NewSinkSlack(webhookURL, "ULOG Test Bot", "", "", "#alert")
if errSlack != nil {
	return
}
defer sink.Close()
telemetryLog := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sink),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryLog.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-slack"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

## NewSinkTelegram
Отправляет логи ошибок в чат Telegram через Bot API.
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
defer sinkTelegram.Close()
telemetryLog := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkTelegram),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryLog.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-telegram"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```

## NewSinkTempo
Отправляет трейсы в Grafana Tempo для распределённой трассировки.
```go
endPoint := os.Getenv("TEMPO_ENDPOINT")
instance := os.Getenv("TEMPO_INSTANCE")
token := os.Getenv("TEMPO_TOKEN")
if endPoint == "" || token == "" {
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
defer sinkTempo.Close()
telemetryTraces := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkTempo),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryTraces.Close()
telemetryTraces.Error(ulog.DataTrace,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-tempo"),
	ulog.String("service", "payments"),
	ulog.String("name", "test"),
	ulog.Kind(ulog.KindServer),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
	ulog.Duration("duration", 150*time.Millisecond),
	ulog.Time("start_time", time.Now().Add(-5*time.Second)),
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
Отправляет логи ошибок в WeCom через вебхук.
```go
webhookURL := os.Getenv("WECHAT_WEBHOOK")
if webhookURL == "" {
	return
}
sinkWeCom, errWeCom := ulog.NewSinkWeCom(webhookURL)
if errWeCom != nil {
	return
}
defer sinkWeCom.Close()
telemetryLog := ulog.NewTelemetry(
	ulog.WithMode(ulog.ModeSync, sinkWeCom),
	ulog.WithFormat(ulog.FormatJson),
)
defer telemetryLog.Close()
telemetryLog.Error(ulog.DataLog,
	ulog.String("environment", "production"),
	ulog.String("namespace", "exam-wecom"),
	ulog.String("service", "payments"),
	ulog.String("message", "test"),
	ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
	ulog.String("span_id", "EEE19B7E-C3C1-B100"),
	ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
)
```
