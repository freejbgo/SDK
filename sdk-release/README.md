# Shield SDK 接入包

**对接步骤只看这一份文档：**

## → `docs/sdk-integration-guide.md`

向运营方索取：**实例 UUID**、**密钥**、控制面 HTTPS（转发规则由运营配置）。

本 zip 各目录放的是**库文件**和**示例工程**；说明文字已统一写在上述对接指南里，按指南中选你的平台（Windows / Linux / Android / iOS / Flutter / Unity / 鸿蒙 / Cocos / uni-app）逐步操作即可。

返回值：**150** = 成功，再连 `127.0.0.1` + SDK 返回的端口。