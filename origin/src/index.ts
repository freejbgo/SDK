import express from 'express';
import cors from 'cors';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const app = express();
const PORT = process.env.PORT ?? 4000;

app.use(cors());
app.use(express.json());
app.use('/static', express.static(path.join(__dirname, '..', 'public')));

app.get('/api/health', (req, res) => {
  const verified = req.headers['x-sdk-shield-verified'];
  res.json({
    status: 'ok',
    role: 'origin',
    verified: verified === '1',
    message: verified ? '请求已通过 SDK盾 网关验签' : '直连源站（未验签）',
  });
});

app.get('/api/user', (req, res) => {
  res.json({ id: 1, name: '演示用户', email: 'user@example.com' });
});

app.listen(PORT, () => {
  console.log(`[SDK盾 Origin] 演示源站 http://localhost:${PORT}`);
});
