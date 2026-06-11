#!/usr/bin/env bash
# Docker 全链路部署 + 验证
set -e

cd "$(dirname "$0")/.."

DOCKER="docker"
if ! docker info > /dev/null 2>&1; then
  if sudo docker info > /dev/null 2>&1; then
    DOCKER="sudo docker"
  else
    echo "错误: 无法连接 Docker daemon"
    exit 1
  fi
fi

COMPOSE="$DOCKER compose"

echo "=== [0/4] 释放本地占用端口 ==="
pkill -f "tsx (server|gateway|edge|origin|console)" 2>/dev/null || true
for port in 3000 3001 3002 4000 8080; do
  fuser -k "${port}/tcp" 2>/dev/null || true
done
sleep 1

echo "=== [1/4] 构建 SDK ==="
npm run build:sdk

echo "=== [2/4] Docker Compose 构建并启动 ==="
$COMPOSE down -v 2>/dev/null || true
$COMPOSE up -d --build

echo "=== [3/4] 等待服务就绪 ==="
ready=0
for i in $(seq 1 40); do
  if curl -sf http://localhost:3001/api/health > /dev/null 2>&1 \
    && curl -sf http://localhost:3002/health > /dev/null 2>&1 \
    && curl -sf http://localhost:8080/health > /dev/null 2>&1 \
    && curl -sf http://localhost:4000/api/health > /dev/null 2>&1; then
    echo "所有服务已就绪"
    ready=1
    break
  fi
  echo "等待中... ($i/40)"
  sleep 3
done

if [ "$ready" -ne 1 ]; then
  echo "服务启动超时"
  $COMPOSE ps
  $COMPOSE logs --tail=30
  exit 1
fi

echo "=== [4/4] 全链路验证 ==="
npm run verify

echo ""
echo "=== Docker 服务状态 ==="
$COMPOSE ps

echo ""
echo "控制台: http://localhost:3000"
echo "演示账号: demo@sdkshield.com / demo123456"
