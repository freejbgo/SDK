import { useEffect, useState } from 'react';
import { api } from '../../api/client';

export default function AdminEvents() {
  const [events, setEvents] = useState<
    { id: string; type: string; level: string; app_key: string; app_name: string; owner_email: string; created_at: string }[]
  >([]);

  useEffect(() => {
    api.adminEvents().then(setEvents).catch(() => {});
  }, []);

  return (
    <div>
      <h1 className="page-title">全平台安全事件</h1>
      <p className="page-desc">查看所有客户应用上报的安全威胁</p>

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr><th>时间</th><th>客户</th><th>应用</th><th>类型</th><th>等级</th></tr>
          </thead>
          <tbody>
            {events.length === 0 ? (
              <tr><td colSpan={5} style={{ textAlign: 'center', color: 'var(--text-muted)' }}>暂无事件</td></tr>
            ) : events.map((e) => (
              <tr key={e.id}>
                <td style={{ fontSize: '13px' }}>{new Date(e.created_at).toLocaleString('zh-CN')}</td>
                <td>{e.owner_email}</td>
                <td>{e.app_name ?? e.app_key?.slice(0, 16)}</td>
                <td>{e.type}</td>
                <td><span className="badge badge-warning">{e.level}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
