import { useEffect, useState } from 'react';
import { api } from '../api/client';

export default function Integration() {
  const [appKey, setAppKey] = useState('your-app-key');

  useEffect(() => {
    api.getApps().then((apps) => {
      if (apps.length > 0) setAppKey(apps[0].app_key);
    }).catch(() => {});
  }, []);

  const webCode = `import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: '${appKey}',
  accessToken: 'your-access-token',  // 浏览器端
  serverUrl: '${window.location.origin.replace(':3000', ':3001')}',
  platform: 'web',
  enableEncryption: true,   // 数据加密
  enableSigning: true,      // 请求签名
  enableAntiDebug: true,    // 防调试
  onThreat: (event) => {
    console.warn('安全威胁:', event);
  },
});

await shield.init();

// 加密敏感数据
const encrypted = await shield.encrypt('sensitive data');

// 发起受保护请求（自动签名 + 指纹）
const res = await shield.request('/api/user/profile');`;

  const nodeCode = `import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: '${appKey}',
  secretKey: process.env.SDK_SECRET_KEY,  // 服务端
  serverUrl: 'https://your-console.example.com',
  platform: 'node',
  autoIntercept: false,
});

await shield.init();`;

  return (
    <div>
      <h1 className="page-title">接入指南</h1>
      <p className="page-desc">参考易盾、爱加密等成熟 SDK 厂商的标准接入流程</p>

      <div className="card">
        <div className="card-title">接入流程</div>
        <ol style={{ fontSize: '14px', paddingLeft: '20px', lineHeight: '2' }}>
          <li>在「应用管理」中创建应用，获取 <strong>App Key</strong> 和 <strong>Secret Key</strong></li>
          <li>在「SDK 下载」中下载对应平台的 SDK 包</li>
          <li>将 SDK 集成到您的应用中，填入 App Key 和密钥</li>
          <li>调用 <code>shield.init()</code> 启动防护</li>
          <li>在「安全监控」中查看实时威胁数据</li>
        </ol>
      </div>

      <div className="card">
        <div className="card-title">Web / H5 接入</div>
        <div className="code-block">{webCode}</div>
      </div>

      <div className="card">
        <div className="card-title">Node.js / 服务端接入</div>
        <div className="code-block">{nodeCode}</div>
      </div>

      <div className="card">
        <div className="card-title">安全能力说明</div>
        <table className="table">
          <thead>
            <tr><th>能力</th><th>说明</th><th>对标</th></tr>
          </thead>
          <tbody>
            <tr><td>通信加密</td><td>AES-GCM 加密请求体，防止中间人攻击</td><td>易盾通信协议加密</td></tr>
            <tr><td>请求签名</td><td>HMAC-SHA256 签名，防篡改和重放</td><td>易盾 SecretId/SecretKey</td></tr>
            <tr><td>防调试</td><td>检测 DevTools 和 debugger 断点</td><td>爱加密防调试</td></tr>
            <tr><td>设备指纹</td><td>采集环境特征辅助风控</td><td>易盾设备指纹</td></tr>
            <tr><td>客户端限流</td><td>令牌桶抑制异常高频请求</td><td>易盾风控引擎</td></tr>
            <tr><td>远程配置</td><td>控制台下发策略，无需发版</td><td>易盾控制台配置</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  );
}
