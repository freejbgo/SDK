# Shield 产品开发报告（运营化与节点地址）

本文档对照 **CDNFly 类商用融合/CDN 运营台** 的预期，说明当前仓库能力边界、缺口、建议迭代顺序，以及 **节点多公网 IP** 的产品约束与实现方案。技术细则仍以 [施工报告.md](施工报告.md) 为规格源；落地新能力时需先增订施工报告再写代码。

**读者**：产品、运营、研发。  
**更新**：2026-12-31（N1 多地址与拨号上限 256/256/512、施工报告 P 表与 §6 库表同步）  
**部署前提**：**全新安装**——旧环境整站删除后重装；**不做**旧库在线升级、字段双写或与历史节点并存。日常安装/升级命令与删库陷阱见 [install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。  
**关联 PR**：#631 SDK zip、#633 N1、#634–#640 运营（O-1～O-4）、#661–#662 代客实例与规则 UI、#664 客户代登、#666 客户列表分页、#665 审计文案、#663 开发报告同步均已合并 `main`

---

## 0. 执行摘要（给决策用）

| 问题 | 结论 |
| --- | --- |
| 这是不是 CDNFly 同级成品？ | **不是**。隧道 + 运营台（客户/实例/默认套餐/节点组）已可用；仍缺用量账单、工单、CDN 产品层等。 |
| 后台是不是只有管理员模式？ | **否**。运营可代做客户实例侧能力（建删实例、密钥、规则等）；客户仍有自助台。 |
| 控制台 SDK 从哪来？ | **仅** CI 全平台 `shield-sdk.zip` → `install.sh` 写入 `deploy/sdk/`；镜像不内置；无包则安装/启动失败。 |
| Android/iOS 之外还有哪些？ | **Flutter、Unity、鸿蒙 Next、uni-app（文档）、Cocos（文档）**、Windows PC、Linux 冒烟库；见 **§9.0**。 |
| 移动库要不要单独发给客户？ | **产品上是不要**。一个 `shield-sdk.zip` 内含原生库 + 各引擎目录，且 AAR/xcframework **自动写入**插件路径。 |
| 节点多公网 IP / v6？ | 主控 **仅 IPv4**；节点 **至少一条 IPv4**，可有 **多条 v4 + 多条 v6**；**禁止纯 v6 节点**。**N1 已上 main**（`dialAddrs[]`）。 |
| `migrations/*.sql` 是不是旧站升级？ | **不是**。`001`–`010`（随嵌入包增长）只在 **空库** 上按序 **建表/改表**；**不支持**旧生产库原地升级。删库重装 → `migrate` → 控制台/API 重建。 |
| 试用设置怎么转正？ | 全局试用默认只影响**新建实例**；老客户用 **O-3** 设客户默认、**O-2** 改已有实例。 |
| 建议先做什么？ | **① 打 `v*` 发首个全平台 SDK Release + `install.sh` 验收** → **② 配置 SMTP**（自助忘密 + 告警邮件）→ P2 计费/合规等。 |

---

## 1. 定位复核：现在是什么、不是什么

| 维度 | Shield 现状（已上线/MVP） | 类 CDNFly 常见预期 |
| --- | --- | --- |
| 核心链路 | 客户实例 → 密钥 → 转发规则 → 接入节点 GOST → 源站；SDK 只连 `127.0.0.1` + 本地端口 | 站点加速、L7 缓存、回源策略、证书批量 |
| 多租户 | `operator` / `customer` 两套 UI；开放注册开关 | 客户管理、套餐、续费、工单、用量账单 |
| 节点 | 公共池 + **独享组**（O-4）；信任 + 心跳 + 端口交集调度 | 权重、更细地域策略 |
| 配额 | 全局试用 → 客户默认（O-3）→ 单实例（O-2）；运营台可改 | 计费周期、自动续费 |
| SDK | CI 全平台 `shield-sdk.zip` → `install.sh` → 控制台下载（见 §9） | 装完即下全平台库，无需手工发移动包 |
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

### 2.3 节点地址模型（已落地）

- 拨号与出口在 **`node_dial_addresses` / `node_egress_addresses`**；`access_nodes` 只保留 `host`（证书 CN，全局唯一）与运维字段。
- 运营 API 使用 **`dialAddrs` / `dialAddrs6` / `egressIps` / `egressIps6`** 四列表；至少一条 IPv4 拨号；禁止纯 v6 节点。
- `/v1/session` 对每条合格拨号地址各生成一个 `accessPoints` 元素（`dialAddr` 仍为单地址字符串）。
- 单节点拨号条数上限（与施工报告 §9.9 一致）：IPv4 **256**、IPv6 **256**、合计 **512**；超出 `code=address_limit`。

---

## 3. 节点多公网 IP — 建议方案

### 3.1 目标

- 一个 **逻辑节点** 对应一台（或一组）机器、**一张**节点服务端证书（同一 `host` / SPKI）。
- **多条拨号地址**（多个 IPv4、多个 IPv6）全部进入 `accessPoints`，SDK 可按策略连接任一地址（证书校验仍用 `spkiSha256`）。
- 创建节点时校验：**至少一个 IPv4 拨号**；禁止「拨号地址列表中无任何 IPv4」。
- 拨号地址 **全局唯一**（`node_dial_addresses.addr` 唯一，冲突码 `dial_addr_taken`），禁止与别节点重复。

### 3.2 数据模型（schema 版本 `002_node_addresses.sql`）

**原则**：拨号地址只存子表；`access_nodes` **不再**保留 `dial_addr` / `dial_addr6` / `egress_ip` / `egress_ip6` 列。`002` 在 **空库** 上于 `001` 之后执行：建子表并 **DROP** 上述列；**没有**从旧列拷贝数据、也没有双写。文件名叫 migration 仅表示 **安装顺序**，不是「旧库在线升级工具」。

```sql
CREATE TABLE node_dial_addresses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  node_id uuid NOT NULL REFERENCES access_nodes(id) ON DELETE CASCADE,
  addr inet NOT NULL UNIQUE,
  sort_order int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX node_dial_addresses_node_idx ON node_dial_addresses (node_id, sort_order);

-- 可选：出口展示（不参与 SDK 拨号）
CREATE TABLE node_egress_addresses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  node_id uuid NOT NULL REFERENCES access_nodes(id) ON DELETE CASCADE,
  addr inet NOT NULL,
  sort_order int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);
```

- **绿场**：`control migrate` 在空库上顺序执行即可；运营重装主控后 **重新创建节点**、节点上 **重新执行** `node.sh`。

上限（与 `control/internal/nodedial/limit.go` 及施工报告 §9.9 一致）：

- `dialAddrs` 最多 **256** 条（IPv4）  
- `dialAddrs6` 最多 **256** 条（IPv6）  
- 两列表合计最多 **512** 条

### 3.3 API 变更

**创建节点** `POST /v1/operator/nodes`（**仅**接受 `dialAddrs` / `egressIps` / `dialAddrs6` / `egressIps6` 数组；**拒绝**已删除的单字段 `dialAddr` / `dialAddr6` / `egressIp` / `egressIp6` 及未知 JSON 键）：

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

### 3.5 实施状态

**已在 `main`**：`002` 子表、运营/引导 API、控制台多行录入与条数校验、`DELETE` 节点递增 `config_epoch`（P859）、拨号上限（P860）。`node.sh` / node-agent 仍不感知拨号列表；绿场重装后通过 API 一次性录入全部 IP。

---

## 4. 运营化能力 — 需求清单与优先级

### P0（不做很难对外卖「客户自助」）

| 编号 | 能力 | 现状 |
| --- | --- | --- |
| O-1 | **客户管理**：列表、冻结登录、删除（及实例策略） | **已合并**（#637） |
| O-2 | **实例运营**：续期、改设备/并发/带宽、代停用/启用；**代建/删实例**；代管密钥与转发规则（含控制台新建规则） | **已合并**（#637、#661、#662） |
| O-3 | **套餐语义**：全局默认 + 按客户默认 + 按实例覆盖 | **#638** 客户默认；实例覆盖见 O-2 |
| O-4 | **节点组**：公共池 / 独享组；实例绑定组；引导与心跳按组过滤 | **已合并 #639**；运营台 #640 |
| O-5 | **SDK 安装即下载（全平台一个 zip）** | **已合 main**：CI 合并 zip + `install` 下载/校验/默认重链 PC；离线见 [sdk-release-ops.md](sdk-release-ops.md) §3 |

### P1（接近商用体验）

| 编号 | 能力 |
| --- | --- |
| O-6 | 用量视图：会话数、设备数、带宽占位；导出 | **已合并**（#643） |
| O-7 | 审计日志：运营改配额、信任节点、冻客户 | **已合并**（#645） |
| O-8 | 告警：节点离线、实例即将到期（邮件/Webhook） | **已合并**（#646/#648/#649） |
| O-9 | 密码：运营代改密 + 客户邮件自助重置；可选注册邮箱验证 | **已合并**（#647/#649/#658）；`008` SMTP + `009` 验证与备份 |
| O-10 | CDN 域名向导：`SHIELD_PANEL_PUBLIC_URL`、运营台安装提示 | **已合并**（#642） |

### P2（可选）

计费对接、回源盾拓扑产品化、主控 HA、合规页（条款/隐私）。

---

## 5. 与 CDNFly 式产品的能力对照（细项）

下列是「客户/运营日常使用」维度，便于评审还差多少才能对外卖。**与 CDNFly 对照的是运营控制台能力，不是 Shield 的 SDK 隧道产品形态**（见 [operator-guide.md](operator-guide.md) CDN 回源说明）。本表随 main 能力更新（§4 P0/P1 已落地项应与此一致）。

### 5.1 运营侧

| 能力 | CDNFly 类 | Shield 现状 | 缺口编号 |
| --- | --- | --- | --- |
| 客户注册与登录 | 有 | 有（可关注册；可选邮箱验证 + SMTP） | — |
| 客户列表、搜索 | 有 | **有**（运营台客户列表，**分页**；暂无搜索） | P2 |
| 冻结/删除客户 | 有 | **有** | — |
| 套餐/计费周期 | 有 | 全局试用默认 + **按客户默认** + **按实例覆盖**；**无在线计费/包月自动续费**（人工收款开通） | P2 |
| 单客户改配额、续期 | 有 | **运营台改实例三限、续期、停用/启用** | — |
| 代客户建删实例、密钥与规则 | 常见 | **有**（客户列表/实例页代建；列表删除；管理页与客户详情同能力） | — |
| 以客户身份进自助台 | 可选 | **有**（客户列表「以客户身份进入」+ 顶栏退出；审计 `customer.impersonate`） | — |
| 节点线路、多 IP | 常见 | 每节点多拨号 IPv4 行录入（N1）；引导多接入点 | — |
| 节点独享/分组 | 常见 | **节点组 + 实例绑定组** | — |
| 证书/域名向导 | 有 | **运营台 CDN/`SHIELD_PANEL_PUBLIC_URL` 向导** + 文档 | — |
| 邮件 / 忘密 / 告警 | 常见 | SMTP + 忘密、可选验证邮件、Webhook/邮件告警 | — |
| 数据库备份 | 常见 | **定时全库 `pg_dump` + 立即备份**（路径/时间/保留可配） | — |
| 审计日志 | 可选 | **有**（改配额、信任节点、冻客户等） | — |
| 工单/消息 | 可选 | **不做** | — |
| 用量/带宽报表 | 有 | **会话/配额视图 + CSV**；带宽实测未做 | P2 |
| 主控 HA / 多机集群 | 可选 | **不做**（单机主控） | P2 |

### 5.2 客户侧

| 能力 | CDNFly 类 | Shield 现状 |
| --- | --- | --- |
| 自助注册 | 有 | 有（运营开关；可要求邮箱验证） |
| 实例/密钥/规则 | 有 | 有（实例详情可 **新建/改/删** 转发规则） |
| SDK 下载 | 全平台包 | 控制台 **shield-sdk.zip**（须 `v*` 发版或 install 下载全包，§9） |
| 自助改密 | 有 | **忘记密码**（邮件链接） |
| 账单/自助续费 | 有 | **无**；续期由运营在后台操作（人工包月） |

### 5.3 技术链路（Shield 已具备）

- 实例隔离：独立客户端 CA、独立 `node_port`、会话证书。  
- 接入：GOST TLS + 双向认证 + 按规则回源。  
- SDK：clink 兼容 + `Shield_*`；SessionURL 链入。  
- 安装：`install.sh` 一条命令主控（节点独立 `node.sh`）。

---

## 6. 角色与典型流程（现状）

### 6.1 运营（operator）

1. `install.sh` 装主控（绿场 migrate 至当前 schema，见文首迁移说明）→ 登录运营后台。  
2. **系统设置**：品牌、开放注册、试用默认、可选 **SMTP/忘密/邮箱验证**、**数据库备份**、告警 Webhook/运营邮箱、**CDN 公网 URL 向导**。  
3. **客户**：列表、冻结/解冻、按客户默认配额（新实例继承）、**代建实例**。  
4. **节点 / 节点组**：创建节点（可多行拨号 IP）→ 安装 `node.sh` → 心跳 → **信任**；实例绑定节点组。  
5. **实例**：页顶或客户行 **代建**；列表 **续期、改三限、代停用/启用、删除**；管理页 **密钥与转发规则**（与客户自助相同，含新建规则）。  
6. **用量 / 审计 / 告警**：用量导出、操作审计、节点离线与即将到期通知。  
7. **下载 SDK**：与客户相同入口（**全平台 zip**，§9）。

### 6.2 客户（customer）

1. `/register` 注册（需运营打开注册）；若开启邮箱验证则收邮件点链后再登录。  
2. **实例** → 创建实例 → **密钥** → **转发规则**（源站 host:port）。  
3. 下载 SDK → 集成；`Shield_Init(实例UUID, key)` 或 clink + InstanceID；游戏只连 `127.0.0.1`。  
4. 停用实例：**自己**停用；过期后须运营续期后才能再启用。  
5. **忘记密码**：邮件重置（SMTP 已配时）。

### 6.3 仍非本版目标 / 明确不做

- **在线计费、客户自助续费、账单页**：商用可走 **人工包月** + 运营台续期（§4 P2）。  
- **工单、站内消息**。  
- **传统 L7 全站 CDN 产品层**（缓存/WAF/站点加速控制台）：Shield 是 SDK + 隧道；前面 CDN 仅 **HTTPS 回源主控**（operator-guide）。  
- **主控 HA**（多机主从/故障切换）：当前 **单机主控**。

---

## 7. 配额与「试用」语义（转正）

- 系统设置里「试用」默认 = **此后新建实例**的 `device_limit`（设备数上限）、`bandwidth_mbps`、`expire_at` 天数，以及 **默认可建应用数** `trial_max_instances`；`concurrency_limit` 与 `device_limit` 同步，不再单独配置。  
- **已存在实例不会随设置改变**（施工报告 P117）。  
- 长期客户：应通过 **O-2** 在后台改实例行，或 **O-3** 给客户绑定默认套餐；不应依赖把试用天数改成 3650 糊弄。  
- 到期：`expire_at` 过期后 session 失败；`status=expired/disabled` 行为见施工报告。

---

## 8. 节点与调度（复核）

- **共享 / 分组**：默认公共池；实例绑定节点组后仅组内心跳合格节点参与引导（O-4）。  
- **选点**：当前实例规则 `node_port` 与节点 `listen_ports` 交集最大者优先；`accessPoints` 列出所有能服务该实例的节点。  
- **多 IP**：节点多拨号地址（N1）→ 引导多 `accessPoints`。  
- **纯 v6 节点**：规格禁止；与 §2.2 一致。

---

## 9. 统一全平台 SDK（**必须一起建**）

### 9.0 支持的平台与引擎矩阵

| 交付对象 | 包内目录 | 核心产物 | 说明 |
| --- | --- | --- | --- |
| **Windows PC** | `windows/` | `shield.dll`、`libclink.dll`、头文件 | 主控 Docker / CI ubuntu + mingw |
| **Linux x64** | `linux-x64/` | `libclink.so` | 开发/冒烟；生产手游不走 Linux |
| **Android 原生** | `android/` | `shield-mobile.aar` | gomobile；API 21+ |
| **iOS 原生** | `ios/` | `ShieldMobile.xcframework` | 仅 macOS CI |
| **Flutter** | `flutter/shield_clink/` | 插件 + `example/` | AAR 在 `example/android/app/libs/`；xcframework 在 `ios/Frameworks/` |
| **Unity** | `unity/` | `Runtime/ShieldTunnel.cs`、`Plugins/**` | AAR 在 `Plugins/Android/libs/`；xcframework 在 `Plugins/iOS/` |
| **鸿蒙 HarmonyOS** | `harmonyos/clink_entry/` | DevEco 工程 + NAPI | AAR 在 `entry/libs/`；见 `INTEGRATION.md` |
| **uni-app** | `docs/mobile-unity-uniapp.md` | 文档 + 与 Android/iOS 相同 AAR/xcframework 路径说明 | 无单独二进制的「第五套库」 |
| **Cocos** | `cocos/README.md` | 接入说明 | 嵌入移动 AAR/xcframework |
| **文档** | `docs/` | `platform-integration.md`、`sdk-core-v2-clink.md` 等 | 与仓库同步副本 |

**原则**：游戏进程只连 **`127.0.0.1` + SDK 本地端口**；`SessionURL` 指向主控；**源站地址不出现在客户端 UI**。返回值约定：**150** 就绪、**0** 失败、**170** 密钥/实例无效。

### 9.1 产品要求（你的结论是对的）

控制台下载的 `shield-sdk.zip` **必须**同时含：

- `windows/*.dll`  
- `android/shield-mobile.aar`  
- `ios/ShieldMobile.xcframework`  
- `linux-x64/libclink.so`（开发/冒烟）  
- `flutter/`、`unity/`、`harmonyos/`、`cocos/`（引擎薄绑定与示例，**不是**只有 README）  
- `docs/*`（含 uni-app）

**不允许**「主控只编 PC，移动库运营另发」的运营模式。

### 9.2 为何之前写「移动库另建」（技术事实，不是产品目标）

| 平台 | 在主控 Linux Docker 内单阶段编译 | 说明 |
| --- | --- | --- |
| Windows | 可以 | mingw |
| Linux | 可以 | CGO |
| Android | 可以但需 Android SDK + JDK + gomobile | 镜像大、首编慢；适合放在 **CI ubuntu job** |
| iOS | **不能** | 仅 macOS + Xcode（`bind_ios.sh` 非 Darwin 即失败） |

**正确做法**：一条 **`sdk-release` 流水线**（ubuntu + macos）→ **同一个** `pack-sdk.sh` 合并 → GitHub Release → `install.sh` 下载到 **deploy/sdk 挂载**（控制镜像不内置 SDK）。

详见 **[sdk-unified-pack.md](sdk-unified-pack.md)**；仓库已添加 `.github/workflows/sdk-release.yml`（合入 `main` 后每次推送可产出 artifact `shield-sdk-unified`）。

### 9.3 与 install.sh / #631 的关系

| 阶段 | 行为 |
| --- | --- |
| **install.sh** | 下载 Release 全包 → `verify-sdk-zip-contents.sh` → **默认**重链 Win/Linux SessionURL → `deploy/sdk/` |
| **CI `sdk-release.yml`** | ubuntu：win+linux+android；macos：ios；artifact `shield-sdk-unified` |
| **`stage-sdk-engine-bindings.sh`** | 引擎目录 + wire AAR/xcframework 进 Flutter/Unity/鸿蒙 |
| **control 镜像** | 仅 `control` 二进制；无 sdk-builtin 半成品 |
| **维护脚本** | `pack-sdk.sh` 供 CI / install 重链 PC；**不是**无主控 Release 时的客户交付路径 |

### 9.6 一键打包脚本链路（实现状态）

```
install.sh 或本地
  └── scripts/pack-sdk.sh
        ├── cp sdk-release/ + docs/
        ├── stage-sdk-engine-bindings.sh (stage)
        ├── build-sdk-release-binaries.sh (win/linux/android; ios 由 CI 注入)
        ├── stage-sdk-engine-bindings.sh wire
        └── zip → deploy/sdk/shield-sdk.zip + shield-sdk.json
```

`pack-sdk.sh` 在 CI 与 install 重链 PC 时调用 `stage-sdk-engine-bindings.sh`（demo 引擎目录）。

### 9.4 InstanceID / SessionURL

- **SessionURL**：全站一份；`install.sh` 默认重链 Win/Linux 库（`SHIELD_PANEL_PUBLIC_URL` / IP）。  
- **InstanceID**：clink 单参 DLL 常按实例链入；**shield.dll** 运行时传 UUID。下载页继续提示实例 UUID。

### 9.5 验收

- zip 大小明显大于 6 KiB（仅引擎+文档时约 **100 KiB+**；含 AAR/xcframework 时 **数十 MB**）。  
- `unzip -l` 必须见：`flutter/shield_clink`、`unity/Runtime`、`harmonyos/clink_entry`，且 CI 全包含非零 `android/*.aar`、`ios/ShieldMobile.xcframework`。  
- 客户下载一次即可交付 Android/iOS/Flutter/Unity/鸿蒙 同学，无需再找运营要库。

---

## 10. 其它复核补遗（易漏点）

1. **节点共享**：所有已信任节点参与 **全部** 客户实例调度，除非做 O-4 节点组。  
2. **`node_port` 14336–65535 全平台唯一**（51200 槽位）：多客户规则占同一端口池，运营需关注耗尽。  
3. **注册关闭** 不影响已有客户；**无**按客户停用。  
4. **重启**：`network_mode: service:proxy` 时用 **`scripts/compose-reload-proxy-control.sh`**（勿 parallel `restart proxy control`）。  
5. **邮件验证** 开关可保存，注册接口仍为 **501**（无发信器）。  
6. **clink `libclink.dll`**：除 SessionURL 外，常需按实例 `-ldflags InstanceID=`；`shield.dll` 可运行时传 instance+key。  
7. **`main` 分支 CI**：`proof/tcpaccept` staticcheck 与 race 超时已在 #631 修复；发版前建议本地跑 `scripts/no-docker-gate.sh`。

---

## 11. 推荐路线图（简图）

```mermaid
flowchart LR
  subgraph now [当前可交付]
    A[控制面 install.sh]
    B[客户实例与规则]
    C[全局节点池]
    D[SDK 下载 zip]
  end
  subgraph phaseA [Phase A]
    O1[客户与实例运营]
    O4[节点组]
    N1[多拨号 IP]
    S9[sdk-release 全平台 zip]
  end
  subgraph phaseB [Phase B]
    M[用量与告警]
  end
  now --> phaseA --> phaseB
```

**建议落地顺序**：

1. **S9 已合 main**：打 `v*` 发 Release，`install.sh` 写入 `deploy/sdk/`（与「一起建」一致）。  
2. **N1** 与 **O-1/O-2** 可并行（你机房多 IP + 客户转正）。  
3. **O-4** 在 N1 之后做独享线路更顺。

---

## 12. 文档与规格维护

| 变更类型 | 动作 |
| --- | --- |
| 新产品行为 | 先改 [施工报告.md](施工报告.md) §1/§9/§14，再实现 |
| 运维步骤 | 改 [operator-guide.md](operator-guide.md)、[README.md](../README.md) |
| 本报告 | 阶段验收后更新 §4/§6 状态 |

---

## 13. 当前工程项状态

| 项 | 状态 | 说明 |
| --- | --- | --- |
| 全平台 SDK zip（#631） | **已合并 main** | `sdk-release.yml`、`install.sh`、绿场 `deploy/sdk`、无镜像内置包 |
| 首发 Release `v*` | **待运营** | Actions 已可开；打 `v*` 跑 **SDK unified pack**；装主控设 `SHIELD_SDK_RELEASE_TAG` |
| N1 多拨号 IP | **已合并**（#633 + 控制台多行表单） | API + 运营台创建节点 |
| O-1 客户管理 | **已合并**（#637） | `/operator/customers` |
| O-2 实例运营 | **已合并**（#637） | PATCH 配额/续期 + 代停启 |
| O-3 客户默认套餐 | **已合并**（#638） | `004` + 新建实例 COALESCE |
| O-4 节点组 | **已合并**（#639/#640） | `005` + 引导按组 + 运营台 |
| O-6 用量 | **已合并**（#643） | `/operator/usage` + CSV |
| O-7 审计 | **已合并**（#645） | `006` + `/operator/audit` |
| O-10 CDN 向导 | **已合并**（#642） | 系统设置 `SHIELD_PANEL_PUBLIC_URL` |
| O-8 告警 | **已合并**（#646/#648/#649） | 控制台 + Webhook + 可选邮件（`008`） |
| O-9 密码 | **已合并**（#647/#649） | 运营代改密 + 客户邮件自助重置 |

---

## 14. 附录 A：对话需求追溯（你提过的问题 → 报告章节）

| 你的关注点 | 章节 |
| --- | --- |
| 下载 zip 只有 README | §0、§9、§9.5 |
| 是否多租户 / 客户后台 | §1、§6 |
| 试用默认 vs 长期客户配额 | §7、O-2/O-3 |
| 客户开启/停用/删除 | §4 O-1、§5.1 |
| 节点是否全用户共享、能否按实例隔离 | §8、O-4 |
| 装主控即下载 SDK、不要手编 GitHub | §9.3、§9.6、O-5 |
| 移动库必须和 PC 一起建 | §9.2 |
| Flutter/Unity/鸿蒙 叫什么、要不要进包 | §9.0、§9.1 |
| 和 CDNFly 差距、还缺什么 | §1、§4、§5 |
| 主控 IPv4、节点多 IP、v4+v6、禁止纯 v6 | §2、§3 |
| 一键打包全部引擎 | §9.0、§9.6、[sdk-unified-pack.md](sdk-unified-pack.md) |
| 运营发版与装主控步骤 | [sdk-release-ops.md](sdk-release-ops.md) |

---

## 15. 附录 B：`shield-sdk.zip` 目标目录清单（合并 #631 + CI 后）

```text
shield-sdk.zip
├── README.md
├── windows/          # shield.dll, libclink.dll
├── linux-x64/        # libclink.so
├── android/          # shield-mobile.aar
├── ios/              # ShieldMobile.xcframework
├── flutter/
│   └── shield_clink/ # 插件 + example（libs/Frameworks 已 wire）
├── unity/
│   ├── Runtime/
│   └── Plugins/      # Android/libs + iOS xcframework + ShieldUnityBridge.mm
├── harmonyos/
│   ├── clink_entry/  # DevEco 工程
│   └── napi/         # NAPI 示例
├── cocos/            # README.txt + native-bridge/ 示例
├── uni-app/          # README.txt
└── docs/
    └── sdk-integration-guide.md   # 客户唯一长文档；各目录 README.txt 指向章节 A–I
```

控制台元数据：`deploy/sdk/shield-sdk.json`（version、sha256、sizeBytes）；UI 展示 SessionURL 与平台列表（含 cocos/uni-app）。

---

## 16. 附录 C：与 CDNFly 式「卖套餐」仍缺的能力（汇总）

1. **客户生命周期**：注册 → 套餐 → 续费 → 冻结/注销（O-1、O-3）。  
2. **实例运营台**：改设备数/并发/带宽/到期日，无需改数据库（O-2）。  
3. **节点产品化**：公共池 vs 独享组；按客户/实例绑定（O-4）。  
4. **线路产品化**：单节点多拨号 IP 进 `accessPoints`（N1）。  
5. **可观测与计费**：用量、带宽、告警、导出（O-6～O-8）。  
6. **L7/CDN 能力**：Shield 第一版刻意不做；与 CDNFly 站点加速不是一条产品线。  

以上项均需在改代码前 **先增订 [施工报告.md](施工报告.md)**，再按 P 序列拆 PR，避免与现网验收用例冲突。

---

## 17. FAQ：不能在同一台 Linux 主控上编译的平台怎么办？

**不能在同一条 Docker 命令里编的主要是 iOS**（Apple 工具链仅 macOS）；Android 可以在 Linux 上编，但镜像大、首编慢，适合放在 CI 而非每台客户主控。

**产品上的「一起打包」**指的是客户只拿 **一个 `shield-sdk.zip`**，不是强迫在你的 CentOS 上编 iOS。

| 步骤 | 谁来做 | 结果 |
| --- | --- | --- |
| 1 | **CI**（ubuntu 编 win/linux/android + macos 编 ios） | artifact / Release 里的**全平台 zip** |
| 2 | **`install.sh` 装主控** | 下载 CI 全包 → 校验 → 默认重链 PC SessionURL → `deploy/sdk/` |
| 3 | 控制台下载 | 客户从主控拉取 **同一份** `shield-sdk.zip` |

若无 Release：`install.sh` **失败**；仅允许预置全量 zip + `SHIELD_SDK_SKIP_FETCH=1`。

---

## 18. FAQ：节点多公网 IP 现在怎么处理的？

**结论：N1 已在 main（#633）。** 一个逻辑节点、一个 `host`/证书，**每条拨号 IP 各一条 `accessPoint`**；API 使用 `dialAddrs` / `dialAddrs6` 数组。

| 你的规则 | 文档/规格 | 现网代码（main） |
| --- | --- | --- |
| 主控仅 IPv4 | §2.1 | 是 |
| 节点至少一条 IPv4 | §2.2、§3 | `dialAddrs[]` 须含 v4 |
| 可有 v4+v6，禁止纯 v6 | §2.2 | `dialAddrs6[]` 可选 |
| 多条 v4 / v6 给 SDK | §3、`002` | `node_dial_addresses`；session 按拨号展开 |
| 绿场部署 | 删旧站、**空库** schema 版本 1→**009** | **无**旧库升级、无双写 |

上线步骤：**停服 → 删库/删机 → install.sh → 空库 migrate → 控制台/API 重建节点与客户**。

---

**下一步建议**：

1. **打 `v*` 标签** → CI 上传 Release（`shield-sdk.zip` 的 `version` 与标签一致）→ **`install.sh` + 控制台下载验收**（见 [sdk-release-ops.md](sdk-release-ops.md)）。  
2. **绿场装主控**：空库 migrate 至 **`009`**；配置 **`SHIELD_SMTP_*`** 后在运营设置开启邮件与可选邮箱验证、数据库定时备份。  
3. 生产环境确认 GitHub Actions **已启用** `SDK unified pack` 工作流；**PR CI 为轻量门禁**（control+console），合并 `main` 后跑完整 `step6`（省免费额度）。