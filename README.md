# SDK盾

**软件开发工具包安全防护盾** — 通过在应用程序中嵌入 SDK 组件，为 App 和客户端软件提供网络安全防护、防黑客攻击、防外挂及数据加密的综合性安全解决方案。

参考 [网易易盾](https://dun.163.com/)、爱加密、梆梆安全等成熟 SDK 安全厂商的产品形态。

## 产品架构

```
┌─────────────────────────────────────────────────────┐
│                   SDK盾 控制台                        │
│  注册登录 → 创建应用 → 下载SDK → 接入指南 → 安全监控    │
└──────────────────────┬──────────────────────────────┘
                       │ API
┌──────────────────────┴──────────────────────────────┐
│              SDK盾 服务端 (API)                       │
│  用户认证 / 应用管理 / SDK分发 / 配置下发 / 事件收集    │
└──────────────────────┬──────────────────────────────┘
                       │
┌──────────────────────┴──────────────────────────────┐
│              SDK盾 客户端 SDK                         │
│  通信加密 / 请求签名 / 防调试 / 设备指纹 / 威胁上报     │
└─────────────────────────────────────────────────────┘
```

## 项目结构

```
├── sdk/          # 客户端 SDK（嵌入到客户应用中）
├── server/       # 控制台后端 API
├── console/      # 客户管理后台（Web 控制台）
└── package.json  # Monorepo 工作区
```

## 快速开始

### 1. 安装依赖

```bash
npm install
```

### 2. 构建 SDK

```bash
npm run build:sdk
```

### 3. 启动控制台

```bash
# 终端 1：启动 API 服务
npm run dev:server

# 终端 2：启动管理后台
npm run dev:console
```

访问 http://localhost:3000 进入控制台。

**演示账号**：`demo@sdkshield.com` / `demo123456`

### 4. 客户接入流程

1. 注册/登录控制台
2. 在「应用管理」创建应用，获取 App Key 和 Secret Key
3. 在「SDK 下载」下载对应平台 SDK
4. 按「接入指南」集成到应用中
5. 在「安全监控」查看威胁事件

## SDK 接入示例

```typescript
import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: 'your-app-key',
  accessToken: 'your-access-token',
  serverUrl: 'https://console.example.com',
  enableEncryption: true,
  enableSigning: true,
  enableAntiDebug: true,
});

await shield.init();
```

## 核心安全能力

| 能力 | 说明 | 对标 |
|------|------|------|
| 通信加密 | AES-GCM 加密敏感数据 | 易盾通信协议加密 |
| 请求签名 | HMAC-SHA256 防篡改重放 | 易盾 SecretId/SecretKey |
| 防调试 | 检测 DevTools / debugger | 爱加密防调试 |
| 设备指纹 | 环境特征风控识别 | 易盾设备指纹 |
| 客户端限流 | 抑制异常高频请求 | 易盾风控引擎 |
| 远程配置 | 控制台下发安全策略 | 易盾控制台 |
| 威胁上报 | 实时事件推送至控制台 | 易盾安全监控 |

## 开发命令

```bash
npm run build          # 构建全部
npm run build:sdk      # 仅构建 SDK
npm run dev:server     # 启动 API（端口 3001）
npm run dev:console    # 启动控制台（端口 3000）
npm test               # 运行 SDK 测试
```

## License

MIT
