import { useEffect, useState } from 'react';
import { api } from '../../api/client';

interface Customer {
  id: string; email: string; company: string; status: string;
  app_count: number; created_at: string;
}

export default function AdminUsers() {
  const [users, setUsers] = useState<Customer[]>([]);

  const load = () => api.adminUsers().then(setUsers).catch(() => {});
  useEffect(() => { load(); }, []);

  const toggle = async (id: string, current: string) => {
    await api.adminSetUserStatus(id, current === 'active' ? 'disabled' : 'active');
    load();
  };

  return (
    <div>
      <h1 className="page-title">客户管理</h1>
      <p className="page-desc">管理所有注册客户，可禁用违规账号</p>

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr><th>邮箱</th><th>公司</th><th>应用数</th><th>状态</th><th>注册时间</th><th>操作</th></tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id}>
                <td>{u.email}</td>
                <td>{u.company || '-'}</td>
                <td>{u.app_count}</td>
                <td>
                  <span className={`badge ${u.status === 'active' ? 'badge-success' : 'badge-danger'}`}>{u.status}</span>
                </td>
                <td style={{ fontSize: '13px' }}>{new Date(u.created_at).toLocaleString('zh-CN')}</td>
                <td>
                  <button className="btn btn-sm btn-danger" onClick={() => toggle(u.id, u.status)}>
                    {u.status === 'active' ? '禁用' : '启用'}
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
