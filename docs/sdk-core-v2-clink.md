# 第二版：金盾 v5.4 C API 兼容（P900）

第一版 Windows/Android 动态库导出 `Shield_Init(instance, key)` 等符号。第二版另建 **`clinkdll`**（`sdk-core/cmd/clinkdll`，构建标签 `clinkcompat`），符号名与 [金盾 SDK 文档](https://sudun.com/artcle/650.html) 一致，便于老游戏只改链接库与 `InstanceID` 注入。

## 构建

```bash
cd sdk-core
CGO_ENABLED=1 go build -tags clinkcompat -buildmode=c-shared -o libclink.so ./cmd/clinkdll   # Linux 冒烟
# Windows：同上，输出 libclink.dll + libclink.h
```

`proof/step6.sh` 在 Linux 上对 `clinkdll` 做与 `shielddll` 相同的 `/dev/null` 构建冒烟。

## 链接期变量

| 变量 | 作用 |
| --- | --- |
| `SessionURL` | 与 v1 相同，必须为 `https://…/v1/session` |
| `InstanceID` | **第二版新增**；`clinkStart(key)` 使用该 UUID，不再传第二参数 |

## 符号映射

| 金盾 | 当前行为（P900） | 后续 P 行 |
| --- | --- | --- |
| `clinkStart(key)` | `Init(InstanceID, key)`；`InstanceID` 为空时返回 170 | — |
| `clinkStop()` | `Stop()` | — |
| `dunGetRunState()` | `State()`（0/1/2/150） | — |
| `dunSetAutoChangePort(bool)` | 仅存标志；**不**自动换端口 | P902 |
| `dunGetCurrentTCPPort(ip, port)` | 无 auto-change 时，仅当 `ip` 为空或 `127.0.0.1` 且 `port` 等于实听端口时返回该端口 | P902 |
| `dunGetCurrentUDPPort` | 恒 0 | P904 |
| `dunGetClientIP(conn)` | 恒 0 | P903 |
| `setPortConflictAlert` | 空操作（保留符号） | 可选 |

## 与 v1 `shielddll` 并存

- 同一进程 **不要** 同时加载 `shielddll` 与 `clinkdll`。
- 新集成仍推荐 `Shield_*` + 双参数；老金盾工程改链 `clinkdll` 并注入 `InstanceID`。

## 仍不在第二版首期范围

UDP、连接迁移、PROXY 玩家 IP、Unity/uni-app 发行包、配额切断、独立盾机拓扑——见施工报告第 18 节 P902–P908。
