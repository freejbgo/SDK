# 回源拆盾机拓扑（P908，可选）

**默认拓扑**：**接入节点**上的 gost `forward+tls` 直接拨规则里的 `originHost` / `originPort`，源站看到的是该节点在运营台登记的出口 IP（`egressIps` / `egressIps6` 中与规则同族的一条）。`deploy/compose.yaml` 只起**控制面**，**不**包含 node-agent；证明网默认栈见 `proof/compose.yaml`（node → origin 单跳）。

P908 描述可选的 **两跳回源**：玩家 → 接入盾机（公网 `nodePort`）→ **回源盾机**（仅内网）→ 客户源站。SDK、引导 JSON、§15 A1–A8 **不变**；差异仅在运营如何把 `originHost` 填成回源盾机地址，以及在回源盾机上配置第二段转发。

## 角色

| 角色 | 职责 | 登记位置 |
| --- | --- | --- |
| 控制面 | `deploy/compose.yaml`：Postgres、Redis、nginx 443、`control` | 本机 127.0.0.1:8080 |
| 接入节点 | 对玩家暴露 `14336–65535`；心跳 `listen_ports`；执行第一条 `forward` 到规则 `originHost` | `access_nodes` + node-agent |
| 回源盾机 | **无**玩家规则端口；仅接受接入节点来源的 TLS/forward，再拨真实源站 | 可作为单独 `access_nodes` 行（`trusted`），或独立进程；规则 `originHost` 指向其内网地址 |
| 客户源站 | 游戏服 / 业务 TCP | 规则最终目标（仅在回源盾机配置中出现，不出现在 SDK） |

## 控制面配置（与默认单跳相同）

1. 创建实例、规则：`localPort` / `nodePort` 仍在接入节点监听。
2. **`originHost` / `originPort`** 填 **回源盾机** 上用于接流的地址（接入节点能路由到的 IP 或内网 DNS），**不要**填客户源站公网 IP 若你希望源站只信任回源盾机网段。
3. 接入节点拨号列表（`node_dial_addresses` → 引导里多个 `accessPoints[].dialAddr`）与出口列表（`node_egress_addresses` → 运营台 `egressIps` / `egressIps6`）分工不变；回源盾机可不加入引导（无就绪规则端口交集时不会出现在 session 列表）。

## 回源盾机侧

node-agent **只**管理本机 `nodePort` 上的 `forward+tls`。回源盾机上典型做法：

- **gost 静态链**（与证明网相同大版本）：监听 `:7001`（示例），`forward` 到 `real-origin:7000`；接入节点规则 `originHost=回源盾机内网`，`originPort=7001`。
- 或使用与 node-agent 无关的独立 gost/systemd，只要接入节点 `forward` 目标可达。

不在回源盾机上暴露 14336–65535 给玩家；不把客户源站主机名写入 SDK 日志或引导响应（仍满足第 17 节）。

## 与单节点 v1 的关系

- **默认**：一条规则、一台接入节点、一次 forward 到源站 —— 仍推荐大多数客户。
- **P908**：多加一台仅回源的主机；**不**修改 `deploy/compose.yaml`、`proof/test.sh` 默认路径。
- 实验室可参考 [`proof/compose-origin-shield.example.yaml`](../proof/compose-origin-shield.example.yaml)（示例 compose，**不**参与 CI 默认 `compose up`）。

## 验收建议（可选）

1. 按 [`proof/compose-origin-shield.example.yaml`](../proof/compose-origin-shield.example.yaml) 起栈（或与生产等价的防火墙分区）。
2. 确认 `origin` 日志里 `peer` 为 **回源盾机** 地址，而非接入节点出口 IP（若你在源站只授权回源盾机网段）。
3. 客户端仍只连 `127.0.0.1` + `Shield_LocalPort` / `dunGetCurrentTCPPort`，与 A2 一致。

## 常见误区

- 把回源盾机登记为带 `20001` 的接入节点却又不让玩家连 —— 可以，但引导只下发有端口交集的节点；无规则端口则不会进 `accessPoints`。
- 在回源盾机上再跑 node-agent 并挂玩家 `nodePort` —— 与「拆回源」目标相反，且增加攻击面。
- 期望 SDK 第二跳地址 —— 仍只有一跳 TLS 到接入点；第二跳 entirely 在节点/回源盾机侧。
