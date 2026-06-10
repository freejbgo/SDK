# SDK盾 完整部署指南

## 架构总览

```
用户 App（嵌入 SDK盾）
    │
    ├── 静态资源 ──→ CDN（第三方 或 自建 Edge）──→ 源站 Origin
    │
    └── API 请求 ──→ API 防护网关 Gateway（验签）──→ 源站 Origin

控制台 Console ←──→ 控制面 API Server
                         ├── 应用/密钥管理
                         ├── CDN 配置下发
                         ├── 边缘节点管理
                         └── 安全事件收集
```

## 方式一：Docker 一键部署（推荐）

```bash
# 构建 SDK
npm install && npm run build:sdk

# 启动全部服务
docker compose up -d --build

# 访问
# 控制台:  http://localhost:3000
# API:     http://localhost:3001
# 网关:    http://localhost:3002
# 边缘CDN: http://localhost:8080
# 源站:    http://localhost:4000
```

| 角色 | 账号 | 密码 | 入口 |
|------|------|------|------|
| 客户 | demo@sdkshield.com | demo123456 | `/` 客户控制台 |
| 管理员 | admin@sdkshield.com | admin123456 | `/admin` 平台管理后台 |

## 方式二：本地开发部署

```bash
npm install
npm run build:sdk

# 5 个终端分别启动
npm run dev:server    # 控制面 API     → :3001
npm run dev:console   # 管理后台       → :3000
npm run dev:origin    # 演示源站       → :4000
npm run dev:gateway   # API 防护网关   → :3002
npm run dev:edge      # 自建 CDN 边缘  → :8080
```

## CDN 两种模式

### 模式 A：第三方 CDN（Cloudflare / 阿里云 / 腾讯云）

1. 控制台 → CDN 加速 → 添加配置
2. 模式选「第三方 CDN」，选择提供商
3. 填写：
   - **源站地址**：你的真实服务器 `https://origin.example.com`
   - **CDN 域名**：第三方分配的加速域名 `https://cdn.example.com`
   - **API 网关**：SDK盾 网关地址 `https://gw.example.com`
4. 在第三方 CDN 控制台将源站指向你的 origin
5. SDK 自动将 `/static/` 等资源重写到 CDN 域名

### 模式 B：自建边缘节点

1. 控制台 → 边缘节点 → 注册节点
2. 在边缘服务器部署 edge 服务：

```bash
docker run -d \
  -e ORIGIN_URL=http://your-origin:4000 \
  -e CONTROL_PLANE=http://api.yourplatform.com:3001 \
  -e EDGE_NODE_ID=<节点ID> \
  -e APP_KEY=<应用Key> \
  -p 8080:8080 \
  sdk-shield-edge
```

3. 控制台 → CDN 加速 → 模式选「自建边缘」
4. CDN 域名填边缘节点地址 `http://edge1.example.com:8080`

## 客户 SDK 接入

```typescript
import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: 'app_xxx',              // 控制台创建应用获取
  accessToken: 'token_xxx',       // 控制台获取
  serverUrl: 'https://api.yourplatform.com',
});

await shield.init();
// SDK 自动从控制台拉取 CDN 域名、网关地址等配置
// /static/* → CDN 边缘加速
// /api/*    → 网关验签 → 源站
```

## 生产环境域名规划

| 服务 | 域名示例 | 端口 |
|------|----------|------|
| 控制台 | console.yourplatform.com | 443 |
| 控制面 API | api.yourplatform.com | 443 |
| CDN（第三方） | cdn.yourplatform.com | 443 |
| CDN（自建边缘） | edge-cn.yourplatform.com | 443 |
| API 网关 | gw.yourplatform.com | 443 |
| 源站（内网） | origin.internal | 不对外 |

## 安全建议

- 源站不对外暴露，只接受 Gateway 和 Edge 回源
- 修改 `JWT_SECRET` 和 `INTERNAL_KEY` 环境变量
- Gateway 与 Server 之间通过内网通信
- 启用 HTTPS（Nginx / Caddy 反代）
