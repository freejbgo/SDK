# SDK 接入系统

玩家侧 TCP 隧道：游戏进程只连 **`127.0.0.1`**，接入节点经 GOST TLS 回源。

## 运维（推荐入口）

[docs/operator-guide.md](docs/operator-guide.md) · [docs/acceptance-field-runbook.md](docs/acceptance-field-runbook.md)

仓库设为公开后，不用安装或登录 Git，一条命令装控制面：

```sh
curl -fsSL https://github.com/freejbgo/SDK/raw/main/install.sh -o install.sh && chmod +x install.sh && ./install.sh
```

支持 Ubuntu 22.04/24.04/26.04、Debian 11/12/13、CentOS 7.9、CentOS Stream 9/10、RHEL/Rocky/AlmaLinux 8、9 和 10。更早的 CentOS 7 和 CentOS 8 不行。出口公网地址、CentOS 7.9 的软件源和节点停住行为见运维指南。节点的安装命令在主控创建节点后出现在页面上。

状态：`./scripts/status.sh`。手工分步、证明网和真网验收见运维指南。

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
