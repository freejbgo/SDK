import { useEffect, useState } from 'react';
import { api } from '../api/client';

export default function Apps() {
  const [apps, setApps] = useState<
    { id: string; name: string; platform: string; app_key: string; secret_key: string; status: string; created_at: string }[]
  >([]);
  const [showCreate, setShowCreate] = useState(false);
  const [name, setName] = useState('');
  const [platform, setPlatform] = useState('web');
  const [loading, setLoading] = useState(false);

  const load = () => api.getApps().then(setApps).catch(() => {});

  useEffect(() => { load(); }, []);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    try {
      await api.createApp(name, platform);
      setShowCreate(false);
      setName('');
      load();
    } catch (err) {
      alert(err instanceof Error ? err.message : '创建失败');
    } finally {
      setLoading(false);
    }
  };

  const remove = async (id: string) => {
    if (!confirm('确定删除此应用？删除后 SDK 将停止工作。')) return;
    await api.deleteApp(id);
    load();
  };

  const copy = (text: string) => navigator.clipboard.writeText(text);

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '32px' }}>
        <div>
          <h1 className="page-title">应用管理</h1>
          <p className="page-desc" style={{ marginBottom: 0 }}>创建应用获取 App Key 和 Secret Key，用于 SDK 接入</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowCreate(true)}>+ 创建应用</button>
      </div>

      {showCreate && (
        <div className="card">
          <div className="card-title">创建新应用</div>
          <form onSubmit={create}>
            <div className="form-group">
              <label className="form-label">应用名称</label>
              <input className="input" value={name} onChange={(e) => setName(e.target.value)} required placeholder="如：我的游戏 / 官网" />
            </div>
            <div className="form-group">
              <label className="form-label">平台</label>
              <select className="select" value={platform} onChange={(e) => setPlatform(e.target.value)}>
                <option value="web">Web / H5</option>
                <option value="android">Android</option>
                <option value="ios">iOS</option>
                <option value="node">Node.js</option>
              </select>
            </div>
            <div style={{ display: 'flex', gap: '8px' }}>
              <button className="btn btn-primary" disabled={loading}>{loading ? '创建中...' : '确认创建'}</button>
              <button type="button" className="btn" style={{ background: 'var(--surface2)', color: 'var(--text)' }} onClick={() => setShowCreate(false)}>取消</button>
            </div>
          </form>
        </div>
      )}

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr>
              <th>应用名称</th>
              <th>平台</th>
              <th>App Key</th>
              <th>Secret Key</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            {apps.length === 0 ? (
              <tr><td colSpan={6} style={{ textAlign: 'center', color: 'var(--text-muted)' }}>暂无应用，点击上方按钮创建</td></tr>
            ) : (
              apps.map((app) => (
                <tr key={app.id}>
                  <td>{app.name}</td>
                  <td><span className="badge badge-success">{app.platform}</span></td>
                  <td><code>{app.app_key}</code> <button className="btn btn-sm" onClick={() => copy(app.app_key)}>复制</button></td>
                  <td><code>{app.secret_key.slice(0, 12)}...</code> <button className="btn btn-sm" onClick={() => copy(app.secret_key)}>复制</button></td>
                  <td><span className="badge badge-success">{app.status}</span></td>
                  <td><button className="btn btn-sm btn-danger" onClick={() => remove(app.id)}>删除</button></td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
