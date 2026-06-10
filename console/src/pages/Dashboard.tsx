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
      <p className="page-desc">SDK盾 为您的应用提供 CDN 加速与全方位安全防护</p>

      <div className="steps">
        <div className="step"><div className="step-num">1</div>注册账号</div>
        <div className="step"><div className="step-num">2</div>创建应用</div>
        <div className="step"><div className="step-num">3</div>配置 CDN</div>
        <div className="step"><div className="step-num">4</div>下载 SDK</div>
        <div className="step"><div className="step-num">5</div>接入使用</div>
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
          <div className="stat-value">2</div>
          <div className="stat-label">CDN 模式</div>
        </div>
      </div>

      <div className="card">
        <div className="card-title">核心能力</div>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '16px', fontSize: '14px' }}>
          <div>🚀 CDN 加速 — 第三方 CDN 或自建边缘节点</div>
          <div>🛡️ API 防护 — 网关验签、限流、挑战</div>
          <div>🔒 通信加密 — AES-GCM 敏感数据保护</div>
          <div>🚫 防调试 — 检测 DevTools 和断点</div>
        </div>
      </div>

      <div className="card">
        <div className="card-title">快速开始</div>
        <div style={{ display: 'flex', gap: '12px', flexWrap: 'wrap' }}>
          <Link to="/apps" className="btn btn-primary">创建应用</Link>
          <Link to="/cdn" className="btn btn-primary" style={{ background: 'var(--surface2)', color: 'var(--text)' }}>配置 CDN</Link>
          <Link to="/sdk" className="btn btn-primary" style={{ background: 'var(--surface2)', color: 'var(--text)' }}>下载 SDK</Link>
          <Link to="/integration" className="btn btn-primary" style={{ background: 'var(--surface2)', color: 'var(--text)' }}>接入文档</Link>
        </div>
        <p style={{ marginTop: '16px', fontSize: '13px', color: 'var(--text-muted)' }}>
          开发人员完整接入文档：
          <a href="https://github.com/freejbgo/SDK/blob/main/docs/INTEGRATION.md" target="_blank" rel="noreferrer"> docs/INTEGRATION.md</a>
        </p>
      </div>
    </div>
  );
}
