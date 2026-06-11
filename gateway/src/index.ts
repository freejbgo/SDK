import express from 'express';
import cors from 'cors';
import { createProxyMiddleware } from 'http-proxy-middleware';
import crypto from 'crypto';

const app = express();
const PORT = process.env.PORT ?? 3002;
const ORIGIN_URL = process.env.ORIGIN_URL ?? 'http://localhost:4000';
const CONTROL_PLANE = process.env.CONTROL_PLANE ?? 'http://localhost:3001';
const INTERNAL_KEY = process.env.INTERNAL_KEY ?? 'sdk-shield-internal';

const secretCache = new Map<string, { secret: string; expires: number }>();
const rateMap = new Map<string, { count: number; reset: number }>();

app.use(cors());
app.use(express.json());

async function getSecret(appKey: string): Promise<string | null> {
  const cached = secretCache.get(appKey);
  if (cached && cached.expires > Date.now()) return cached.secret;

  try {
    const res = await fetch(`${CONTROL_PLANE}/api/config/secret/${appKey}`, {
      headers: { 'X-Internal-Key': INTERNAL_KEY },
    });
    if (!res.ok) return null;
    const data = await res.json() as { secret_key: string };
    secretCache.set(appKey, { secret: data.secret_key, expires: Date.now() + 300_000 });
    return data.secret_key;
  } catch {
    return null;
  }
}

function verifySignature(method: string, url: string, headers: Record<string, string>, secret: string): boolean {
  const timestamp = headers['x-sdk-shield-timestamp'] ?? '';
  const nonce = headers['x-sdk-shield-nonce'] ?? '';
  const signature = headers['x-sdk-shield-signature'] ?? '';
  if (!timestamp || !nonce || !signature) return false;
  if (Math.abs(Date.now() / 1000 - Number(timestamp)) > 300) return false;
  const payload = [method.toUpperCase(), url, timestamp, nonce, ''].join('\n');
  const expected = crypto.createHmac('sha256', secret).update(payload).digest('hex');
  return signature === expected;
}

function rateLimit(ip: string, limit = 100): boolean {
  const now = Date.now();
  const entry = rateMap.get(ip);
  if (!entry || now > entry.reset) {
    rateMap.set(ip, { count: 1, reset: now + 60_000 });
    return true;
  }
  if (entry.count >= limit) return false;
  entry.count++;
  return true;
}

/** 验签中间件 */
app.use('/api', async (req, res, next) => {
  const ip = req.ip ?? 'unknown';
  if (!rateLimit(ip)) {
    res.status(429).json({ error: 'Gateway rate limit exceeded' });
    return;
  }

  const appKey = String(req.headers['x-sdk-shield-app-key'] ?? '');
  if (!appKey) {
    res.status(401).json({ error: '缺少 App Key' });
    return;
  }

  const secret = await getSecret(appKey);
  if (!secret) {
    res.status(401).json({ error: '无效 App Key' });
    return;
  }

  const fullUrl = `${req.protocol}://${req.get('host')}${req.originalUrl}`;
  const headers: Record<string, string> = {};
  for (const [k, v] of Object.entries(req.headers)) {
    if (typeof v === 'string') headers[k] = v;
  }

  if (!verifySignature(req.method, fullUrl, headers, secret)) {
    res.status(403).json({
      error: '签名验证失败',
      'X-SDK-Shield-Challenge-Type': 'js-challenge',
      'X-SDK-Shield-Challenge-Id': crypto.randomUUID(),
    });
    return;
  }

  next();
});

app.use('/api', createProxyMiddleware({
  target: ORIGIN_URL,
  changeOrigin: true,
  // 挂载在 /api 下时中间件会剥掉前缀，回源需还原完整路径
  pathRewrite: (path) => `/api${path}`,
  on: {
    proxyReq(proxyReq) {
      proxyReq.setHeader('X-SDK-Shield-Verified', '1');
      proxyReq.setHeader('X-Forwarded-By', 'sdk-shield-gateway');
    },
  },
}));

app.get('/health', (_req, res) => {
  res.json({ status: 'ok', role: 'api-gateway' });
});

app.listen(PORT, () => {
  console.log(`[SDK盾 Gateway] API 防护网关 http://localhost:${PORT}`);
  console.log(`[SDK盾 Gateway] 回源地址: ${ORIGIN_URL}`);
});
