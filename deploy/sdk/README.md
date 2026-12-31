# SDK 分发目录（主控挂载）

绿场部署**只接受 CI 产出的全平台** `shield-sdk.zip`（含 Android AAR + iOS xcframework）。

| 来源 | 说明 |
| --- | --- |
| 默认 | `install.sh` / `upgrade-control-source.sh` 在元数据为 `main`/`dev` 等占位或 SHA 不匹配时，**自动**从 GitHub **Release** 拉取到本目录 |
| 内网 | `SHIELD_SDK_PREFETCH_URL` 指向同结构 zip |
| 离线 | 手工拷贝全量 zip 后 `SHIELD_SDK_SKIP_FETCH=1` 重跑 `install.sh` |

`install.sh` 会校验包内容（`scripts/verify-sdk-zip-contents.sh`），并按主控地址重链 Win/Linux 库中的 `SessionURL`。

控制面容器启动时若本目录无 zip 会**直接失败**（镜像内不内置半成品包）。