#!/usr/bin/env bash
# Full dev-machine gate without Docker: phase-c + P842 non-container (step6 skips compose).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if command -v docker >/dev/null 2>&1; then
  echo "no-docker-gate: docker is available (optional compose stacks not required for this script)"
else
  echo "no-docker-gate: no docker — compose-smoke / proof|deploy test.sh will be skipped via step6"
fi

./scripts/phase-c.sh
./proof/step6.sh

echo "no-docker-gate ok"
