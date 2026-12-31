# Linux PC（x86_64）

## 文件

`libclink.so` — clink 兼容动态库（`clinkStart` / `dunGetCurrentTCPPort` 等）。

放在可执行文件同目录，或设置 `LD_LIBRARY_PATH`。

## 示例

```c
int code = clinkStart("sk-your-key");
if (code != 150) return;
int port = dunGetCurrentTCPPort(0);
/* connect 127.0.0.1:port */
```

若使用 **Shield_Init(实例, key)**，请向运营确认是否提供带 `Shield_*` 导出的 Linux 构建；本 zip 默认可执行 `libclink.so` 为 clink 产物。

运营包内 `.so` 已写入 SessionURL。返回值见 **`docs/sdk-integration-guide.md` 第 2、4 节**。