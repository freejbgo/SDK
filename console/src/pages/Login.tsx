import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';

export default function Login() {
  const navigate = useNavigate();
  const [isRegister, setIsRegister] = useState(false);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [company, setCompany] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const res = isRegister
        ? await api.register(email, password, company)
        : await api.login(email, password);
      localStorage.setItem('token', res.token);
      localStorage.setItem('user', JSON.stringify(res.user));
      navigate(res.user.role === 'admin' ? '/admin' : '/');
    } catch (err) {
      setError(err instanceof Error ? err.message : '操作失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div className="auth-logo">
          SDK<span>盾</span>
        </div>
        <div className="auth-subtitle">客户控制台 / 平台管理后台</div>

        {error && <div className="auth-error">{error}</div>}

        <form onSubmit={submit}>
          <div className="form-group">
            <label className="form-label">邮箱</label>
            <input className="input" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          </div>
          <div className="form-group">
            <label className="form-label">密码</label>
            <input className="input" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </div>
          {isRegister && (
            <div className="form-group">
              <label className="form-label">公司名称</label>
              <input className="input" value={company} onChange={(e) => setCompany(e.target.value)} />
            </div>
          )}
          <button className="btn btn-primary" style={{ width: '100%', marginTop: '8px' }} disabled={loading}>
            {loading ? '处理中...' : isRegister ? '注册' : '登录'}
          </button>
        </form>

        <div className="auth-footer">
          {isRegister ? (
            <>
              已有账号？<a href="#" onClick={() => setIsRegister(false)}>去登录</a>
            </>
          ) : (
            <>
              没有账号？<a href="#" onClick={() => setIsRegister(true)}>免费注册</a>
              <div style={{ marginTop: '12px', lineHeight: '1.8' }}>
                客户演示：demo@sdkshield.com / demo123456<br />
                管理员：admin@sdkshield.com / admin123456
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
