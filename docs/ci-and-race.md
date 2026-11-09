# CI 与竞态检测（data race）

运维部署不需要读本页。研发与 PR 自检见 [DEV-GATES.md](DEV-GATES.md)。

## data race 是什么？

多个 **goroutine** 同时访问同一块内存，且至少一方在 **写**，又没有用 mutex/channel 等同步，即为 **data race**。表现多为：本地偶发失败、并行 CI 偶发红、线上难复现错乱。

**跑 race** = 在测试时打开 Go 竞态检测器：

```sh
go test -race -short ./sdk-core/...
```

本仓库封装为：`./scripts/phase-c-race.sh`（含 `ci.sh`、全量 `staticcheck -checks=all`、各包 `-race`）。

历史上 P936 曾在 `sdk-core` UDP 收尾与 `onListenerAcceptFailed` 并发时由 `-race` 捕获并修复。

## 何时跑什么

```mermaid
flowchart TD
  subgraph every_pr [每个 PR / push main]
    CI[CI workflow]
    CI --> Step6[proof/step6.sh]
    CI --> SC[scripts/shellcheck.sh]
  end

  subgraph race_job [Phase C race workflow 约 7–10 分钟]
    PCR[scripts/phase-c-race.sh]
    PCR --> RaceGo["go test -race 全工作区包"]
  end

  PR[pull_request] --> every_pr
  PR -->|"仅改 sdk-core / node-agent / testwait / phase-c* / go.work"| race_job
  Cron["schedule: 每周日 02:00 UTC"] --> race_job
  Dispatch[workflow_dispatch 手动] --> race_job
```

| 触发 | 跑什么 | 不跑什么 |
| --- | --- | --- |
| **CI**（一律） | step6、shellcheck | `-race` |
| **Race PR** | 仅上表路径变更 | 只改 `control/`、`proof/`、`docs/`、`deploy/` 的 PR **不**自动 race |
| **Race 每周 / 手动** | 全仓库 race 门禁 | — |

改 `control` / `proof` 且涉及并发逻辑时，合并前请本地 `./scripts/phase-c-race.sh` 或手动触发 **Phase C race** workflow。

## 本地推荐顺序

1. `./scripts/ci.sh` — 快
2. `./scripts/phase-c.sh` — 合并前
3. `./scripts/phase-c-race.sh` — 改 engine/agent 或发版前
4. 有 Docker：`./scripts/compose-smoke.sh`
