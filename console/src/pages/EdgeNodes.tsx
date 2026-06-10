import { useEffect, useState } from 'react';
import { api, type EdgeNode } from '../api/client';

export default function EdgeNodes() {
  const [nodes, setNodes] = useState<EdgeNode[]>([]);
  const [showForm, setShowForm] = useState(false);
  const [name, setName] = useState('');
  const [host, setHost] = useState('');
  const [region, setRegion] = useState('cn-east');

  const load = () => api.getEdgeNodes().then(setNodes).catch(() => {});
  useEffect(() => { load(); }, []);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    const res = await api.createEdgeNode({ name, host, region });
    alert(`节点已注册，ID: ${res.id}`);
    setShowForm(false);
    load();
  };

  const remove = async (id: string) => {
    if (!confirm('确定删除？')) return;
    await api.deleteEdgeNode(id);
    load();
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '32px' }}>
        <div>
          <h1 className="page-title">边缘节点</h1>
          <p className="page-desc" style={{ marginBottom: 0 }}>管理自建 CDN 边缘节点，实现静态资源就近缓存分发</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowForm(true)}>+ 注册节点</button>
      </div>

      {showForm && (
        <div className="card">
          <div className="card-title">注册边缘节点</div>
          <form onSubmit={create}>
            <div className="form-group">
              <label className="form-label">节点名称</label>
              <input className="input" value={name} onChange={(e) => setName(e.target.value)} placeholder="如：华东-1" required />
            </div>
            <div className="form-group">
              <label className="form-label">主机地址</label>
              <input className="input" value={host} onChange={(e) => setHost(e.target.value)} placeholder="如：edge1.example.com 或 IP" required />
            </div>
            <div className="form-group">
              <label className="form-label">区域</label>
              <select className="select" value={region} onChange={(e) => setRegion(e.target.value)}>
                <option value="cn-east">华东</option>
                <option value="cn-north">华北</option>
                <option value="cn-south">华南</option>
                <option value="us-west">美西</option>
                <option value="eu">欧洲</option>
              </select>
            </div>
            <button className="btn btn-primary" type="submit">注册</button>
          </form>
        </div>
      )}

      <div className="card">
        <div className="card-title">部署命令</div>
        <div className="code-block">{`# 在边缘服务器上运行
docker run -d \\
  -e ORIGIN_URL=https://your-origin.com \\
  -e CONTROL_PLANE=https://api.yourplatform.com \\
  -e EDGE_NODE_ID=<节点ID> \\
  -e APP_KEY=<应用Key> \\
  -p 8080:8080 \\
  sdk-shield-edge`}</div>
      </div>

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr>
              <th>名称</th>
              <th>主机</th>
              <th>区域</th>
              <th>状态</th>
              <th>缓存命中</th>
              <th>缓存未命中</th>
              <th>最后心跳</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            {nodes.length === 0 ? (
              <tr><td colSpan={8} style={{ textAlign: 'center', color: 'var(--text-muted)' }}>暂无边缘节点</td></tr>
            ) : nodes.map((n) => (
              <tr key={n.id}>
                <td>{n.name}</td>
                <td><code>{n.host}:{n.port}</code></td>
                <td>{n.region}</td>
                <td>
                  <span className={`badge ${n.status === 'online' ? 'badge-success' : 'badge-warning'}`}>{n.status}</span>
                </td>
                <td>{n.cache_hits}</td>
                <td>{n.cache_misses}</td>
                <td style={{ fontSize: '13px' }}>{n.last_heartbeat ? new Date(n.last_heartbeat).toLocaleString('zh-CN') : '-'}</td>
                <td><button className="btn btn-sm btn-danger" onClick={() => remove(n.id)}>删除</button></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
