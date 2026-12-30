---
outline: deep
---

# Go
```bash
go get github.com/mikhaildadaev/ulog/v3
```

::: info **Info**
The latest stable version of `ulog` is **v3.0.0**
:::

## Run Tests
```bash
go test ./...
go test -bench=. ./...
go test -cover ./...
go test -race ./...
```

## Key Features
- **Unified API** — One API for logs, metrics, and traces.
- **Context Extraction** — Automatic extraction `environment`, `host_id`, `instance_id`, `service`, `version`, `trace_id`, etc. from `context.Context`.
- **Colored output** – `Dark` and `Light` themes with auto-detection for TEXT format.
- **16 Field Types** — `Bool`, `Bools`, `Duration`, `Durations`, `Error`, `Errors`, `Float64`, `Floats64`, `Int`, `Ints`, `Int64`, `Ints64`, `String`, `Strings`, `Time`, `Times`.
- **SinkFile** — Non-blocking atomic rotation with `gzip`.
- **SinkHttp** — `Batching`, `Circuit Breaker`, `Deduplication`, `Retry`, `Sampling`.
- **SinkS3** — S3-compatible object storage (`AWS S3`, `MinIO`, `Cloudflare R2`, `Supabase`, `Yandex Object Storage`, `Backblaze B2`): `Batching`, `Circuit Breaker`, `Deduplication`, `Gzip`, `Retry`, `Sampling`, `SigV4`.
- **TeeSink** — Fan-out: send the same record to multiple sinks (`SinkFile`, `SinkHttp`, `SinkS3`, ...) from a single `Telemetry`.
- **9 Integrations** — `Discord`, `Kafka`, `Loki`, `OTLP`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeCom`.
- **JSON** — human-readable, handy for debugging and piping to custom sinks.
- **OTLP (protobuf)** — `OpenTelemetry` protocol for Loki, Prometheus and Tempo.

## Limits
- **Async buffer**: if full, the record falls back to a synchronous write (no drops, brief blocking of the caller)
- **Caller information**: only for `LevelDebug` (performance optimization)
- **Time precision**: microseconds (6 digits) — sufficient for 99% of use cases, reduces allocations
- **Deduplication cache**: in-memory only, cleared periodically (no persistence across restarts)
- **Circuit Breaker**: resets on application restart (no persistent state)
- **File rotation**: checks size on each write; rotation triggered by first write exceeding limit
- **HTTP batching**: messages may be lost if application crashes before flush
- **Kafka sink**: uses REST Proxy API (not native Kafka protocol) — requires Confluent REST Proxy
- **S3 sink**: uses SigV4 (AWS Signature Version 4) — compatible with S3-compatible storages (AWS, MinIO, R2, Supabase, Yandex, B2). Not compatible with non-S3 storages (Azure Blob, GCS JSON API). Path-style addressing by default.
- **Labels & cardinality**: across all sinks, indexable keys (Loki labels, Prometheus series labels, Tempo tags) are fixed at configuration time. Record fields are never promoted to indexable labels — query them via field filters (logQL), or send pre-aggregated values through the Prometheus sink instead. This keeps cardinality bounded.
- **Context extraction**: only works with values stored via `context.WithValue()`
- **Zero dependencies**: by design; no external libraries for features like Kafka native protocol
