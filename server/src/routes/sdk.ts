import { Router } from 'express';
import path from 'path';
import fs from 'fs';
import { fileURLToPath } from 'url';
import db from '../db.js';
import { authMiddleware } from '../middleware/auth.js';

const router = Router();
const __dirname = path.dirname(fileURLToPath(import.meta.url));

router.get('/versions', authMiddleware, (_req, res) => {
  const versions = db
    .prepare('SELECT platform, version, changelog, download_url, created_at FROM sdk_versions ORDER BY platform')
    .all();
  res.json(versions);
});

router.get('/download/:platform', authMiddleware, (req, res) => {
  const platform = req.params.platform;
  if (platform === 'web' || platform === 'node') {
    const sdkPath = path.join(__dirname, '..', '..', '..', 'sdk', 'dist', 'index.js');
    if (fs.existsSync(sdkPath)) {
      res.download(sdkPath, `sdk-shield-${platform}-0.1.0.js`);
      return;
    }
  }
  res.status(404).json({ error: 'SDK 文件暂未提供，请先构建 SDK' });
});

export default router;
