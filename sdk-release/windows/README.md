# Windows PC

## 文件

| 库 | API |
| --- | --- |
| `shield.dll` | `Shield_Init(实例UUID, 密钥)`（推荐） |
| `libclink.dll` | `clinkStart(密钥)`（单参 clink，库内需已配置实例 UUID） |

将 DLL 与游戏 exe 放在同一目录。若包内提供 `libclink.h`，以头文件符号为准。

## 示例

```c
int code = Shield_Init("实例-UUID", "sk-your-key");
if (code != 150) return;
int port = Shield_LocalPort(0);
```

运营包内 PC 库已写入 SessionURL；运行时仍须正确 **实例 UUID** 与 **密钥**。

详见 **`docs/sdk-integration-guide.md` 第 4 节**。