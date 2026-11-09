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

Shell（可选，需安装 [shellcheck](https://github.com/koalaman/shellcheck)）：`./scripts/shellcheck.sh`

验收与部署见 [operator-guide.md](operator-guide.md)。
