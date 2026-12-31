# §15 A2 — 本机地址与源站对端（真网手册）

A2 证明：**游戏或 demo 只连 `127.0.0.1` + 本地监听端口**；客户源站看到的 TCP 对端是当前接入节点在 **`egressIps` / `egressIps6`** 中与本次连接同族的那条出口地址，与控制台节点列表一致。记录表：[acceptance-A1-A8.md](acceptance-A1-A8.md#a2--本机地址与源站对端)。

与 A6 的关系：A6 要求三端各留一套 A2 证据；本文是 **逐步操作**，A6 是 **平台清单**。

## 前置

| 项 | 说明 |
| --- | --- |
| 实例 | `status=active`、`expire_at` 在未来；至少一条**就绪**规则（节点已听 `nodePort`）。 |
| 源站夹具 | 主机名 **`origin-9f3c.example`**（或你环境等价 IP）；能打印 `peer <对端IP> ping` / 回复 `pong\n`（与 proof origin 语义相同即可）。 |
| 节点 | 运营确认被测连接的 `accessPoints[].host` 对应节点在控制台列出的 **`egressIps` / `egressIps6`** 中与规则族别一致的一条；记下为 `EXPECTED_EGRESS`。 |
| SDK | `SessionURL` 指向 HTTPS 控制面；Windows 建议先过 A1 再上 A2。 |
| 可选拓扑 P908 | 若规则 `originHost` 指向**回源盾机**，源站 `peer` 可能是盾机地址而非接入节点出口 IP；见 [deploy-origin-shield-topology.md](deploy-origin-shield-topology.md)，并在留档中写明拓扑。 |

## Windows（推荐首测）

1. **A1 已通过**：`Shield_Init` → 150（或 clink `clinkStart` → 150；§15 仍以 `Shield_*` 为主档）。
2. 打开 [demo/windows](../demo/windows/README.md) WPF：`Shield_LocalPort(0)` 显示后，demo 会对 `127.0.0.1:该端口` 发 `ping\n` 并显示 `pong`。
3. **留档 A2-本地**（任选）：
 - 界面截图：显示 **127.0.0.1** 与端口，**不出现**源站主机名/端口；
 - 或 `netstat`/Process Explorer 显示游戏/demo 连的是 `127.0.0.1:<localPort>`。
4. **留档 A2-源站**：在源站日志检索本次连接时间窗口内的 `peer` 行：

```sh
# 在源站机或日志聚合里；EXPECTED_EGRESS 换成控制台该节点 egress
grep -F 'peer ' /var/log/origin.log | tail -20
# 期望形如：peer <EXPECTED_EGRESS> ping
```

5. 将两段原文写入 `docs/acceptance-records/A2-windows-<timestamp>-CST.txt`（目录已 gitignore）。

**自动换端口（clink）**：若使用 `dunSetAutoChangePort(1)`，游戏仍连配置端口，但 `dunGetCurrentTCPPort` 可能映射到实听端口；留档时同时记录配置端口与 `dunGetCurrentTCPPort` 返回值。

## Android / iOS

按 [acceptance-playbook-A6.md](acceptance-playbook-A6.md) 各平台构建并运行 demo；A2 判定与 Windows 相同：

- Logcat / Xcode 日志中连接目标为 **`127.0.0.1`** + `localPort(0)`（或薄绑定 `ResolveListenPort`）。
- 源站 `peer` 行与 `EXPECTED_EGRESS` 一致（或 P908 拓扑说明）。

文件命名建议：`A2-android-*.txt`、`A2-ios-*.txt`。

## 与 A3 衔接

A2 通过后建议立即跑 A3 检索（无源站字符串泄漏）：

```sh
./scripts/acceptance-http.sh a3 path/to/bootstrap.json path/to/sdk-stderr.log
export ORIGIN_IP='203.0.113.x' # 若使用固定源站 IP
./scripts/acceptance-http.sh a3 path/to/bootstrap.json
```

## 常见不通过

| 现象 | 排查 |
| --- | --- |
| 源站无 `peer` | 规则未就绪、节点未 trusted、`listen_ports` 未含规则端口、或 SDK 未 Init 150。 |
| `peer` 不是节点 egress | 是否 P908 第二跳；或连错节点 / 多网卡 egress 与控制台不一致。 |
| demo 连公网 | `SessionURL` 或本地转发配置错误；应只有隧道到节点，无直连源站。 |
| `peer` 为客户端 NAT 地址 | 未走盾隧道（绕过 SDK 连源站）。 |

## 相关脚本（不替代现场 A2）

| 命令 | 作用 |
| --- | --- |
| `./scripts/acceptance-http.sh` | HTTP 层 A1；**不**证明源站对端 |
| `./scripts/compose-smoke.sh` | Docker 证明网 T2（开发机回归，**不**等同 §15 真网 A2 留档） |

回填 [acceptance-A1-A8.md](acceptance-A1-A8.md) A2 表时贴 **未删节** 源站日志与本地连接证据，并注明 **Asia/Shanghai** 时间。
