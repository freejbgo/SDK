# sdk-shield

SDK盾 客户端 SDK，嵌入到客户 Web / Node.js 应用中使用。

## 安装

```bash
npm install sdk-shield
```

## 快速使用

```typescript
import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: 'your-app-key',
  accessToken: 'your-access-token',
  serverUrl: 'https://api.yourplatform.com',
});

await shield.init();
```

## 文档

完整接入参数、API 参考、签名协议见项目根目录：

- [客户接入指南](../docs/INTEGRATION.md)
- [架构说明](../docs/ARCHITECTURE.md)

## 构建

```bash
npm run build    # 输出 dist/index.js + dist/index.cjs
npm test
```
