#!/usr/bin/env bash
# Bring the control-plane stack up after Docker/host start.
# control uses network_mode: service:proxy; Docker restart policy alone can leave
# nginx up while 127.0.0.1:8080 is dead (HTTP 502 on /v1/*).
set -euo pipefail

ROOT="${1:-}"
if [[ -z "$ROOT" ]]; then
  ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fi
if [[ ! -f "$ROOT/deploy/compose.yaml" || ! -f "$ROOT/deploy/.env" ]]; then
  echo "boot-control-stack: missing $ROOT/deploy/compose.yaml or .env" >&2
  exit 1
fi
if [[ ! -x "$ROOT/scripts/compose-reload-proxy-control.sh" ]]; then
  echo "boot-control-stack: missing compose-reload-proxy-control.sh" >&2
  exit 1
fi

healthz_ok() {
  local body crt
  crt="$ROOT/deploy/certs/proxy.crt"
  if body="$(curl -fsS --max-time 5 http://127.0.0.1/healthz 2>/dev/null)" && [[ "$body" == "ok" ]]; then
    return 0
  fi
  if [[ -f "$crt" ]] && body="$(curl -fsS --cacert "$crt" --max-time 5 https://127.0.0.1/healthz 2>/dev/null)" && [[ "$body" == "ok" ]]; then
    return 0
  fi
  return 1
}

attempt=0
while [[ "$attempt" -lt 60 ]]; do
  attempt=$((attempt + 1))
  if docker info >/dev/null 2>&1; then
    break
  fi
  sleep 1
done
if ! docker info >/dev/null 2>&1; then
  echo "boot-control-stack: docker is not ready" >&2
  exit 1
fi

cf=(-f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env")
echo "==> 启动 postgres / redis / proxy"
docker compose "${cf[@]}" up -d postgres redis proxy

echo "==> 按序挂上 control（共用 proxy 网络栈）"
"$ROOT/scripts/compose-reload-proxy-control.sh" "$ROOT"

attempt=0
while [[ "$attempt" -lt 90 ]]; do
  attempt=$((attempt + 1))
  if healthz_ok; then
    echo "boot-control-stack: ok"
    exit 0
  fi
  sleep 1
done
echo "boot-control-stack: /healthz 未就绪" >&2
exit 1
