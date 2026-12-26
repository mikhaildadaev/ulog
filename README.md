[![License](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://github.com/mikhaildadaev/ulog/blob/main/LICENSE.md)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mikhaildadaev/ulog)](https://github.com/mikhaildadaev/ulog)
[![Go Reference](https://pkg.go.dev/badge/github.com/mikhaildadaev/ulog/v2.svg)](https://pkg.go.dev/github.com/mikhaildadaev/ulog/v2)
[![CI](https://github.com/mikhaildadaev/ulog/actions/workflows/ci.yml/badge.svg)](https://github.com/mikhaildadaev/ulog/actions/workflows/ci.yml)
[![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-6E56CF)](https://deepwiki.com/mikhaildadaev/ulog)

# ULOG
Universal Logger Observability Gateway - а high-performance, zero-dependency platform for logs, metrics, and traces.  

## License

ULOG is dual-licensed, at your option:

- **Open Source**: [AGPL-3.0-only](https://github.com/mikhaildadaev/ulog/blob/main/LICENSE.md) —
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
go get github.com/mikhaildadaev/ulog/v2
```

> **Info**
>
> The latest stable version of ulog is v2.2.0

### Run Tests 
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
- **SinkS3** — S3-compatible object storage (`AWS S3`, `MinIO`, `Cloudflare R2`, `Supabase`, `Yandex Object Storage`, `Backblaze B2`): `Batching`, `Circuit Breaker`, `Gzip`, `Retry`, `SigV4`.
- **TeeSink** — Fan-out: send the same record to multiple sinks (`SinkFile`, `SinkHttp`, `SinkS3`, ...) from a single `Telemetry`.
- **9 Integrations** — `Discord`, `Kafka`, `Loki`, `OTLP`, `Prometheus`, `Slack`, `Telegram`, `Tempo`, `WeCom`.
- **JSON** — human-readable, handy for debugging and piping to custom sinks.
- **OTLP (protobuf)** — `OpenTelemetry` protocol for Loki, Prometheus and Tempo.

### Limits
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
| Async | **DebugWithContext** | 951.6K     | 1,272        | 2,236         | 7      |
| Sync  | **DebugWithContext** | 1.3M       | 969.3        | 2,042         | 6      |
| Async | **ErrorWithContext** | 1.3M       | 910.4        | 1,957         | 6      |
| Sync  | **ErrorWithContext** | 1.7M       | 721.2        | 1,796         | 5      |
| Async | **InfoWithContext**  | 1.0M       | 1,087        | 1,957         | 6      |
| Sync  | **InfoWithContext**  | 1.5M       | 734.4        | 1,796         | 5      |
| Async | **WarnWithContext**  | 1.0M       | 1,016        | 1,957         | 6      |
| Sync  | **WarnWithContext**  | 1.6M       | 715.8        | 1,796         | 5      |

#### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **DebugWithContext** | 317.9K     | 3,407        | 2,228         | 7      |
| Sync  | **DebugWithContext** | 410.8K     | 2,923        | 2,035         | 6      |
| Async | **ErrorWithContext** | 1.0M       | 1,351        | 1,953         | 6      |
| Sync  | **ErrorWithContext** | 1.0M       | 1,129        | 1,793         | 5      |
| Async | **InfoWithContext**  | 1.0M       | 1,380        | 1,953         | 6      |
| Sync  | **InfoWithContext**  | 1.0M       | 1,190        | 1,793         | 5      |
| Async | **WarnWithContext**  | 1.0M       | 1,377        | 1,953         | 6      |
| Sync  | **WarnWithContext**  | 1.0M       | 1,204        | 1,793         | 5      |

> **Note**
>
> All benchmarks write to `io.Discard` (equivalent to `/dev/null` on Unix or `NUL` on Windows). This measures only the logging overhead (field formatting, JSON encoding) without disk or network I/O. Real-world performance will depend on your output destination.
>
> Debug calls always include caller information (see Limits), so they are noticeably slower than Info/Warn/Error.
>
> Async mode adds queue overhead per call; its benefit is not lower per-call latency, but that a slow consumer (disk, network) never blocks the caller.
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

## TelemetryLog(Error) Performance
These benchmarks measure the `TelemetryLog` adapter — the bridge from the standard `log` package to `ulog`. Each call goes through `log.Print`-compatible entry, is filtered by the configured level (`LevelError`), and is written to `io.Discard`.

#### MultiThread
| Mode      | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-----------|------------|--------------|---------------|--------|
| Async     | 1.0M       | 1,066        | 417           | 3      |
| Sync      | 1.5M       | 782.7        | 304           | 2      |

#### SingleThread
| Mode      | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-----------|------------|--------------|---------------|--------|
| Async     | 1.2M       | 931.4        | 417           | 3      |
| Sync      | 1.7M       | 668.6        | 304           | 2      |

> **Note**
>
> This is the lightest path in `ulog`: no context extraction and no field formatting — the message is a plain string. Compared to `Telemetry` (~1,800–2,200 B/op), `TelemetryLog` allocates 5–7 times less per call.
>
> Drop-in compatibility with the standard `log` package is the point of this adapter: it is meant for gradual migration of existing codebases, where switching a logger must not change call sites.
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkFile Performance
Benchmark data writes structured JSON logs to a **real file** with **atomic rotation** enabled.

#### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 1.4M       | 838.5        | 1,963         | 6      |
| Sync  | **AllSupportLevels** | 1.0M       | 1,073        | 1,805         | 5      |

#### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 919.8K     | 1,324        | 1,963         | 6      |
| Sync  | **AllSupportLevels** | 1.0M       | 1,192        | 1,802         | 5      |

> **Note**
>
> Writes structured JSON logs to a **real file**. Includes full overhead: field formatting, JSON encoding, file I/O, and rotation checks.
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkHttp Performance
Benchmark data that measures the internal costs of the `ulog` HTTP receiver using `httptest.Server` without network latency.

#### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 14.5K      | 70,053       | 8,956         | 82     |
| Sync  | **AllSupportLevels** | 19.3K      | 65,842       | 31,332        | 91     |

#### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 14.5K      | 70,363       | 9,125         | 82     |
| Sync  | **AllSupportLevels** | 14.1K      | 83,339       | 9,009         | 85     |

> **Note**
>
> Uses `httptest.Server` to simulate HTTP endpoint. Measures full overhead: JSON formatting, context extraction, HTTP request/response. In a real environment, the delay is mainly determined by network I/O (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`. *Multi* benchmarks use `b.RunParallel` to simulate real-world concurrent load. 
>
> The gap in memory between Sync MultiThread (~31,000 B/op) and Sync SingleThread (~9,000 B/op) is driven by TCP connection churn in `http.Transport` and per-connection buffers on the server side, not by `ulog` itself.
>
> Do not compare these numbers with the Core or SinkFile tables: those measure the cost of logging, this one measures the cost of the HTTP stack around it.
>
> *Benchmarked on Intel Core i9-9880H (2.30 GHz).*

### SinkS3 Performance
Benchmark data that measures the internal costs of `SinkS3` using `httptest.Server` without network latency.

#### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 1.1M       | 1,114        | 2,246         | 6      |
| Sync  | **AllSupportLevels** | 770.7K     | 1,525        | 2,550         | 8      |

#### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 668.2K     | 1,690        | 2,295         | 6      |
| Sync  | **AllSupportLevels** | 579.1K     | 2,090        | 2,574         | 8      |

> **Note**
>
> Uses `httptest.Server` to simulate S3 endpoint. Measures full overhead: JSON formatting, context extraction, SigV4 signing, HTTP PUT, batch flush. In a real environment, the delay is mainly determined by network I/O and S3 provider latency (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`.
>
> S3 sink uses **batching** (`WithS3Batch(1000, 5s)` by default) — records are accumulated and sent in one PUT. This is why `SinkS3` is much faster than `SinkHttp` without batching.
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
- **SinkS3** — delivery: sent/failed/retried, batching, circuit breaker, filtering, bytes written.

By default all layers share one internal `Stats` object — the aggregate view. For per-layer statistics, create separate `Stats` explicitly.

## Usage
```go
import (
	"context"
    "errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/mikhaildadaev/ulog/v2"
)

func usage() {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700")
	appUsage := ulog.NewStatsRegistry()
	http.Handle("/appUsage", ulog.StatsRegistryHandler(appUsage))
	coreStats := ulog.NewStats()
	fileStats := ulog.NewStats()
	httpStats := ulog.NewStats()
	s3Stats := ulog.NewStats()
	endPointFile := os.Getenv("PATH_ENDPOINT")
	if endPointFile == "" {
		endPointFile = "tmp/usage.log"
		if err := os.MkdirAll(filepath.Dir(endPointFile), 0o755); err != nil {
            log.Println("skip: cannot create directory:", err)
			return
		}
	}
	if err := os.Remove(endPointFile); err != nil && !os.IsNotExist(err) {
		log.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPointFile,
		ulog.WithFileStatsInstance(fileStats),
		ulog.WithFileStatsName(appUsage, "statsFile"),
	)
	if errFile != nil {
		log.Println("skip:", errFile)
		return
	}
	defer sinkFile.Close()
	endPointHttp := os.Getenv("HOST_ENDPOINT")
	if endPointHttp == "" {
		log.Println("skip: HOST_ENDPOINT is not set, HTTP sink disabled")
        return
	}
	sinkHttp, errHttp := ulog.NewSinkHttp(endPointHttp,
		ulog.WithHttpBatch(100, 5*time.Second),
		ulog.WithHttpStatsInstance(httpStats),
		ulog.WithHttpStatsName(appUsage, "statsHttp"),
	)
	if errHttp != nil {
		log.Println("skip:", errHttp)
		return
	}
	defer sinkHttp.Close()
	bucketS3 := os.Getenv("S3_SUPABASE_BUCKET")
	endPointS3 := os.Getenv("S3_SUPABASE_ENDPOINT")
	regionS3 := os.Getenv("S3_SUPABASE_REGION")
	accessKeyS3 := os.Getenv("S3_SUPABASE_ACCESSKEY")
	secretKeyS3 := os.Getenv("S3_SUPABASE_SECRETKEY")
	if endPointS3 == "" || bucketS3 == "" || accessKeyS3 == "" || secretKeyS3 == "" || regionS3 == "" {
        log.Println("skip: S3_SUPABASE_* variables are not set, S3 sink disabled")
		return
	}
	sinkS3, errS3 := ulog.NewSinkS3(endPointS3, regionS3, bucketS3, accessKeyS3, secretKeyS3,
		ulog.WithS3Batch(1000, 5*time.Second),
		ulog.WithS3StatsInstance(s3Stats),
		ulog.WithS3StatsName(appUsage, "statsS3"),
		ulog.WithS3Prefix("logs"),
	)
	if errS3 != nil {
		log.Println("skip:", errS3)
		return
	}
	defer sinkS3.Close()
	teeSink := ulog.NewTeeSink(sinkFile, sinkHttp, sinkS3)
	defer teeSink.Close()
	telemetryAsync := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, teeSink, 10000),
		ulog.WithStatsInstance(coreStats),
		ulog.WithStatsName(appUsage, "core"),
	)
	defer telemetryAsync.Close()
	telemetryAsync.Debug(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "debugging request"),
		ulog.String("path", "/api/user"),
	)
	telemetryAsync.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "server started"),
		ulog.Int("port", 8080),
	)
	telemetryAsync.Warn(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "high latency"),
		ulog.Duration("latency", 150*time.Millisecond),
	)
	telemetryAsync.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "database error"),
		ulog.Error(errors.New("connection refused")),
	)
	telemetrySync := ulog.NewTelemetry(
		ulog.WithExtractor("node_id", "trace_id"),
		ulog.WithFormat(ulog.FormatText),
		ulog.WithMode(ulog.ModeSync, teeSink),
		ulog.WithTheme(ulog.ThemeDark),
	)
	defer telemetrySync.Close()
	telemetrySync.DebugWithContext(ctx, ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "debugging request"),
		ulog.String("path", "/api/user"),
	)
	telemetrySync.InfoWithContext(ctx, ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "server started"),
		ulog.Int("port", 8080),
	)
	telemetrySync.WarnWithContext(ctx, ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "high latency"),
		ulog.Duration("latency", 150*time.Millisecond),
	)
	telemetrySync.ErrorWithContext(ctx, ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "app-usage"),
		ulog.String("service", "payments"),
		ulog.String("message", "database error"),
		ulog.Error(errors.New("connection refused")),
	)
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, os.Stdout),
	)
	defer telemetry.Close()
	telemetryLogger := ulog.NewTelemetryLogger(ulog.LevelError, telemetry)
	telemetryLogger.Println("error from standard logger")
	go func() {
		log.Println("listening on :8080 (appUsage)")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Printf("http server: %v", err)
		}
	}()
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
}
```

## Roadmap
- **Cloud** — Alibaba Cloud Log Service, AWS CloudWatch, Google Cloud Logging.