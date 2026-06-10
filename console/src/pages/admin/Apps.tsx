import { useEffect, useState } from 'react';
import { api } from '../../api/client';

export default function AdminApps() {
  const [apps, setApps] = useState<
    { id: string; name: string; platform: string; app_key: string; status: string; owner_email: string; owner_company: string }[]
  >([]);

  const load = () => api.adminApps().then(setApps).catch(() => {});
  useEffect(() => { load(); }, []);

  const toggle = async (id: string, status: string) => {
    await api.adminSetAppStatus(id, status === 'active' ? 'disabled' : 'active');
    load();
  };

  return (
    <div>
      <h1 className="page-title">全平台应用</h1>
      <p className="page-desc">查看和管理所有客户接入的应用</p>

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr><th>应用</th><th>平台</th><th>客户</th><th>App Key</th><th>状态</th><th>操作</th></tr>
          </thead>
          <tbody>
            {apps.map((a) => (
              <tr key={a.id}>
                <td>{a.name}</td>
                <td><span className="badge badge-success">{a.platform}</span></td>
                <td>{a.owner_email}<br /><small style={{ color: 'var(--text-muted)' }}>{a.owner_company}</small></td>
                <td><code>{a.app_key}</code></td>
                <td><span className={`badge ${a.status === 'active' ? 'badge-success' : 'badge-danger'}`}>{a.status}</span></td>
                <td>
                  <button className="btn btn-sm btn-danger" onClick={() => toggle(a.id, a.status)}>
                    {a.status === 'active' ? '停用' : '启用'}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
