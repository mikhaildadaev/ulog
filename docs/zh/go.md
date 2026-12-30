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
- **统一 API** — 日志、指标和追踪的单一 API。
- **上下文提取** — 从 `context.Context` 自动提取 `environment`、`host_id`、`instance_id`、`service`、`version`、`trace_id` 等。
- **彩色输出** — `Dark` 和 `Light` 主题，TEXT 格式支持自动检测。
- **16 种字段类型** — `Bool`、`Bools`、`Duration`、`Durations`、`Error`、`Errors`、`Float64`、`Floats64`、`Int`、`Ints`、`Int64`、`Ints64`、`String`、`Strings`、`Time`、`Times`。
- **文件写入** — 非阻塞原子轮转，支持 `gzip` 压缩。
- **网络写入** — `Batching`、`Circuit Breaker`、`Deduplication`、`Retry`、`Sampling`。
- **S3 sink**：S3兼容的对象存储（`AWS`、`MinIO`、`Cloudflare R2`、`Supabase`、`Yandex`、`B2`）。: `Batching`、`Circuit Breaker`、`Deduplication`、`Gzip`、`Retry`、`Sampling`、`SigV4`.
- **9 种集成** — `Discord`、`Kafka`、`Loki`、`OTLP`, `Prometheus`、`Slack`、`Telegram`、`Tempo`、`WeCom`。
- **JSON** — 人类可读的格式，便于调试和接入自定义接收端。
- **OTLP (protobuf)** — 用于 Loki、Prometheus 和 Tempo 的 `OpenTelemetry` 协议。

## Limits
- **异步缓冲区**：如果缓冲区已满，记录将转为同步写入（不会丢失，仅短暂阻塞调用方）
- **调用者信息**：仅 `LevelDebug` 级别可用（性能优化）
- **时间精度**：微秒（6 位数字）—— 满足 99% 的使用场景，减少内存分配
- **去重缓存**：仅存储在内存中，定期清理（重启后不持久化）
- **断路器**：应用重启后重置（无持久化状态）
- **文件轮转**：每次写入时检查大小；首次超过限制时触发轮转
- **HTTP 批处理**：应用在刷新前崩溃可能导致消息丢失
- **Kafka 接收器**：使用 REST Proxy API（非原生 Kafka 协议）—— 需要 Confluent REST Proxy
- **S3 sink**：使用 SigV4（AWS Signature Version 4）——兼容 S3 兼容存储（AWS、MinIO、R2、Supabase、Yandex、B2）。不兼容非 S3 存储（Azure Blob、GCS JSON API）。默认使用 path-style 寻址。
- **标签与基数**：在所有 sink 中，可索引的键（Loki 标签、Prometheus 序列标签、Tempo 标签）均在配置阶段固定。记录字段永远不会提升为可索引标签——请通过字段过滤器（logQL）查询，或通过 Prometheus sink 发送预聚合后的值。这将基数控制在合理范围内。
- **上下文提取**：仅适用于通过 `context.WithValue()` 存储的值
- **零依赖**：有意为之；像原生 Kafka 协议等功能不使用外部库
