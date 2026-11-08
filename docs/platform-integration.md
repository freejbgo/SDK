# 平台接入矩阵（对齐金盾产品线）

与金盾文档同类能力：**iOS / Android / Flutter / Unity / PC** 等。游戏进程仍只连 **`127.0.0.1`** + 本地端口；密钥与 `SessionURL` 在构建期注入，**源站不出现在安装包 UI**。

## 返回值（与金盾 clink 语义对齐）

| 码 | 含义 | 本仓库 |
| --- | --- | --- |
| **150** | 盾启动成功，可 `connect 127.0.0.1` + 端口 | `Init` / `ClinkInit` / `clinkStart` 成功 |
| **0** | 网络不通或 5 秒内未打通隧道 | 无候选节点、隧道失败等 |
| **170** | 密钥/实例无效 | 错误 key、实例停用等 |
| **2** | 链接期未注入 `InstanceID`（仅 v2 单参） | `ClinkInit` / `clinkStart` |

v1 双参 `Shield_Init(instance, key)` 不用码 **2**。

## 平台一览

| 平台 | 最低版本 | 状态 | 文档 / 产物 |
| --- | --- | --- | --- |
| **iOS** | iOS 11+（bind 目标以 Xcode 为准） | 已支持 | [demo/ios](../demo/ios/README.md) · `bind_ios.sh` → `ShieldMobile.xcframework` |
| **Android** | API **21**（5.0+） | 已支持 | [demo/android](../demo/android/README.md) · `bind_android.sh` → `shield-mobile.aar` |
| **Flutter** | 随 Flutter 3.x | **P915–P916** 插件 + 示例 | [shield_clink](../demo/flutter/shield_clink/README.md) · [clink_example](../demo/flutter/shield_clink/example/README.md) |
| **Unity** | 各版本 IL2CPP/Mono | 薄绑定文档 | [mobile-unity-uniapp.md](mobile-unity-uniapp.md) · 嵌 AAR/xcframework |
| **Windows PC** | — | 已支持 | [demo/windows](../demo/windows/README.md) · `shield.dll` / `libclink.dll` |
| **uni-app** | App 端 | 文档 | [mobile-unity-uniapp.md](mobile-unity-uniapp.md) § uni-app |
| **Cocos** | 原生插件 | 模式同 Unity | 用各平台原生壳调 `mobile` 或 `clinkdll`，勿写第二套隧道 |

## 选 API：Shield vs Clink（金盾迁移）

| API | 参数 | 移动 / Flutter | PC |
| --- | --- | --- | --- |
| v1 `Shield_*` | `instance` + `key` | `mobile.Shield.Init` | `shield.dll` |
| v2 金盾 | 仅 `key` + 链接期 `InstanceID` | `ClinkInit` / Flutter `Clink.start` | `libclink.dll` `clinkStart` |

同一进程 **不要** 混载两套库。构建时统一：

```bash
export LDFLAGS='-X shield/sdk-core.SessionURL=https://控面/v1/session -X shield/sdk-core.InstanceID=<UUID>'
```

Android：`LDFLAGS=... ./bind_android.sh`；iOS：同上 `./bind_ios.sh`。

## Flutter（金盾同款体验）

```dart
WidgetsFlutterBinding.ensureInitialized();
final ret = await Clink.start(key);
if (ret == 150) {
  debugPrint('盾启动成功');
}
```

实现见 **shield_clink** 插件（MethodChannel → 原生 `ClinkInit`）。下发 **150 / 0 / 170** 与上表一致。

## Unity / Cocos 要点

1. 嵌入与 [mobile-unity-uniapp.md](mobile-unity-uniapp.md) 相同的 AAR/xcframework。
2. v2 顺序：`SetAutoChangeLocalPort`（可选）→ `ClinkInit` → `ResolveListenPort` → 游戏连 `127.0.0.1`。
3. Editor/Windows 玩家包用 `libclink.dll`，移动包用 gomobile，**不要** 在同一进程双载。

## 玩家 IP（IPv4 / IPv6）

- **IPv4**：节点 PROXY **TCP4** → `dunGetClientIP`（PC）或将来移动原生扩展。
- **IPv6**：PROXY **TCP6** → `dunGetClientIPv6`（16 字节，**P913**）。边缘须发对应 PROXY 行。

## 验收

- 开发机：`go test ./sdk-core/mobile/...`、`./scripts/ci.sh`。
- §15：**A6** 真机三端 + [acceptance-playbook-A6.md](acceptance-playbook-A6.md)；Flutter 现场留档建议 `A6-flutter-*.txt`。

## 仍不在本平台范围

CDN、DNS、对象存储、流量清洗等「速盾式」全家桶 —— 见施工报告 §1 差异表；要做须另开 **P916+** 增订。
