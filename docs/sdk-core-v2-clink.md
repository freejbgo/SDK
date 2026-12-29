# clink C API 兼容（clinkdll）

仓库同时支持：

- **`shielddll`** — 导出 `Shield_Init` / `Shield_Stop` / `Shield_State` / `Shield_LocalPort`（多端 demo 默认）。
- **`clinkdll`** — clink 兼容符号（`clinkStart`、`dunGetRunState` 等），便于老游戏只改链接库与 `InstanceID` 注入。

头文件对照：`sdk-core/third_party/clink/ClinkAPI.reference.h`（参考；以 `go build -buildmode=c-shared` 生成的 `.h` 为准）。

## 构建

```bash
cd sdk-core
CGO_ENABLED=1 go build -tags clinkcompat -buildmode=c-shared -o libclink.so ./cmd/clinkdll # Linux 冒烟
# Windows：同上，输出 libclink.dll + libclink.h
```

**必须**带 `-tags clinkcompat`。`proof/step6.sh` 用 `nm` 断言 `clinkdll` **不含** `Shield_*`，且导出 `clinkStart` / `clinkStop` / `dunGetRunState` / `dunGetCurrentTCPPort`。

## 链接期变量

| 变量 | 作用 |
| --- | --- |
| `SessionURL` | 必须为 `https://…/v1/session` |
| `InstanceID` | `clinkStart(key)` 使用的实例 UUID |

缺少 `InstanceID` 时 `clinkStart` 返回 **2**（配置错误），不是 170（密钥/实例拒绝）。

## 符号与行为

| clink 符号 | 当前行为 |
| --- | --- |
| `clinkStart(key)` | `ClinkInit(key)` |
| `clinkStop()` | `Stop()` |
| `dunGetRunState()` | 与 `Shield_State()`（运行中 **150**） |
| `dunSetAutoChangePort` | start 前调用；端口冲突时改绑随机可用端口 |
| `dunGetCurrentTCPPort` | State=150 时返回实听端口或原样 `port` |
| `dunGetClientIP` / IPv6 | PROXY v1 玩家地址（TCP4/TCP6） |
| UDP 端口 API | 规则含 UDP 时监听并转发 |

## 已知与 clink 参考实现不完全一致

| 项 | 说明 |
| --- | --- |
| 本机监听 | 引擎绑定 **`127.0.0.1`**；游戏应对 `127.0.0.1` + 端口 |
| 重复 start | 运行中会重新引导；换绑会断开已有本机连接 |
| 错误密钥 | 返回 170，进程不退出 |
| `dunSetAutoChangePort` | 须在 `clinkStart` **之前**调用 |

同一进程 **不要** 同时加载 `shielddll` 与 `clinkdll`。细节见施工报告 §12.1。

A1 真网验收以 **`Shield_*`** 为准；clink 冒烟见 [release-checklist.md](release-checklist.md)。部署见 [operator-guide.md](operator-guide.md)。
