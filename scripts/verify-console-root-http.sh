#!/usr/bin/env bash
# GET / on :80 should be 200 when console/dist and nginx index are correct.
set -euo pipefail

ROOT="${1:-}"
if [[ -z "$ROOT" ]]; then
  ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fi

http_code="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 10 http://127.0.0.1/ 2>/dev/null || echo 000)"
if [[ "$http_code" == "200" ]]; then
  echo "verify-console-root-http: ok (HTTP ${http_code})"
  exit 0
fi

echo "verify-console-root-http: GET http://127.0.0.1/ returned ${http_code} (expected 200)" >&2
if [[ ! -f "$ROOT/console/dist/index.html" ]]; then
  echo "  missing $ROOT/console/dist/index.html — run SHIELD_REBUILD_CONSOLE=1 ./install.sh" >&2
fi
if [[ -f "$ROOT/deploy/nginx.conf" ]] && ! grep -q 'index index.html;' "$ROOT/deploy/nginx.conf"; then
  echo "  deploy/nginx.conf missing: index index.html;" >&2
fi
exit 1