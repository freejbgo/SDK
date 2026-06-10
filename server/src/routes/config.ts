import { Router } from 'express';
import db from '../db.js';

const router = Router();

router.get('/:appKey', (req, res) => {
  const app = db.prepare('SELECT * FROM apps WHERE app_key = ? AND status = ?').get(
    req.params.appKey, 'active',
  ) as Record<string, unknown> | undefined;

  if (!app) {
    res.status(404).json({ error: '应用不存在或已停用' });
    return;
  }

  const cdn = db.prepare('SELECT * FROM cdn_configs WHERE app_id = ? AND status = ?').get(
    app.id, 'active',
  ) as Record<string, unknown> | undefined;

  const cdnDomain = cdn ? String(cdn.cdn_domain) : '';
  const originDomain = cdn ? String(cdn.origin_domain) : '';
  const apiGateway = cdn ? String(cdn.api_gateway || '') : '';
  const pathPrefixes = cdn ? JSON.parse(String(cdn.path_prefixes ?? '[]')) : ['/static/', '/assets/'];
  const mode = cdn ? String(cdn.mode) : 'none';
  const provider = cdn ? String(cdn.provider) : 'custom';

  res.json({
    enableSigning: true,
    enableEncryption: true,
    enableAntiDebug: true,
    enableIntegrityCheck: true,
    enableRateLimit: true,
    enableCDN: !!cdn,
    maxRequestsPerSecond: 50,
    protectedPathPrefixes: ['/api/'],
    cdnPathPrefixes: pathPrefixes,
    cdn: {
      mode,
      provider,
      cdnDomain,
      originDomain,
      apiGateway,
    },
  });
});

/** 网关查询 app secret（内部 API） */
router.get('/secret/:appKey', (req, res) => {
  const internalKey = req.headers['x-internal-key'];
  if (internalKey !== (process.env.INTERNAL_KEY ?? 'sdk-shield-internal')) {
    res.status(403).json({ error: 'Forbidden' });
    return;
  }
  const app = db.prepare('SELECT app_key, secret_key FROM apps WHERE app_key = ? AND status = ?').get(
    req.params.appKey, 'active',
  );
  if (!app) {
    res.status(404).json({ error: '应用不存在' });
    return;
  }
  res.json(app);
});

export default router;
