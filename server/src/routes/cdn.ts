import { Router } from 'express';
import { v4 as uuid } from 'uuid';
import db from '../db.js';
import { authMiddleware, AuthRequest } from '../middleware/auth.js';

const router = Router();
router.use(authMiddleware);

router.get('/', (req: AuthRequest, res) => {
  const configs = db.prepare(`
    SELECT c.*, a.name as app_name, a.app_key
    FROM cdn_configs c
    JOIN apps a ON c.app_id = a.id
    WHERE a.user_id = ?
    ORDER BY c.created_at DESC
  `).all(req.userId);
  res.json((configs as Record<string, unknown>[]).map(parseCdnRow));
});

router.post('/', (req: AuthRequest, res) => {
  const { appId, mode, provider, cdnDomain, originDomain, apiGateway, pathPrefixes, providerConfig } = req.body;

  const app = db.prepare('SELECT id FROM apps WHERE id = ? AND user_id = ?').get(appId, req.userId);
  if (!app) {
    res.status(404).json({ error: '应用不存在' });
    return;
  }

  const existing = db.prepare('SELECT id FROM cdn_configs WHERE app_id = ?').get(appId);
  if (existing) {
    res.status(409).json({ error: '该应用已有 CDN 配置，请编辑现有配置' });
    return;
  }

  const id = uuid();
  db.prepare(`
    INSERT INTO cdn_configs (id, app_id, mode, provider, cdn_domain, origin_domain, api_gateway, path_prefixes, provider_config)
    VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
  `).run(
    id, appId, mode ?? 'self_hosted', provider ?? 'custom',
    cdnDomain, originDomain, apiGateway ?? '',
    JSON.stringify(pathPrefixes ?? ['/static/', '/assets/', '/js/', '/css/']),
    JSON.stringify(providerConfig ?? {}),
  );

  res.json({ id, message: 'CDN 配置已创建' });
});

router.put('/:id', (req: AuthRequest, res) => {
  const { mode, provider, cdnDomain, originDomain, apiGateway, pathPrefixes, providerConfig, status } = req.body;
  const row = db.prepare(`
    SELECT c.id FROM cdn_configs c JOIN apps a ON c.app_id = a.id WHERE c.id = ? AND a.user_id = ?
  `).get(req.params.id, req.userId);
  if (!row) {
    res.status(404).json({ error: '配置不存在' });
    return;
  }

  db.prepare(`
    UPDATE cdn_configs SET
      mode = COALESCE(?, mode),
      provider = COALESCE(?, provider),
      cdn_domain = COALESCE(?, cdn_domain),
      origin_domain = COALESCE(?, origin_domain),
      api_gateway = COALESCE(?, api_gateway),
      path_prefixes = COALESCE(?, path_prefixes),
      provider_config = COALESCE(?, provider_config),
      status = COALESCE(?, status)
    WHERE id = ?
  `).run(
    mode, provider, cdnDomain, originDomain, apiGateway,
    pathPrefixes ? JSON.stringify(pathPrefixes) : null,
    providerConfig ? JSON.stringify(providerConfig) : null,
    status, req.params.id,
  );

  res.json({ message: '已更新' });
});

router.delete('/:id', (req: AuthRequest, res) => {
  const result = db.prepare(`
    DELETE FROM cdn_configs WHERE id = ? AND app_id IN (SELECT id FROM apps WHERE user_id = ?)
  `).run(req.params.id, req.userId);
  if (result.changes === 0) {
    res.status(404).json({ error: '配置不存在' });
    return;
  }
  res.json({ message: '已删除' });
});

/** 第三方 CDN 对接指南 */
router.get('/providers', (_req, res) => {
  res.json([
    {
      id: 'cloudflare',
      name: 'Cloudflare',
      steps: ['在 Cloudflare 添加站点', '将源站指向 originDomain', '开启 CDN 代理（橙色云朵）', '将 cdnDomain 设为 Cloudflare 分配的域名'],
    },
    {
      id: 'aliyun',
      name: '阿里云 CDN',
      steps: ['登录阿里云 CDN 控制台', '添加加速域名', '源站类型选源站域名，填入 originDomain', '将 cdnDomain 设为加速域名'],
    },
    {
      id: 'tencent',
      name: '腾讯云 CDN',
      steps: ['登录腾讯云 CDN 控制台', '添加域名', '源站配置填入 originDomain', '将 cdnDomain 设为 CDN 域名'],
    },
    {
      id: 'custom',
      name: '自建边缘节点',
      steps: ['在「边缘节点」页面部署 edge 服务', '将 cdnDomain 设为边缘节点地址', '边缘节点自动从源站缓存静态资源'],
    },
  ]);
});

function parseCdnRow(row: Record<string, unknown>) {
  return {
    ...row,
    path_prefixes: JSON.parse(String(row.path_prefixes ?? '[]')),
    provider_config: JSON.parse(String(row.provider_config ?? '{}')),
  };
}

export default router;
