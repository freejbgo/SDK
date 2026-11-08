# §15 鸿蒙真网手册（P927，可选 A6）

与 Windows/Android/iOS 同标准：**A1** 150/170、**A2** 仅 `127.0.0.1` + 源站 egress、**A3** 无源站串。主表：[acceptance-A1-A8.md](acceptance-A1-A8.md)；三端清单：[acceptance-playbook-A6.md](acceptance-playbook-A6.md)。

工程：[demo/harmonyos/clink_entry](../demo/harmonyos/clink_entry/README.md)（DevEco Open）；嵌入 AAR 见 [INTEGRATION.md](../demo/harmonyos/clink_entry/INTEGRATION.md)。

## 前置

| 项 | 说明 |
| --- | --- |
| 设备 | 鸿蒙 **真机**（勿仅用模拟器作最终留档） |
| SDK | DevEco + API **12+**；工程 `compatibleSdkVersion` 与本地 SDK 对齐 |
| 隧道 | `shield-mobile.aar` + `LDFLAGS` 已链 `SessionURL` / `InstanceID` |
| 控面 | 与 A6 相同：实例 active、双节点、源站 `origin-9f3c.example` 或等价 |

## A1

1. 安装 Debug/Release HAP；记下进程 PID（系统监视器或 `hilog`）。
2. 正确密钥 → 界面 **150**；错误密钥 → **170**，进程不退出。
3. 留档：`docs/acceptance-records/A6-harmonyos-A1-<timestamp>-CST.txt`（含码与 PID）。

## A2

1. 成功 150 后记录界面 **`127.0.0.1:<port>`**，**无**源站主机名。
2. 游戏或 demo  socket 只连该 loopback 地址（可用 `netstat`/hilog 佐证）。
3. 源站日志 `peer <节点 egress>`：同 [acceptance-playbook-A2.md](acceptance-playbook-A2.md)。

## A3

```sh
export ORIGIN_HOST='origin-9f3c.example'
./scripts/acceptance-field-kit.sh --a3 /path/to/hap-unpacked/ /path/to/hilog-export.txt
```

## 开发机门禁

```sh
./scripts/harmony-deveco-tree-check.sh
```

含于 `proof/step6.sh`；**不**替代真机 A6。

## 与 CDN

本手册及 P926–P928 **不包含** CDN/DNS/对象存储；见 [v2-product-boundary.md](v2-product-boundary.md) · [v2-handoff.md](v2-handoff.md)。
