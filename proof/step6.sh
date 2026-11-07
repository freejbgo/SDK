#!/usr/bin/env sh
# P842 / step 6: no new product behavior.
# Mirrored by .github/workflows/ci.yml (compose tests skipped when stack not running).
# Runs: legacy path check; scripts/ci.sh (go.work tests/vet/staticcheck/govulncheck);
#       sdk-core devhttp tag tests; shielddll c-shared smoke;
#       console locale keys + vite build; optional proof/test.sh + deploy/test.sh when compose is up.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

for path in gateway sdk docker-compose.yml; do
  if [ -e "$path" ]; then
    echo "legacy HTTP shield path still present: $path"
    exit 1
  fi
done

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"

./scripts/ci.sh
(cd sdk-core && CGO_ENABLED=1 go test -tags devhttp ./... -count=2 -short -p 1)
(cd sdk-core && CGO_ENABLED=1 go build -tags shielddll -buildmode=c-shared -o /dev/null ./cmd/shielddll)
(cd sdk-core && CGO_ENABLED=1 go build -tags clinkcompat -buildmode=c-shared -o /dev/null ./cmd/clinkdll)
# P900: clinkdll must be built with -tags clinkcompat (see sdk-core-v2-clink.md).
(cd console && node check-locales.mjs)
if [ -f console/package.json ]; then
  if [ ! -d console/node_modules ]; then
    (cd console && npm ci)
  fi
  (cd console && npm run build)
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
    echo "deploy compose not running; skip deploy/test.sh (start with: docker compose -f deploy/compose.yaml up --build -d)"
  fi
else
  echo "docker not available; skip proof/test.sh and deploy/test.sh"
fi

echo "step 6 ok"
