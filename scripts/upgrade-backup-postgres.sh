#!/usr/bin/env bash
# Dump shield DB from a running deploy/compose postgres (best-effort).
set -euo pipefail

ROOT="${1:-}"
OUT="${2:-}"

if [[ -z "$ROOT" || -z "$OUT" ]]; then
  echo "usage: $0 <install-root> <shield.sql path>" >&2
  exit 2
fi

if [[ ! -f "$ROOT/deploy/.env" || ! -f "$ROOT/deploy/compose.yaml" ]]; then
  exit 0
fi
if ! command -v docker >/dev/null 2>&1; then
  exit 0
fi

if ! docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" ps --status running postgres -q 2>/dev/null | grep -q .; then
  exit 0
fi

mkdir -p "$(dirname "$OUT")"
if docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" \
  exec -T postgres pg_dump -U shield -d shield --no-owner --no-acl >"$OUT"; then
  if [[ ! -s "$OUT" ]]; then
    echo "警告: PostgreSQL 备份文件为空（继续升级可能有丢数据风险）。" >&2
    rm -f "$OUT"
  else
    echo "==> PostgreSQL 已备份: $OUT ($(wc -c <"$OUT") bytes)"
  fi
else
  echo "警告: PostgreSQL 备份失败（继续升级可能有丢数据风险）。" >&2
  rm -f "$OUT"
fi