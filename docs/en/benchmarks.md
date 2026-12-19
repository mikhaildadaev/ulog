---
outline: deep
---

# Benchmarks
::: info **Info**
The best way to compare libraries is to run benchmarks in **your own environment** with **your own workload**. Each project has unique requirements — latency, throughput, memory usage, and integration complexity — and no single test can cover them all.

I recommend that you test `ulog` alongside other libraries and choose the tool that best suits your needs.
:::

## Core Performance
These benchmarks measure the **cost of formatting and extracting context** by writing to `io.Discard`.

### MultiThread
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

### SingleThread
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

::: tip **Note**
All benchmarks write to `io.Discard` (equivalent to `/dev/null` on Unix or `NUL` on Windows). This measures only the logging overhead (field formatting, JSON encoding) without disk or network I/O. Real-world performance will depend on your output destination.

Debug calls always include caller information (see Limits), so they are noticeably slower than Info/Warn/Error.

Async mode adds queue overhead per call; its benefit is not lower per-call latency, but that a slow consumer (disk, network) never blocks the caller.

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

## TelemetryLog(Error) Performance
These benchmarks measure the `TelemetryLog` adapter — the bridge from the standard `log` package to `ulog`. Each call goes through `log.Print`-compatible entry, is filtered by the configured level (`LevelError`), and is written to `io.Discard`.

### MultiThread
| Mode      | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-----------|------------|--------------|---------------|--------|
| Async     | 1.0M       | 1,066        | 417           | 3      |
| Sync      | 1.5M       | 782.7        | 304           | 2      |

### SingleThread
| Mode      | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-----------|------------|--------------|---------------|--------|
| Async     | 1.2M       | 931.4        | 417           | 3      |
| Sync      | 1.7M       | 668.6        | 304           | 2      |

::: tip **Note**
This is the lightest path in `ulog`: no context extraction and no field formatting — the message is a plain string. Compared to `Telemetry` (~1,800–2,200 B/op), `TelemetryLog` allocates 4–6 times less per call.

Drop-in compatibility with the standard `log` package is the point of this adapter: it is meant for gradual migration of existing codebases, where switching a logger must not change call sites.

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

## SinkFile Performance
Benchmark data writes structured JSON logs to a **real file** with **atomic rotation** enabled.

### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 1.4M       | 838.5        | 1,963         | 6      |
| Sync  | **AllSupportLevels** | 1.0M       | 1,073        | 1,805         | 5      |

### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 919.8K     | 1,324        | 1,963         | 6      |
| Sync  | **AllSupportLevels** | 1.0M       | 1,192        | 1,802         | 5      |

::: tip **Note**
Uses `WithExtractor("node_id", "trace_id")` to automatically extract from context. Writes structured JSON logs to a **real file** with **atomic rotation** enabled (`WithFileMaxSize(15)`). Includes full overhead: JSON formatting, context extraction, file I/O, and non-blocking rotation checks. 

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

## SinkHttp Performance
Benchmark data that measures the internal costs of the `ulog` HTTP receiver using `httptest.Server` without network latency.

### MultiThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 14.5K      | 70,053       | 8,956         | 82     |
| Sync  | **AllSupportLevels** | 19.3K      | 65,842       | 31,332        | 91     |

### SingleThread
| Mode  | Level                | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|----------------------|------------|--------------|---------------|--------|
| Async | **AllSupportLevels** | 14.5K      | 70,363       | 9,125         | 82     |
| Sync  | **AllSupportLevels** | 14.1K      | 83,339       | 9,009         | 85     |

::: tip **Note**
Uses `httptest.Server` to simulate HTTP endpoint. Measures full overhead: JSON formatting, context extraction, HTTP request/response. In a real environment, the delay is mainly determined by network I/O (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`. *Multi* benchmarks use `b.RunParallel` to simulate real-world concurrent load. 

The gap in memory between Sync MultiThread (~31,000 B/op) and Sync SingleThread (~9,000 B/op) is driven by TCP connection churn in `http.Transport` and per-connection buffers on the server side, not by `ulog` itself.

Do not compare these numbers with the Core or SinkFile tables: those measure the cost of logging, this one measures the cost of the HTTP stack around it.

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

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

::: tip **Note**
Uses `httptest.Server` to simulate S3 endpoint. Measures full overhead: JSON formatting, context extraction, SigV4 signing, HTTP PUT, batch flush. In a real environment, the delay is mainly determined by network I/O and S3 provider latency (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`.

S3 sink uses **batching** (`WithS3Batch(1000, 5s)` by default) — records are accumulated and sent in one PUT. This is why `SinkS3` is much faster than `SinkHttp` without batching.

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::