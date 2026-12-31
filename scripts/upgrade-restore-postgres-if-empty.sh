#!/usr/bin/env bash
# Restore pre-upgrade dump when the DB looks freshly empty (instances/nodes gone).
set -euo pipefail

ROOT="${1:-}"
SQL="${2:-}"

if [[ -z "$ROOT" || ! -s "$SQL" ]]; then
  exit 0
fi
if [[ ! -f "$ROOT/deploy/.env" || ! -f "$ROOT/deploy/compose.yaml" ]]; then
  exit 0
fi

if ! docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" ps --status running postgres -q 2>/dev/null | grep -q .; then
  exit 0
fi

instances="$(docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" \
  exec -T postgres psql -U shield -d shield -tAc "SELECT COUNT(*) FROM instances" 2>/dev/null | tr -d '[:space:]' || echo "")"
customers="$(docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" \
  exec -T postgres psql -U shield -d shield -tAc "SELECT COUNT(*) FROM customers" 2>/dev/null | tr -d '[:space:]' || echo "")"

if [[ -n "$instances" && "$instances" != "0" ]]; then
  exit 0
fi
if [[ -n "$customers" && "$customers" != "0" ]]; then
  exit 0
fi

echo "==> 检测到库内无客户/实例，正在从升级前备份恢复…"
if docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" \
  exec -T postgres psql -U shield -d shield <"$SQL"; then
  echo "==> 已从备份恢复数据库"
else
  echo "警告: 自动恢复失败，请用 ${SQL} 手动恢复。" >&2
fi