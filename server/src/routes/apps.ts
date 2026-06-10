import { Router } from 'express';
import { v4 as uuid } from 'uuid';
import db from '../db.js';
import { authMiddleware, AuthRequest } from '../middleware/auth.js';

const router = Router();
router.use(authMiddleware);

router.get('/', (req: AuthRequest, res) => {
  const apps = db
    .prepare('SELECT id, name, platform, package_name, app_key, secret_key, status, created_at FROM apps WHERE user_id = ? ORDER BY created_at DESC')
    .all(req.userId);
  res.json(apps);
});

router.post('/', (req: AuthRequest, res) => {
  const { name, platform, packageName } = req.body;
  if (!name) {
    res.status(400).json({ error: '应用名称不能为空' });
    return;
  }
  const id = uuid();
  const appKey = 'app_' + uuid().replace(/-/g, '').slice(0, 16);
  const secretKey = uuid().replace(/-/g, '') + uuid().replace(/-/g, '');
  db.prepare(
    'INSERT INTO apps (id, user_id, name, platform, package_name, app_key, secret_key) VALUES (?, ?, ?, ?, ?, ?, ?)',
  ).run(id, req.userId, name, platform ?? 'web', packageName ?? '', appKey, secretKey);

  res.json({
    id,
    name,
    platform: platform ?? 'web',
    appKey,
    secretKey,
    message: '应用创建成功，请妥善保管密钥',
  });
});

router.delete('/:id', (req: AuthRequest, res) => {
  const result = db
    .prepare('DELETE FROM apps WHERE id = ? AND user_id = ?')
    .run(req.params.id, req.userId);
  if (result.changes === 0) {
    res.status(404).json({ error: '应用不存在' });
    return;
  }
  res.json({ message: '已删除' });
});

export default router;
