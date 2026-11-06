#!/usr/bin/env bash
# Run the full Go quality gate from the repository root (uses go.work).
# node-agent tests use ports 27xxx / 17xxx so they do not collide with
# sdk-core tunnel tests on 20xxx when packages run in parallel.
set -euo pipefail

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

go work sync

go test ./control/... ./node-agent/... ./proof/... ./sdk-core/... \
  -count=1 -short

go vet ./control/... ./node-agent/... ./proof/... ./sdk-core/...

staticcheck ./control/... ./node-agent/... ./proof/... ./sdk-core/...

for mod in control node-agent proof sdk-core; do
  (cd "$ROOT/$mod" && govulncheck ./...)
done
