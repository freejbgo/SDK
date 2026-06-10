import { Router } from 'express';
import { v4 as uuid } from 'uuid';
import db from '../db.js';
import { authMiddleware, AuthRequest } from '../middleware/auth.js';

const router = Router();

// SDK 客户端上报（无需登录，通过 appKey 识别）
router.post('/', (req, res) => {
  const { appKey, type, level, detail, fingerprint, timestamp } = req.body;
  if (!appKey || !type) {
    res.status(400).json({ error: '缺少必要参数' });
    return;
  }
  const app = db.prepare('SELECT id FROM apps WHERE app_key = ?').get(appKey);
  if (!app) {
    res.status(404).json({ error: '无效 appKey' });
    return;
  }
  db.prepare(
    'INSERT INTO security_events (id, app_key, type, level, detail, fingerprint, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)',
  ).run(
    uuid(),
    appKey,
    type,
    level ?? 'medium',
    JSON.stringify(detail ?? {}),
    fingerprint ?? '',
    timestamp ? new Date(timestamp).toISOString() : new Date().toISOString(),
  );
  res.json({ ok: true });
});

// 控制台查看安全事件
router.get('/', authMiddleware, (req: AuthRequest, res) => {
  const appKey = req.query.appKey as string | undefined;
  let events;
  if (appKey) {
    const app = db.prepare('SELECT id FROM apps WHERE app_key = ? AND user_id = ?').get(appKey, req.userId);
    if (!app) {
      res.status(403).json({ error: '无权查看' });
      return;
    }
    events = db
      .prepare('SELECT * FROM security_events WHERE app_key = ? ORDER BY created_at DESC LIMIT 100')
      .all(appKey);
  } else {
    const userApps = db.prepare('SELECT app_key FROM apps WHERE user_id = ?').all(req.userId) as { app_key: string }[];
    const keys = userApps.map((a) => a.app_key);
    if (keys.length === 0) {
      res.json([]);
      return;
    }
    const placeholders = keys.map(() => '?').join(',');
    events = db
      .prepare(`SELECT * FROM security_events WHERE app_key IN (${placeholders}) ORDER BY created_at DESC LIMIT 100`)
      .all(...keys);
  }
  res.json(events);
});

// 安全统计
router.get('/stats', authMiddleware, (req: AuthRequest, res) => {
  const userApps = db.prepare('SELECT app_key FROM apps WHERE user_id = ?').all(req.userId) as { app_key: string }[];
  const keys = userApps.map((a) => a.app_key);
  if (keys.length === 0) {
    res.json({ total: 0, byType: {}, byLevel: {} });
    return;
  }
  const placeholders = keys.map(() => '?').join(',');
  const total = db
    .prepare(`SELECT COUNT(*) as c FROM security_events WHERE app_key IN (${placeholders})`)
    .get(...keys) as { c: number };

  const byType = db
    .prepare(`SELECT type, COUNT(*) as count FROM security_events WHERE app_key IN (${placeholders}) GROUP BY type`)
    .all(...keys);

  const byLevel = db
    .prepare(`SELECT level, COUNT(*) as count FROM security_events WHERE app_key IN (${placeholders}) GROUP BY level`)
    .all(...keys);

  res.json({ total: total.c, byType, byLevel });
});

export default router;
