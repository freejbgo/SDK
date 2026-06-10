import { useEffect, useState } from 'react';
import { api } from '../../api/client';

export default function AdminEdges() {
  const [nodes, setNodes] = useState<
    { id: string; name: string; host: string; region: string; status: string; owner_email: string; cache_hits: number; cache_misses: number; last_heartbeat: string | null }[]
  >([]);

  useEffect(() => {
    api.adminEdgeNodes().then(setNodes).catch(() => {});
  }, []);

  return (
    <div>
      <h1 className="page-title">全平台边缘节点</h1>
      <p className="page-desc">查看所有客户部署的自建 CDN 边缘节点</p>

      <div className="card" style={{ padding: 0 }}>
        <table className="table">
          <thead>
            <tr><th>节点</th><th>客户</th><th>地址</th><th>区域</th><th>状态</th><th>命中/未命中</th><th>最后心跳</th></tr>
          </thead>
          <tbody>
            {nodes.map((n) => (
              <tr key={n.id}>
                <td>{n.name}</td>
                <td>{n.owner_email}</td>
                <td><code>{n.host}</code></td>
                <td>{n.region}</td>
                <td><span className={`badge ${n.status === 'online' ? 'badge-success' : 'badge-warning'}`}>{n.status}</span></td>
                <td>{n.cache_hits} / {n.cache_misses}</td>
                <td style={{ fontSize: '13px' }}>{n.last_heartbeat ? new Date(n.last_heartbeat).toLocaleString('zh-CN') : '-'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
