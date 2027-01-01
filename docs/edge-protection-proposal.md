# 边缘防护方案（CAPTCHA / WAF）— 供评审

> **状态**：方案稿，**未**纳入 `施工报告.md` 行为。实现前须增订 §9 并拆 P 行。

## 1. 现状（main）

| 层 | 已有能力 |
| --- | --- |
| 控制面 API | `/v1/session` 30/min/IP；登录、找回密码 Redis 限流；实例 **device / concurrency** 双指标配额；`session/release` |
| 运营告警 | Webhook SSRF 校验、无重定向、30s 超时 |
| 缺口 | **无**人机验证；**无**按玩家 IP 的运营封禁；**无**节点侧 L7 WAF；CC 打到节点公网端口仍依赖机房/CDN |

控制台已说明：玩家侧封禁应在 **源站** 使用 `clientIp` / `dunGetClientIP`（见 [operator-guide.md](operator-guide.md) §安全与 CC）。

## 2. 目标与边界

**目标**

1. 降低针对 **控制台登录/注册/找回** 与 **批量 `/v1/session`** 的自动化滥用成本。
2. 给运营 **可选** 的「按 IP / 按实例」临时止血，而不改 SDK 协议。
3. 节点 **TLS 入口** 的 volumetric / 握手 flood 仍主推 **机房高防 + 安全组**；Shield 只做能确定性落地的 L4/L7 辅助。

**不做（仍归 P959+ 产品增订）**

- 内置商业 WAF 规则库全量替代云 WAF。
- 在节点上终止 CAPTCHA 网页（玩家只连 `127.0.0.1`，CAPTCHA 不放在隧道里）。

## 3. 建议分期

### 阶段 A — 控制面人机（P959 候选，2–3 个 PR）

| 项 | 设计 |
| --- | --- |
| 提供商 | **Cloudflare Turnstile** 或 **hCaptcha**（二选一；运营在 `system_settings` 填 `siteKey` + 进程环境 `SHIELD_CAPTCHA_SECRET`） |
| 挂载点 | `POST /v1/auth/login`、`register`、`forgot-password`；可选 `POST /v1/session`（仅当单 IP 接近限流时要求，避免拖慢正常 SDK） |
| 协议 | JSON 增可选 `captchaToken`；未配置 CAPTCHA 时字段忽略（向后兼容） |
| 控制台 | 登录/注册/找回页嵌入 widget；SDK **不**改默认路径 |
| 失败 | `400` `code=captcha_required` / `captcha_invalid`；与现有限流正交 |
| 测试 | 桩验证器 + `devhttp` 环境变量跳过（仅测试） |

**工作量**：`control` 校验模块、`console` 三语、`operator-guide` 配置节、施工报告 §9.2–9.6 增订。

### 阶段 B — 运营 IP 名单（P960 候选）

| 项 | 设计 |
| --- | --- |
| 数据 | Redis 集合 `ban:session_ip:<ip>` TTL 或永久；`ban:login_ip:<ip>` 分开（避免误伤 SDK 与后台混用） |
| API | 运营 `POST/DELETE /v1/operator/security/bans` body `{"scope":"session|login","ip","ttlSeconds"}`；审计日志 |
| 生效点 | `sessionClientIP` 解析后、`enforceIPRateLimit` 之前返回 **429** `code=banned`（session）或 login 401 统一文案 |
| 控制台 | 实例详情或「安全」页：最近触发限流的 IP 列表（从 Redis 计数只读展示，可选） |
| 边界 | 只封 **引导与控制面** 可见 IP，**不**声称封节点 443 上的 SYN flood |

### 阶段 C — 与外部 WAF 协同（文档 + 可选钩子，P961）

| 项 | 设计 |
| --- | --- |
| 文档 | `operator-guide` 增「CDN/WAF 回源」：仅回源 `443`、保留 `X-Forwarded-For`、不要把 `/v1/session` 缓存 |
| 可选 | `system_settings.trustProxyCidrs`：仅当请求来自可信反代 CIDR 时才信 `X-Forwarded-For`（现行为 nginx 覆盖 XFF，需与 deploy 模板一并评审） |
| 节点 | 维持现状：iptables / 云安全组限速由运维负责；**不**在 node-agent 内嵌 ModSecurity |

### 阶段 D — SDK `deviceId`（已随 P958 控制面落地）

多开/模拟器在引导 JSON 传稳定 `deviceId`，与 **device_limit** 对齐；SDK 后续版本可自动生成并持久化（本地文件），需单独 P 行，避免静默改变配额语义。

## 4. 风险与依赖

| 风险 | 缓解 |
| --- | --- |
| CAPTCHA 误伤自动化验收脚本 | 测试专用 `SHIELD_CAPTCHA_MODE=off` 或固定 token 环境变量 |
| IP 封禁误伤 NAT | 默认 TTL（如 1h）、运营二次确认、scope 分离 login/session |
| 双指标配额迁移 | `015` 回填 `device_key=cert_serial`，旧会话仍各占 1 设备直至过期 |

## 5. 建议决策点（请你拍板）

1. **CAPTCHA 厂商**：Turnstile vs hCaptcha vs 仅自建图形码（不推荐）。
2. **`/v1/session` 是否要上 CAPTCHA**：仅「软启动」（接近限流才要）还是永远不要（只靠限流+配额）。
3. **IP 封禁是否要进第一版**：若要做，是否必须带 TTL 上限（如 7 天）。
4. **SDK 何时默认发送 `deviceId`**：下一版 sdk-core 发布节奏是否与 control 迁移同步。

确认后可按阶段 A→B 在 `施工报告.md` 开 **P959+** 表行并实现。