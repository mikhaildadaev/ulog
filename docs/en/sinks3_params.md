---
outline: deep
---

# API / SinkS3 / Params

::: info **Info**
This page covers all configuration options for `SinkS3`: batching, circuit breaker, deduplication, retry, sampling, and more.
:::

## WithS3Batch
Batch messages: send up to `size` messages or every `flushInterval`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3BatchBytes
Limit batch size: send when the batch reaches `maxBytes` (in addition to `WithS3Batch` limits).
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3BatchMerger
Merges a batch into a single request body using custom logic.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3CircuitBreaker
Open circuit after `maxFailures` errors, wait `timeout` before recovery.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledBatch
Disable message batching (send immediately).
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledCircuit
Disable Circuit Breaker.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3DisabledKeepAlive
Disable HTTP Keep-Alive connections.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3FilterData
Filter by data type: `DataLog`, `DataMetric`, `DataTrace`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3FilterLevel
Filter by minimum level: `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Formatter
Custom formatter function `func(attributes, fields) ([]byte, error)`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Gzip
Compress objects with gzip before upload. When enabled, the object key gets a `.gz` suffix and the request is sent with `Content-Encoding: gzip`. Applies to both batched and single-record uploads.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3PathStyle
Use path-style addressing (`endpoint/bucket`) instead of virtual-hosted (`bucket.endpoint`). Path-style is required for most S3-compatible storage (MinIO, Yandex Object Storage-compatible endpoints, on-prem), virtual-hosted is the classic AWS S3 form.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Prefix
Prefix for object keys. Slashes at the beginning and end are trimmed, so both `myapp` and `/myapp/` produce the same keys. All objects (batched and single-record, with or without the `.gz` suffix) are placed under this prefix, which makes bucket layout predictable and lets you scope lifecycle rules, bucket policies or per-service prefixes.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Retry
Retry failed requests up to `maxRetries` times with exponential `backoff`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3SessionToken
Temporary credentials session token (STS). Added to every request as the `X-Amz-Security-Token` header and included in the AWS SigV4 signed headers, so it works with temporary credentials (AWS STS, IRSA, MinIO STS) that require all three parts: access key, secret key and session token.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Stats
Attaches a custom `Stats` instance to the sink.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3StatsName
Registers the sink in the `StatsRegistry` under the given `name`.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```

## WithS3Timeout
HTTP client timeout: the total time allowed to complete the request, including reading the response body.
```go

```
**Result:**
```json
{"level":"error","type":"log","message":"payment failed","service":"billing"}
```
