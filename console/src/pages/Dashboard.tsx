import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';

export default function Dashboard() {
  const [stats, setStats] = useState({ total: 0, byType: [] as { type: string; count: number }[], byLevel: [] as { level: string; count: number }[] });
  const [appCount, setAppCount] = useState(0);

  useEffect(() => {
    api.getEventStats().then(setStats).catch(() => {});
    api.getApps().then((apps) => setAppCount(apps.length)).catch(() => {});
  }, []);

  return (
    <div>
      <h1 className="page-title">概览</h1>
      <p className="page-desc">SDK盾 为您的应用提供全方位安全防护</p>

      <div className="steps">
        <div className="step"><div className="step-num">1</div>注册账号</div>
        <div className="step"><div className="step-num">2</div>创建应用</div>
        <div className="step"><div className="step-num">3</div>下载 SDK</div>
        <div className="step"><div className="step-num">4</div>接入使用</div>
      </div>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-value">{appCount}</div>
          <div className="stat-label">已创建应用</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.total}</div>
          <div className="stat-label">安全事件总数</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">4</div>
          <div className="stat-label">支持平台</div>
        </div>
      </div>

      <div className="card">
        <div className="card-title">核心能力</div>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '16px', fontSize: '14px' }}>
          <div>🛡️ 网络安全防护 — 通信加密、请求签名</div>
          <div>🔒 防黑客攻击 — 防调试、完整性校验</div>
          <div>🚫 防外挂作弊 — 设备指纹、环境检测</div>
          <div>🔐 数据加密 — AES-GCM 敏感数据保护</div>
        </div>
      </div>

      <div className="card">
        <div className="card-title">快速开始</div>
        <p style={{ fontSize: '14px', color: 'var(--text-muted)', marginBottom: '16px' }}>
          按照以下步骤完成 SDK 接入，参考网易易盾、爱加密等成熟厂商的标准流程。
        </p>
        <div style={{ display: 'flex', gap: '12px' }}>
          <Link to="/apps" className="btn btn-primary">创建应用</Link>
          <Link to="/sdk" className="btn btn-primary" style={{ background: 'var(--surface2)', color: 'var(--text)' }}>下载 SDK</Link>
          <Link to="/integration" className="btn btn-primary" style={{ background: 'var(--surface2)', color: 'var(--text)' }}>查看接入文档</Link>
        </div>
      </div>
    </div>
  );
}
