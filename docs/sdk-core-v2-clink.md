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
| `dunSetAutoChangePort` | 仅存标志；**须在 start 前调用才在金盾生效**——P902 前引擎不换端口；`dunGetCurrentTCPPort` 仍按「无冲突原样返回」 | P902 |
| `dunGetCurrentTCPPort(ip, port)` | State=150 且 `ip` 为空或 `127.*`：无映射时 **原样返回 port**（金盾「无冲突」语义）；有实听端口匹配时返回实听端口 | P902 映射表 |
| `dunGetCurrentUDPPort` | 恒 0 | P904 |
| `dunGetClientIP(conn)` | 恒 0 | P903 |
| `setPortConflictAlert` | 空操作（保留符号） | 可选 |

## 已知与金盾不完全一致（避免踩坑）

| 项 | 金盾常见行为 | 本仓库 P900 |
| --- | --- | --- |
| 转发规则客户端 IP | 控制台可配 `127.0.x.x` | 引擎固定 `net.Listen` 在 **`127.0.0.1`**；`dunGetCurrentTCPPort` 的 `ip` 可写 `127.0.10.21`，但 **connect 仍应对 `127.0.0.1`** + 端口 |
| 重复 `clinkStart` | 已启动时直接返回首次结果，不重新引导 | 与 `Shield_Init` 相同：运行中会关监听并 **重新引导** |
| 错误密钥 | 文档称可能崩溃 | 返回 170，进程不退出 |
| 网络不通后恢复 | 文档称可再次 start 得 150 | 需再次 `clinkStart`；无后台自动重连线程 |
| `dunSetAutoChangePort(1)` | **须在 `clinkStart` 前调用**；冲突时换端口 + 查新端口 | P902 前仅记标志、引擎不换端口；未在 start 前调用时 P902 才可能校验顺序 |

## 与 v1 `shielddll` 并存

- 同一进程 **不要** 同时加载 `shielddll` 与 `clinkdll`。
- 新集成仍推荐 `Shield_*` + 双参数；老金盾工程改链 `clinkdll` 并注入 `InstanceID`。

## 仍不在第二版首期范围

UDP、连接迁移、PROXY 玩家 IP、Unity/uni-app 发行包、配额切断、独立盾机拓扑——见施工报告第 18 节 P902–P908。

**合并 P900 后建议顺序**：P901 ‖ **P902** → P903；P905 在 P902 后；P904 UDP 独立不挡 P902；P906 在 P901 后。详见施工报告 §18「推荐实施顺序」。

## PR 拆分说明

- **P900** 一行：施工报告 §18/§12.1 + `clinkdll` + `v2_api` + step6 冒烟（不硬拆 PR；P901/P902 后续分行）。
- **P901** 再单独做 Windows demo / 链接文档，避免与符号导出行耦合失败。
