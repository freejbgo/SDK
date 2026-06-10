import { Router } from 'express';
import bcrypt from 'bcryptjs';
import { v4 as uuid } from 'uuid';
import db from '../db.js';
import { signToken } from '../middleware/auth.js';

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
  db.prepare('INSERT INTO users (id, email, password_hash, company) VALUES (?, ?, ?, ?)').run(
    id,
    email,
    hash,
    company ?? '',
  );
  const token = signToken(id);
  res.json({ token, user: { id, email, company } });
});

router.post('/login', (req, res) => {
  const { email, password } = req.body;
  const user = db.prepare('SELECT * FROM users WHERE email = ?').get(email) as
    | { id: string; email: string; password_hash: string; company: string }
    | undefined;
  if (!user || !bcrypt.compareSync(password, user.password_hash)) {
    res.status(401).json({ error: '邮箱或密码错误' });
    return;
  }
  const token = signToken(user.id);
  res.json({ token, user: { id: user.id, email: user.email, company: user.company } });
});

export default router;
