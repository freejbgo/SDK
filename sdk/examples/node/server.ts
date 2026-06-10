import { SDKShield } from '../../src/index.js';

const shield = new SDKShield({
  appKey: process.env.SDK_APP_KEY ?? 'your-app-key',
  secretKey: process.env.SDK_SECRET_KEY ?? 'your-secret-key',
  serverUrl: process.env.SDK_SERVER_URL ?? 'http://localhost:3001',
  platform: 'node',
  autoIntercept: false,
  debug: true,
});

await shield.init();
console.log('SDK盾 状态:', shield.getStatus());
