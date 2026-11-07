# §15 A4 / A5 运维手册（非 Docker 可读）

本页给**真实两台 node-agent + 控制面**验收用；开发机无 Docker 时也可先读流程，待环境就绪再执行。

## 无 Docker 时你能跑的仓库门禁

| 命令 | 作用 |
| --- | --- |
| `./scripts/ci.sh` | Go 全工作区测试与静态分析 |
| `./scripts/phase-c.sh` | 上者 + `staticcheck -checks=all` |
| `./scripts/phase-c-race.sh` | 含 `-race`（约 15–20 分钟） |
| `./scripts/no-docker-gate.sh` | `phase-c.sh` + `proof/step6.sh`（跳过 compose） |

有 Docker 后再跑：`compose-smoke.sh`、`acceptance-http.sh`、本文 A4/A5 现场命令。

## A4 — 90 秒下线

停服命令示例：systemd [ops/node-agent-stop.example.md](ops/node-agent-stop.example.md)；Kubernetes [ops/node-agent-stop-k8s.example.md](ops/node-agent-stop-k8s.example.md)。

**前置**

- 确认要下线的节点 `host`（与引导 JSON `accessPoints[].host` 一致），记下为 `STOPPED_NODE_HOST`。
- 控制面 443 可达；`deploy/certs/proxy.crt` 或生产 CA 可用。
- 实例 ID 与明文 bootstrap key 已导出。

**步骤**

1. 停止目标机 **node-agent**（systemd/k8s/手工均可），并保证 **120s 内外层不会自动拉起**（仅停 gost、30s 内被拉起不计入通过）。
2. 在仓库根（或任意能访问 `curl` 的机器）：

```sh
export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
export SHIELD_CA='/path/to/proxy.crt'          # 非 compose 时换成生产 CA
export SHIELD_BASE_URL='https://control.example'
export STOPPED_NODE_HOST='node-a.example'      # 可选：脚本在 index 里标注 host 是否出现
./scripts/acceptance-a4-sample.sh
```

3. 打开 `docs/acceptance-records/A4-sample-*.index.txt` 与各 `t*s.json`：
   - **t ≤ 90**：`STOPPED_NODE_HOST` 仍可出现在 `accessPoints`（或 `code` 仍为 150 且含该 host）。
   - **t > 90**：该 host 不再出现。
4. 将 index + 关键 JSON 片段粘贴进 [acceptance-A1-A8.md](acceptance-A1-A8.md) A4 表。

单次手工采样（不用脚本）仍可用该文档中的 `curl | tee` 示例，在 89s / 90s / 91s 各执行一次。

## A5 — 5 秒内 failover

**前置**：两台节点合格、心跳正常，且都听着被测实例全部就绪规则端口；SDK 或游戏已能 `ping`/`pong`。

| 顺序 | 操作 | 留档 |
| --- | --- | --- |
| 1 | 经 `127.0.0.1` + `Shield_LocalPort(0)` 完成一次 `ping`/`pong` | 源站日志对端 = 当前节点 egress |
| 2 | **停**当前服务流量的那台 **node-agent**（5s 内勿拉起） | 记下 Asia/Shanghai 停进程时刻 |
| 3 | 关掉旧 TCP/TLS 连接 | |
| 4 | **5s 内**新建连接并 `ping` | 收到 `pong\n` 的时间戳 |
| 5 | 查源站新日志 | 对端 = **另一台**节点同族 egress（IPv4 规则看 `egress_ip`，IPv6 看 `egress_ip6`） |

**本机探测示例**（`PORT` 来自 `Shield_LocalPort(0)` 或控制台）：

```sh
printf 'ping\n' | nc -w 3 127.0.0.1 PORT
# 源站：tail -f 访问日志，对比 peer / 对端地址
```

**勿与 A4 混淆**：A4 验引导 JSON 在停 agent 后 >90s 下线；A5 验**新连接 5s 内**切到另一节点，两者都要单独留原始输出。

## 相关脚本索引

| 脚本 | 需 Docker | 说明 |
| --- | --- | --- |
| [../scripts/compose-smoke.sh](../scripts/compose-smoke.sh) | 是 | deploy + proof 栈 |
| [../scripts/acceptance-http.sh](../scripts/acceptance-http.sh) | 否* | 需 live 443 |
| [../scripts/acceptance-a4-sample.sh](../scripts/acceptance-a4-sample.sh) | 否* | 需 live 443 |
| [../scripts/no-docker-gate.sh](../scripts/no-docker-gate.sh) | 否 | 开发机深挖 |

\* 控制面不必是 compose，只要 HTTPS 与 CA 正确即可。
