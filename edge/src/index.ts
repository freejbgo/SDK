import express from 'express';
import cors from 'cors';
import fs from 'fs';
import path from 'path';
import crypto from 'crypto';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

const app = express();
const PORT = process.env.PORT ?? 8080;
const ORIGIN_URL = process.env.ORIGIN_URL ?? 'http://localhost:4000';
const CONTROL_PLANE = process.env.CONTROL_PLANE ?? 'http://localhost:3001';
const EDGE_NODE_ID = process.env.EDGE_NODE_ID ?? '';
const CACHE_DIR = path.join(__dirname, '..', '.cache');
const CACHE_TTL = Number(process.env.CACHE_TTL ?? 3600) * 1000;

if (!fs.existsSync(CACHE_DIR)) fs.mkdirSync(CACHE_DIR, { recursive: true });

let pathPrefixes = ['/static/', '/assets/', '/js/', '/css/', '/media/'];
let cacheHits = 0;
let cacheMisses = 0;

app.use(cors());

app.get('/health', (_req, res) => {
  res.json({ status: 'ok', role: 'cdn-edge', cacheHits, cacheMisses, pathPrefixes });
});

interface CacheMeta { ts: number; contentType: string; }

function cacheKey(url: string): string {
  return crypto.createHash('md5').update(url).digest('hex');
}

function shouldCache(pathname: string): boolean {
  return pathPrefixes.some((p) => pathname.startsWith(p));
}

async function fetchOrigin(url: string): Promise<{ body: Buffer; contentType: string }> {
  const res = await fetch(url);
  const body = Buffer.from(await res.arrayBuffer());
  return { body, contentType: res.headers.get('content-type') ?? 'application/octet-stream' };
}

app.get('*', async (req, res) => {
  const pathname = req.path;

  if (!shouldCache(pathname)) {
    try {
      const originRes = await fetch(`${ORIGIN_URL}${pathname}`);
      const body = Buffer.from(await originRes.arrayBuffer());
      res.set('X-Cache', 'BYPASS');
      res.set('X-Edge-Node', EDGE_NODE_ID || 'local');
      res.type(originRes.headers.get('content-type') ?? 'text/plain');
      res.send(body);
    } catch {
      res.status(502).json({ error: '源站不可达' });
    }
    return;
  }

  const key = cacheKey(pathname);
  const cacheFile = path.join(CACHE_DIR, key);
  const metaFile = path.join(CACHE_DIR, `${key}.meta`);

  if (fs.existsSync(cacheFile) && fs.existsSync(metaFile)) {
    const meta: CacheMeta = JSON.parse(fs.readFileSync(metaFile, 'utf-8'));
    if (Date.now() - meta.ts < CACHE_TTL) {
      cacheHits++;
      res.set('X-Cache', 'HIT');
      res.set('X-Edge-Node', EDGE_NODE_ID || 'local');
      res.type(meta.contentType);
      res.send(fs.readFileSync(cacheFile));
      return;
    }
  }

  try {
    cacheMisses++;
    const { body, contentType } = await fetchOrigin(`${ORIGIN_URL}${pathname}`);
    fs.writeFileSync(cacheFile, body);
    fs.writeFileSync(metaFile, JSON.stringify({ ts: Date.now(), contentType }));
    res.set('X-Cache', 'MISS');
    res.set('X-Edge-Node', EDGE_NODE_ID || 'local');
    res.type(contentType);
    res.send(body);
  } catch {
    res.status(502).json({ error: '源站不可达' });
  }
});

async function heartbeat(): Promise<void> {
  if (!EDGE_NODE_ID) return;
  try {
    await fetch(`${CONTROL_PLANE}/api/edge/heartbeat`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ nodeId: EDGE_NODE_ID, cacheHits, cacheMisses }),
    });
  } catch { /* ignore */ }
}

async function loadConfig(): Promise<void> {
  const appKey = process.env.APP_KEY;
  if (!appKey) return;
  try {
    const res = await fetch(`${CONTROL_PLANE}/api/edge/config/${appKey}`);
    if (res.ok) {
      const cfg = await res.json() as { pathPrefixes: string[] };
      pathPrefixes = cfg.pathPrefixes;
    }
  } catch { /* use defaults */ }
}

loadConfig().then(() => {
  app.listen(PORT, () => {
    console.log(`[SDK盾 Edge] 自建 CDN 边缘节点 http://localhost:${PORT}`);
    console.log(`[SDK盾 Edge] 回源: ${ORIGIN_URL}`);
    setInterval(heartbeat, 30_000);
  });
});
