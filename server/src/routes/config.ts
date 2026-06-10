import { Router } from 'express';
import db from '../db.js';

const router = Router();

/** SDK 客户端拉取远程配置（通过 appKey 识别，无需登录） */
router.get('/:appKey', (req, res) => {
  const app = db.prepare('SELECT * FROM apps WHERE app_key = ? AND status = ?').get(
    req.params.appKey,
    'active',
  );
  if (!app) {
    res.status(404).json({ error: '应用不存在或已停用' });
    return;
  }
  res.json({
    enableSigning: true,
    enableEncryption: true,
    enableAntiDebug: true,
    enableIntegrityCheck: true,
    enableRateLimit: true,
    maxRequestsPerSecond: 50,
    protectedPathPrefixes: ['/api/'],
  });
});

export default router;
