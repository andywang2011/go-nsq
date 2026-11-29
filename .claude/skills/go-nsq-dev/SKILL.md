---
name: go-nsq-dev
description: >-
  Modify, extend, or fix the go-nsq library (NSQ producer/consumer wrapper).
  Use when the user asks to change go-nsq itself — connection reuse, Topology,
  MaxInFlight, retry, consumer lifecycle — or when a defect is found while
  using it. Not for writing demo-script consumer commands.
---

# go-nsq 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- 入口 `NewProducer` / `NewConsumer` / `NewClient` 返回接口；禁 init/New 自动 Start；生命周期归调用方。
- 无 viper / env / Fatal / 单例；TLS 优先。
- 连接复用、consumer 并发与 Stop 语义是行为契约（demo API producer + demo-script consumer 依赖），改动 = 破坏性 → CHANGELOG + major。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（nsqio mock；覆盖复用/并发/Stop/幂等关闭）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag；列出 demo API / demo-script 需跟进点。

## Done checklist

- [ ] 接口与生命周期契约未破坏
- [ ] mock 测试覆盖并发与关闭
- [ ] CHANGELOG / example 已同步；已提醒打 tag
