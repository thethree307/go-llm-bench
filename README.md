# go-llm-bench

A tiny LLM API concurrency benchmark written in Go — fire concurrent requests at one or more endpoints and get success rate, p50/p95/p99 latency, and an error breakdown. | Go 命令行 LLM API 并发压测工具

## 功能特点

- **并发压测**：用 goroutine + channel 信号量控制并发数，`sync.WaitGroup` 等待全部请求完成
- **多端点轮询**：`-endpoints` 传多个地址（逗号分隔），请求依次轮流打到每个端点
- **单次超时**：每个请求带 `context.WithTimeout`，超时自动取消
- **延迟分位数**：输出 p50 / p95 / p99 延迟，比平均值更能反映尾部表现
- **错误分布**：失败按「超时/网络错误」和 HTTP 状态码分类统计
- **自带 Mock 服务**：`mockserver/` 是一个模拟 LLM 接口的小服务，本地就能练手，不花一分钱额度

## 快速开始

先启动模拟 LLM 服务（监听 :8089）：

```bash
go run ./mockserver
```

再开一个终端跑压测（默认打 `http://127.0.0.1:8089/ok?delay=20`）：

```bash
go run . -n 100 -c 10
```

输出示例：

```
=== LLM API 并发测试报告 ===
总共请求100次 成功100次 失败0次 成功率100.0%
延迟 p50=21ms p95=23ms p99=25ms
错误分布
```

想看失败长什么样，把端点换成 `/fail`（返回 500）：

```bash
go run . -endpoints "http://127.0.0.1:8089/ok?delay=20,http://127.0.0.1:8089/fail" -n 100 -c 10
```

## 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-endpoints` | `http://127.0.0.1:8089/ok?delay=20` | 被测端点，多个用逗号分隔，轮流请求 |
| `-n` | `100` | 总请求数 |
| `-c` | `10` | 并发数（同时最多跑几个请求） |
| `-timeout` | `3000` | 单次请求超时（毫秒） |

Mock 服务的 `/ok` 和 `/fail` 都支持 `?delay=毫秒` 参数模拟接口延迟。

## 练到的知识点

- goroutine 与 channel：信号量限流、结果收集
- `sync.WaitGroup` 等待并发任务收尾
- `context.WithTimeout` 控制单次请求超时
- `net/http` 客户端与服务端
- 分位数（percentile）计算与延迟统计
- `flag` 包解析命令行参数

## 后续计划

- [ ] 支持 POST 请求和自定义请求体（更贴近真实 LLM 接口）
- [ ] 输出 QPS 和延迟直方图
- [ ] 支持把报告导出为 JSON
