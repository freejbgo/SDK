# 开发机回归清单

与 **§15 真网 A1–A8** 分开：本页只列 **仓库内可脚本化** 的门禁。现场验收见 [acceptance-field-runbook.md](acceptance-field-runbook.md)。

规格细节仍以 [施工报告.md](施工报告.md) 为准；施工报告内的 P 行表供研发审计，**运维不必逐行对照**。

## 默认发版前

```sh
./scripts/no-docker-gate.sh
```

**客户用全平台 SDK zip**（含 iOS/Android）须走 GitHub Actions **[sdk-release.yml](.github/workflows/sdk-release.yml)**：合并 `main` 后打 `v*` 标签，见 [sdk-release-ops.md](sdk-release-ops.md)。本地 `./scripts/pack-sdk.sh` 仅开发冒烟（常无移动库）。

含 `phase-c.sh`、`proof/step6.sh`（`clinkdll` 等）。更重：`PHASE_C_RACE=1 ./scripts/phase-c-race.sh`（见 [ci-and-race.md](ci-and-race.md)）。

## 有 Docker 时追加

`deploy/sdk/shield-sdk.zip` 须为 **CI 全量包**（`install.sh` 或 `SHIELD_SDK_SKIP_FETCH=1`），否则 control 容器启动会失败。主控日常升级用 `upgrade-control-source.sh`，勿与 `compose down -v` 混用，见 [install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。

```sh
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
docker compose -f proof/compose.yaml up --build -d
./scripts/compose-smoke.sh

export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
./scripts/acceptance-field-kit.sh --http
# 配额并发留档（limits=1）：
./scripts/acceptance-field-kit.sh --all-local-p948
```

## 已交付能力（摘要）

| 能力 | 验证 |
| --- | --- |
| `clinkdll` + `Shield_*` | `./proof/step6.sh` · [sdk-core-v2-clink.md](sdk-core-v2-clink.md) |
| UDP / 自动换端口 / 玩家 IP | `go test ./sdk-core/...` |
| 会话配额 P907 | `go test ./control/... -run p907` · `acceptance-field-kit --http-p907` |
| 控面/节点/证明网加固 | [DEV-GATES.md](DEV-GATES.md) §加固 |
| 全平台 demo | [platform-integration.md](platform-integration.md) |
| Shell 脚本 | `./scripts/shellcheck.sh` |
| IP / 地区边缘防护（P959–P974） | `go test ./control/internal/ipaccess/... ./control/internal/httpapi -run 'InstanceSessionIP|Ingress|CustomerInstance'` · `go test ./node-agent/internal/ingresspolicy/...` · [edge-protection-proposal.md](edge-protection-proposal.md) |

## 留档命名

真网：`docs/acceptance-records/A*`（§15 表）。 
开发机 HTTP/配额：`v2-*` 前缀文件（**不要**写进 A1–A8 主表）。

## 不做

CDN、DNS、对象存储 —— 见 [operator-guide.md](operator-guide.md)。
