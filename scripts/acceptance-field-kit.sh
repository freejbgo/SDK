#!/usr/bin/env bash
# §15 field acceptance orchestrator (P925): print playbook order, optional compose/http/a3.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

RUN_HTTP=0
RUN_COMPOSE=0
RUN_A3=0
RUN_DEVECO=0
PRINT_ONLY=0

usage() {
  cat <<'EOF'
Usage: ./scripts/acceptance-field-kit.sh [options]

  Prints §15 A1–A8 playbook order (acceptance-field-kit.md) and optional gates.

Options:
  --print-only        Only print checklist (default if no other run flag)
  --compose-smoke     Run ./scripts/compose-smoke.sh (requires both compose stacks up)
  --http              Run ./scripts/acceptance-http.sh when SHIELD_INSTANCE_* set
  --http-p907         Same as --http with ACCEPTANCE_P907_QUOTA=1 (limits must be 1)
  --http-p948         P907 + ACCEPTANCE_P907_CONCURRENT=1 (P948 parallel burst)
  --a3 PATH [PATH...] Run acceptance-http.sh a3 on paths (ORIGIN_HOST optional)
  --all-local         compose-smoke + http (if creds) + no-docker-gate skipped
  --all-local-p948    compose-smoke + http-p948 (needs creds; limits must be 1)
  --deveco-tree       Run ./scripts/harmony-deveco-tree-check.sh (P927 HarmonyOS tree)

Env: same as acceptance-http.sh; RECORD via ACCEPTANCE_RECORDS_DIR.
Doc: docs/acceptance-field-runbook.md (ops) · docs/acceptance-field-kit.md
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    -h|--help) usage; exit 0 ;;
    --print-only) PRINT_ONLY=1 ;;
    --compose-smoke) RUN_COMPOSE=1 ;;
    --http) RUN_HTTP=1 ;;
    --http-p907)
      RUN_HTTP=1
      export ACCEPTANCE_P907_QUOTA=1
      ;;
    --http-p948)
      RUN_HTTP=1
      export ACCEPTANCE_P907_QUOTA=1
      export ACCEPTANCE_P907_CONCURRENT=1
      ;;
    --a3)
      RUN_A3=1
      shift
      A3_PATHS=("$@")
      break
      ;;
    --all-local)
      RUN_COMPOSE=1
      RUN_HTTP=1
      ;;
    --all-local-p948)
      RUN_COMPOSE=1
      RUN_HTTP=1
      export ACCEPTANCE_P907_QUOTA=1
      export ACCEPTANCE_P907_CONCURRENT=1
      ;;
    --deveco-tree) RUN_DEVECO=1 ;;
    *) echo "acceptance-field-kit: unknown option $1" >&2; usage; exit 1 ;;
  esac
  shift
done

print_kit() {
  cat <<'EOF'
§15 field kit — order (full detail: docs/acceptance-field-kit.md)

  0. Prereq: deploy + proof compose, 2 nodes trusted, instance active
  1. A1 — docs/acceptance-playbook-A1.md (+ acceptance-http.sh)
  2. A2 — docs/acceptance-playbook-A2.md
  3. A3 — docs/acceptance-playbook-A3.md (acceptance-http.sh a3)
  4. A4/A5 — docs/acceptance-playbook-A4-A5.md
  5. A6 — docs/acceptance-playbook-A6.md (Win/Android/iOS; 鸿蒙 docs/acceptance-playbook-harmonyos.md)
  6. A7/A8 — docs/acceptance-playbook-A7-A8.md

Dev machine without Docker: ./scripts/no-docker-gate.sh
Greenfield ops: docs/operator-guide.md
Ops one-pager: docs/acceptance-field-runbook.md
v2 checklist: docs/acceptance-v2-checklist.md (do not mix into A1–A8 table)
EOF
}

print_kit

if [ "$PRINT_ONLY" = 1 ] && [ "$RUN_COMPOSE" = 0 ] && [ "$RUN_HTTP" = 0 ] && [ "$RUN_A3" = 0 ] && [ "$RUN_DEVECO" = 0 ]; then
  exit 0
fi

if [ "$RUN_COMPOSE" = 1 ]; then
  echo "=== acceptance-field-kit: compose-smoke ==="
  ./scripts/compose-smoke.sh
fi

if [ "$RUN_HTTP" = 1 ]; then
  if [ -z "${SHIELD_INSTANCE_ID:-}" ] || [ -z "${SHIELD_INSTANCE_KEY:-}" ]; then
    echo "acceptance-field-kit: skip --http (set SHIELD_INSTANCE_ID and SHIELD_INSTANCE_KEY)" >&2
    if [ "${ACCEPTANCE_P907_QUOTA:-0}" = "1" ]; then
      exit 1
    fi
  else
    echo "=== acceptance-field-kit: acceptance-http (P907_QUOTA=${ACCEPTANCE_P907_QUOTA:-0} P907_CONCURRENT=${ACCEPTANCE_P907_CONCURRENT:-0}) ==="
    ./scripts/acceptance-http.sh
  fi
fi

if [ "$RUN_A3" = 1 ]; then
  if [ -z "${A3_PATHS:-}" ] || [ "${#A3_PATHS[@]}" -eq 0 ]; then
    echo "acceptance-field-kit: --a3 needs paths" >&2
    exit 1
  fi
  echo "=== acceptance-field-kit: a3 ==="
  ./scripts/acceptance-http.sh a3 "${A3_PATHS[@]}"
fi

if [ "$RUN_DEVECO" = 1 ]; then
  echo "=== acceptance-field-kit: harmony-deveco-tree ==="
  ./scripts/harmony-deveco-tree-check.sh
fi
