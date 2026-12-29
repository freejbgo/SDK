# Shield 产品开发报告（运营化与节点地址）

本文档对照 **CDNFly 类商用融合/CDN 运营台** 的预期，说明当前仓库能力边界、缺口、建议迭代顺序，以及 **节点多公网 IP** 的产品约束与实现方案。技术细则仍以 [施工报告.md](施工报告.md) 为规格源；落地新能力时需先增订施工报告再写代码。

**读者**：产品、运营、研发。  
**更新**：2026-12-29

---

## 1. 定位复核：现在是什么、不是什么

| 维度 | Shield 现状（已上线/MVP） | 类 CDNFly 常见预期 |
| --- | --- | --- |
| 核心链路 | 客户实例 → 密钥 → 转发规则 → 接入节点 GOST → 源站；SDK 只连 `127.0.0.1` + 本地端口 | 站点加速、L7 缓存、回源策略、证书批量 |
| 多租户 | `operator` / `customer` 两套 UI；开放注册开关 | 客户管理、套餐、续费、工单、用量账单 |
| 节点 | 全局共享池；信任 + 心跳 + 端口交集调度 | 线路分组、独享、权重、地域策略 |
| 配额 | 创建实例时复制「试用默认」；续期/提配额无运营 UI | 套餐绑定、到期自动停、后台一键转正 |
| SDK | 控制台下载 zip；安装时可 Docker 编 Windows/Linux 库（见 PR #631） | 全平台预编译 + 版本管理 + 可选运营上传 |
| 主控网络 | **仅 IPv4** 对外（80/443）；无 IPv6 面板 | 视产品而定 |

**结论**：当前系统是 **游戏 SDK 隧道的可部署技术底座 + 简化运营台**，不是可直接对标 CDNFly 卖套餐的成品。差距主要在 **运营产品层（客户/套餐/节点组）** 与 **节点地址模型（多 IP）**，而非单点 bug。

---

## 2. 你已确认的网络假设（写入规格的前提）

### 2.1 主控（控制面）

- 对外 **只有 IPv4**（面板、CDN 回源、`/v1/session` 由主控域名或 IPv4 提供）。
- 不要求主控配置 IPv6。

### 2.2 接入节点（允许的组合）

| 情况 | 是否允许 | 说明 |
| --- | --- | --- |
| 仅 IPv4 公网（可多条 v4） | **允许** | 必须至少有一条 IPv4 拨号地址 |
| IPv4 + IPv6 公网（各可多条） | **允许** | v6 为增强可达性，不能替代 v4 |
| **仅 IPv6、无 IPv4** | **不允许** | 与现规格一致：创建节点时若仅有 v6 拨号应返回 400 |

### 2.3 与现实现状的差异（关键）

现表 `access_nodes` **每个逻辑节点**仅：

- 1× `dial_addr`（IPv4）+ 1× `egress_ip`
- 可选 1× `dial_addr6` + 1× `egress_ip6`
- 1× `host`（证书 CN，全局唯一）

`/v1/session` 对每个节点最多生成 **2 个** `accessPoints`（一个 v4 拨号、一个 v6 拨号）。**无法**表达「同一节点 3 条电信/联通/移动 IPv4 都要给客户端选」。

**临时变通（不推荐长期使用）**：同一物理机创建 **多个逻辑节点**（不同 `host` + 不同 `dialAddr`），各跑一份 node-agent 或后续合并为单 agent 多实例。缺点：`host` 唯一、运维割裂、规则端口仍全局唯一，易混淆。

---

## 3. 节点多公网 IP — 建议方案

### 3.1 目标

- 一个 **逻辑节点** 对应一台（或一组）机器、**一张**节点服务端证书（同一 `host` / SPKI）。
- **多条拨号地址**（多个 IPv4、多个 IPv6）全部进入 `accessPoints`，SDK 可按策略连接任一地址（证书校验仍用 `spkiSha256`）。
- 创建节点时校验：**至少一个 IPv4 拨号**；禁止「拨号地址列表中无任何 IPv4」。
- 拨号地址 **全局唯一**（与现 `dial_addr` 冲突语义一致），禁止与别节点重复。

### 3.2 数据模型（建议迁移 `002_node_addresses.sql`）

新增表（示意）：

```sql
CREATE TABLE node_dial_addresses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  node_id uuid NOT NULL REFERENCES access_nodes(id) ON DELETE CASCADE,
  addr inet NOT NULL UNIQUE,
  sort_order int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX node_dial_addresses_node_idx ON node_dial_addresses (node_id, sort_order);
```

- `access_nodes.dial_addr` / `dial_addr6`：**过渡期**保留，与表中「第一个 v4 / 第一个 v6」同步，或只读镜像，避免一次改断 node-agent。
- **出口 IP**（源站日志用）：可另表 `node_egress_addresses` 或 JSON 列表；**不**参与 SDK 拨号，仅运营展示与验收文档。

限制（可配置上限，建议首版）：

- 每节点 IPv4 拨号：1–16 条  
- 每节点 IPv6 拨号：0–16 条  
- 合计拨号 ≤ 32

### 3.3 API 变更

**创建节点** `POST /v1/operator/nodes`（增订字段，与旧字段兼容）：

```json
{
  "name": "bj-01",
  "host": "node-bj.example.com",
  "region": "华北",
  "isp": "电信",
  "dialAddrs": ["203.0.113.10", "203.0.113.11", "198.51.100.2"],
  "dialAddrs6": ["2001:db8::1"],
  "egressIps": ["203.0.113.10", "198.51.100.2"],
  "egressIps6": ["2001:db8::1"]
}
```

校验顺序建议：

1. `dialAddrs` 非空且至少一条为 IPv4（`Unmap` 后）。  
2. 若提供 `dialAddrs6`，每条为 IPv6 且与 v4 不同族。  
3. 禁止仅 `dialAddrs6`、无 v4。  
4. 全部地址过现网「拒绝回环/组播/未指定」规则；`addr` 全局唯一。

**列表/详情**：返回 `dialAddrs[]`、`dialAddrs6[]`（及 egress 列表）。

**会话引导** `GET/POST /v1/session`：

- `buildSessionAccessPoints`：对每个合格节点，对其 **每一条** 拨号地址生成一条 `accessPoints`（`host`、`region`、`spkiSha256` 相同，`dialAddr` 为各地址文本）。
- `pickSessionAnchorNode` 逻辑可不变（仍按端口交集选锚点）；客户端可从完整 `accessPoints` 列表故障转移。

**node-agent**：仍只听 `:<node_port>`，**无需**感知具体公网 IP 列表（现规格已如此）。

### 3.4 控制台

- 节点创建：多行输入或「添加 IPv4 / 添加 IPv6」动态表单。  
- 列表：主 IP +「+N」展开或弹层显示全部拨号地址。  
- 文案明确：**主控仅 IPv4**；节点至少一条 IPv4；v6 可选。

### 3.5 实施顺序（建议独立 PR 栈）

1. 迁移 + 后端创建/列表 + 引导多 `accessPoints` + 回归测试（P 序列）。  
2. 控制台表单。  
3. `node.sh` / 文档：说明多 IP 在面板上一次录入即可，agent 仍一条安装命令。

---

## 4. 运营化能力 — 需求清单与优先级

### P0（不做很难对外卖「客户自助」）

| 编号 | 能力 | 现状 |
| --- | --- | --- |
| O-1 | **客户管理**：列表、冻结登录、删除（及实例策略） | 无 |
| O-2 | **实例运营**：续期、改设备/并发/带宽、代停用/启用 | 仅客户自封；续期靠改库 |
| O-3 | **套餐语义**：全局默认 + 按客户默认 + 按实例覆盖 | 仅全局「试用默认」 |
| O-4 | **节点组**：公共池 / 独享组；实例绑定组；引导与心跳按组过滤 | 全局共享 |
| O-5 | **SDK 安装即下载**（Windows/Linux 库 + SessionURL） | PR #631；移动库仍要 AAR/xcframework 注入 |

### P1（接近商用体验）

| 编号 | 能力 |
| --- | --- |
| O-6 | 用量视图：会话数、设备数、带宽占位；导出 |
| O-7 | 审计日志：运营改配额、信任节点、冻客户 |
| O-8 | 告警：节点离线、实例即将到期（邮件/Webhook） |
| O-9 | 密码重置 / 运营代改密 |
| O-10 | CDN 域名向导：`SHIELD_SDK_SESSION_URL`、证书 SAN 与文档一致 |

### P2（可选）

计费对接、回源盾拓扑产品化、主控 HA、合规页（条款/隐私）。

---

## 5. 其它复核补遗（易漏点）

1. **节点共享**：所有已信任节点参与 **全部** 客户实例调度，除非做 O-4 节点组。  
2. **`node_port` 20000–20999 全平台唯一**：多客户规则占同一端口池，运营需关注耗尽。  
3. **注册关闭** 不影响已有客户；**无**按客户停用。  
4. **重启**：`network_mode: service:proxy` 时须 `restart proxy control` 一起。  
5. **邮件验证** 开关可保存，注册接口仍为 **501**（无发信器）。  
6. **clink `libclink.dll`**：除 SessionURL 外，常需按实例 `-ldflags InstanceID=`；`shield.dll` 可运行时传 instance+key。  
7. **`main` 分支 CI**：曾因 `proof/tcpaccept` 使用已弃用 `Temporary()` 失败；已在 #631 分支修复，合并后 `main` 应恢复绿。

---

## 6. 推荐路线图（简图）

```mermaid
flowchart LR
  subgraph now [当前可交付]
    A[控制面 install.sh]
    B[客户实例与规则]
    C[全局节点池]
    D[SDK 下载 zip]
  end
  subgraph phaseA [Phase A 运营化]
    O1[客户与实例运营]
    O4[节点组]
    N1[多拨号 IP]
  end
  subgraph phaseB [Phase B]
    M[用量与告警]
    S[SDK 移动包流水线]
  end
  now --> phaseA --> phaseB
```

**建议落地顺序**：**N1 多拨号 IP**（与你机房模型强相关）与 **O-1/O-2**（转正与续费）可并行；**O-4 节点组** 依赖多 IP 稳定后再做独享线路更顺。

---

## 7. 文档与规格维护

| 变更类型 | 动作 |
| --- | --- |
| 新产品行为 | 先改 [施工报告.md](施工报告.md) §1/§9/§14，再实现 |
| 运维步骤 | 改 [operator-guide.md](operator-guide.md)、[README.md](../README.md) |
| 本报告 | 阶段验收后更新 §4/§6 状态 |

---

## 8. 当前进行中的工程项

| 项 | 说明 |
| --- | --- |
| PR [#631](https://github.com/freejbgo/SDK/pull/631) | 安装时 Docker 自动编译 SDK 库；含 staticcheck 修复 |
| 本文档 | 产品与节点多 IP 方案，待评审后排期 P 序列 |

---

**下一步建议（需你确认优先级）**：

1. 是否 **先做「节点多拨号 IP」**（第二节约束 + 第三节方案）？  
2. 还是 **先做运营台 O-1/O-2**（客户冻结 + 实例续期改配额）？  

确认后可按施工报告惯例拆 P 任务逐行合并实现。