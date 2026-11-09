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
  # shellcheck disable=SC2086
  go test -race $PKGS -short -count=1 -p 1
else
  echo "phase-c: skip race (set PHASE_C_RACE=1 to enable)"
fi

# shellcheck disable=SC2086
staticcheck -checks=all $PKGS

echo "phase-c ok"
