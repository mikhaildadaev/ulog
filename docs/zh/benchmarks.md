---
outline: deep
---

# Benchmarks

::: info **关于**
比较库的最佳方式是在**您自己的环境**中使用**您自己的工作负载**运行基准测试。每个项目都有独特的需求——延迟、吞吐量、内存使用和集成复杂性——没有任何单一的测试能够覆盖所有情况。

我建议您将 `ulog` 与其他库一起测试，并选择最适合您需求的工具。
:::

## Core Performance
这些基准测试通过写入 `io.Discard` 来测量**格式化和上下文提取的成本**。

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

::: tip **注**
所有基准测试均写入 `io.Discard`（相当于 Unix 中的 `/dev/null` 或 Windows 中的 `NUL`）。这里只测量日志记录本身的开销（字段格式化、JSON 编码），不包含磁盘和网络 I/O。实际性能取决于您的日志输出目标。

Debug 调用始终包含调用者信息（参见 Limits），因此明显慢于 Info/Warn/Error。

异步模式在每次调用时都会增加队列开销；它的优势不在于降低单次调用的延迟，而在于让慢速消费者（磁盘、网络）永远不会阻塞调用方。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

## TelemetryLog(Error) Performance
这些基准测试衡量 `TelemetryLog` 适配器 —— 标准库 `log` 包与 `ulog` 之间的桥梁。每次调用都经过与 `log.Print` 兼容的入口，按配置的级别（`LevelError`）过滤后写入 `io.Discard`。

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

::: tip **注**
这是 `ulog` 中最轻量的路径：不提取上下文，也不格式化字段 —— 消息本身就是纯字符串。与 `Telemetry`（约 1,800–2,200 B/op）相比，`TelemetryLog` 每次调用的内存分配要少 4–6 倍。

与标准库 `log` 包的即插即用兼容性正是这个适配器的意义所在：它面向现有代码库的渐进式迁移，让替换日志器时无需改动调用处。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

## SinkFile Performance
基准数据将结构化JSON日志写入启用 **原子旋转** 的 **真实文件**。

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

::: tip **注**
使用 `WithExtractor("node_id", "trace_id")` 从上下文中自动提取。将结构化 JSON 日志写入**真实文件**，并启用**原子轮转**（`WithFileMaxSize(15)`）。包含完整开销：JSON 格式化、上下文提取、文件 I/O 和非阻塞轮转检查。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

## SinkHttp Performance
基准测试数据，使用 `httptest.Server` 测量 `ulog` HTTP 接收器的内部成本，不含网络延迟。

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

::: tip **注**
使用 `httptest.Server` 模拟 HTTP 端点。测量完整的开销：JSON 格式化、上下文提取、HTTP 请求与响应。在真实环境中，延迟主要由网络 I/O 决定（通常高 10–100 倍）。这些数字仅反映 `ulog` 本身的内部开销。*Multi* 基准测试使用 `b.RunParallel` 模拟真实的并发负载。

Sync MultiThread（约 31,000 B/op）与 Sync SingleThread（约 9,000 B/op）之间的内存差距，来自 `http.Transport` 中 TCP 连接的反复建立以及服务器端每个连接的缓冲区，而非 `ulog` 本身。

请勿将这些数字与 Core 或 SinkFile 的表格相比较：那些表格衡量的是日志记录的成本，而这里衡量的是其外围 HTTP 协议栈的成本。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

### SinkS3 Performance
使用 `httptest.Server` 测量 `SinkS3` 内部开销的基准测试数据，无网络延迟。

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

::: tip **注**
使用 `httptest.Server` 模拟 S3 endpoint。测量完整开销：JSON 格式化、上下文提取、SigV4 签名、HTTP PUT、批处理 flush。在真实环境中，延迟主要由网络 I/O 和 S3 提供商的延迟决定（通常高 10–100 倍）。这些数字仅反映 `ulog` 的内部开销。

S3 sink 使用 **batching**（默认 `WithS3Batch(1000, 5s)`）——记录会累积并通过一次 PUT 发送。这就是为什么 `SinkS3` 比没有 batching 的 `SinkHttp` 快得多。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::