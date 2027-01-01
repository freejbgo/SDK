# 边缘访问控制（已明确不做 CAPTCHA）

> **产品决定**：控制面 **不做人机验证**（Turnstile / hCaptcha / 图形验证码等），**现在不做，以后也不做**。访问控制以 **IP 黑白名单** 与 **地区 Geo 名单** 为主（类 CDNfly：大洲或国家/地区；**CN / HK / MO / TW** 分列）。

## 已实现（main，迁移 `016_ip_access.sql`，地区见 `017_ip_access_geo.sql`）

三套 **独立** 策略，各自模式：`open`（默认全允许）、`blacklist`（表内拒绝）、`whitelist`（仅表内允许）。

| 范围 | `scope` | 执行位置 | 对象 |
| --- | --- | --- | --- |
| **主控访问** | `control` | control HTTP | 运营/客户后台、登录注册、运营 API 等；**不含** `GET /healthz`、`POST /v1/node/heartbeat` |
| **玩家引导** | `session` | control HTTP | 仅 `POST /v1/session`、`POST /v1/session/release`（玩家出口 IP） |
| **节点玩家入站** | `node_ingress` | node-agent（Linux） | 玩家 TCP 连节点公网 TLS 端口；经心跳 `ingressIpPolicy` 下发 |

拒绝时主控返回 **403** `code=ip_not_allowed`。

运营 API：`GET|PUT /v1/operator/security/ip-access`（需运营 Bearer）；地区树 `GET .../geo-catalog`。控制台：**运营 → IP 访问控制**。

**地区规则**：条目为 `cont:AS`（整洲）或 `ct:HK`（单国/地区）；与 IP 列表在同一 `blacklist`/`whitelist` 下 **OR** 匹配。主控用 **`SHIELD_GEOIP_COUNTRY_DB`** 加载 MaxMind **GeoLite2-Country** `.mmdb`；配置 **`SHIELD_GEOIP_LICENSE_KEY`** 后每日 **04:00**（`SHIELD_GEOIP_UPDATE_TZ`，默认上海时区）自动下载并 reload，或 `control geoip-update`。未配置 DB 路径时 **地区规则不生效**（IP 规则仍生效）。**主控 + 玩家引导** 在 control HTTP 用 MMDB 执行 Geo。**节点入站** 黑名单：主控将 `geoRegions` 展开为 **MaxMind Blocks CSV** 中的 CIDR，与手写 IP 一并写入心跳 `ingressIpPolicy.entries`，node-agent 照旧 ipset 拒绝（需与 MMDB 一同下载 CSV，见 P964/P965）。

**IP 条目格式**（每行一条，无条数上限；单次 PUT 请求体上限 16 MiB）：

- IPv4 / IPv6 单址（保存为 `/32` 或 `/128`）
- CIDR：`10.0.0.0/8`、`2001:db8::/32`
- 闭区间范围（不规则网段）：`203.0.113.10-203.0.113.250`、`2001:db8::10-2001:db8::20`

**节点白名单**：宿主机上 **黑名单** 用 `ipset`+`iptables` 自动下发（CIDR 与范围分 v4/v6 集合）；**白名单**请在机房安全组/防火墙配置，或后续 P 行增强。

## 仍不做

- CAPTCHA / 人机验证（永久排除）
- 内置商业 WAF 替代云 WAF
- 在隧道里弹网页验证

## 可选后续（未排期）

- 节点白名单在 iptables 上按 **仅 GOST 监听端口** 生效
- 按实例维度的 IP 表（当前为全平台）