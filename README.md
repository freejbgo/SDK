# SDK盾

**软件开发工具包安全防护盾** — 为 App 和客户端软件提供 CDN 加速、网络安全防护、防黑客攻击、防外挂及数据加密的综合性安全解决方案。

## 核心能力

- **CDN 加速** — 支持第三方 CDN（Cloudflare / 阿里云 / 腾讯云）和自建边缘节点
- **API 防护** — 网关验签、限流、挑战验证
- **客户端安全** — 通信加密、请求签名、防调试、设备指纹、威胁上报
- **双控制台** — 客户自助管理 + 平台管理员运营后台

## 架构一览

```
用户 App（SDK盾）
  ├─ /static/* → CDN 边缘（第三方 or 自建）→ 源站
  └─ /api/*    → 防护网关（验签）→ 源站

控制台 ←→ 控制面 API（配置下发 / 密钥 / 监控）
```

## 快速开始

```bash
git clone https://github.com/freejbgo/SDK.git
cd SDK
npm install && npm run build:sdk
docker compose up -d --build
```

| 服务 | 地址 |
|------|------|
| 控制台 | http://localhost:3000 |
| 控制面 API | http://localhost:3001 |
| API 网关 | http://localhost:3002 |
| CDN 边缘 | http://localhost:8080 |
| 演示源站 | http://localhost:4000 |

| 角色 | 账号 | 密码 | 入口 |
|------|------|------|------|
| 客户 | demo@sdkshield.com | demo123456 | `/` |
| 管理员 | admin@sdkshield.com | admin123456 | `/admin` |

## 文档

| 文档 | 读者 |
|------|------|
| [📖 文档中心](./docs/README.md) | 所有人 |
| [🏗 架构说明](./docs/ARCHITECTURE.md) | 技术了解 |
| [🚀 部署指南](./docs/DEPLOY.md) | 运维 / 平台方 |
| [🔌 客户接入指南](./docs/INTEGRATION.md) | **客户开发人员** |
| [⚙️ 管理员手册](./docs/ADMIN.md) | 平台运营方 |

## 客户 SDK 快速接入

```typescript
import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: 'app_xxx',                    // 控制台创建应用获取
  accessToken: 'your-token',            // 浏览器端使用
  serverUrl: 'https://api.yourplatform.com',
});

await shield.init();
// /static/* 自动 CDN 加速，/api/* 自动签名走网关
```

完整参数与接入说明见 **[客户接入指南](./docs/INTEGRATION.md)**。

## 项目结构

```
├── sdk/        # 客户端 SDK（客户嵌入 App）
├── server/     # 控制面 API
├── console/    # Web 控制台（客户 + 管理员）
├── gateway/    # API 防护网关
├── edge/       # 自建 CDN 边缘节点
├── origin/     # 演示源站
└── docs/       # 完整文档
```

## 开发命令

```bash
npm run build:sdk      # 构建 SDK
npm run dev:server     # 控制面 API
npm run dev:console    # Web 控制台
npm run dev:gateway    # API 网关
npm run dev:edge       # CDN 边缘
npm run dev:origin     # 演示源站
npm test               # 运行测试
npm run verify         # 全链路验证（需先启动各服务）
```

## License

MIT
