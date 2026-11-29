# go-nsq AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-nsq`：NSQ Producer / Consumer 薄封装（**包名 `nsq`**，基于 nsqio 接口）。
- 不依赖其他 go-*；消费方：demo-admin-api / demo-app-api（Producer）、demo-script（Consumer）。
- 已发布 v0.2.0。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewProducer(ctx, cfg)` / `NewProducerWithRetry(ctx, cfg)` | `Producer` 接口；按 nsqd 地址复用连接 |
| `NewConsumer(ctx, topo *Topology, cfg, handler)` | 基于 Topology + Lookup；`MaxInFlight` 调并发 |
| `NewClient(producer, lookupCfg)` | 聚合 Client |
| `Start` / `Stop` | 生命周期由调用方进程掌控（demo-script `nsq:consumer`） |

调用方契约（demo 侧已依赖）：**NSQ 发布前检查 `ctx.Err()`**；consumer handler 单条 panic 不得毒死 consumer。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`；无 viper / 不读环境变量 / 无 `log.Fatal` / 无包级单例；禁在 init/New 自动 Start。
- `New*` 返回接口；`mock_test.go` 提供 fake（nsqio 接口注入）。
- Secure defaults：TLS 优先，明文需显式开关。

## 改库规则

- 公共 API 破坏性变更 → CHANGELOG + major；行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：构造成败、producer 复用、consumer 并发/Stop、幂等关闭；仓库内 `cover.out` 勿提交。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [examples/](examples/) · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
