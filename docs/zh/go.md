---
outline: deep
---

# Go
```bash
go get github.com/mikhaildadaev/ulog/v3
```

::: info **关于**
`ulog` 的最新稳定版本是 **v3.0.0**
:::

## Run Tests
```bash
go test ./...
go test -bench=. ./...
go test -cover ./...
go test -race ./...
```

## Key Features
- **统一 API** — 日志、指标与追踪共用一个 API。
- **上下文提取** — 自动从 `context.Context` 中提取 `environment`、`host_id`、`instance_id`、`version` 等字段。
- **彩色输出** — 深色与浅色主题，TEXT 格式支持自动检测。
- **16 种字段类型** — `Bool`、`Bools`、`Duration`、`Durations`、`Error`、`Errors`、`Float64`、`Floats64`、`Int`、`Ints`、`Int64`、`Ints64`、`String`、`Strings`、`Time`、`Times`。
- **SinkFile** — 非阻塞原子轮转，支持 `gzip`。
- **SinkHttp 与 SinkS3** — 批处理、熔断器、去重、重试、采样。
- **TeeSink** — 扇出：将同一条记录从单个 `Telemetry` 发送到多个 sink（`SinkFile`、`SinkHttp`、`SinkS3` 等）。
- **9 种集成** — `Discord`、`Kafka`、`Loki`、`OTLP`、`Prometheus`、`Slack`、`Telegram`、`Tempo`、`WeCom`。
- **OpenTelemetry 协议** — 基于 protobuf，被 `Loki`、`Tempo` 和 `Prometheus` 使用。

## Limits
- **异步缓冲区**：如果已满，记录会回退到同步写入（不丢数据，调用方会被短暂阻塞）
- **调用方信息**：仅用于 `LevelDebug` 和 `LevelFatal`（性能优化）
- **时间精度**：微秒（6 位）— 足以满足 99% 的使用场景，并减少内存分配
- **去重缓存**：仅存在于内存中，会定期清空（重启后不保留）
- **熔断器**：应用重启时重置（不持久化状态）
- **文件轮转**：每次写入时检查大小；当首次写入超过限制时触发轮转
- **HTTP 批处理**：如果应用在刷盘前崩溃，消息可能丢失
- **Kafka sink**：使用 REST Proxy API（非 Kafka 原生协议）— 需要 Kafka REST Proxy，例如 Confluent REST Proxy。
- **S3 sink**：使用 SigV4（AWS Signature Version 4）— 兼容 S3 兼容存储（`AWS S3`、`MinIO`、`Cloudflare R2`、`Supabase`、`Yandex Object Storage`、`Backblaze B2`）。不兼容非 S3 存储（`Azure Blob`、`GCS JSON API`）。默认使用 path-style 寻址。
- **标签与基数**：在所有 sink 中，可索引键（Loki 标签、Prometheus 序列标签、Tempo 标签）在配置阶段固定。记录字段永远不会被提升为可索引标签 — 请通过字段过滤器（logQL）查询，或通过 Prometheus sink 发送预聚合值。这样可以将基数控制在合理范围内。
- **上下文提取**：仅适用于通过 `context.WithValue()` 存储的值
- **零依赖**：有意为之；诸如原生 Kafka 协议之类的功能不使用外部库
