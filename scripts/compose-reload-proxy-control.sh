#!/usr/bin/env bash
# control 使用 network_mode: service:proxy。勿 `docker compose restart proxy control`（并行时
# proxy 先停会导致 control 报 cannot join network of a non running container）。
set -euo pipefail

ROOT="${1:-}"
if [[ -z "$ROOT" ]]; then
  ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fi
if [[ ! -f "$ROOT/deploy/compose.yaml" || ! -f "$ROOT/deploy/.env" ]]; then
  echo "compose-reload-proxy-control: missing $ROOT/deploy/compose.yaml or .env" >&2
  exit 1
fi

cf=(-f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env")

if ! command -v docker >/dev/null 2>&1; then
  echo "compose-reload-proxy-control: docker not available" >&2
  exit 1
fi

echo "==> stop control（先脱离 proxy 网络栈）"
docker compose "${cf[@]}" stop control

echo "==> restart proxy"
docker compose "${cf[@]}" restart proxy

echo "==> 等待 proxy healthy"
attempt=0
while [[ "$attempt" -lt 60 ]]; do
  attempt=$((attempt + 1))
  if docker compose "${cf[@]}" ps proxy 2>/dev/null | grep -q '(healthy)'; then
    break
  fi
  sleep 1
done

echo "==> 重建 control（挂载当前 proxy 网络栈）"
docker compose "${cf[@]}" up -d --no-deps --force-recreate control

echo "compose-reload-proxy-control: ok"