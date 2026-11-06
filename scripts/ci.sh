#!/usr/bin/env bash
# Run the full Go quality gate from the repository root (uses go.work).
# Package tests are serialized (-p 1) so parallel runs across modules do not
# contend on localhost ports in sdk-core / integration-style tests.
set -euo pipefail

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

go work sync

go test ./control/... ./node-agent/... ./proof/... ./sdk-core/... \
  -count=1 -short -p 1

go vet ./control/... ./node-agent/... ./proof/... ./sdk-core/...

staticcheck ./control/... ./node-agent/... ./proof/... ./sdk-core/...

for mod in control node-agent proof sdk-core; do
  (cd "$ROOT/$mod" && govulncheck ./...)
done
