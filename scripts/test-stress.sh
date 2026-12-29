#!/usr/bin/env bash
# Optional stability pass: same packages as scripts/ci.sh with repeated -count.
# Does not run vet/staticcheck/govulncheck or shell syntax gates — run scripts/ci.sh first.
set -euo pipefail

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

COUNT="${1:-5}"

go work sync

go test ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/... \
  -count="$COUNT" -short
