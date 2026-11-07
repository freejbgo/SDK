# SDK 接入系统

本仓库按 [docs/施工报告.md](docs/施工报告.md) 施工。除该文件规定的目录外，不要添加代码。

旧的 HTTP 拦截、CDN 和网关已删除。第一版只做 TCP 本机接入：游戏连 `127.0.0.1`，接入节点用 GOST v3.3.0 的 `forward` 加 TLS 回源。主控公网入口只接受 IPv4，不部署 IPv6 地址。节点要么只有 IPv4，要么同时有 IPv4 和 IPv6。节点监听、源站和客户端地址同时接受 IPv4 与 IPv6。两种地址都有时，IPv4 与 IPv6 访问者进入同一个监听，由同一条规则转发。本机连 IPv4 环回和 IPv6 环回时，发出的 `ping` 都要出现在源站日志里，并且都要收到源站的 `pong`。后台和 SDK 里接受 IPv4 的地址输入、展示和拨号，同样接受 IPv6。后台第二对地址也能输入 IPv6。游戏、SDK 和控制面的本机监听仍是 `127.0.0.1`。

实现顺序在报告第 14 节，从 P1 到 P842。第 6 步在开发机上执行 `./proof/step6.sh`（先跑根目录 [`scripts/ci.sh`](scripts/ci.sh)，再跑 `sdk-core` 的 `devhttp` 标签测试与 `shielddll` 冒烟、console 语言包键与 `vite build`；Docker 已起 compose 时还会跑 `proof/test.sh` 和/或 `deploy/test.sh`）。P842 之后按 [docs/acceptance-A1-A8.md](docs/acceptance-A1-A8.md) 在真实环境记录报告第 15 节验收（原始输出可放在 `docs/acceptance-records/`，默认不提交）。实施模型是 Composer 2.5，每个 PR 只做表里的一行。玩家侧对标金盾 v5.4，差异以报告第 1 节为准。在开发机上起该行要求的环境，跑完验证。

**本仓库 Go 自测**：根目录有 `go.work`（`control` / `node-agent` / `proof` / `sdk-core` / `testwait`）与 [`scripts/ci.sh`](scripts/ci.sh)，在仓库根执行 `./scripts/ci.sh` 会跑全工作区 `go test -short -count=2`、`go vet`、`staticcheck`、各模块 `govulncheck`。GitHub Actions 跑 `./proof/step6.sh`（内含 `ci.sh`，并追加 `devhttp`/`shielddll`/console 构建；无 compose 时跳过 Docker 集成，与本地无 Docker 行为一致）。日常可只跑 `ci.sh`；完整 P842 非容器部分用 `step6.sh`。集成测试条件等待统一用 [`testwait`](testwait/wait.go)（包内 godoc 为准；勿在测试里散落 `time.Sleep`/`select+After`）。`proof/test.sh` 在容器内用 250ms 轮询等待端口与稳定日志窗口（T1/T3），不再用固定 `sleep`。引导与心跳 HTTP 均忽略 `HTTP_PROXY`/`HTTPS_PROXY`（见第 12 节与 node-agent `transport.go`）。更重随机压测用 [`scripts/test-stress.sh`](scripts/test-stress.sh)（默认 `-count=5`）。阶段 C 深挖用 [`scripts/phase-c.sh`](scripts/phase-c.sh)（含 `ci.sh` + 全量 `staticcheck -checks=all`；`PHASE_C_RACE=1` 时加 `-race`）。各测试包本地端口已分区。T3 通过之后再写控制面。
