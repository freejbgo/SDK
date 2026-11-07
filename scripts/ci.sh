#!/usr/bin/env bash
# Run the full Go quality gate from the repository root (uses go.work).
# Port budget (localhost tests): sdk-core tunnel/bootstrap tests pick ephemeral
# loopback ports and poll for TCP/TLS readiness (see engine_test_helpers_test.go);
# node-agent tests use helpers like freePort() (:0) so packages do not fight over
# fixed listens. Control httpapi tests use named fixture ports in
# httpapi_test_ports_test.go (documented ranges still match product constraints).
# Test timing: use shield/testwait (PollUntil, WaitElapsedSince, SleepUntil, etc.);
# multi-second holds stay only in probe/TLS stubs and product budgets (initPhaseBudget).
# Full workspace test packages run twice in CI (-count=2); heavier sweep: ./scripts/test-stress.sh [count].
set -euo pipefail

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

go work sync

go test ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/... \
  -count=1 -short

go test ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/... \
  -count=2 -short

go vet ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/...

staticcheck ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/...

for mod in control node-agent proof sdk-core testwait; do
  (cd "$ROOT/$mod" && govulncheck ./...)
done
