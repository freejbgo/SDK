import { useEffect, useState } from 'react';

export default function SdkDownload() {
  const [versions, setVersions] = useState<
    { platform: string; version: string; changelog: string; download_url: string }[]
  >([]);

  useEffect(() => {
    fetch('/api/sdk/versions', {
      headers: { Authorization: `Bearer ${localStorage.getItem('token')}` },
    })
      .then((r) => r.json())
      .then(setVersions)
      .catch(() => {});
  }, []);

  const platformLabel: Record<string, string> = {
    web: 'Web / H5',
    android: 'Android',
    ios: 'iOS',
    node: 'Node.js',
  };

  return (
    <div>
      <h1 className="page-title">SDK 下载</h1>
      <p className="page-desc">选择对应平台的 SDK 进行下载和集成</p>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: '16px' }}>
        {versions.map((v) => (
          <div className="card" key={v.platform}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
              <div className="card-title" style={{ margin: 0 }}>{platformLabel[v.platform] ?? v.platform}</div>
              <span className="badge badge-success">v{v.version}</span>
            </div>
            <p style={{ fontSize: '13px', color: 'var(--text-muted)', marginBottom: '16px' }}>{v.changelog}</p>
            {v.download_url.startsWith('/') ? (
              <a className="btn btn-primary btn-sm" href={v.download_url}>下载 SDK</a>
            ) : (
              <span className="badge badge-warning">即将推出</span>
            )}
          </div>
        ))}
      </div>

      <div className="card" style={{ marginTop: '24px' }}>
        <div className="card-title">安装方式</div>
        <div className="code-block">{`# npm 安装
npm install sdk-shield

# 或下载 SDK 文件后直接引入
<script type="module">
  import { SDKShield } from './sdk-shield.js';
</script>`}</div>
      </div>
    </div>
  );
}
