/**
 * Node.js 服务端接入示例
 *
 * 在服务端使用 secretKey 进行请求签名，
 * 适合 BFF / SSR 场景。
 */
import { ShieldCDN } from '../../src/index.js';

const sdk = new ShieldCDN({
  appId: process.env.SHIELD_APP_ID ?? 'your-app-id',
  secretKey: process.env.SHIELD_SECRET_KEY ?? 'your-secret-key',
  cdnDomain: 'https://cdn.example.com',
  autoIntercept: false, // 服务端通常不需要拦截全局 fetch
  enableSigning: true,
  debug: true,
});

sdk.init();

// 生成 CDN 加速 URL
const imageUrl = sdk.cdnUrl('https://origin.example.com/static/banner.jpg');
console.log('CDN URL:', imageUrl);

// 手动发起签名请求
async function fetchProtectedData() {
  const response = await sdk.request('https://api-gw.example.com/api/data');
  const data = await response.json();
  console.log('Data:', data);
}

fetchProtectedData();
