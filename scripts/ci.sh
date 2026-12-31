#!/usr/bin/env bash
# Run the full Go quality gate from the repository root (uses go.work).
# Port budget (localhost tests): sdk-core tunnel/bootstrap tests pick ephemeral
# loopback ports and poll for TCP/TLS readiness (see engine_test_helpers_test.go);
# node-agent tests use helpers like freePort() (:0) so packages do not fight over
# fixed listens. Control httpapi tests use named fixture ports in
# httpapi_test_ports_test.go (documented ranges still match product constraints).
# Test timing: use shield/testwait (see package godoc); multi-second wall waits only in
# probe/TLS fixtures and product budgets (initPhaseBudget, probePerAccessBudget, etc.).
# Integrations: proof/test.sh polls ports/log counts (250ms); no fixed sleep in the test body.
# CI runs all workspace tests with -count=2. Heavier: ./scripts/test-stress.sh [count].
# Full P842 (no compose): ./proof/step6.sh (runs this script, then devhttp/shielddll/clinkdll/console).
# Phase C deep pass: ./scripts/phase-c.sh (ci + staticcheck -checks=all; PHASE_C_RACE=1 for -race).
# GitHub Actions: ci.yml → proof/step6.sh; optional phase-c-race.yml (workflow_dispatch).
set -euo pipefail

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

for shf in \
  scripts/ci.sh \
  scripts/test-stress.sh \
  scripts/phase-c.sh \
  scripts/phase-c-race.sh \
  scripts/compose-smoke.sh \
  scripts/acceptance-http.sh \
  scripts/acceptance-a4-sample.sh \
  scripts/no-docker-gate.sh \
  proof/step6.sh \
  proof/test.sh \
  proof/gencerts.sh \
  deploy/test.sh \
  deploy/gencerts.sh \
  sdk-core/test.sh
do
  if [ ! -x "$shf" ]; then
    echo "expected executable (git mode 100755): $shf"
    exit 1
  fi
  sh -n "$shf"
done

for bashf in sdk-core/bind_android.sh sdk-core/bind_ios.sh; do
  bash -n "$bashf"
done

go work sync

go test ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/... \
  -count=2 -short

go vet ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/...

staticcheck ./control/... ./node-agent/... ./proof/... ./sdk-core/... ./testwait/...

for mod in control node-agent proof sdk-core testwait; do
  (cd "$ROOT/$mod" && go run golang.org/x/vuln/cmd/govulncheck@latest ./...)
done
