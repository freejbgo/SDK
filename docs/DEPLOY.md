# 部署指南

本文档说明如何部署 SDK盾 全栈平台，适用于**平台运维人员**。

---

## 1. 部署架构

```
                    ┌─────────────────────────────────┐
                    │  Nginx / Caddy（HTTPS 反代）      │
                    └───────┬──────────┬──────────────┘
                            │          │
              console.yourplatform.com  api.yourplatform.com
                            │          │
                    ┌───────┴──┐  ┌────┴─────┐
                    │ Console  │  │  Server  │
                    │  :3000   │  │  :3001   │
                    └──────────┘  └────┬─────┘
                                       │
         ┌─────────────────────────────┼─────────────────────────────┐
         │                             │                             │
   cdn.yourplatform.com        gw.yourplatform.com          origin（内网）
         │                             │                             │
    ┌────┴────┐                  ┌─────┴─────┐               ┌──────┴──────┐
    │  Edge   │                  │  Gateway  │──────────────►│   Origin    │
    │  :8080  │─────────────────►│  :3002    │               │   :4000     │
    └─────────┘    回源           └───────────┘               └─────────────┘
```

---

## 2. 环境要求

| 项目 | 要求 |
|------|------|
| Node.js | >= 18（本地开发） |
| Docker | >= 20（生产推荐） |
| Docker Compose | >= 2.0 |
| 内存 | 建议 >= 2GB |
| 磁盘 | 建议 >= 10GB（含边缘缓存） |

---

## 3. 方式一：Docker 一键部署（推荐）

### 3.1 克隆与一键部署验证

```bash
git clone https://github.com/freejbgo/SDK.git
cd SDK
npm install
npm run docker:verify   # 构建 SDK + Docker 启动 + 全链路验证
```

### 3.2 分步启动

```bash
npm run build:sdk
docker compose up -d --build
npm run verify
```

### 3.3 验证服务

| 服务 | 地址 | 健康检查 |
|------|------|----------|
| 控制台 | http://localhost:3000 | 页面可访问 |
| 控制面 API | http://localhost:3001/api/health | `{"status":"ok"}` |
| API 网关 | http://localhost:3002/health | `{"status":"ok"}` |
| CDN 边缘 | http://localhost:8080/health | `{"status":"ok"}` |
| 演示源站 | http://localhost:4000/api/health | `{"status":"ok"}` |

### 3.4 全链路验证

服务启动后运行：

```bash
npm run verify
```

将自动检查：控制面 API、网关、CDN 边缘、源站、登录、CDN 配置、静态加速、网关验签全链路。

### 3.5 默认账号

| 角色 | 账号 | 密码 | 入口 |
|------|------|------|------|
| 客户 | demo@sdkshield.com | demo123456 | http://localhost:3000 |
| 管理员 | admin@sdkshield.com | admin123456 | http://localhost:3000/admin |

> **生产环境务必修改密码和密钥！**

### 3.6 停止与重启

```bash
docker compose down          # 停止
docker compose up -d         # 重启
docker compose logs -f server  # 查看日志
```

### 3.7 容器网络说明

网关、边缘与控制台通过 `host.docker.internal` 访问控制面与源站（经宿主机端口映射），以兼容部分云主机上 Docker bridge 互通受限的环境。标准 Linux 服务器上也可正常工作。

部分受限环境需使用 `vfs` 存储驱动启动 Docker daemon，例如：

```bash
sudo dockerd --storage-driver=vfs &
```

---


## 4. 方式二：本地开发部署

适合开发与调试，需开 5 个终端：

```bash
# 终端 0：安装依赖
npm install && npm run build:sdk

# 终端 1：控制面 API
npm run dev:server      # → http://localhost:3001

# 终端 2：Web 控制台
npm run dev:console     # → http://localhost:3000

# 终端 3：演示源站
npm run dev:origin      # → http://localhost:4000

# 终端 4：API 防护网关
npm run dev:gateway     # → http://localhost:3002

# 终端 5：CDN 边缘节点
npm run dev:edge        # → http://localhost:8080
```

或使用一条命令（需安装 concurrently）：

```bash
npm run dev:all
```

---

## 5. 环境变量

### 5.1 Server（控制面 API）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `3001` | 监听端口 |
| `JWT_SECRET` | `sdk-shield-dev-secret` | JWT 签名密钥，**生产必改** |
| `INTERNAL_KEY` | `sdk-shield-internal` | 网关内部通信密钥，**生产必改** |
| `DATA_DIR` | `./` | SQLite 数据库目录 |

### 5.2 Gateway（API 防护网关）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `3002` | 监听端口 |
| `ORIGIN_URL` | `http://localhost:4000` | 回源地址 |
| `CONTROL_PLANE` | `http://localhost:3001` | 控制面 API 地址 |
| `INTERNAL_KEY` | `sdk-shield-internal` | 与 Server 保持一致 |

### 5.3 Edge（CDN 边缘节点）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ORIGIN_URL` | `http://localhost:4000` | 回源地址 |
| `CONTROL_PLANE` | `http://localhost:3001` | 控制面 API 地址 |
| `EDGE_NODE_ID` | — | 控制台注册的边缘节点 ID |
| `APP_KEY` | — | 关联应用 Key（拉取缓存策略） |
| `CACHE_TTL` | `3600` | 缓存过期时间（秒） |

### 5.4 Origin（演示源站）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `4000` | 监听端口 |

---

## 6. 生产环境部署

### 6.1 域名规划

| 服务 | 域名示例 | 说明 |
|------|----------|------|
| 控制台 | `console.yourplatform.com` | 客户 + 管理员登录 |
| 控制面 API | `api.yourplatform.com` | SDK 配置下发、事件上报 |
| CDN（第三方） | `cdn.yourplatform.com` | 第三方 CDN 分配的域名 |
| CDN（自建） | `edge-cn.yourplatform.com` | 自建边缘节点 |
| API 网关 | `gw.yourplatform.com` | SDK API 请求入口 |
| 源站 | 不对外暴露 | 仅内网，接受 Gateway/Edge 回源 |

### 6.2 HTTPS 反代（Nginx 示例）

```nginx
# 控制台
server {
    listen 443 ssl;
    server_name console.yourplatform.com;

    ssl_certificate     /etc/ssl/console.crt;
    ssl_certificate_key /etc/ssl/console.key;

    location / {
        proxy_pass http://127.0.0.1:3000;
    }
    location /api/ {
        proxy_pass http://127.0.0.1:3001/api/;
    }
}

# API 网关
server {
    listen 443 ssl;
    server_name gw.yourplatform.com;

    ssl_certificate     /etc/ssl/gw.crt;
    ssl_certificate_key /etc/ssl/gw.key;

    location / {
        proxy_pass http://127.0.0.1:3002;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

# CDN 边缘
server {
    listen 443 ssl;
    server_name edge-cn.yourplatform.com;

    ssl_certificate     /etc/ssl/edge.crt;
    ssl_certificate_key /etc/ssl/edge.key;

    location / {
        proxy_pass http://127.0.0.1:8080;
    }
}
```

### 6.3 生产 docker-compose 覆盖

创建 `docker-compose.prod.yml`：

```yaml
version: '3.8'
services:
  server:
    environment:
      - JWT_SECRET=${JWT_SECRET}
      - INTERNAL_KEY=${INTERNAL_KEY}
  gateway:
    environment:
      - ORIGIN_URL=http://origin:4000
      - CONTROL_PLANE=http://server:3001
      - INTERNAL_KEY=${INTERNAL_KEY}
```

启动：

```bash
JWT_SECRET=your-random-secret \
INTERNAL_KEY=your-internal-key \
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

---

## 7. CDN 配置

### 7.1 第三方 CDN

以 Cloudflare 为例：

1. 客户控制台 → **CDN 加速** → 模式选「第三方 CDN」
2. 提供商选 `cloudflare`
3. 填写：
   - 源站地址：`https://origin.yourplatform.com`
   - CDN 域名：`https://cdn.yourplatform.com`（Cloudflare 分配的域名）
   - API 网关：`https://gw.yourplatform.com`
4. 在 Cloudflare 控制台添加站点，源站指向 origin，开启代理（橙色云朵）
5. 客户 SDK 初始化后自动将 `/static/` 等资源重写到 CDN 域名

阿里云 / 腾讯云流程类似，控制台内有分步指引。

### 7.2 自建边缘节点

**步骤 1：** 客户控制台 → **边缘节点** → 注册节点，记录节点 ID

**步骤 2：** 在边缘服务器部署：

```bash
docker build -t sdk-shield-edge ./edge

docker run -d \
  --name sdk-shield-edge \
  -e ORIGIN_URL=https://origin.yourplatform.com \
  -e CONTROL_PLANE=https://api.yourplatform.com \
  -e EDGE_NODE_ID=<节点ID> \
  -e APP_KEY=<应用Key> \
  -e CACHE_TTL=3600 \
  -p 8080:8080 \
  --restart unless-stopped \
  sdk-shield-edge
```

**步骤 3：** 控制台 → **CDN 加速** → 模式选「自建边缘」，CDN 域名填 `https://edge-cn.yourplatform.com:8080`

**步骤 4：** 验证：访问 `https://edge-cn.yourplatform.com/static/app.js`，响应头应含 `X-Cache: HIT` 或 `MISS`

---

## 8. 多边缘节点扩展

```
                    ┌─────────────┐
                    │   DNS 智能   │
                    │   解析/GSLB  │
                    └──────┬──────┘
           ┌───────────────┼───────────────┐
           ▼               ▼               ▼
      Edge 华东        Edge 华北        Edge 美西
      :8080            :8080            :8080
           │               │               │
           └───────────────┴───────────────┘
                           │ 回源
                    ┌──────┴──────┐
                    │   Origin    │
                    └─────────────┘
```

每个边缘节点独立部署 `edge` 服务，在控制台分别注册，CDN 域名可通过 DNS 轮询或 GeoDNS 指向最近节点。

---

## 9. 安全加固清单

- [ ] 修改 `JWT_SECRET` 和 `INTERNAL_KEY`
- [ ] 修改管理员默认密码
- [ ] 源站不对外暴露，仅内网访问
- [ ] 启用 HTTPS
- [ ] Gateway 与 Server 走内网通信
- [ ] 定期备份 `server/data.db`（SQLite）
- [ ] 生产环境关闭 `debug: true`

---

## 10. 故障排查

| 现象 | 可能原因 | 处理 |
|------|----------|------|
| SDK init 后 cdnDomain 为空 | 未配置 CDN | 控制台 → CDN 加速 → 添加配置 |
| API 返回 403 签名失败 | secretKey 不匹配或时间戳过期 | 检查 appKey、服务器时间同步 |
| Edge 返回 502 | 源站不可达 | 检查 `ORIGIN_URL` 和网络 |
| 控制台无法登录 | JWT_SECRET 变更 | 清除浏览器 token 重新登录 |
| 网关无法验签 | INTERNAL_KEY 不一致 | 确保 Server 和 Gateway 环境变量相同 |

---

## 11. 目录与端口速查

| 目录 | 服务 | 默认端口 |
|------|------|----------|
| `server/` | 控制面 API | 3001 |
| `console/` | Web 控制台 | 3000 |
| `gateway/` | API 防护网关 | 3002 |
| `edge/` | CDN 边缘 | 8080 |
| `origin/` | 演示源站 | 4000 |
| `sdk/` | 客户端 SDK | — |
