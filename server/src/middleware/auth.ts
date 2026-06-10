import { Request, Response, NextFunction } from 'express';
import jwt from 'jsonwebtoken';
import db from '../db.js';

const JWT_SECRET = process.env.JWT_SECRET ?? 'sdk-shield-dev-secret';

export type UserRole = 'customer' | 'admin';

export interface AuthRequest extends Request {
  userId?: string;
  userRole?: UserRole;
}

export function signToken(userId: string, role: UserRole): string {
  return jwt.sign({ userId, role }, JWT_SECRET, { expiresIn: '7d' });
}

export function authMiddleware(req: AuthRequest, res: Response, next: NextFunction): void {
  const header = req.headers.authorization;
  if (!header?.startsWith('Bearer ')) {
    res.status(401).json({ error: '未登录' });
    return;
  }
  try {
    const payload = jwt.verify(header.slice(7), JWT_SECRET) as { userId: string; role?: UserRole };
    const user = db.prepare('SELECT id, role, status FROM users WHERE id = ?').get(payload.userId) as
      | { id: string; role: UserRole; status: string }
      | undefined;

    if (!user || user.status === 'disabled') {
      res.status(401).json({ error: '账号已禁用或不存在' });
      return;
    }

    req.userId = user.id;
    req.userRole = user.role ?? payload.role ?? 'customer';
    next();
  } catch {
    res.status(401).json({ error: '登录已过期' });
  }
}

/** 仅平台管理员可访问 */
export function adminMiddleware(req: AuthRequest, res: Response, next: NextFunction): void {
  if (req.userRole !== 'admin') {
    res.status(403).json({ error: '需要管理员权限' });
    return;
  }
  next();
}
