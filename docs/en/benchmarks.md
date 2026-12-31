---
outline: deep
---

# Benchmarks
::: info **Info**
The best way to compare libraries is to run benchmarks in **your own environment** with **your own workload**. Each project has unique requirements — latency, throughput, memory usage, and integration complexity — and no single test can cover them all.

I recommend that you test `ulog` alongside other libraries and choose the tool that best suits your needs.
:::

## Core Performance

### Telemetry
These benchmarks measure the core `Telemetry`: the cost of formatting and extracting context by writing to `io.Discard`.

#### MultiThread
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

#### SingleThread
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

::: tip **Note**
All benchmarks write to `io.Discard` (equivalent to `/dev/null` on Unix or `NUL` on Windows). This measures only the logging overhead (field formatting, JSON encoding) without disk or network I/O. Real-world performance will depend on your output destination.

Debug calls always include caller information (see Limits), so they are noticeably slower than Info/Warn/Error.

Async mode adds queue overhead per call; its benefit is not lower per-call latency, but that a slow consumer (disk, network) never blocks the caller.

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

### TelemetryLogger adapter
A bridge from the standard `log` package to `ulog`. Each call goes through a `log.Print`-compatible entry, is filtered by the configured level (`LevelError`), and is written to `io.Discard`.

#### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.01M      | 1,066        | 305           | 2      |
| Sync  | Error | 1.34M      | 747.0        | 304           | 2      |

#### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.12M      | 896.8        | 305           | 2      |
| Sync  | Error | 1.65M      | 606.5        | 304           | 2      |

::: tip **Note**
This is the lightest path: no context extraction and no field formatting — the message is a plain string, at a cost of one extra allocation for the message copy.

Drop-in compatibility with the standard `log` package is the point of this adapter: it is meant for gradual migration of existing codebases, where switching a logger must not change call sites.

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

## SinkFile Performance
Benchmark data writes structured JSON logs to a **real file** with **atomic rotation** enabled.

### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.71M      | 583.9        | 453           | 2      |
| Sync  | Error | 1.74M      | 575.3        | 450           | 2      |

### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.33M      | 906.4        | 454           | 2      |
| Sync  | Error | 1.84M      | 653.1        | 448           | 2      |

::: tip **Note**
Writes structured JSON logs to a **real file**. Includes full overhead: field formatting, JSON encoding, file I/O, and rotation checks.

Benchmarked at the Error level, which bypasses sampling and deduplication — other levels add a small constant cost (an atomic counter and a cache lookup). 

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

## SinkHttp Performance
Benchmark data that measures the internal costs of `SinkHttp` using `httptest.Server` without network latency.

### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 25.1K      | 42,212       | 8,147         | 84     |
| Sync  | Error | 28.8K      | 42,047       | 31,050        | 92     |

### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 13.96K     | 71,637       | 8,593         | 85     |
| Sync  | Error | 12.02K     | 83,217       | 7,790         | 83     |

::: tip **Note**
Uses `httptest.Server` to simulate HTTP endpoint. Measures full overhead: JSON formatting, context extraction, HTTP request/response. In a real environment, the delay is mainly determined by network I/O (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`. *Multi* benchmarks use `b.RunParallel` to simulate real-world concurrent load. 

The gap in memory between Sync MultiThread and Sync SingleThread is driven by TCP connection churn in `http.Transport` and per-connection buffers on the server side, not by `ulog` itself.

Do not compare these numbers with the Core or SinkFile tables: those measure the cost of logging, this one measures the cost of the HTTP stack around it.

The HTTP sink uses batching (`WithHttpBatch(100, 5s)` by default) — records are accumulated and sent in one POST. This is why `SinkHttp` is noticeably slower than `SinkS3`: its default batch is 10× smaller.

Benchmarked at the Error level, which bypasses sampling and deduplication — other levels add a small constant cost (an atomic counter and a cache lookup).

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::

## SinkS3 Performance
Benchmark data that measures the internal costs of `SinkS3` using `httptest.Server` without network latency.

### MultiThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 1.98M      | 506.4        | 825           | 3      |
| Sync  | Error | 2.08M      | 481.4        | 643           | 2      |

### SingleThread
| Mode  | Level | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|-------|-------|------------|--------------|---------------|--------|
| Async | Error | 909.1K     | 1,100        | 950           | 3      |
| Sync  | Error | 1.11M      | 902.7        | 762           | 2      |

::: tip **Note**
Uses `httptest.Server` to simulate S3 endpoint. Measures full overhead: JSON formatting, context extraction, SigV4 signing, HTTP PUT, batch flush. In a real environment, the delay is mainly determined by network I/O and S3 provider latency (usually 10–100x higher). These numbers only reflect the internal costs of `ulog`.

S3 sink uses batching (`WithS3Batch(1000, 5s)` by default) vs. 100 records per POST in the HTTP sink (`WithHttpBatch(100, 5s)`) — a 10× larger batch amortizes the per-record overhead.

Benchmarked at the Error level, which bypasses sampling and deduplication — other levels add a small constant cost (an atomic counter and a cache lookup).

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::