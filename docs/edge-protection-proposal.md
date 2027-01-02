# 边缘访问控制（已明确不做 CAPTCHA）

> **产品决定**：控制面 **不做人机验证**（Turnstile / hCaptcha / 图形验证码等），**现在不做，以后也不做**。访问控制以 **IP 黑白名单** 与 **地区 Geo 名单** 为主（类 CDNfly：大洲或国家/地区；**CN / HK / MO / TW** 分列）。

## 已实现（main，绿场 `control migrate` 含 `016`–`020`）

- **平台**三套 scope：`016_ip_access.sql`；地区 `017_ip_access_geo.sql`
- **按实例 session**：`018_instance_ip_access.sql`
- **按实例 node_ingress**（含 scope 列）：`019_instance_ip_access_scope.sql`；共节点 **`portPolicies`**（P973–P974）

三套 **独立** 策略，各自模式：`open`（默认全允许）、`blacklist`（表内拒绝）、`whitelist`（仅表内允许）。

| 范围 | `scope` | 执行位置 | 对象 |
| --- | --- | --- | --- |
| **主控访问** | `control` | control HTTP | 运营/客户后台、登录注册、运营 API 等；**不含** `GET /healthz`、`POST /v1/node/heartbeat` |
| **玩家引导** | `session` | control HTTP | 仅 `POST /v1/session`、`POST /v1/session/release`（玩家出口 IP） |
| **节点玩家入站** | `node_ingress` | node-agent（Linux） | 玩家 TCP 连节点公网 TLS 端口；经心跳 `ingressIpPolicy` 下发 |

拒绝时主控返回 **403** `code=ip_not_allowed`。

### 模式语义（每 scope 仅一种，不可混用）

| 模式 | 含义 |
| --- | --- |
| `open` | 不限制 |
| `blacklist` | **匹配则拒绝**：客户端 IP 命中任一 **IP/CIDR/范围** 条目，或 GeoIP 国家/地区命中任一 **`geoRegions`**（`cont:` / `ct:`，二者 **OR**） |
| `whitelist` | **仅匹配则允许**：未命中任何 IP 条目且未命中任何地区 → **拒绝**（列表与地区都为空时等价于全拒） |

主控与玩家引导在 HTTP 层用 MMDB 判国家；`POST /v1/session` 与 **`/v1/session/release`** 均按**实例** session 策略（或 `inherit` 平台）校验出口 IP。节点入站由主控把 **IP + 展开后的地区网段** 写入心跳 `ingressIpPolicy`。**黑名单**为全局 DROP；**白名单**仅在 **GOST `listeningPorts`** 的 TCP 端口上对非白名单源 DROP（与黑名单互斥，切换模式会清理对侧 iptables 规则）。

运营 API：`GET|PUT /v1/operator/security/ip-access`（需运营 Bearer）；地区树 `GET /v1/operator/security/ip-access/geo-catalog`。按实例：**玩家引导** `GET|PUT /v1/operator/instances/{id}/ip-access/session` 与客户同源 `GET|PUT /v1/instances/{id}/ip-access/session`（客户地区树 `GET /v1/ip-access/geo-catalog`）；**节点入站** `.../ip-access/node-ingress`（`inherit` = 沿用平台 `node_ingress`）。多实例共节点时主控按 **forward 监听端口** 下发 `ingressIpPolicy.portPolicies`。控制台：**运营/客户 → 实例详情**。

**地区规则**：条目为 `cont:AS`（整洲）或 `ct:HK`（单国/地区）；与 IP 列表在同一 `blacklist`/`whitelist` 下 **OR** 匹配。GeoIP 数据在 **`control serve` 进程内**按日刷新（默认 **04:00**，`SHIELD_GEOIP_UPDATE_TZ` 默认上海），**无需宿主机 crontab**；首次缺库会 bootstrap 下载。默认走公共镜像（**无需 License Key**），可选 **`SHIELD_GEOIP_LICENSE_KEY`** 走 MaxMind 官方；落盘目录 compose 卷 `shield-geoip`。MMDB 用于主控/引导 HTTP 查国家；节点入站地区网段由 CSV 展开后经心跳下发。需立刻更新时在 control 容器执行 **`control geoip-update`**（与自动任务相同源）。**主控 + 玩家引导** 在 control HTTP 用 MMDB 执行 Geo。**节点入站**（黑/白名单）：主控将 `geoRegions` 展开为 **MaxMind Blocks CSV**（及无 Key 时的 sapics 国家网段）中的 CIDR，与手写 IP 一并写入心跳 `ingressIpPolicy.entries`；node-agent 按 `mode` 落 ipset（黑=DROP 集，白=ACCEPT 集 + 监听端口 DROP）（见 P964–P967）。

**IP 条目格式**（每行一条，无条数上限；单次 PUT 请求体上限 16 MiB）：

- IPv4 / IPv6 单址（保存为 `/32` 或 `/128`）
- CIDR：`10.0.0.0/8`、`2001:db8::/32`
- 闭区间范围（不规则网段）：`203.0.113.10-203.0.113.250`、`2001:db8::10-2001:db8::20`

**节点**：Linux node-agent 对 **黑名单 / 白名单** 均用 `ipset` + `iptables`/`ip6tables`（见上表）；运营其他端口或 SSH 等不受 `node_ingress` 白名单 DROP 规则约束（仅 `--dport` 为监听端口）。

## 仍不做

- CAPTCHA / 人机验证（永久排除）
- 内置商业 WAF 替代云 WAF
- 在隧道里弹网页验证

**绿场部署**：见 [operator-guide.md](operator-guide.md) 与 [README.md](../README.md)；数据库由安装流程自动 migrate，无需未上线环境单独升级步骤。