#!/usr/bin/env bash
# Run the full Go quality gate from the repository root (uses go.work).
# Port budget (localhost tests): sdk-core uses 19xxx/20xxx/10000 band;
# node-agent uses 27xxx (rule listen) and 37xxx (loopback origin) so parallel
# go test across modules does not bind the same TCP ports.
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
