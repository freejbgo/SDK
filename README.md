# SDK盾

**软件开发工具包安全防护盾** — 应用嵌入式 SDK + CDN 加速 + API 防护的全栈安全平台。

支持 **第三方 CDN 对接**（Cloudflare / 阿里云 / 腾讯云）和 **自建边缘节点** 两种加速模式。

## 架构

```
用户 App（SDK盾）
  ├─ 静态资源 → CDN 边缘（第三方 or 自建）→ 源站
  └─ API 请求 → 防护网关（验签）→ 源站

控制台 ←→ 控制面 API（配置下发 / 密钥 / 监控）
```

## 项目结构

| 目录 | 说明 |
|------|------|
| `sdk/` | 客户端 SDK（嵌入客户 App） |
| `server/` | 控制面 API |
| `console/` | 客户管理后台 |
| `gateway/` | API 防护网关（验签 + 转发） |
| `edge/` | 自建 CDN 边缘节点 |
| `origin/` | 演示源站 |

## 快速开始

```bash
npm install
npm run build:sdk

# Docker 一键部署
docker compose up -d --build

# 或本地开发
npm run dev:server    # :3001
npm run dev:console   # :3000
npm run dev:origin    # :4000
npm run dev:gateway   # :3002
npm run dev:edge      # :8080
```

访问 http://localhost:3000

| 角色 | 账号 | 密码 | 入口 |
|------|------|------|------|
| 客户 | demo@sdkshield.com | demo123456 | `/` |
| 管理员 | admin@sdkshield.com | admin123456 | `/admin` |

详细部署见 [DEPLOY.md](./DEPLOY.md)

## SDK 接入

```typescript
import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: 'your-app-key',
  accessToken: 'your-token',
  serverUrl: 'http://localhost:3001',
});

await shield.init();
```

## 核心能力

| 模块 | 能力 |
|------|------|
| **CDN 加速** | URL 重写、预连接、预取；支持第三方 CDN 和自建边缘 |
| **API 防护** | 网关验签、限流、挑战 |
| **客户端安全** | 加密、签名、防调试、指纹、威胁上报 |
| **控制台** | 应用管理、CDN 配置、边缘节点、SDK 下载、安全监控 |

## License

MIT
