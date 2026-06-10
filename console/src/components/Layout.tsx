import { NavLink, useNavigate } from 'react-router-dom';

const NAV = [
  { to: '/', label: '概览' },
  { to: '/apps', label: '应用管理' },
  { to: '/cdn', label: 'CDN 加速' },
  { to: '/edge', label: '边缘节点' },
  { to: '/sdk', label: 'SDK 下载' },
  { to: '/integration', label: '接入指南' },
  { to: '/security', label: '安全监控' },
];

export default function Layout({ children }: { children: React.ReactNode }) {
  const navigate = useNavigate();
  const user = JSON.parse(localStorage.getItem('user') ?? '{}');

  const logout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    navigate('/login');
  };

  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="sidebar-logo">
          SDK<span>盾</span>
        </div>
        <nav>
          {NAV.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.to === '/'}
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div style={{ marginTop: 'auto', padding: '12px', fontSize: '13px', color: 'var(--text-muted)' }}>
          <div>{user.email}</div>
          <button className="btn btn-sm" style={{ marginTop: '8px', width: '100%' }} onClick={logout}>
            退出登录
          </button>
        </div>
      </aside>
      <main className="main">{children}</main>
    </div>
  );
}
