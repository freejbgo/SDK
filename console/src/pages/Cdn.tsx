import { useEffect, useState } from 'react';
import { api, type CdnConfig } from '../api/client';

const PROVIDERS = [
  { id: 'cloudflare', name: 'Cloudflare' },
  { id: 'aliyun', name: '阿里云 CDN' },
  { id: 'tencent', name: '腾讯云 CDN' },
  { id: 'aws', name: 'AWS CloudFront' },
  { id: 'custom', name: '自建边缘' },
];

export default function Cdn() {
  const [configs, setConfigs] = useState<CdnConfig[]>([]);
  const [apps, setApps] = useState<{ id: string; name: string }[]>([]);
  const [providers, setProviders] = useState<{ id: string; name: string; steps: string[] }[]>([]);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({
    appId: '', mode: 'self_hosted' as 'third_party' | 'self_hosted',
    provider: 'custom', cdnDomain: '', originDomain: '', apiGateway: '',
  });

  const load = () => {
    api.getCdnConfigs().then(setConfigs).catch(() => {});
    api.getApps().then((a) => setApps(a.map((x) => ({ id: x.id, name: x.name })))).catch(() => {});
    api.getCdnProviders().then(setProviders).catch(() => {});
  };

  useEffect(() => { load(); }, []);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    await api.createCdnConfig({
      appId: form.appId,
      mode: form.mode,
      provider: form.provider,
      cdnDomain: form.cdnDomain,
      originDomain: form.originDomain,
      apiGateway: form.apiGateway,
    });
    setShowForm(false);
    load();
  };

  const providerGuide = providers.find((p) => p.id === form.provider);

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '32px' }}>
        <div>
          <h1 className="page-title">CDN 加速</h1>
          <p className="page-desc" style={{ marginBottom: 0 }}>对接第三方 CDN 或自建边缘节点，为应用提供静态资源加速</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowForm(true)}>+ 添加 CDN 配置</button>
      </div>

      {showForm && (
        <div className="card">
          <div className="card-title">新建 CDN 配置</div>
          <form onSubmit={submit}>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '16px' }}>
              <div className="form-group">
                <label className="form-label">关联应用</label>
                <select className="select" value={form.appId} onChange={(e) => setForm({ ...form, appId: e.target.value })} required>
                  <option value="">选择应用</option>
                  {apps.map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}
                </select>
              </div>
              <div className="form-group">
                <label className="form-label">CDN 模式</label>
                <select className="select" value={form.mode} onChange={(e) => setForm({ ...form, mode: e.target.value as 'third_party' | 'self_hosted' })}>
                  <option value="self_hosted">自建边缘节点</option>
                  <option value="third_party">第三方 CDN</option>
                </select>
              </div>
              <div className="form-group">
                <label className="form-label">提供商</label>
                <select className="select" value={form.provider} onChange={(e) => setForm({ ...form, provider: e.target.value })}>
                  {PROVIDERS.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
                </select>
              </div>
              <div className="form-group">
                <label className="form-label">CDN 域名</label>
                <input className="input" value={form.cdnDomain} onChange={(e) => setForm({ ...form, cdnDomain: e.target.value })} placeholder="https://cdn.example.com" required />
              </div>
              <div className="form-group">
                <label className="form-label">源站地址</label>
                <input className="input" value={form.originDomain} onChange={(e) => setForm({ ...form, originDomain: e.target.value })} placeholder="https://origin.example.com" required />
              </div>
              <div className="form-group">
                <label className="form-label">API 防护网关</label>
                <input className="input" value={form.apiGateway} onChange={(e) => setForm({ ...form, apiGateway: e.target.value })} placeholder="https://gw.example.com" />
              </div>
            </div>
            {providerGuide && (
              <div style={{ margin: '16px 0', padding: '12px', background: 'var(--surface2)', borderRadius: '8px', fontSize: '13px' }}>
                <strong>{providerGuide.name} 对接步骤：</strong>
                <ol style={{ marginTop: '8px', paddingLeft: '20px' }}>
                  {providerGuide.steps.map((s, i) => <li key={i}>{s}</li>)}
                </ol>
              </div>
            )}
            <div style={{ display: 'flex', gap: '8px' }}>
              <button className="btn btn-primary" type="submit">保存</button>
              <button type="button" className="btn" style={{ background: 'var(--surface2)', color: 'var(--text)' }} onClick={() => setShowForm(false)}>取消</button>
            </div>
          </form>
        </div>
      )}

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr>
              <th>应用</th>
              <th>模式</th>
              <th>提供商</th>
              <th>CDN 域名</th>
              <th>源站</th>
              <th>网关</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            {configs.length === 0 ? (
              <tr><td colSpan={7} style={{ textAlign: 'center', color: 'var(--text-muted)' }}>暂无 CDN 配置</td></tr>
            ) : configs.map((c) => (
              <tr key={c.id}>
                <td>{c.app_name}</td>
                <td><span className="badge badge-success">{c.mode === 'self_hosted' ? '自建' : '第三方'}</span></td>
                <td>{c.provider}</td>
                <td><code>{c.cdn_domain}</code></td>
                <td><code>{c.origin_domain}</code></td>
                <td><code>{c.api_gateway || '-'}</code></td>
                <td><span className="badge badge-success">{c.status}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
