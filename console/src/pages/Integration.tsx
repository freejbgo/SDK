import { useEffect, useState } from 'react';
import { api } from '../api/client';

export default function Integration() {
  const [appKey, setAppKey] = useState('your-app-key');
  const [serverUrl, setServerUrl] = useState(
    typeof window !== 'undefined'
      ? window.location.origin.replace(':3000', ':3001')
      : 'http://localhost:3001',
  );

  useEffect(() => {
    api.getApps().then((apps) => {
      if (apps.length > 0) setAppKey(apps[0].app_key);
    }).catch(() => {});
  }, []);

  const webCode = `import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  // === 必填参数 ===
  appKey: '${appKey}',
  accessToken: 'your-access-token',  // 浏览器端，勿用 secretKey
  serverUrl: '${serverUrl}',

  // === 可选参数（通常由控制台远程下发，无需填写）===
  // cdnDomain: 'http://localhost:8080',
  // apiGateway: 'http://localhost:3002',
  platform: 'web',
  enableCDN: true,
  enableSigning: true,
  enableEncryption: true,
  enableAntiDebug: true,

  onThreat: (event) => console.warn('安全威胁:', event),
});

await shield.init();

// 手动 CDN 重写
const url = shield.cdnUrl('/static/app.js');

// 受保护 API 请求
const res = await shield.request('/api/user');`;

  const nodeCode = `import { SDKShield } from 'sdk-shield';

const shield = new SDKShield({
  appKey: process.env.SDK_APP_KEY!,
  secretKey: process.env.SDK_SECRET_KEY!,  // 服务端可用 secretKey
  serverUrl: process.env.SDK_SERVER_URL!,
  platform: 'node',
  autoIntercept: false,
});

await shield.init();`;

  return (
    <div>
      <h1 className="page-title">接入指南</h1>
      <p className="page-desc">
        客户开发人员接入文档。完整参数说明见项目
        <a href="https://github.com/freejbgo/SDK/blob/main/docs/INTEGRATION.md" target="_blank" rel="noreferrer"> docs/INTEGRATION.md</a>
      </p>

      <div className="card">
        <div className="card-title">接入流程</div>
        <ol style={{ fontSize: '14px', paddingLeft: '20px', lineHeight: '2.2' }}>
          <li>注册并登录控制台</li>
          <li><strong>应用管理</strong> → 创建应用 → 获取 <code>appKey</code> / <code>secretKey</code></li>
          <li><strong>CDN 加速</strong> → 配置 CDN 域名和 API 网关</li>
          <li><strong>SDK 下载</strong> → 安装 <code>npm install sdk-shield</code></li>
          <li>集成代码并 <code>await shield.init()</code></li>
          <li><strong>安全监控</strong> → 查看威胁事件</li>
        </ol>
      </div>

      <div className="card">
        <div className="card-title">必填参数</div>
        <table className="table">
          <thead><tr><th>参数</th><th>类型</th><th>说明</th></tr></thead>
          <tbody>
            <tr><td><code>appKey</code></td><td>string</td><td>应用 Key，控制台创建应用后获取</td></tr>
            <tr><td><code>serverUrl</code></td><td>string</td><td>控制面 API 地址</td></tr>
            <tr><td><code>accessToken</code></td><td>string</td><td>浏览器/App 端令牌（二选一）</td></tr>
            <tr><td><code>secretKey</code></td><td>string</td><td>服务端密钥（二选一，禁止写入前端）</td></tr>
          </tbody>
        </table>
      </div>

      <div className="card">
        <div className="card-title">Web / H5 接入</div>
        <div className="code-block">{webCode}</div>
      </div>

      <div className="card">
        <div className="card-title">Node.js 接入</div>
        <div className="code-block">{nodeCode}</div>
      </div>

      <div className="card">
        <div className="card-title">自动处理规则</div>
        <table className="table">
          <thead><tr><th>路径</th><th>处理方式</th></tr></thead>
          <tbody>
            <tr><td><code>/static/*</code> <code>/assets/*</code> <code>/js/*</code> 等</td><td>URL 重写到 CDN 域名加速</td></tr>
            <tr><td><code>/api/*</code></td><td>路由到防护网关 + HMAC 签名 + 设备指纹</td></tr>
            <tr><td>其他</td><td>原样发出</td></tr>
          </tbody>
        </table>
      </div>

      <div className="card">
        <div className="card-title">SDK API</div>
        <table className="table">
          <thead><tr><th>方法</th><th>说明</th></tr></thead>
          <tbody>
            <tr><td><code>await shield.init()</code></td><td>初始化，拉取远程配置</td></tr>
            <tr><td><code>shield.cdnUrl(url)</code></td><td>手动 CDN URL 重写</td></tr>
            <tr><td><code>shield.prefetch(urls)</code></td><td>预取资源</td></tr>
            <tr><td><code>shield.request(url)</code></td><td>受保护请求</td></tr>
            <tr><td><code>shield.encrypt(data)</code></td><td>加密敏感数据</td></tr>
            <tr><td><code>shield.getStatus()</code></td><td>运行状态与统计</td></tr>
            <tr><td><code>shield.destroy()</code></td><td>销毁 SDK</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  );
}
