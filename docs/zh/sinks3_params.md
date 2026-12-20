---
outline: deep
---

# API / SinkS3 / 参数

::: info **关于**
本页涵盖了 `SinkS3` 的所有配置选项：批处理、断路器、去重、重试、采样等。
:::

## WithS3Batch
批量发送消息：最多 `size` 条消息或每 `flushInterval` 发送一次。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3BatchBytes
批量大小限制：当批量达到 `maxBytes` 时发送（在 `WithS3Batch` 的限制之外额外生效）。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3BatchMerger
使用自定义逻辑将一批数据合并为单个请求体。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3CircuitBreaker
在 `maxFailures` 次错误后断开电路，等待 `timeout` 后恢复。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledBatch
禁用消息批处理（立即发送）。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledCircuit
禁用断路器。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledKeepAlive
禁用 HTTP Keep-Alive 连接。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3FilterData
按数据类型过滤：`DataLog`、`DataMetric`、`DataTrace`。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3FilterLevel
按最低级别过滤：`LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Formatter
自定义格式化函数 `func(attributes, fields) ([]byte, error)`。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Gzip
上传前使用 gzip 压缩对象。启用后，对象键会添加 `.gz` 后缀，并且请求会附带 `Content-Encoding: gzip` 请求头发送。同时适用于批量上传和单条记录上传。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3PathStyle
使用 path-style 寻址（`endpoint/bucket`）而非 virtual-hosted（`bucket.endpoint`）。大多数兼容 S3 的存储（MinIO、兼容 S3 的 Yandex Object Storage 端点、自建部署）要求使用 path-style，而 virtual-hosted 是 AWS S3 的传统形式。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Prefix
对象键的前缀。首尾的斜杠会被裁剪，因此 `myapp` 和 `/myapp/` 生成相同的键。所有对象（无论是批量上传还是单条记录上传，带 `.gz` 后缀或不带后缀）都会放置在该前缀下，这使存储桶的结构可预测，并便于你按前缀划分生命周期规则（lifecycle rules）、存储桶策略或各服务的前缀。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Retry
重试失败的请求，最多 `maxRetries` 次，采用指数退避 `backoff`。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3SessionToken
临时凭证会话令牌（STS）。它作为 `X-Amz-Security-Token` 请求头添加到每个请求中，并包含在 AWS SigV4 的已签名请求头内，因此适用于需要完整三部分凭证的临时凭证场景（AWS STS、IRSA、MinIO STS）：access key、secret key 和 session token。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Stats
将自定义的 `Stats` 实例连接到 sink。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3StatsName
在 `StatsRegistry` 中注册名为 `name` 的接收器（sink）。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Timeout
HTTP 客户端超时：允许完成请求的总时间，包括读取响应体。
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```
