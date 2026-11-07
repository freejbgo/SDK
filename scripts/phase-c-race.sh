#!/usr/bin/env bash
# Runs phase-c.sh with -race enabled and fails the script on any failed pipeline step.
set -euo pipefail

export PHASE_C_RACE=1
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
exec "$ROOT/scripts/phase-c.sh"
