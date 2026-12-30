#!/usr/bin/env sh
# Step 6 gate (P842 baseline + post-P900 clinkdll smoke). Mirrored by .github/workflows/ci.yml.
# Runs: legacy path check; scripts/ci.sh; sdk-core devhttp tests;
#       shielddll + clinkdll c-shared smoke (clinkdll must not export Shield_*);
#       console; optional proof/test.sh + deploy/test.sh when compose is up.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

for path in gateway sdk docker-compose.yml; do
  if [ -e "$path" ]; then
    echo "legacy HTTP shield path still present: $path"
    exit 1
  fi
done

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"

./scripts/ci.sh
(cd sdk-core && CGO_ENABLED=1 go test -tags devhttp ./... -count=2 -short -p 1)
(cd sdk-core && CGO_ENABLED=1 go build -tags shielddll -buildmode=c-shared -o /dev/null ./cmd/shielddll)
clink_so="${TMPDIR:-/tmp}/clink-smoke-$$.so"
cleanup_clink() { rm -f "$clink_so"; }
trap cleanup_clink EXIT HUP INT TERM
(cd sdk-core && CGO_ENABLED=1 go build -tags clinkcompat -buildmode=c-shared -o "$clink_so" ./cmd/clinkdll)
if ! command -v nm >/dev/null 2>&1; then
  echo "step6: nm required for clinkdll export checks (install binutils)"
  exit 1
fi
if nm -D "$clink_so" 2>/dev/null | grep -qE ' T Shield_'; then
  echo "clinkdll must not export Shield_* (build with -tags clinkcompat only; see docs/sdk-core-v2-clink.md)"
  exit 1
fi
for sym in clinkStart clinkStop dunGetRunState dunGetCurrentTCPPort dunGetClientIPv6; do
  if ! nm -D "$clink_so" 2>/dev/null | grep -qE " T ${sym}$"; then
    echo "clinkdll missing export: $sym"
    exit 1
  fi
done
if command -v staticcheck >/dev/null 2>&1; then
  (cd sdk-core && staticcheck -tags clinkcompat ./cmd/clinkdll)
fi
(cd console && node check-control-install-url.mjs)
(cd console && node check-node-install-command.mjs)
(cd console && node check-sdk-session-url.mjs)
./scripts/pack-sdk.sh
if [ -f console/package.json ]; then
  if [ ! -d console/node_modules ]; then
    (cd console && npm ci)
  fi
  (cd console && node check-locales.mjs)
  (cd console && npm run typecheck && npm run build)
fi

if command -v docker >/dev/null 2>&1; then
  if docker compose -f proof/compose.yaml ps --status running --format '{{.Service}}' 2>/dev/null \
    | grep -qx origin; then
    (cd proof && ./test.sh)
  else
    echo "proof compose not running; skip proof/test.sh (start with: docker compose -f proof/compose.yaml up --build -d)"
  fi
  if docker compose -f deploy/compose.yaml ps --status running --format '{{.Service}}' 2>/dev/null \
    | grep -qx control; then
    (cd deploy && ./test.sh)
  else
    echo "deploy compose not running; skip deploy/test.sh (start with: docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d)"
  fi
else
  echo "docker not available; skip proof/test.sh and deploy/test.sh"
fi

./scripts/harmony-deveco-tree-check.sh

echo "step 6 ok"
