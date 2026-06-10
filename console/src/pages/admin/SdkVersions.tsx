import { useEffect, useState } from 'react';
import { api } from '../../api/client';

export default function AdminSdkVersions() {
  const [versions, setVersions] = useState<
    { id: string; platform: string; version: string; changelog: string; created_at: string }[]
  >([]);
  const [platform, setPlatform] = useState('web');
  const [version, setVersion] = useState('');
  const [changelog, setChangelog] = useState('');

  const load = () => api.adminSdkVersions().then(setVersions).catch(() => {});
  useEffect(() => { load(); }, []);

  const publish = async (e: React.FormEvent) => {
    e.preventDefault();
    await api.adminPublishSdk({ platform, version, changelog });
    setVersion('');
    setChangelog('');
    load();
  };

  return (
    <div>
      <h1 className="page-title">SDK 版本管理</h1>
      <p className="page-desc">发布和管理供客户下载的 SDK 版本</p>

      <div className="card">
        <div className="card-title">发布新版本</div>
        <form onSubmit={publish} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 2fr auto', gap: '12px', alignItems: 'end' }}>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">平台</label>
            <select className="select" value={platform} onChange={(e) => setPlatform(e.target.value)}>
              <option value="web">Web</option>
              <option value="android">Android</option>
              <option value="ios">iOS</option>
              <option value="node">Node.js</option>
            </select>
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">版本号</label>
            <input className="input" value={version} onChange={(e) => setVersion(e.target.value)} placeholder="0.2.0" required />
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">更新说明</label>
            <input className="input" value={changelog} onChange={(e) => setChangelog(e.target.value)} placeholder="更新内容" />
          </div>
          <button className="btn btn-primary" type="submit">发布</button>
        </form>
      </div>

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead><tr><th>平台</th><th>版本</th><th>说明</th><th>发布时间</th></tr></thead>
          <tbody>
            {versions.map((v) => (
              <tr key={v.id}>
                <td>{v.platform}</td>
                <td><span className="badge badge-success">v{v.version}</span></td>
                <td>{v.changelog}</td>
                <td style={{ fontSize: '13px' }}>{new Date(v.created_at).toLocaleString('zh-CN')}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
