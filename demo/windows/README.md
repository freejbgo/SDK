# Windows Shield demo (P838)

WPF sample that calls `Shield_Init`, shows the returned code, then connects to `127.0.0.1` on `Shield_LocalPort(0)` and displays `pong` lines. The UI does not show origin host or port.

## Build `shield.dll`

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
