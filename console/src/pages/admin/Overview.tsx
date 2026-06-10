import { useEffect, useState } from 'react';
import { api } from '../../api/client';

export default function AdminOverview() {
  const [stats, setStats] = useState({
    totalCustomers: 0, totalApps: 0, totalEvents: 0,
    onlineEdgeNodes: 0, totalCdnConfigs: 0, newCustomersThisWeek: 0,
  });

  useEffect(() => {
    api.adminStats().then(setStats).catch(() => {});
  }, []);

  return (
    <div>
      <h1 className="page-title">平台概览</h1>
      <p className="page-desc">SDK盾 平台管理员视图 — 全平台运营数据</p>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-value">{stats.totalCustomers}</div>
          <div className="stat-label">注册客户</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.newCustomersThisWeek}</div>
          <div className="stat-label">本周新增</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.totalApps}</div>
          <div className="stat-label">接入应用</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.totalEvents}</div>
          <div className="stat-label">安全事件</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.totalCdnConfigs}</div>
          <div className="stat-label">CDN 配置</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.onlineEdgeNodes}</div>
          <div className="stat-label">在线边缘节点</div>
        </div>
      </div>

      <div className="card">
        <div className="card-title">角色说明</div>
        <table className="table">
          <thead><tr><th>角色</th><th>入口</th><th>权限</th></tr></thead>
          <tbody>
            <tr>
              <td><span className="badge badge-success">客户 (customer)</span></td>
              <td>/</td>
              <td>管理自己的应用、CDN、SDK 下载、安全监控</td>
            </tr>
            <tr>
              <td><span className="badge" style={{ background: 'rgba(167,139,250,0.15)', color: '#a78bfa' }}>管理员 (admin)</span></td>
              <td>/admin</td>
              <td>管理全平台客户、应用、SDK 版本、查看所有安全事件</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  );
}
