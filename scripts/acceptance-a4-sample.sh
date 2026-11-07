#!/usr/bin/env bash
# A4 helper: after you stop node-agent (outer must NOT auto-restart), sample POST /v1/session ~89–91s.
# Requires live control plane HTTPS and SHIELD_INSTANCE_ID + SHIELD_INSTANCE_KEY.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

CA="${SHIELD_CA:-$ROOT/deploy/certs/proxy.crt}"
BASE="${SHIELD_BASE_URL:-https://127.0.0.1}"
RECORDS="${ACCEPTANCE_RECORDS_DIR:-$ROOT/docs/acceptance-records}"
STOPPED_NODE_HOST="${STOPPED_NODE_HOST:-}"

usage() {
  cat <<'EOF'
Usage: ./scripts/acceptance-a4-sample.sh

  1. Stop node-agent on the node under test (no supervisor restart within 120s).
  2. Export SHIELD_INSTANCE_ID and SHIELD_INSTANCE_KEY (plain bootstrap key).
  3. Optional STOPPED_NODE_HOST — jq-free check: grep this host in saved JSON for pass/fail notes.

Polls every 1s from t=0 for 100s; writes docs/acceptance-records/A4-sample-*.
EOF
}

if [ "${1:-}" = "-h" ] || [ "${1:-}" = "--help" ]; then
  usage
  exit 0
fi

if [ ! -f "$CA" ]; then
  echo "acceptance-a4-sample: missing CA $CA" >&2
  exit 1
fi
if [ -z "${SHIELD_INSTANCE_ID:-}" ] || [ -z "${SHIELD_INSTANCE_KEY:-}" ]; then
  echo "acceptance-a4-sample: set SHIELD_INSTANCE_ID and SHIELD_INSTANCE_KEY" >&2
  exit 1
fi

mkdir -p "$RECORDS"
echo "Stop node-agent now. No auto-restart for at least 100s. Press Enter when stopped."
read -r _

start_epoch=$(date +%s)
run_id="$(TZ=Asia/Shanghai date +%Y%m%d-%H%M%S-CST)"
index="$RECORDS/A4-sample-$run_id.index.txt"
: >"$index"

session_post() {
  curl -sS --cacert "$CA" -X POST "$BASE/v1/session" \
    -H 'Content-Type: application/json' \
    -d "{\"instanceId\":\"$SHIELD_INSTANCE_ID\",\"key\":\"$SHIELD_INSTANCE_KEY\",\"platform\":\"windows\",\"sdkVersion\":\"0.0.0\"}"
}

while true; do
  now=$(date +%s)
  elapsed=$((now - start_epoch))
  if [ "$elapsed" -gt 100 ]; then
    break
  fi
  ts="$(TZ=Asia/Shanghai date '+%F %T %Z')"
  body="$(session_post || true)"
  out="$RECORDS/A4-sample-${run_id}-t${elapsed}s.json"
  {
    echo "# elapsed=${elapsed}s wall=$ts"
    printf '%s\n' "$body"
  } >"$out"
  line="t=${elapsed}s $ts file=$(basename "$out")"
  if [ -n "$STOPPED_NODE_HOST" ]; then
    if printf '%s' "$body" | grep -Fq "$STOPPED_NODE_HOST"; then
      line="$line host=$STOPPED_NODE_HOST present=yes"
    else
      line="$line host=$STOPPED_NODE_HOST present=no"
    fi
  fi
  echo "$line" | tee -a "$index"
  sleep 1
done

echo "acceptance-a4-sample done: $index"
echo "Judge: stopped node host should appear at t<=90 and be absent at t>90 in accessPoints JSON."
