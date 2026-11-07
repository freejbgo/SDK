#!/usr/bin/env bash
# Requires deploy and proof compose stacks already up. Runs deploy/test.sh + proof/test.sh.
# Use before pasting §15 A1–A8 records (see docs/acceptance-A1-A8.md).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if ! command -v docker >/dev/null 2>&1; then
  echo "compose-smoke: docker not available" >&2
  exit 1
fi

proof_running="$(docker compose -f proof/compose.yaml ps --status running --format '{{.Service}}' 2>/dev/null || true)"
if ! printf '%s\n' "$proof_running" | grep -qx origin; then
  echo "compose-smoke: proof stack not running (docker compose -f proof/compose.yaml up --build -d)" >&2
  exit 1
fi

deploy_running="$(docker compose -f deploy/compose.yaml ps --status running --format '{{.Service}}' 2>/dev/null || true)"
if ! printf '%s\n' "$deploy_running" | grep -qx control; then
  echo "compose-smoke: deploy stack not running (set POSTGRES_PASSWORD etc.; docker compose -f deploy/compose.yaml up --build -d)" >&2
  exit 1
fi

(cd proof && ./test.sh)
(cd deploy && ./test.sh)

echo "compose-smoke ok"
