---
outline: deep
---

# Benchmarks

::: info **关于**
比较库的最佳方式是在**您自己的环境**中使用**您自己的工作负载**运行基准测试。每个项目都有独特的需求——延迟、吞吐量、内存使用和集成复杂性——没有任何单一的测试能够覆盖所有情况。

我建议您将 `ulog` 与其他库一起测试，并选择最适合您需求的工具。
:::

## Core Performance

### Telemetry
这些基准测试测量核心 `Telemetry`：通过写入 `io.Discard` 测量格式化和上下文提取的成本。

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

::: tip **注**
所有基准测试均写入 `io.Discard`（相当于 Unix 上的 `/dev/null` 或 Windows 上的 `NUL`）。这仅测量日志记录的开销（字段格式化、JSON 编码），不包含磁盘和网络 I/O。实际性能取决于您的输出目标。

Debug 调用总是包含调用者信息（参见 Limits），因此明显慢于 Info/Warn/Error。

Async 模式为每次调用增加队列开销；它的优势不在于降低单次调用的延迟，而在于慢速消费者（磁盘、网络）永远不会阻塞调用方。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

### TelemetryLogger adapter
标准库 `log` 包与 `ulog` 之间的桥梁。每次调用都经过与 `log.Print` 兼容的入口，按配置的级别（`LevelError`）过滤后写入 `io.Discard`。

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

::: tip **注**
这是最轻量的路径：不提取上下文、不格式化字段——消息就是一条纯字符串，代价是每次调用多一次用于复制消息的内存分配。

与标准 `log` 包的开箱即用兼容是此适配器的意义所在：它面向现有代码库的渐进式迁移——更换日志器不应改变调用点。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

## SinkFile Performance
基准数据将结构化 JSON 日志写入启用 **原子轮转** 的 **真实文件**。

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

::: tip **注**
将结构化 JSON 日志写入**真实文件**。包含完整开销：字段格式化、JSON 编码、文件 I/O 和轮转检查。

基准测试在 Error 级别进行，该级别绕过采样和去重——其他级别会增加少量固定开销（一个原子计数器和一次缓存查找）。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

## SinkHttp Performance
基准测试数据，使用 `httptest.Server` 测量 `SinkHttp` 的内部成本，不含网络延迟。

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

::: tip **注**
使用 `httptest.Server` 模拟 HTTP 端点。测量完整开销：JSON 格式化、上下文提取、HTTP 请求/响应。在真实环境中，延迟主要由网络 I/O 决定（通常高出 10–100 倍）。这些数字仅反映 `ulog` 的内部开销。*Multi* 基准测试使用 `b.RunParallel` 模拟真实并发负载。

Sync 多线程与 Sync 单线程之间的内存差距由 `http.Transport` 中 TCP 连接的频繁建立与销毁，以及服务端每个连接的缓冲区造成，而非 `ulog` 本身。

请勿将这些数字与 Core 或 SinkFile 的表格相比较：那些测量的是日志记录的成本，而这里测量的是包裹在外的 HTTP 协议栈的成本。

HTTP 接收端使用**批处理**（默认 `WithHttpBatch(100, 5s)`）——记录先累积，再一次 POST 发送。因此 `SinkHttp` 明显慢于 `SinkS3`：它的默认批次小 10 倍。

基准测试在 Error 级别进行，该级别绕过采样和去重——其他级别会增加少量固定开销（一个原子计数器和一次缓存查找）。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::

## SinkS3 Performance
使用 `httptest.Server` 测量 `SinkS3` 内部开销的基准测试数据，无网络延迟。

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

::: tip **注**
使用 `httptest.Server` 模拟 S3 端点。测量完整开销：JSON 格式化、上下文提取、SigV4 签名、HTTP PUT、批量刷新。在真实环境中，延迟主要由网络 I/O 和 S3 服务商的延迟决定（通常高出 10–100 倍）。这些数字仅反映 `ulog` 的内部开销。

S3 接收端使用**批处理**（默认 `WithS3Batch(1000, 5s)`），而 HTTP 接收端每次 POST 发送 100 条记录（`WithHttpBatch(100, 5s)`）——批次大 10 倍，将每条记录的开销摊薄了。

基准测试在 Error 级别进行，该级别绕过采样和去重——其他级别会增加少量固定开销（一个原子计数器和一次缓存查找）。

*在 Intel Core i9-9880H (2.30 GHz) 上测试。*
:::