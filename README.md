[![License](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://github.com/mikhaildadaev/ulog/blob/main/LICENSE.md)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mikhaildadaev/ulog)](https://github.com/mikhaildadaev/ulog)
[![Go Reference](https://pkg.go.dev/badge/github.com/mikhaildadaev/ulog.svg)](https://pkg.go.dev/github.com/mikhaildadaev/ulog)
[![CI](https://github.com/mikhaildadaev/ulog/actions/workflows/ci.yml/badge.svg)](https://github.com/mikhaildadaev/ulog/actions/workflows/ci.yml)
[![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-6E56CF)](https://deepwiki.com/mikhaildadaev/ulog)

# ULOG

A high-performance, zero-dependency platform for logs, metrics, and traces.  

## Go
```bash
go get github.com/mikhaildadaev/ulog/v2
```

> **Info**
>
> The latest stable version of ulog is v2.26.12.

### Run Test 
```bash
go test ./...
go test -bench=. ./...
go test -cover ./...
go test -race ./...
```

### Key Features
- **Unified API** — One API for logs, metrics, and traces.
- **Context Extraction** — Automatic extraction `node_id`, `trace_id`, etc. from `context.Context`.
- **Colored output** – `Dark` and `Light` themes with auto-detection for TEXT format.
- **16 Field Types** — `Bool`, `Bools`, `Duration`, `Durations`, `Error`, `Errors`, `Float64`, `Floats64`, `Int`, `Ints`, `Int64`, `Ints64`, `String`, `Strings`, `Time`, `Times`.
- **SinkFile** — Non-blocking atomic rotation with `gzip`.
- **SinkHttp** — `Batching`, `Circuit Breaker`, `Deduplication`, `Retry`, `Sampling`.
- **8 Integrations** — `Discord`, `Kafka`, `Loki`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeChat`.
- **OTLP/HTTP (JSON)** — `OpenTelemetry` data models for Loki, Prometheus and Tempo.

### Limits
- **Async buffer**: if full, log is written synchronously (no blocking)
- **Caller information**: only for `LevelDebug` (performance optimization)
- **Time precision**: microseconds (6 digits) — sufficient for 99% of use cases, reduces allocations
- **Deduplication cache**: in-memory only, cleared periodically (no persistence across restarts)
- **Circuit Breaker**: resets on application restart (no persistent state)
- **File rotation**: checks size on each write; rotation triggered by first write exceeding limit
- **HTTP batching**: messages may be lost if application crashes before flush
- **Kafka sink**: uses REST Proxy API (not native Kafka protocol) — requires Confluent REST Proxy
- **Loki sink**: uses HTTP API (`/loki/api/v1/push`) — labels must be pre-configured
- **Context extraction**: only works with values stored via `context.WithValue()`
- **Zero dependencies**: by design; no external libraries for features like Kafka native protocol

## Benchmarks
> **Info**
>
> The best way to compare libraries is to run benchmarks in **your own environment** with **your own workload**. Each project has unique requirements — latency, throughput, memory usage, and integration complexity — and no single test can cover them all.
>
> I recommend that you test `ulog` alongside other libraries and choose the tool that best suits your needs.

### Core Performance
These benchmarks measure the cost of formatting and extracting context by writing to `io.Discard`.

#### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **DebugWithContext** | 5.8M       | 180.7        |  536          | 3      |
| Async | **ErrorWithContext** | 2.0M       | 578.3        | 1922          | 6      |
| Async | **InfoWithContext**  | 2.3M       | 555.9        | 1922          | 6      |
| Async | **WarnWithContext**  | 2.4M       | 470.7        | 1922          | 6      |
| Sync  | **DebugWithContext** | 6.3M       | 203.3        |  536          | 3      |
| Sync  | **ErrorWithContext** | 3.2M       | 372.1        | 1794          | 5      |
| Sync  | **InfoWithContext**  | 3.7M       | 326.7        | 1794          | 5      |
| Sync  | **WarnWithContext**  | 4.0M       | 299.9        | 1794          | 5      |

#### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **DebugWithContext** | 2.1M       |  567.1       |  536          | 3      |
| Async | **ErrorWithContext** | 1.0M       | 1045.0       | 1922          | 6      |
| Async | **InfoWithContext**  | 1.0M       | 1006.0       | 1922          | 6      |
| Async | **WarnWithContext**  | 1.2M       |  953.6       | 1922          | 6      |
| Sync  | **DebugWithContext** | 2.1M       |  562.6       |  536          | 3      |
| Sync  | **ErrorWithContext** | 1.4M       |  875.1       | 1794          | 5      |
| Sync  | **InfoWithContext**  | 1.5M       |  810.0       | 1794          | 5      |
| Sync  | **WarnWithContext**  | 1.5M       |  790.5       | 1794          | 5      |

> **Note**
>
> Uses `WithExtractor("node_id", "trace_id")` to automatically extract from context. All tests write to `io.Discard` (equivalent to `/dev/null` on Unix or `NUL` on Windows). This measures only the logging overhead (field formatting, JSON encoding, context extraction) without disk or network I/O. Real-world performance will depend on your output destination (file, network, etc.).
>
>*Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkFile Performance
Benchmark data writes structured JSON logs to a **real file** with **atomic rotation** enabled.

#### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** |     212.2K |        7,784 |          1963 |      6 |
| Sync  | **AllSupportLevels** |     140.6K |        8,360 |          1800 |      5 |

#### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** |     244.5K |        6,471 |          1965 |      6 |
| Sync  | **AllSupportLevels** |     200.8K |        6,390 |          1802 |      5 |

> **Note**
>
>Uses `WithExtractor("node_id", "trace_id")` to automatically extract from context. Writes structured JSON logs to a **real file** with **atomic rotation** enabled (`WithFileMaxSize(15)`). Includes full overhead: JSON formatting, context extraction, file I/O, and non-blocking rotation checks.
>
>*Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkHttp Performance
Benchmark data that measures the internal costs of the `ulog` HTTP receiver using `httptest.Server` without network latency.

#### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** |      18.1K |       55,427 |         8,828 |     82 |
| Sync  | **AllSupportLevels** |      19.5K |       64,989 |        31,419 |     91 |

#### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** |      13.1K |       76,392 |         9,179 |     82 |
| Sync  | **AllSupportLevels** |      14.4K |       81,589 |         8,940 |     85 |

> **Note**
>
> Uses `httptest.Server` to simulate HTTP endpoint. Measures full overhead: JSON formatting, context extraction, HTTP request/response. In a real environment, the delay is mainly determined by network I/O (usually 10-100 times higher). These numbers only reflect the internal costs of `ulog`. *Multi* benchmarks use `b.RunParallel` to simulate real-world concurrent load.
>
>*Benchmarked on Intel Core i9-9880H (2.30 GHz).*

## Usage
```go
import (
    "fmt"
    "log"
    "github.com/mikhaildadaev/ulog"
)
func main() {
    ctx := context.Background()
    ctx = context.WithValue(ctx, "node_id", "123-abc")
    ctx = context.WithValue(ctx, "trace_id", "abc-123")
    telemetryAsync := ulog.NewTelemetry(
        ulog.WithFormat(ulog.FormatJson),
        ulog.WithMode(ulog.ModeAsync, os.Stdout, 10000),
    )
    defer telemetryAsync.Close()
    telemetryAsync.Debug(DataLog, "debugging request", ulog.String("path", "/api/user"))
    telemetryAsync.DebugWithContext(ctx, DataLog, "debugging request", ulog.String("path", "/api/user"))
    telemetryAsync.Info(DataLog, "server started", ulog.Int("port", 8080))
    telemetryAsync.InfoWithContext(ctx, DataLog, "server started", ulog.Int("port", 8080))
    telemetryAsync.Warn(DataLog, "high latency", ulog.Duration("latency", 150*time.Millisecond))
    telemetryAsync.WarnWithContext(ctx, DataLog, "high latency", ulog.Duration("latency", 150*time.Millisecond))
    telemetryAsync.Error(DataLog, "database error", ulog.Error(nil))
    telemetryAsync.ErrorWithContext(ctx, DataLog, "database error", ulog.Error(nil))
    telemetrySync := ulog.NewTelemetry(
        ulog.WithFormat(ulog.FormatText),
        ulog.WithMode(ulog.ModeSync, os.Stdout),
        ulog.WithTheme(ulog.ThemeDark),
    )
    defer telemetrySync.Close()
    telemetrySync.Debug(DataLog, "debugging request", ulog.String("path", "/api/user"))
    telemetrySync.DebugWithContext(ctx, DataLog, "debugging request", ulog.String("path", "/api/user"))
    telemetrySync.Info(DataLog, "server started", ulog.Int("port", 8080))
    telemetrySync.InfoWithContext(ctx, DataLog, "server started", ulog.Int("port", 8080))
    telemetrySync.Warn(DataLog, "high latency", ulog.Duration("latency", 150*time.Millisecond))
    telemetrySync.WarnWithContext(ctx, DataLog, "high latency", ulog.Duration("latency", 150*time.Millisecond))
    telemetrySync.Error(DataLog, "database error", ulog.Error(nil))
    telemetrySync.ErrorWithContext(ctx, DataLog, "database error", ulog.Error(nil))
    telemetry := ulog.NewTelemetry(
        ulog.WithFormat(ulog.FormatJson),
        ulog.WithMode(ulog.ModeSync, os.Stdout),
    )
    defer telemetry.Close()
    telemetryLog := ulog.NewTelemetryLog(ulog.LevelError, telemetry)
    telemetryLog.Print("error from standard logger")
}
```

## Roadmap
- **Cloud** — Alibaba Cloud Log Service, AWS CloudWatch, Google Cloud Logging.
- **Enterprise** — S3 for long-term log archival with automatic compression.