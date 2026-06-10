import { useEffect, useState } from 'react';
import { api } from '../api/client';

const LEVEL_BADGE: Record<string, string> = {
  low: 'badge-success',
  medium: 'badge-warning',
  high: 'badge-danger',
  critical: 'badge-danger',
};

export default function Security() {
  const [events, setEvents] = useState<
    { id: string; app_key: string; type: string; level: string; detail: string; fingerprint: string; created_at: string }[]
  >([]);
  const [stats, setStats] = useState({ total: 0, byType: [] as { type: string; count: number }[], byLevel: [] as { level: string; count: number }[] });

  useEffect(() => {
    api.getEvents().then(setEvents).catch(() => {});
    api.getEventStats().then(setStats).catch(() => {});
  }, []);

  return (
    <div>
      <h1 className="page-title">安全监控</h1>
      <p className="page-desc">实时查看 SDK 上报的安全威胁事件</p>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-value">{stats.total}</div>
          <div className="stat-label">事件总数</div>
        </div>
        {stats.byLevel.map((l) => (
          <div className="stat-card" key={l.level}>
            <div className="stat-value">{l.count}</div>
            <div className="stat-label">{l.level} 级别</div>
          </div>
        ))}
      </div>

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr>
              <th>时间</th>
              <th>应用</th>
              <th>事件类型</th>
              <th>威胁等级</th>
              <th>设备指纹</th>
            </tr>
          </thead>
          <tbody>
            {events.length === 0 ? (
              <tr><td colSpan={5} style={{ textAlign: 'center', color: 'var(--text-muted)' }}>暂无安全事件</td></tr>
            ) : (
              events.map((e) => (
                <tr key={e.id}>
                  <td style={{ fontSize: '13px' }}>{new Date(e.created_at).toLocaleString('zh-CN')}</td>
                  <td><code>{e.app_key.slice(0, 16)}...</code></td>
                  <td>{e.type}</td>
                  <td><span className={`badge ${LEVEL_BADGE[e.level] ?? 'badge-warning'}`}>{e.level}</span></td>
                  <td><code>{e.fingerprint?.slice(0, 12) ?? '-'}...</code></td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
