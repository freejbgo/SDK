# 平台接入矩阵

与 clink 集成说明同类能力：**iOS / Android / Flutter / Unity / PC / HarmonyOS** 等。游戏进程仍只连 **`127.0.0.1`** + 本地端口；密钥与 `SessionURL` 在构建期注入，**源站不出现在安装包 UI**。

## 返回值（与 clink API 语义一致）

| 码 | 含义 | 本仓库 |
| --- | --- | --- |
| **150** | 盾启动成功，可 `connect 127.0.0.1` + 端口 | `Init` / `ClinkInit` / `clinkStart` 成功 |
| **0** | 网络不通或 5 秒内未打通隧道 | 无候选节点、隧道失败等 |
| **170** | 密钥/实例无效 | 错误 key、实例停用等 |
| **2** | 链接期未注入 `InstanceID`（仅 clink 单参） | `ClinkInit` / `clinkStart` |

双参 `Shield_Init(instance, key)` 不用码 **2**。

## 平台一览

| 平台 | 最低版本 | 状态 | 文档 / 产物 |
| --- | --- | --- | --- |
| **iOS** | iOS 11+（bind 目标以 Xcode 为准） | 已支持 | [demo/ios](../demo/ios/README.md) · `bind_ios.sh` → `ShieldMobile.xcframework` |
| **Android** | API **21**（5.0+） | 已支持 | [demo/android](../demo/android/README.md) · `bind_android.sh` → `shield-mobile.aar` |
| **Flutter** | 3.47.9（见 example `.metadata`） | **P915–P919** | [shield_clink](../demo/flutter/shield_clink/README.md) · 进仓 `example/android`+`ios` |
| **Unity** | 各版本 IL2CPP/Mono | **P917** 示例 C# | [demo/unity](../demo/unity/README.md) · [mobile-unity-uniapp.md](mobile-unity-uniapp.md) |
| **Windows PC** | — | 已支持 | [demo/windows](../demo/windows/README.md) · `shield.dll` / `libclink.dll` |
| **uni-app** | App 端 | 文档 | [mobile-unity-uniapp.md](mobile-unity-uniapp.md) § uni-app |
| **Cocos** | 原生插件 | **P918** 文档 | [demo/cocos](../demo/cocos/README.md) · 模式同 Unity |
| **HarmonyOS** | API **12+**（NEXT / Stage） | **P922–P927** | [clink_entry](../demo/harmonyos/clink_entry/README.md) · [INTEGRATION.md](../demo/harmonyos/clink_entry/INTEGRATION.md) |

## 选 API：Shield vs Clink（clink 兼容）

| API | 参数 | 移动 / Flutter | PC |
| --- | --- | --- | --- |
| `Shield_*` | `instance` + `key` | `mobile.Shield.Init` | `shield.dll` |
| clink 兼容 | 仅 `key` + 链接期 `InstanceID` | `ClinkInit` / Flutter `Clink.start` | `libclink.dll` `clinkStart` |

同一进程 **不要** 混载两套库。构建时统一：

```bash
export LDFLAGS='-X shield/sdk-core.SessionURL=https://控面/v1/session -X shield/sdk-core.InstanceID=<UUID>'
```

Android：`LDFLAGS=... ./bind_android.sh`；iOS：同上 `./bind_ios.sh`。

## Flutter

常见示例在 `main()` 里 `await Clink.start`；本仓库示例改为 **首屏绑定**（见 `shield_clink/example/lib/shield_session.dart`），避免阻塞 `runApp`。底层仍用 **shield_clink** 插件 → 原生 `ClinkInit`，码表 **150 / 0 / 170** 不变。

## Unity / Cocos 要点

1. 嵌入与 [mobile-unity-uniapp.md](mobile-unity-uniapp.md) 相同的 AAR/xcframework。
2. v2 顺序：`SetAutoChangeLocalPort`（可选）→ `ClinkInit` → `ResolveListenPort` → 游戏连 `127.0.0.1`。
3. Editor/Windows 玩家包用 `libclink.dll`，移动包用 gomobile，**不要** 在同一进程双载。

## 玩家 IP（IPv4 / IPv6）

- **IPv4**：节点 PROXY **TCP4** → `dunGetClientIP`（PC）或将来移动原生扩展。
- **IPv6**：PROXY **TCP6** → `dunGetClientIPv6`（16 字节，**P913**）。边缘须发对应 PROXY 行。

## 运营节点四数组（速查）

全栈/自运维团队在登记接入节点时使用；**游戏进程不读这些字段**，只连 `127.0.0.1` + 本地端口，线路由引导里的 `accessPoints[].dialAddr` 下发。细则见 [施工报告.md](施工报告.md) §9.9、[operator-guide.md](operator-guide.md) 节点表单。

| JSON 字段 | 存储 | 含义 |
| --- | --- | --- |
| `dialAddrs` | `node_dial_addresses`（IPv4 行） | 玩家 SDK **拨号**用的公网 IP（再加规则里的 `nodePort`） |
| `egressIps` | `node_egress_addresses`（IPv4 行） | 与每条 `dialAddrs` **一一对应**的出口 IP（源站日志对齐用） |
| `dialAddrs6` | 同上（IPv6 行） | 可选；与 `dialAddrs` **地址族互补**的拨号列表 |
| `egressIps6` | 同上（IPv6 行） | 与 `dialAddrs6` **等长、成对** |

**约束（创建 `POST` / 修改 `PATCH /v1/operator/nodes/:id`）**

| 规则 | 说明 |
| --- | --- |
| 长度成对 | `len(egressIps) == len(dialAddrs)`；若出现 `dialAddrs6` 则 `len(egressIps6) == len(dialAddrs6)` |
| 至少一条 IPv4 拨号 | `dialAddrs` 非空且含 IPv4；**禁止**仅 IPv6 节点 |
| 互补列表 | `dialAddrs6` 与 `egressIps6` 同时省略，或同时提供（控制台留空则不发送键） |
| 拨号全局唯一 | 任意 `dialAddrs` / `dialAddrs6` 元素不可与别节点冲突（`dial_addr_taken`） |
| 拒收旧字段 | 请求体含 `dialAddr`、`dialAddr6`、`egressIp`、`egressIp6` 等未知键 → **400** |
| `host` | 创建时由主控生成（证书 SAN）；**PATCH 不可改** |

**列表 `GET /v1/operator/nodes`**：未设置 `dialAddrs6` / `egressIps6` 时两字段均为空数组 `[]`（不是 `null`）。

**示例**（单 IPv4 + 一条互补 IPv6）：

```json
{
  "name": "edge-hk-1",
  "host": "node-….shield.internal",
  "dialAddrs": ["203.0.113.10"],
  "egressIps": ["203.0.113.11"],
  "dialAddrs6": ["2001:db8::1"],
  "egressIps6": ["2001:db8::2"],
  "region": "hk",
  "isp": "example"
}
```

引导侧：上表每一行拨号地址各对应引导响应里的一项 `accessPoints`（字段名仍是单值 **`dialAddr`**，不是数组）。

## 验收

- 开发机：`go test ./sdk-core/mobile/...`、`./scripts/ci.sh`。
- §15：**A6** 真机三端 + [acceptance-playbook-A6.md](acceptance-playbook-A6.md)；Flutter 现场留档建议 `A6-flutter-*.txt`。

## 仍不在本平台范围

CDN、DNS、对象存储等 —— 见 [operator-guide.md](operator-guide.md) 与施工报告 §1；要做须 增订施工报告 增订 §18。
