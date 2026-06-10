import { NavLink, useNavigate } from 'react-router-dom';

const NAV = [
  { to: '/admin', label: '平台概览' },
  { to: '/admin/users', label: '客户管理' },
  { to: '/admin/apps', label: '全平台应用' },
  { to: '/admin/events', label: '安全事件' },
  { to: '/admin/sdk', label: 'SDK 版本' },
  { to: '/admin/edges', label: '边缘节点' },
];

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const navigate = useNavigate();
  const user = JSON.parse(localStorage.getItem('user') ?? '{}');

  const logout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    navigate('/login');
  };

  return (
    <div className="layout">
      <aside className="sidebar" style={{ borderRightColor: '#3b1f8e' }}>
        <div className="sidebar-logo">
          SDK<span>盾</span> <span style={{ fontSize: '12px', color: '#a78bfa', fontWeight: 500 }}>管理后台</span>
        </div>
        <nav>
          {NAV.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.to === '/admin'}
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div style={{ marginTop: 'auto', padding: '12px', fontSize: '13px', color: 'var(--text-muted)' }}>
          <div style={{ color: '#a78bfa', marginBottom: '4px' }}>管理员</div>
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
