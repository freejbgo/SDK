# 客户接入指南

本文档面向**客户开发人员**，说明如何将 SDK盾 集成到 Web / Node.js 应用中。

---

## 1. 接入流程概览

```
① 注册控制台账号
      ↓
② 创建应用 → 获取 appKey、secretKey
      ↓
③ 配置 CDN（第三方 或 自建边缘）
      ↓
④ 下载 SDK → 安装到项目
      ↓
⑤ 初始化 SDKShield → 联调验证
      ↓
⑥ 控制台查看安全监控
```

---

## 2. 控制台操作

### 2.1 注册与登录

访问控制台（默认 `http://localhost:3000`），注册企业账号并登录。

### 2.2 创建应用

进入 **应用管理** → **创建应用**，填写：

| 字段 | 说明 | 示例 |
|------|------|------|
| 应用名称 | 业务标识 | `我的官网` |
| 平台 | 运行环境 | `web` / `android` / `ios` / `node` |

创建成功后获得：

| 凭证 | 说明 | 使用场景 |
|------|------|----------|
| `appKey` | 应用唯一标识 | SDK 初始化必填，可公开 |
| `secretKey` | 应用密钥 | **服务端**签名，严禁暴露到浏览器 |

> 浏览器 / App 端请使用控制台颁发的 `accessToken`（或使用 secretKey 派生的短期令牌），不要将 `secretKey` 写入前端代码。

### 2.3 配置 CDN

进入 **CDN 加速** → **添加 CDN 配置**：

| 字段 | 说明 | 示例 |
|------|------|------|
| CDN 模式 | `third_party` 第三方 / `self_hosted` 自建 | 自建边缘 |
| 提供商 | cloudflare / aliyun / tencent / custom | custom |
| CDN 域名 | 静态资源加速地址 | `http://localhost:8080` |
| 源站地址 | 真实业务服务器 | `http://localhost:4000` |
| API 网关 | SDK盾 防护网关地址 | `http://localhost:3002` |

配置保存后，SDK 初始化时会自动拉取，无需在代码中硬编码 CDN 域名。

### 2.4 下载 SDK

进入 **SDK 下载**，选择对应平台下载，或通过 npm 安装：

```bash
npm install sdk-shield
```

---

## 3. SDK 安装

### npm 安装（推荐）

```bash
npm install sdk-shield
```

### 直接引入

```html
<script type="module">
  import { SDKShield } from './sdk-shield.js';
</script>
```

---

## 4. 初始化配置参数

### 4.1 完整参数表

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `appKey` | `string` | ✅ | — | 控制台创建应用后获取 |
| `serverUrl` | `string` | ✅ | — | 控制面 API 地址，如 `https://api.yourplatform.com` |
| `secretKey` | `string` | 二选一 | — | 应用密钥，**仅服务端使用** |
| `accessToken` | `string` | 二选一 | — | 访问令牌，**浏览器/App 端使用** |
| `cdnDomain` | `string` | ❌ | 远程下发 | CDN 加速域名，通常由控制台配置自动下发 |
| `apiGateway` | `string` | ❌ | 远程下发 | API 防护网关地址，通常由控制台配置自动下发 |
| `platform` | `string` | ❌ | `'web'` | 平台：`web` / `android` / `ios` / `node` |
| `autoIntercept` | `boolean` | ❌ | `true` | 自动拦截全局 `fetch` |
| `autoInterceptXHR` | `boolean` | ❌ | `true` | 自动拦截 `XMLHttpRequest` |
| `enableCDN` | `boolean` | ❌ | `true` | 启用 CDN URL 重写与预连接 |
| `enableEncryption` | `boolean` | ❌ | `true` | 启用 AES-GCM 请求体加密 |
| `enableSigning` | `boolean` | ❌ | `true` | 启用 HMAC-SHA256 请求签名 |
| `enableAntiDebug` | `boolean` | ❌ | `true` | 启用防调试检测 |
| `enableIntegrityCheck` | `boolean` | ❌ | `true` | 启用完整性校验 |
| `enableRateLimit` | `boolean` | ❌ | `true` | 启用客户端限流 |
| `maxRequestsPerSecond` | `number` | ❌ | `50` | 客户端每秒最大请求数 |
| `cdnPathPrefixes` | `string[]` | ❌ | 见下方 | 走 CDN 加速的路径前缀 |
| `protectedPathPrefixes` | `string[]` | ❌ | `['/api/']` | 走防护网关的路径前缀 |
| `onChallenge` | `function` | ❌ | — | 人机挑战回调 |
| `onThreat` | `function` | ❌ | — | 安全威胁回调 |
| `debug` | `boolean` | ❌ | `false` | 调试日志 |

**默认 CDN 路径前缀：**
```json
["/static/", "/assets/", "/images/", "/js/", "/css/", "/media/"]
```

### 4.2 远程配置（自动下发）

SDK 调用 `init()` 时会请求：

```
GET {serverUrl}/api/config/{appKey}
```

响应示例：

```json
{
  "enableSigning": true,
  "enableEncryption": true,
  "enableAntiDebug": true,
  "enableCDN": true,
  "maxRequestsPerSecond": 50,
  "protectedPathPrefixes": ["/api/"],
  "cdnPathPrefixes": ["/static/", "/assets/", "/js/", "/css/"],
  "cdn": {
    "mode": "self_hosted",
    "provider": "custom",
    "cdnDomain": "http://localhost:8080",
    "originDomain": "http://localhost:4000",
    "apiGateway": "http://localhost:3002"
  }
}
```

本地配置与远程配置合并，**远程配置优先**。

---

## 5. 接入示例

### 5.1 Web / H5（浏览器）

```typescript
import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  // 必填
  appKey: 'app_xxxxxxxxxxxxxxxx',
  accessToken: 'your-access-token',       // 浏览器端用 accessToken，不要用 secretKey
  serverUrl: 'https://api.yourplatform.com',

  // 可选：本地覆盖（通常不需要，控制台会自动下发）
  // cdnDomain: 'https://cdn.yourplatform.com',
  // apiGateway: 'https://gw.yourplatform.com',

  platform: 'web',
  debug: true,

  // 安全威胁回调
  onThreat: (event) => {
    console.warn('[SDK盾] 安全事件:', event.type, event.level);
  },

  // 人机挑战回调（网关返回 403 挑战时触发）
  onChallenge: async (challenge) => {
    // 接入 Turnstile / reCAPTCHA 等
    return 'challenge-token';
  },
});

// 必须 await init()
await shield.init();

// 此后所有 fetch / XHR 自动处理：
// - /static/* → CDN 加速
// - /api/*    → 签名 + 路由到网关
```

### 5.2 Node.js / SSR / BFF

```typescript
import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: process.env.SDK_APP_KEY!,
  secretKey: process.env.SDK_SECRET_KEY!,   // 服务端可用 secretKey
  serverUrl: process.env.SDK_SERVER_URL!,
  platform: 'node',
  autoIntercept: false,                     // 服务端一般不拦截全局 fetch
});

await shield.init();

// 手动发起受保护请求
const res = await shield.request('https://gw.yourplatform.com/api/user');
const data = await res.json();
```

### 5.3 HTML 直接引入

```html
<!DOCTYPE html>
<html>
<head>
  <title>SDK盾 接入示例</title>
</head>
<body>
  <script type="module">
    import { SDKShield } from './sdk-shield.js';

    const shield = new SDKShield({
      appKey: 'app_xxxxxxxxxxxxxxxx',
      accessToken: 'your-access-token',
      serverUrl: 'http://localhost:3001',
    });

    await shield.init();
    console.log('SDK盾 状态:', shield.getStatus());
  </script>
</body>
</html>
```

---

## 6. SDK API 参考

### 6.1 方法

| 方法 | 说明 | 返回值 |
|------|------|--------|
| `await shield.init()` | 初始化：拉取远程配置、安装拦截器 | `SDKShield` |
| `shield.destroy()` | 销毁 SDK，恢复原始 fetch | `void` |
| `shield.cdnUrl(url)` | 手动将 URL 重写为 CDN 地址 | `string` |
| `shield.prefetch(urls)` | 预取资源到浏览器缓存 | `void` |
| `shield.request(url, init?)` | 发起受保护 HTTP 请求 | `Promise<Response>` |
| `await shield.encrypt(data)` | AES-GCM 加密字符串 | `Promise<string>` |
| `await shield.decrypt(data)` | AES-GCM 解密字符串 | `Promise<string>` |
| `await shield.getFingerprint()` | 获取设备指纹 | `Promise<string>` |
| `shield.getStatus()` | 获取运行状态与统计 | `SDKShieldStatus` |
| `shield.on(event, handler)` | 监听事件（如 `threat`） | `() => void` 取消订阅 |
| `shield.updateConfig(partial)` | 运行时更新配置 | `void` |

### 6.2 getStatus() 返回值

```typescript
{
  initialized: boolean;      // 是否已初始化
  appKey: string;
  platform: string;
  cdnMode: 'third_party' | 'self_hosted' | 'none';
  cdnDomain: string;         // 当前 CDN 域名
  apiGateway: string;        // 当前网关地址
  interceptActive: boolean;
  requestCount: number;      // 总请求数
  blockedCount: number;      // 被限流拦截数
  threatCount: number;       // 安全威胁数
  cdnRewriteCount: number;   // CDN 重写次数
  antiDebugActive: boolean;
}
```

---

## 7. 请求签名协议

SDK 对 `protectedPathPrefixes` 匹配的请求自动添加以下 HTTP 头：

| 请求头 | 说明 |
|--------|------|
| `X-SDK-Shield-App-Key` | 应用 Key |
| `X-SDK-Shield-Timestamp` | Unix 时间戳（秒） |
| `X-SDK-Shield-Nonce` | 16 字节随机十六进制 |
| `X-SDK-Shield-Signature` | HMAC-SHA256 签名 |
| `X-SDK-Shield-Fingerprint` | 设备指纹 |
| `X-SDK-Shield-Encrypted` | 值为 `1` 时表示请求体已加密 |

### 签名算法

```
payload = METHOD + "\n" + URL + "\n" + timestamp + "\n" + nonce + "\n" + body
signature = HMAC-SHA256(payload, secretKey)
```

- `METHOD`：大写 HTTP 方法，如 `GET`、`POST`
- `URL`：完整请求 URL（含协议、域名、路径）
- `body`：请求体字符串，GET 请求为空字符串

### 网关验签

API 防护网关收到请求后：
1. 检查 `X-SDK-Shield-*` 头是否完整
2. 从控制面查询 `secretKey`
3. 重新计算签名并比对
4. 检查时间戳是否在 5 分钟有效期内
5. 验签通过 → 转发到源站，附加 `X-SDK-Shield-Verified: 1`

源站可据此判断请求是否经过 SDK盾 验证：

```javascript
// 源站示例（Express）
app.get('/api/user', (req, res) => {
  if (req.headers['x-sdk-shield-verified'] !== '1') {
    return res.status(403).json({ error: '未通过 SDK盾 验签' });
  }
  res.json({ id: 1, name: '用户' });
});
```

---

## 8. 自动处理规则

SDK 安装拦截器后，请求按以下规则自动处理：

| 请求路径 | 处理方式 |
|----------|----------|
| 匹配 `cdnPathPrefixes` | URL 重写到 `cdnDomain` |
| 匹配 `protectedPathPrefixes` | 路由到 `apiGateway` + 签名 + 指纹 |
| 其他 | 原样发出 |

默认：
- CDN 路径：`/static/`、`/assets/`、`/images/`、`/js/`、`/css/`、`/media/`
- 防护路径：`/api/`

---

## 9. 安全事件

SDK 检测到威胁时触发 `onThreat` 回调，并上报到 `POST {serverUrl}/api/events`：

| 事件类型 | 说明 | 等级 |
|----------|------|------|
| `cdn-rewrite` | CDN URL 已重写 | low |
| `signed` | 请求已签名 | low |
| `rate-limited` | 客户端限流触发 | medium |
| `debug-detected` | 检测到调试器 | high / critical |
| `tamper-detected` | 完整性校验失败 | high |
| `challenge-required` | 需要人机验证 | medium |
| `blocked` | 请求被拦截 | high |

在控制台 **安全监控** 页可查看所有上报事件。

---

## 10. 联调检查清单

- [ ] 控制台已创建应用，获取 `appKey`
- [ ] CDN 配置已保存（CDN 域名 + 网关地址）
- [ ] SDK 已安装并 `await shield.init()` 成功
- [ ] `shield.getStatus()` 中 `cdnDomain`、`apiGateway` 不为空
- [ ] 访问 `/static/xxx` 时 Network 面板显示 CDN 域名
- [ ] 访问 `/api/xxx` 时请求头包含 `X-SDK-Shield-Signature`
- [ ] 网关返回 200，源站收到 `X-SDK-Shield-Verified: 1`
- [ ] 控制台安全监控页有事件记录

---

## 11. 常见问题

### Q: 浏览器端能用 secretKey 吗？

**不能。** `secretKey` 只用于服务端。浏览器端使用 `accessToken`，否则密钥会泄露。

### Q: 还需要手动配置 cdnDomain 吗？

通常不需要。在控制台配置 CDN 后，SDK 初始化时自动拉取。仅在测试或特殊场景下本地覆盖。

### Q: 如何关闭某项安全能力？

```typescript
const shield = new SDKShield({
  appKey: '...',
  accessToken: '...',
  serverUrl: '...',
  enableAntiDebug: false,  // 关闭防调试
  enableCDN: false,        // 关闭 CDN
});
```

或在控制台调整远程配置（后续版本支持）。

### Q: 第三方 CDN 如何对接？

1. 在 Cloudflare / 阿里云等配置源站指向你的 origin
2. 控制台 CDN 模式选「第三方」，填写第三方分配的 CDN 域名
3. SDK 自动将静态资源 URL 重写到该域名

详见 [部署指南 - CDN 配置](./DEPLOY.md#cdn-配置)。
