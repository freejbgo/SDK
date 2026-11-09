# 开发者门禁（非运维）

绿场上线前 **不必** 对运营人员要求本页命令。CI 与发布前由研发在仓库根执行。

| 命令 | 作用 |
| --- | --- |
| `./scripts/ci.sh` | Go 测试、vet、staticcheck、govulncheck |
| `./scripts/phase-c.sh` | ci + `staticcheck -checks=all`（须零输出） |
| `./scripts/phase-c-race.sh` | 上者 + `go test -race`（慢，约 7–10 分钟） |
| `./scripts/no-docker-gate.sh` | phase-c + `proof/step6.sh`（无 compose） |
| `./proof/step6.sh` | ci + devhttp + shielddll/clinkdll 冒烟 + console；compose 已起时跑 test.sh |

更重随机：`./scripts/test-stress.sh`（默认 `-count=5`）。

Shell：`./scripts/shellcheck.sh`（本地需 [shellcheck](https://github.com/koalaman/shellcheck)；GitHub **CI** 每 PR/main 跑）

GitHub **Phase C race**（约 7–10 分钟）：`pull_request` 仅在改动 `sdk-core` / `node-agent` / `testwait` 或 `phase-c*` / `go.work` 时自动跑（**不**含仅改 `control`/`proof` 的 PR）；每周日定时与 `workflow_dispatch` 仍跑全量。图解与说明：[ci-and-race.md](ci-and-race.md)。本地：`./scripts/phase-c-race.sh`

验收与部署见 [operator-guide.md](operator-guide.md)。

## §18 加固收口（P943–P950）

绿场 spec（P900–P942）之上的 **有界读 / 超时 / 事务 / 验收脚本** 已落在 main；产品 CDN/DNS/OSS 仍 **不做**（须施工报告 **P954+** 增订 §1）。

| 域 | 快速核对 |
| --- | --- |
| control/httpapi | `go test ./control/... -short`；P945：`go test ./control/internal/httpapi -run P945` |
| proof | `go test -race ./proof/...` |
| node-agent | `go test ./node-agent/...` |
| sdk-core | `go test -run P947 ./sdk-core` |
| 现场 HTTP | [acceptance-http.sh](../scripts/acceptance-http.sh)；或 [acceptance-field-kit.sh](../scripts/acceptance-field-kit.sh) `--http-p907` / `--http-p948` |

发版前默认仍跑 **`./scripts/no-docker-gate.sh`**；有 Docker 时再 `compose-smoke.sh` + `acceptance-http.sh`。逐项表：[acceptance-v2-checklist.md](acceptance-v2-checklist.md)（P943–P950）。
