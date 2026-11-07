# SDK 接入系统

本仓库按 [docs/施工报告.md](docs/施工报告.md) 施工。除该文件规定的目录外，不要添加代码。

旧的 HTTP 拦截、CDN 和网关已删除。第一版只做 TCP 本机接入：游戏连 `127.0.0.1`，接入节点用 GOST v3.3.0 的 `forward` 加 TLS 回源。主控公网入口只接受 IPv4，不部署 IPv6 地址。节点要么只有 IPv4，要么同时有 IPv4 和 IPv6。节点监听、源站和客户端地址同时接受 IPv4 与 IPv6。两种地址都有时，IPv4 与 IPv6 访问者进入同一个监听，由同一条规则转发。本机连 IPv4 环回和 IPv6 环回时，发出的 `ping` 都要出现在源站日志里，并且都要收到源站的 `pong`。后台和 SDK 里接受 IPv4 的地址输入、展示和拨号，同样接受 IPv6。后台第二对地址也能输入 IPv6。游戏、SDK 和控制面的本机监听仍是 `127.0.0.1`。

实现顺序在报告第 14 节，从 P1 到 P842。第 6 步在开发机上执行 `./proof/step6.sh`（`proof`/`control`/`node-agent`/`sdk-core` 测试、console 语言包键与 `vite build`、`shielddll` 冒烟；Docker 已起 compose 时还会跑 `proof/test.sh` 和/或 `deploy/test.sh`）。P842 之后按 [docs/acceptance-A1-A8.md](docs/acceptance-A1-A8.md) 在真实环境记录报告第 15 节验收（原始输出可放在 `docs/acceptance-records/`，默认不提交）。实施模型是 Composer 2.5，每个 PR 只做表里的一行。玩家侧对标金盾 v5.4，差异以报告第 1 节为准。在开发机上起该行要求的环境，跑完验证。

**本仓库 Go 自测**：根目录有 `go.work`（`control` / `node-agent` / `proof` / `sdk-core` / `testwait`）与 [`scripts/ci.sh`](scripts/ci.sh)，在仓库根执行 `./scripts/ci.sh` 会跑四模块 `go test -short`、`go vet`、`staticcheck`、各模块 `govulncheck`（与 `.github/workflows/ci.yml` 一致）。集成测试里的条件等待用共享包 [`testwait`](testwait/wait.go)（`PollUntil`、`WaitElapsedSince`、`WaitChan` 等）；多秒阻塞只留在夹具里模拟超时或慢握手（见 `scripts/ci.sh` 注释）。`testwait` 包自带单元测试；CI 对工作区内全部测试包再跑一遍 `-count=2`；更重压测用 [`scripts/test-stress.sh`](scripts/test-stress.sh)（默认 `-count=5`）。各测试包占用的本地端口已分区，避免并行测试抢端口。T3 通过之后再写控制面。
