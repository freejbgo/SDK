#!/usr/bin/env bash
# Phase C: deeper repo health pass (high/medium/low). Not a substitute for compose/A1–A8.
# Runs ci.sh, optional race (-race is slower), and staticcheck with all checks.
set -euo pipefail

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

RUN_RACE="${PHASE_C_RACE:-0}"

./scripts/ci.sh

PKGS="./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/..."
if [ "$RUN_RACE" = "1" ]; then
  # Serial packages under -race: avoids CPU pile-up and 15s+ log probe flakes.
  go test -race $PKGS -short -count=1 -p 1
else
  echo "phase-c: skip race (set PHASE_C_RACE=1 to enable)"
fi

staticcheck -checks=all $PKGS 2>/dev/null | tee /tmp/phase-c-staticcheck.log || true
if rg -q . /tmp/phase-c-staticcheck.log 2>/dev/null; then
  if rg -v 'ST1000|ST1003' /tmp/phase-c-staticcheck.log | rg -q .; then
    echo "phase-c: staticcheck findings (non ST1000/1003):" >&2
    rg -v 'ST1000|ST1003' /tmp/phase-c-staticcheck.log >&2
    exit 1
  fi
  echo "phase-c: only style nits ST1000/ST1003 remain"
fi

echo "phase-c ok"
