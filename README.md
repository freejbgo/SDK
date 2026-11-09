# SDK 接入系统

玩家侧 TCP 隧道：游戏进程只连 **`127.0.0.1`**，接入节点经 GOST TLS 回源。

## 运维（推荐入口）

[docs/operator-guide.md](docs/operator-guide.md) · [docs/acceptance-field-runbook.md](docs/acceptance-field-runbook.md)

```sh
./scripts/status.sh
cp deploy/.env.example deploy/.env    # 编辑后勿提交
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
docker compose -f proof/compose.yaml up --build -d
./scripts/compose-smoke.sh
```

真网验收：`./scripts/acceptance-field-kit.sh --print-only`

## 研发

[docs/DEV-GATES.md](docs/DEV-GATES.md) · `./scripts/ci.sh` · `./scripts/no-docker-gate.sh`

CI：`proof/step6.sh` + `shellcheck.sh`（race 见 [docs/ci-and-race.md](docs/ci-and-race.md)）。

## 集成

| 主题 | 文档 |
| --- | --- |
| 金盾 clink / Shield | [docs/sdk-core-v2-clink.md](docs/sdk-core-v2-clink.md) |
| 全平台 | [docs/platform-integration.md](docs/platform-integration.md) |
| 回归清单 | [docs/release-checklist.md](docs/release-checklist.md) |

文档地图：[docs/README.md](docs/README.md) · 规格：[docs/施工报告.md](docs/施工报告.md)
