# 第二版：金盾 v5.4 C API 兼容（P900）

第一版 Windows/Android 动态库导出 `Shield_Init(instance, key)` 等符号。第二版另建 **`clinkdll`**（`sdk-core/cmd/clinkdll`，构建标签 `clinkcompat`），符号名与 [金盾 SDK 文档](https://sudun.com/artcle/650.html) 一致，便于老游戏只改链接库与 `InstanceID` 注入。头文件对照：`sdk-core/third_party/clink/ClinkAPI.reference.h`（参考用，以 `go build -buildmode=c-shared` 生成的 `.h` 为准）。

## 构建

```bash
cd sdk-core
CGO_ENABLED=1 go build -tags clinkcompat -buildmode=c-shared -o libclink.so ./cmd/clinkdll   # Linux 冒烟
# Windows：同上，输出 libclink.dll + libclink.h
```

**必须**带 `-tags clinkcompat`。`cmd/clinkdll` 源文件带 `//go:build clinkcompat`；省掉标签时 `go build ./cmd/clinkdll` **直接失败**（不会产出混合库）。发布物须通过 `proof/step6.sh` 的 `nm` 检查。

`proof/step6.sh` 构建 `clinkdll`：用 `nm` 断言 **不含** `Shield_*`，且必须导出 `clinkStart` / `clinkStop` / `dunGetRunState` / `dunGetCurrentTCPPort`（无 `nm` 则 step6 失败）。有 `staticcheck` 时再扫 `-tags clinkcompat ./cmd/clinkdll`。

## 链接期变量

| 变量 | 作用 |
| --- | --- |
| `SessionURL` | 与 v1 相同，必须为 `https://…/v1/session` |
| `InstanceID` | **第二版新增**；`clinkStart(key)` 使用该 UUID，不再传第二参数 |

缺少 `InstanceID` 时 `clinkStart` 返回 **2**（链接配置错误），不是 170（密钥/实例拒绝）。

## 符号映射

| 金盾 | 当前行为（P900） | 后续 P 行 |
| --- | --- | --- |
| `clinkStart(key)` | `ClinkInit(key)`；空 `key` 仍走 `Init` → 170，**不会**像金盾那样崩溃 | — |
| `clinkStop()` | `Stop()` | — |
| `dunGetRunState()` | 与 `Shield_State()`（运行中为 **150**） | — |
| `dunSetAutoChangePort` | **须在 start 前调用**；为真时端口冲突改绑随机可用端口（P902） | — |
| `dunGetCurrentTCPPort(ip, port)` | State=150：有映射返回实听端口，否则原样返回 `port` | — |
| `dunGetCurrentUDPPort` | 与 TCP 映射相同语义；引导规则含 `localUdpPort`/`nodeUdpPort` 时监听并转发 UDP | — |
| `dunGetClientIP(conn)` | PROXY v1 **TCP4**（或 TCP6 的 IPv4-mapped）玩家 IPv4（`uint32` 大端）；纯 v6 为 0 | — |
| `dunGetClientIPv6(conn, buf, 16)` | **P913 扩展**：PROXY **TCP4/TCP6** 写入 16 字节地址（v4 为 `::ffff:…`）；返回 16 或 0 | 金盾头文件无此符号 |
| `setPortConflictAlert` | 空操作（保留符号） | 可选 |

## 已知与金盾不完全一致（避免踩坑）

| 项 | 金盾常见行为 | 本仓库 P900 |
| --- | --- | --- |
| 转发规则客户端 IP | 控制台可配 `127.0.x.x` | 引擎固定 `net.Listen` 在 **`127.0.0.1`**；`dunGetCurrentTCPPort` 的 `ip` 可写 `127.0.10.21`，但 **connect 仍应对 `127.0.0.1`** + 端口 |
| 重复 `clinkStart` | 已启动时直接返回首次结果，不重新引导 | 与 `Shield_Init` 相同：运行中会关监听并 **重新引导**；重绑会 **断开** 已有本机游戏 TLS，不续传（P905） |
| 错误密钥 | 文档称可能崩溃 | 返回 170，进程不退出 |
| 网络不通后恢复 | 文档称可再次 start 得 150 | 需再次 `clinkStart`；无后台自动重连线程 |
| `dunSetAutoChangePort(1)` | **须在 `clinkStart` 前调用** | P902 已启用引擎换端口；未在 start 前调用则无映射效果 |

## 与 v1 `shielddll` 并存

- 同一进程 **不要** 同时加载 `shielddll` 与 `clinkdll`。
- 新集成仍推荐 `Shield_*` + 双参数；老金盾工程改链 `clinkdll` 并注入 `InstanceID`。

## 仍不在第二版首期范围

配额切断见 P907；可选回源盾机拓扑见 [deploy-origin-shield-topology.md](deploy-origin-shield-topology.md)（P908）。移动端/Unity/uni-app 薄绑定见 [mobile-unity-uniapp.md](mobile-unity-uniapp.md)（P906）。

**合并 P900 后建议顺序**：P901 ‖ P902 → **P903**；P905 在 P902 后；P904 UDP 独立不挡 P902；P906 在 P901 后。详见施工报告 §18「推荐实施顺序」。

## PR 拆分说明

- **P900** 一行：施工报告 §18/§12.1 + `clinkdll` + `v2_api` + step6 冒烟（不硬拆 PR；P901/P902 后续分行）。
- **P901** 再单独做 Windows demo / 链接文档，避免与符号导出行耦合失败。
