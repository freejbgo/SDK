# SDK盾 文档中心

欢迎使用 **SDK盾**（软件开发工具包安全防护盾）文档。本平台提供应用嵌入式 SDK、CDN 加速、API 防护网关及客户/管理员双控制台。

## 文档导航

| 文档 | 适用读者 | 说明 |
|------|----------|------|
| [架构说明](./ARCHITECTURE.md) | 所有人 | 系统组成、请求链路、角色权限 |
| [部署指南](./DEPLOY.md) | 运维 / 平台方 | Docker 部署、生产环境、域名规划 |
| [客户接入指南](./INTEGRATION.md) | **客户开发人员** | SDK 安装、配置参数、接入示例、验签说明 |
| [管理员手册](./ADMIN.md) | 平台运营方 | 管理后台功能、客户与应用管理 |

## 快速链接

### 我是客户开发人员
1. 在控制台注册并创建应用 → 获取 `appKey` / `secretKey`
2. 阅读 [客户接入指南](./INTEGRATION.md)
3. 下载 SDK 并集成到项目中

### 我是平台运维
1. 阅读 [部署指南](./DEPLOY.md)
2. 执行 `docker compose up -d --build`
3. 使用管理员账号登录 `/admin`

### 演示环境

| 角色 | 账号 | 密码 | 入口 |
|------|------|------|------|
| 客户 | demo@sdkshield.com | demo123456 | http://localhost:3000 |
| 管理员 | admin@sdkshield.com | admin123456 | http://localhost:3000/admin |

## 项目结构

```
sdk-shield-platform/
├── sdk/        # 客户端 SDK（客户嵌入）
├── server/     # 控制面 API
├── console/    # Web 控制台（客户 + 管理员）
├── gateway/    # API 防护网关
├── edge/       # 自建 CDN 边缘节点
├── origin/     # 演示源站
└── docs/       # 本文档
```
