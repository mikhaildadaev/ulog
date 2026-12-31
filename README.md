[![License](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://github.com/mikhaildadaev/ulog/blob/main/LICENSE.md)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mikhaildadaev/ulog)](https://github.com/mikhaildadaev/ulog)
[![Go Reference](https://pkg.go.dev/badge/github.com/mikhaildadaev/ulog/v3.svg)](https://pkg.go.dev/github.com/mikhaildadaev/ulog/v3)
[![CI](https://github.com/mikhaildadaev/ulog/actions/workflows/ci.yml/badge.svg)](https://github.com/mikhaildadaev/ulog/actions/workflows/ci.yml)
[![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-6E56CF)](https://deepwiki.com/mikhaildadaev/ulog)

# ULOG
Universal Logger Observability Gateway - a high-performance, zero-dependency platform for logs, metrics, and traces.  

## License

ULOG is dual-licensed, at your option:

- **Open Source**: [AGPL-3.0-only](https://spdx.org/licenses/AGPL-3.0-only.html) —
  free of charge, subject to the obligations of that license, including the
  requirement to release the source code of derivative works and of modified
  versions deployed as a network service. See the
  [LICENSE](https://github.com/mikhaildadaev/ulog/blob/main/LICENSE.md) file.
- **Commercial**: a separate license for proprietary and closed-source use,
  distribution as part of commercial products, professional support with SLA,
  and legal warranty and indemnification. The commercial license is granted
  only by a signed agreement. See
  [LICENSE-COMMERCIAL](https://github.com/mikhaildadaev/ulog/blob/main/LICENSE-COMMERCIAL.md)
  or contact the author.

## Go
```bash
go get github.com/mikhaildadaev/ulog/v3
```

> **Info**
>
> The latest stable version of ulog is v3.0.0

### Run Tests
```bash
go test ./...
go test -bench=. ./...
go test -cover ./...
go test -race ./...
```

### Key Features
- **Unified API** — One API for logs, metrics, and traces.
- **Context Extraction** — Automatic extraction of `environment`, `host_id`, `instance_id`, `version`, etc. from `context.Context`.
- **Colored output** — `Dark` and `Light` themes with auto-detection for TEXT format.
- **16 Field Types** — `Bool`, `Bools`, `Duration`, `Durations`, `Error`, `Errors`, `Float64`, `Floats64`, `Int`, `Ints`, `Int64`, `Ints64`, `String`, `Strings`, `Time`, `Times`.
- **SinkFile** — Non-blocking atomic rotation with `gzip`.
- **SinkHttp and SinkS3** — `Batching`, `Circuit Breaker`, `Deduplication`, `Retry`, `Sampling`.
- **TeeSink** — Fan-out: send the same record to multiple sinks (`SinkFile`, `SinkHttp`, `SinkS3`, ...) from a single `Telemetry`.
- **9 Integrations** — `Discord`, `Kafka`, `Loki`, `OTLP`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeCom`.
- **OpenTelemetry protocol** — protobuf-based, used by `Loki`, `Tempo` and `Prometheus`.

### Limits
- **Async buffer**: if full, the record falls back to a synchronous write (no drops, brief blocking of the caller)
- **Caller information**: only for `LevelDebug` and `LevelFatal` (performance optimization)
- **Time precision**: microseconds (6 digits) — sufficient for 99% of use cases, reduces allocations
- **Deduplication cache**: in-memory only, cleared periodically (no persistence across restarts)
- **Circuit Breaker**: resets on application restart (no persistent state)
- **File rotation**: checks size on each write; rotation triggered by first write exceeding limit
- **HTTP batching**: messages may be lost if application crashes before flush
- **Kafka sink**: uses REST Proxy API (not native Kafka protocol) — requires a Kafka REST Proxy, e.g. Confluent REST Proxy.
- **S3 sink**: uses SigV4 (AWS Signature Version 4) — compatible with S3-compatible storages (`AWS S3`, `MinIO`, `Cloudflare R2`, `Supabase`, `Yandex Object Storage`, `Backblaze B2`). Not compatible with non-S3 storages (Azure Blob, GCS JSON API). Path-style addressing by default.
- **Labels & cardinality**: across all sinks, indexable keys (Loki labels, Prometheus series labels, Tempo tags) are fixed at configuration time. Record fields are never promoted to indexable labels — query them via field filters (logQL), or send pre-aggregated values through the Prometheus sink instead. This keeps cardinality bounded.
- **Context extraction**: only works with values stored via `context.WithValue()`
- **Zero dependencies**: by design; no external libraries for features like Kafka native protocol

## Benchmarks
> **Info**
>
> The best way to compare libraries is to run benchmarks in **your own environment** with **your own workload**. Each project has unique requirements — latency, throughput, memory usage, and integration complexity — and no single test can cover them all.
>
> I recommend that you test `ulog` alongside other libraries and choose the tool that best suits your needs.

### Core Performance

#### Telemetry
These benchmarks measure the core `Telemetry`: the cost of formatting and extracting context by writing to `io.Discard`.

##### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Debug | 2.46M      | 407.3        | 292           | 1      |
| Sync  | Debug | 2.71M      | 368.8        | 291           | 1      |
| Async | Error | 3.56M      | 281.3        | 290           | 1      |
| Sync  | Error | 5.58M      | 179.1        | 291           | 1      |
| Async | Info  | 4.24M      | 235.8        | 290           | 1      |
| Sync  | Info  | 6.01M      | 166.5        | 291           | 1      |
| Async | Warn  | 4.12M      | 242.7        | 290           | 1      |
| Sync  | Warn  | 6.29M      | 159.0        | 291           | 1      |

##### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Debug | 485.7K     | 2,059        | 289           | 1      |
| Sync  | Debug | 603.5K     | 1,657        | 288           | 1      |
| Async | Error | 1.26M      | 796.2        | 289           | 1      |
| Sync  | Error | 1.93M      | 517.9        | 288           | 1      |
| Async | Info  | 1.26M      | 794.3        | 289           | 1      |
| Sync  | Info  | 1.92M      | 520.0        | 288           | 1      |
| Async | Warn  | 1.23M      | 811.2        | 289           | 1      |
| Sync  | Warn  | 1.91M      | 523.9        | 288           | 1      |

> **Note**
>
> All benchmarks write to `io.Discard` (equivalent to `/dev/null` on Unix or `NUL` on Windows). This measures only the logging overhead (field formatting, JSON encoding) without disk or network I/O. Real-world performance will depend on your output destination.
>
> Debug calls always include caller information (see Limits), so they are noticeably slower than Info/Warn/Error.
>
> Async mode adds queue overhead per call; its benefit is not lower per-call latency, but that a slow consumer (disk, network) never blocks the caller.
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

#### TelemetryLogger adapter
A bridge from the standard `log` package to `ulog`. Each call goes through a `log.Print`-compatible entry, is filtered by the configured level (`LevelError`), and is written to `io.Discard`.

##### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.01M      | 1,066        | 305           | 2      |
| Sync  | Error | 1.34M      | 747.0        | 304           | 2      |

##### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.12M      | 896.8        | 305           | 2      |
| Sync  | Error | 1.65M      | 606.5        | 304           | 2      |

> **Note**
>
> This is the lightest path: no context extraction and no field formatting — the message is a plain string, at a cost of one extra allocation for the message copy.
>
> Drop-in compatibility with the standard `log` package is the point of this adapter: it is meant for gradual migration of existing codebases, where switching a logger must not change call sites.
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkFile Performance
Benchmark data writes structured JSON logs to a **real file** with **atomic rotation** enabled.

#### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.71M      | 583.9        | 453           | 2      |
| Sync  | Error | 1.74M      | 575.3        | 450           | 2      |

#### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.33M      | 906.4        | 454           | 2      |
| Sync  | Error | 1.84M      | 653.1        | 448           | 2      |

> **Note**
>
> Writes structured JSON logs to a **real file**. Includes full overhead: field formatting, JSON encoding, file I/O, and rotation checks.
>
> Benchmarked at the Error level, which bypasses sampling and deduplication — other levels add a small constant cost (an atomic counter and a cache lookup).
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkHttp Performance
Benchmark data that measures the internal costs of `SinkHttp` using `httptest.Server` without network latency.

#### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 25.1K      | 42,212       | 8,147         | 84     |
| Sync  | Error | 28.8K      | 42,047       | 31,050        | 92     |

#### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 13.96K     | 71,637       | 8,593         | 85     |
| Sync  | Error | 12.02K     | 83,217       | 7,790         | 83     |

> **Note**
>
> Uses `httptest.Server` to simulate HTTP endpoint. Measures full overhead: JSON formatting, context extraction, HTTP request/response. In a real environment, the delay is mainly determined by network I/O (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`. *Multi* benchmarks use `b.RunParallel` to simulate real-world concurrent load. 
>
> The gap in memory between Sync MultiThread and Sync SingleThread is driven by TCP connection churn in `http.Transport` and per-connection buffers on the server side, not by `ulog` itself.
>
> Do not compare these numbers with the Core or SinkFile tables: those measure the cost of logging, this one measures the cost of the HTTP stack around it.
>
> The HTTP sink uses batching (`WithHttpBatch(100, 5s)` by default) — records are accumulated and sent in one POST. This is why `SinkHttp` is noticeably slower than `SinkS3`: its default batch is 10× smaller.
>
> Benchmarked at the Error level, which bypasses sampling and deduplication — other levels add a small constant cost (an atomic counter and a cache lookup).
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkS3 Performance
Benchmark data that measures the internal costs of `SinkS3` using `httptest.Server` without network latency.

#### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.98M      | 506.4        | 825           | 3      |
| Sync  | Error | 2.08M      | 481.4        | 643           | 2      |

#### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 909.1K     | 1,100        | 950           | 3      |
| Sync  | Error | 1.11M      | 902.7        | 762           | 2      |

> **Note**
>
> Uses `httptest.Server` to simulate S3 endpoint. Measures full overhead: JSON formatting, context extraction, SigV4 signing, HTTP PUT, batch flush. In a real environment, the delay is mainly determined by network I/O and S3 provider latency (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`.
>
> S3 sink uses batching (`WithS3Batch(1000, 5s)` by default) vs. 100 records per POST in the HTTP sink (`WithHttpBatch(100, 5s)`) — a 10× larger batch amortizes the per-record overhead.
>
> Benchmarked at the Error level, which bypasses sampling and deduplication — other levels add a small constant cost (an atomic counter and a cache lookup).
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

## Stats
> **Info**
>
> Ulog instruments itself: delivery, batching, circuit breaker, deduplication, sampling and async drops are counted internally and exposed in Prometheus text format via `StatsHandler` / `StatsRegistryHandler`.

### Self-monitoring model
- **Core** (`Telemetry`, `asyncWriter`) — counts async buffer drops (`ulog_async_dropped_total`).
- **SinkHttp** — delivery: sent/failed/retried, batching, circuit breaker, dedup, filtering, sampling.
- **SinkFile** — file writes: sent/failed, bytes written.
- **SinkS3** — delivery: sent/failed/retried, batching, circuit breaker, dedup, filtering, sampling, bytes written.

By default all layers share one internal `Stats` object — the aggregate view. For per-layer statistics, create separate `Stats` explicitly.

## Usage
```go
import (
	"errors"

	"github.com/mikhaildadaev/ulog/v3"
)

func main() {
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, ulog.DefaultWriterOut, 1000),
	)
	defer telemetry.Close()
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.String("service", "payments"),
		ulog.String("message", "server started"),
		ulog.Int("port", 8080),
	)
	telemetry.SetExtractor("environment", "host_id", "instance_id", "version")
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "payments"),
		ulog.String("message", "database error"),
		ulog.Error(errors.New("connection refused")),
	)
}
```

## Roadmap
- **Cloud** — Alibaba Cloud Log Service, AWS CloudWatch, Google Cloud Logging.