import { Router } from 'express';
import { v4 as uuid } from 'uuid';
import db from '../db.js';
import { authMiddleware, AuthRequest } from '../middleware/auth.js';

const router = Router();

/** 控制台：查看边缘节点 */
router.get('/', authMiddleware, (req: AuthRequest, res) => {
  const nodes = db.prepare('SELECT * FROM edge_nodes WHERE user_id = ? ORDER BY created_at DESC').all(req.userId);
  res.json(nodes);
});

/** 控制台：注册边缘节点 */
router.post('/', authMiddleware, (req: AuthRequest, res) => {
  const { name, host, region, port } = req.body;
  if (!name || !host) {
    res.status(400).json({ error: '名称和主机地址不能为空' });
    return;
  }
  const id = uuid();
  const token = uuid().replace(/-/g, '');
  db.prepare(
    'INSERT INTO edge_nodes (id, user_id, name, host, region, port) VALUES (?, ?, ?, ?, ?, ?)',
  ).run(id, req.userId, name, host, region ?? 'default', port ?? 8080);
  res.json({ id, edgeToken: token, message: '边缘节点已注册，请部署 edge 服务并配置 EDGE_NODE_ID' });
});

router.delete('/:id', authMiddleware, (req: AuthRequest, res) => {
  const result = db.prepare('DELETE FROM edge_nodes WHERE id = ? AND user_id = ?').run(req.params.id, req.userId);
  if (result.changes === 0) {
    res.status(404).json({ error: '节点不存在' });
    return;
  }
  res.json({ message: '已删除' });
});

/** 边缘节点心跳 */
router.post('/heartbeat', (req, res) => {
  const { nodeId, cacheHits, cacheMisses } = req.body;
  if (!nodeId) {
    res.status(400).json({ error: '缺少 nodeId' });
    return;
  }
  const result = db.prepare(`
    UPDATE edge_nodes SET status = 'online', last_heartbeat = datetime('now'),
    cache_hits = COALESCE(?, cache_hits), cache_misses = COALESCE(?, cache_misses)
    WHERE id = ?
  `).run(cacheHits ?? null, cacheMisses ?? null, nodeId);
  if (result.changes === 0) {
    res.status(404).json({ error: '节点不存在' });
    return;
  }
  res.json({ ok: true });
});

/** 边缘节点拉取配置（按 appKey） */
router.get('/config/:appKey', (req, res) => {
  const row = db.prepare(`
    SELECT c.*, a.app_key FROM cdn_configs c
    JOIN apps a ON c.app_id = a.id
    WHERE a.app_key = ? AND c.mode = 'self_hosted' AND c.status = 'active'
  `).get(req.params.appKey) as Record<string, unknown> | undefined;

  if (!row) {
    res.status(404).json({ error: '无自建 CDN 配置' });
    return;
  }

  res.json({
    originDomain: row.origin_domain,
    pathPrefixes: JSON.parse(String(row.path_prefixes ?? '[]')),
    cacheTTL: 3600,
  });
});

export default router;
