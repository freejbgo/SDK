import { Router } from 'express';
import { v4 as uuid } from 'uuid';
import db from '../db.js';
import { authMiddleware, adminMiddleware, AuthRequest } from '../middleware/auth.js';

const router = Router();
router.use(authMiddleware, adminMiddleware);

/** 平台概览统计 */
router.get('/stats', (_req, res) => {
  const users = db.prepare('SELECT COUNT(*) as c FROM users WHERE role = ?').get('customer') as { c: number };
  const apps = db.prepare('SELECT COUNT(*) as c FROM apps').get() as { c: number };
  const events = db.prepare('SELECT COUNT(*) as c FROM security_events').get() as { c: number };
  const edges = db.prepare("SELECT COUNT(*) as c FROM edge_nodes WHERE status = 'online'").get() as { c: number };
  const cdns = db.prepare('SELECT COUNT(*) as c FROM cdn_configs').get() as { c: number };

  const recentUsers = db.prepare(
    "SELECT COUNT(*) as c FROM users WHERE role = 'customer' AND created_at > datetime('now', '-7 days')",
  ).get() as { c: number };

  res.json({
    totalCustomers: users.c,
    totalApps: apps.c,
    totalEvents: events.c,
    onlineEdgeNodes: edges.c,
    totalCdnConfigs: cdns.c,
    newCustomersThisWeek: recentUsers.c,
  });
});

/** 客户列表 */
router.get('/users', (_req, res) => {
  const users = db.prepare(`
    SELECT u.id, u.email, u.company, u.role, u.status, u.created_at,
      (SELECT COUNT(*) FROM apps WHERE user_id = u.id) as app_count
    FROM users u
    WHERE u.role = 'customer'
    ORDER BY u.created_at DESC
  `).all();
  res.json(users);
});

/** 禁用/启用客户 */
router.put('/users/:id/status', (req, res) => {
  const { status } = req.body;
  if (!['active', 'disabled'].includes(status)) {
    res.status(400).json({ error: '无效状态' });
    return;
  }
  const user = db.prepare('SELECT role FROM users WHERE id = ?').get(req.params.id) as { role: string } | undefined;
  if (!user || user.role === 'admin') {
    res.status(403).json({ error: '无法操作该用户' });
    return;
  }
  db.prepare('UPDATE users SET status = ? WHERE id = ?').run(status, req.params.id);
  res.json({ message: status === 'disabled' ? '已禁用' : '已启用' });
});

/** 全平台应用列表 */
router.get('/apps', (_req, res) => {
  const apps = db.prepare(`
    SELECT a.*, u.email as owner_email, u.company as owner_company
    FROM apps a JOIN users u ON a.user_id = u.id
    ORDER BY a.created_at DESC
  `).all();
  res.json(apps);
});

/** 停用/启用应用 */
router.put('/apps/:id/status', (req, res) => {
  const { status } = req.body;
  if (!['active', 'disabled'].includes(status)) {
    res.status(400).json({ error: '无效状态' });
    return;
  }
  db.prepare('UPDATE apps SET status = ? WHERE id = ?').run(status, req.params.id);
  res.json({ message: '已更新' });
});

/** 全平台安全事件 */
router.get('/events', (req, res) => {
  const limit = Number(req.query.limit ?? 200);
  const events = db.prepare(`
    SELECT e.*, a.name as app_name, u.email as owner_email
    FROM security_events e
    LEFT JOIN apps a ON e.app_key = a.app_key
    LEFT JOIN users u ON a.user_id = u.id
    ORDER BY e.created_at DESC LIMIT ?
  `).all(limit);
  res.json(events);
});

/** 管理 SDK 版本 */
router.get('/sdk-versions', (_req, res) => {
  res.json(db.prepare('SELECT * FROM sdk_versions ORDER BY platform').all());
});

router.post('/sdk-versions', (req, res) => {
  const { platform, version, changelog, downloadUrl } = req.body;
  if (!platform || !version) {
    res.status(400).json({ error: '平台和版本号必填' });
    return;
  }
  const id = uuid();
  db.prepare(
    'INSERT INTO sdk_versions (id, platform, version, changelog, download_url) VALUES (?, ?, ?, ?, ?)',
  ).run(id, platform, version, changelog ?? '', downloadUrl ?? `/api/sdk/download/${platform}`);
  res.json({ id, message: 'SDK 版本已发布' });
});

/** 全平台边缘节点 */
router.get('/edge-nodes', (_req, res) => {
  const nodes = db.prepare(`
    SELECT e.*, u.email as owner_email
    FROM edge_nodes e JOIN users u ON e.user_id = u.id
    ORDER BY e.created_at DESC
  `).all();
  res.json(nodes);
});

export default router;
