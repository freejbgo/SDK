import express from 'express';
import cors from 'cors';
import authRoutes from './routes/auth.js';
import appsRoutes from './routes/apps.js';
import sdkRoutes from './routes/sdk.js';
import eventsRoutes from './routes/events.js';
import configRoutes from './routes/config.js';
import cdnRoutes from './routes/cdn.js';
import edgeRoutes from './routes/edge.js';
import adminRoutes from './routes/admin.js';

const app = express();
const PORT = process.env.PORT ?? 3001;

app.use(cors());
app.use(express.json());

app.get('/api/health', (_req, res) => {
  res.json({ status: 'ok', product: 'SDK盾' });
});

app.use('/api/auth', authRoutes);
app.use('/api/apps', appsRoutes);
app.use('/api/sdk', sdkRoutes);
app.use('/api/events', eventsRoutes);
app.use('/api/config', configRoutes);
app.use('/api/cdn', cdnRoutes);
app.use('/api/edge', edgeRoutes);
app.use('/api/admin', adminRoutes);

app.listen(PORT, () => {
  console.log(`[SDK盾] 控制台 API 运行于 http://localhost:${PORT}`);
  console.log(`[SDK盾] 客户演示: demo@sdkshield.com / demo123456`);
  console.log(`[SDK盾] 管理员:   admin@sdkshield.com / admin123456`);
});
