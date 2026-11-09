# Windows Shield demo (P838)

WPF sample that calls `Shield_Init`, shows the returned code, then connects to `127.0.0.1` on `Shield_LocalPort(0)` and displays `pong` lines. The UI does not show origin host or port.

## Build `shield.dll` (v1 `Shield_*`)

On a Windows dev machine with Go 1.26 and a C toolchain:

```powershell
cd sdk-core
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -tags shielddll -o ..\demo\windows\ShieldDemo\shield.dll ./cmd/shielddll
```

Copy `shield.h` if needed; the demo only imports the four `Shield_*` exports.

## Run the demo

```powershell
cd demo\windows\ShieldDemo
dotnet run
```

Place `shield.dll` next to the built `ShieldDemo.exe`. Point `SessionURL` at your control plane (link-time `-X` on the DLL build) before starting Init.

---

## 金盾 `clinkdll`（第二版，P901）

与 **P838** 的 `shield.dll`（`Shield_Init(instance, key)`）并存，但**不要在同一进程里同时加载**两套 DLL。老游戏金盾兼容用 `sdk-core/cmd/clinkdll`（构建标签 **`clinkcompat`**）。

### 构建 `libclink.dll`

```powershell
cd sdk-core
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -tags clinkcompat `
  -ldflags "-X shield/sdk-core.SessionURL=https://YOUR-CONTROL/v1/session -X shield/sdk-core.InstanceID=YOUR-INSTANCE-UUID" `
  -o ..\demo\windows\ShieldDemo\libclink.dll ./cmd/clinkdll
```

- **必须**带 `-tags clinkcompat`（无标签时该包不参与构建，见 `docs/sdk-core-v2-clink.md`）。
- **`InstanceID`** 在链接期注入；`clinkStart` 只接收金盾 **key** 一个参数。
- 产物旁会生成 `libclink.h`（符号名：`clinkStart`、`dunGetCurrentTCPPort`、`dunGetClientIP` 等）。
- 本地冒烟（任意 OS）：仓库根目录 `./proof/step6.sh` 会构建 `clinkdll` 并用 `nm` 检查导出（禁止混出 `Shield_*`）。

### 调用顺序（与金盾文档对齐）

1. `dunSetAutoChangePort(1)` — 若需要换端口，**必须在** `clinkStart` **之前**调用（P902）。
2. `clinkStart(key)` — 返回 **150** 表示监听成功；空链接期 `InstanceID` 返回 **2**（非 170）。
3. 游戏 `connect` 到 `127.0.0.1` + `dunGetCurrentTCPPort("127.0.0.1", configuredPort)` 得到的端口。
4. 节点侧 PROXY v1：**TCP4** → `dunGetClientIP`；**IPv6 玩家**（TCP6）→ `dunGetClientIPv6(conn, buf, 16)`（P913）。
5. `clinkStop()` 收尾。

本目录 **未** 附带 C# 版 clink 示例工程（避免与 P838 WPF 耦合）；新集成可照 `ShieldNative.cs` 的 P/Invoke 方式声明 `libclink.dll` 导出。完整符号表与差异项见 [`docs/sdk-core-v2-clink.md`](../../docs/sdk-core-v2-clink.md)。
