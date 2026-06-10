import Database, { type Database as DatabaseType } from 'better-sqlite3';
import bcrypt from 'bcryptjs';
import { v4 as uuid } from 'uuid';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const dataDir = process.env.DATA_DIR ?? path.join(__dirname, '..');
const db: DatabaseType = new Database(path.join(dataDir, 'data.db'));

db.exec(`
  CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    company TEXT,
    created_at TEXT DEFAULT (datetime('now'))
  );

  CREATE TABLE IF NOT EXISTS apps (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    name TEXT NOT NULL,
    platform TEXT NOT NULL DEFAULT 'web',
    package_name TEXT,
    app_key TEXT UNIQUE NOT NULL,
    secret_key TEXT NOT NULL,
    status TEXT DEFAULT 'active',
    created_at TEXT DEFAULT (datetime('now')),
    FOREIGN KEY (user_id) REFERENCES users(id)
  );

  CREATE TABLE IF NOT EXISTS sdk_versions (
    id TEXT PRIMARY KEY,
    platform TEXT NOT NULL,
    version TEXT NOT NULL,
    changelog TEXT,
    download_url TEXT NOT NULL,
    created_at TEXT DEFAULT (datetime('now'))
  );

  CREATE TABLE IF NOT EXISTS security_events (
    id TEXT PRIMARY KEY,
    app_key TEXT NOT NULL,
    type TEXT NOT NULL,
    level TEXT NOT NULL,
    detail TEXT,
    fingerprint TEXT,
    created_at TEXT DEFAULT (datetime('now'))
  );

  CREATE TABLE IF NOT EXISTS cdn_configs (
    id TEXT PRIMARY KEY,
    app_id TEXT NOT NULL,
    mode TEXT NOT NULL DEFAULT 'self_hosted',
    provider TEXT DEFAULT 'custom',
    cdn_domain TEXT NOT NULL,
    origin_domain TEXT NOT NULL,
    api_gateway TEXT,
    path_prefixes TEXT DEFAULT '["/static/","/assets/","/js/","/css/"]',
    provider_config TEXT DEFAULT '{}',
    status TEXT DEFAULT 'active',
    created_at TEXT DEFAULT (datetime('now')),
    FOREIGN KEY (app_id) REFERENCES apps(id)
  );

  CREATE TABLE IF NOT EXISTS edge_nodes (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    name TEXT NOT NULL,
    host TEXT NOT NULL,
    region TEXT DEFAULT 'default',
    port INTEGER DEFAULT 8080,
    status TEXT DEFAULT 'offline',
    last_heartbeat TEXT,
    cache_hits INTEGER DEFAULT 0,
    cache_misses INTEGER DEFAULT 0,
    created_at TEXT DEFAULT (datetime('now')),
    FOREIGN KEY (user_id) REFERENCES users(id)
  );
`);

const versionCount = db.prepare('SELECT COUNT(*) as c FROM sdk_versions').get() as { c: number };
if (versionCount.c === 0) {
  const insert = db.prepare(
    'INSERT INTO sdk_versions (id, platform, version, changelog, download_url) VALUES (?, ?, ?, ?, ?)',
  );
  insert.run(uuid(), 'web', '0.1.0', 'CDN加速 + 安全防护 + 远程配置', '/api/sdk/download/web');
  insert.run(uuid(), 'android', '0.1.0', 'Android SDK（即将推出）', '#');
  insert.run(uuid(), 'ios', '0.1.0', 'iOS SDK（即将推出）', '#');
  insert.run(uuid(), 'node', '0.1.0', 'Node.js SDK', '/api/sdk/download/node');
}

const demoUser = db.prepare('SELECT id FROM users WHERE email = ?').get('demo@sdkshield.com') as { id: string } | undefined;
if (!demoUser) {
  const userId = uuid();
  const hash = bcrypt.hashSync('demo123456', 10);
  db.prepare('INSERT INTO users (id, email, password_hash, company) VALUES (?, ?, ?, ?)').run(
    userId, 'demo@sdkshield.com', hash, '演示公司',
  );

  const appId = uuid();
  const appKey = 'demo_' + uuid().replace(/-/g, '').slice(0, 16);
  const secretKey = uuid().replace(/-/g, '') + uuid().replace(/-/g, '');
  db.prepare(
    'INSERT INTO apps (id, user_id, name, platform, app_key, secret_key) VALUES (?, ?, ?, ?, ?, ?)',
  ).run(appId, userId, '演示应用', 'web', appKey, secretKey);

  db.prepare(`
    INSERT INTO cdn_configs (id, app_id, mode, provider, cdn_domain, origin_domain, api_gateway, path_prefixes)
    VALUES (?, ?, 'self_hosted', 'custom', 'http://localhost:8080', 'http://localhost:4000', 'http://localhost:3002', ?)
  `).run(uuid(), appId, JSON.stringify(['/static/', '/assets/', '/js/', '/css/']));
}

export default db;
