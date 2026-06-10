import { Router } from 'express';
import bcrypt from 'bcryptjs';
import jwt from 'jsonwebtoken';
import { v4 as uuid } from 'uuid';
import db from '../db.js';
import { signToken, authMiddleware, AuthRequest } from '../middleware/auth.js';

const JWT_SECRET = process.env.JWT_SECRET ?? 'sdk-shield-dev-secret';
const router = Router();

router.post('/register', (req, res) => {
  const { email, password, company } = req.body;
  if (!email || !password) {
    res.status(400).json({ error: '邮箱和密码不能为空' });
    return;
  }
  const existing = db.prepare('SELECT id FROM users WHERE email = ?').get(email);
  if (existing) {
    res.status(409).json({ error: '邮箱已注册' });
    return;
  }
  const id = uuid();
  const hash = bcrypt.hashSync(password, 10);
  db.prepare(
    'INSERT INTO users (id, email, password_hash, company, role, status) VALUES (?, ?, ?, ?, ?, ?)',
  ).run(id, email, hash, company ?? '', 'customer', 'active');

  const token = signToken(id, 'customer');
  res.json({ token, user: { id, email, company: company ?? '', role: 'customer' } });
});

router.post('/login', (req, res) => {
  const { email, password } = req.body;
  const user = db.prepare('SELECT * FROM users WHERE email = ?').get(email) as
    | { id: string; email: string; password_hash: string; company: string; role: string; status: string }
    | undefined;

  if (!user || !bcrypt.compareSync(password, user.password_hash)) {
    res.status(401).json({ error: '邮箱或密码错误' });
    return;
  }
  if (user.status === 'disabled') {
    res.status(403).json({ error: '账号已被禁用，请联系管理员' });
    return;
  }

  const role = (user.role ?? 'customer') as 'customer' | 'admin';
  const token = signToken(user.id, role);
  res.json({
    token,
    user: { id: user.id, email: user.email, company: user.company, role },
  });
});

router.get('/me', authMiddleware, (req: AuthRequest, res) => {
  const user = db.prepare('SELECT id, email, company, role, status, created_at FROM users WHERE id = ?').get(req.userId);
  res.json(user);
});

export default router;
