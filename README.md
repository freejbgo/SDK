# ShieldCDN SDK

CDN 加速与安全防护 SDK — 让客户一键接入，获得 CDN 分发加速和攻击防御能力。

## 功能特性

| 模块 | 能力 |
|------|------|
| **CDN 加速** | 静态资源 URL 自动重写、边缘节点预连接、资源预取 |
| **请求签名** | HMAC-SHA256 签名，防篡改、防重放 |
| **客户端限流** | 令牌桶算法，抑制异常高频请求 |
| **人机挑战** | 自动处理 403 挑战响应，对接 Turnstile / reCAPTCHA |
| **设备指纹** | 浏览器环境特征采集，辅助服务端风控 |
| **全局拦截** | 自动拦截 `fetch` 和 `XMLHttpRequest`，零改造接入 |

## 快速开始

### 安装

```bash
npm install @shieldcdn/sdk
```

### 浏览器接入

```html
<script type="module">
  import { ShieldCDN } from '@shieldcdn/sdk';

  const sdk = new ShieldCDN({
    appId: 'your-app-id',
    accessToken: 'your-access-token',
    cdnDomain: 'https://cdn.yourplatform.com',
    apiGateway: 'https://api-gw.yourplatform.com',
  });

  sdk.init();
  // 此后所有 fetch / XHR 请求自动走 CDN 加速和安全防护
</script>
```

### Node.js / SSR 接入

```typescript
import { ShieldCDN } from '@shieldcdn/sdk';

const sdk = new ShieldCDN({
  appId: 'your-app-id',
  secretKey: 'your-secret-key',
  cdnDomain: 'https://cdn.yourplatform.com',
  autoIntercept: false,
});

sdk.init();

const cdnUrl = sdk.cdnUrl('https://origin.com/static/app.js');
```

## 配置项

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `appId` | `string` | 是 | 平台分配的 App ID |
| `secretKey` | `string` | 二选一 | 密钥（服务端使用） |
| `accessToken` | `string` | 二选一 | 访问令牌（浏览器端使用） |
| `cdnDomain` | `string` | 是 | CDN 加速域名 |
| `apiGateway` | `string` | 否 | API 防护网关域名 |
| `autoIntercept` | `boolean` | 否 | 自动拦截 fetch，默认 `true` |
| `autoInterceptXHR` | `boolean` | 否 | 自动拦截 XHR，默认 `true` |
| `enableSigning` | `boolean` | 否 | 启用请求签名，默认 `true` |
| `enableRateLimit` | `boolean` | 否 | 启用客户端限流，默认 `true` |
| `maxRequestsPerSecond` | `number` | 否 | 每秒最大请求数，默认 `50` |
| `cdnPathPrefixes` | `string[]` | 否 | CDN 加速路径前缀 |
| `protectedPathPrefixes` | `string[]` | 否 | 需防护的 API 路径前缀 |
| `onChallenge` | `function` | 否 | 人机验证回调 |
| `onSecurityEvent` | `function` | 否 | 安全事件回调 |
| `debug` | `boolean` | 否 | 调试模式 |

## 架构

```
客户网站
  │
  ▼
┌─────────────────────────────────┐
│         ShieldCDN SDK           │
│  ┌───────────┐ ┌─────────────┐  │
│  │ CDN 加速   │ │ 安全防护     │  │
│  │ ·URL重写   │ │ ·请求签名    │  │
│  │ ·预连接    │ │ ·客户端限流  │  │
│  │ ·资源预取  │ │ ·人机挑战    │  │
│  │           │ │ ·设备指纹    │  │
│  └───────────┘ └─────────────┘  │
│  ┌───────────────────────────┐  │
│  │  fetch / XHR 拦截器        │  │
│  └───────────────────────────┘  │
└────────────┬────────────────────┘
             │
     ┌───────┴───────┐
     ▼               ▼
 CDN 边缘节点    API 防护网关
 (静态加速)      (WAF / 签名验证)
```

## API 参考

### `sdk.init()`

初始化 SDK，安装请求拦截器并预连接 CDN 节点。

### `sdk.cdnUrl(url: string): string`

将原始 URL 重写为 CDN 加速地址。

### `sdk.prefetch(urls: string | string[]): void`

预取资源到浏览器缓存。

### `sdk.request(url, init?): Promise<Response>`

发起受保护的 HTTP 请求（自动签名 + 指纹）。

### `sdk.getFingerprint(): Promise<string>`

获取当前设备指纹。

### `sdk.getStatus(): SDKStatus`

获取 SDK 运行状态和统计数据。

### `sdk.on(event, handler): () => void`

监听 SDK 事件（`security` 等）。

### `sdk.destroy()`

销毁 SDK，恢复原始 fetch。

## 开发

```bash
# 安装依赖
npm install

# 开发模式（热更新）
npm run dev

# 构建
npm run build

# 类型检查
npm run typecheck

# 测试
npm test
```

## 目录结构

```
src/
├── core/           # SDK 核心（Client, Config, Events）
├── cdn/            # CDN 加速模块
├── security/       # 安全防护模块
├── interceptors/   # fetch / XHR 拦截器
├── types.ts        # 类型定义
└── index.ts        # 入口
examples/
├── browser/        # 浏览器接入示例
└── node/           # Node.js 接入示例
```

## License

MIT
