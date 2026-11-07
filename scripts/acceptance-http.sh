#!/usr/bin/env bash
# §15 HTTP helpers against live deploy compose (443). Does not replace A2/A5/A6/A8 manual steps.
# Optional: SHIELD_INSTANCE_ID + SHIELD_INSTANCE_KEY for A1 session curls.
# Set ACCEPTANCE_EXPECT_REGISTER_403=1 after operator disables registration (A7 gate).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

CA="${SHIELD_CA:-$ROOT/deploy/certs/proxy.crt}"
BASE="${SHIELD_BASE_URL:-https://127.0.0.1}"
RECORDS="${ACCEPTANCE_RECORDS_DIR:-$ROOT/docs/acceptance-records}"

usage() {
  cat <<'EOF'
Usage: ./scripts/acceptance-http.sh [run|a3 PATH...]

  run (default) — healthz, login 401, optional A1 session, A7 register curl (tee to acceptance-records)
  a3 PATH...    — grep -F origin-9f3c.example and ORIGIN_HOST (if set) on each path; exit 1 on match
Env: SHIELD_INSTANCE_ID, SHIELD_INSTANCE_KEY, ORIGIN_HOST=origin-9f3c.example, ACCEPTANCE_EXPECT_REGISTER_403=1
EOF
}

if [ ! -f "$CA" ]; then
  echo "acceptance-http: missing CA $CA (run deploy/gencerts.sh and deploy compose)" >&2
  exit 1
fi

stamp() {
  TZ=Asia/Shanghai date +%Y%m%d-%H%M%S-CST
}

run_a3() {
  if [ "$#" -eq 0 ]; then
    echo "acceptance-http: a3 needs at least one PATH" >&2
    exit 1
  fi
  needle_host="${ORIGIN_HOST:-origin-9f3c.example}"
  failed=0
  for path in "$@"; do
    echo "=== A3 grep: $path ==="
    if grep -F "$needle_host" "$path" 2>/dev/null; then
      echo "A3 FAIL: found $needle_host in $path"
      failed=1
    else
      echo "ok: no $needle_host"
    fi
    if [ -n "${ORIGIN_IP:-}" ]; then
      if grep -F "$ORIGIN_IP" "$path" 2>/dev/null; then
        echo "A3 FAIL: found ORIGIN_IP in $path"
        failed=1
      else
        echo "ok: no ORIGIN_IP"
      fi
    fi
  done
  return "$failed"
}

run_http() {
  mkdir -p "$RECORDS"
  ts="$(stamp)"
  echo "acceptance-http: records -> $RECORDS (stamp $ts, TZ Asia/Shanghai)"

  echo "=== healthz ==="
  body="$(curl -fsS --cacert "$CA" "$BASE/healthz")"
  printf '%s\n' "$body" | tee "$RECORDS/preflight-healthz-$ts.txt"
  if [ "$body" != "ok" ]; then
    echo "healthz expected ok" >&2
    exit 1
  fi

  echo "=== login 401 (wrong password) ==="
  code="$(curl -sS -o "$RECORDS/A0-login-401-body-$ts.txt" -w '%{http_code}' --cacert "$CA" \
    -X POST "$BASE/v1/auth/login" \
    -H 'Content-Type: application/json' \
    -d '{"email":"nobody@example.com","password":"wrong"}')"
  echo "http_code=$code" | tee "$RECORDS/A0-login-401-$ts.txt"
  if [ "$code" != "401" ]; then
    echo "login failure expected 401, got $code" >&2
    exit 1
  fi

  if [ -n "${SHIELD_INSTANCE_ID:-}" ] && [ -n "${SHIELD_INSTANCE_KEY:-}" ]; then
    echo "=== A1 session wrong key (expect code 170) ==="
    curl -sS --cacert "$CA" -X POST "$BASE/v1/session" \
      -H 'Content-Type: application/json' \
      -d "{\"instanceId\":\"$SHIELD_INSTANCE_ID\",\"key\":\"wrong-key-on-purpose\",\"platform\":\"windows\",\"sdkVersion\":\"0.0.0\"}" \
      | tee "$RECORDS/A1-170-$ts.json"

    echo "=== A1 session correct key (expect code 150) ==="
    curl -sS --cacert "$CA" -X POST "$BASE/v1/session" \
      -H 'Content-Type: application/json' \
      -d "{\"instanceId\":\"$SHIELD_INSTANCE_ID\",\"key\":\"$SHIELD_INSTANCE_KEY\",\"platform\":\"windows\",\"sdkVersion\":\"0.0.0\"}" \
      | tee "$RECORDS/A1-150-$ts.json"
  else
    echo "skip A1 session: set SHIELD_INSTANCE_ID and SHIELD_INSTANCE_KEY"
  fi

  echo "=== A7 POST /v1/auth/register ==="
  code="$(curl -sS -o "$RECORDS/A7-register-body-$ts.txt" -w '%{http_code}' --cacert "$CA" \
    -X POST "$BASE/v1/auth/register" \
    -H 'Content-Type: application/json' \
    -d '{"email":"new-'$ts'@example.com","password":"long-enough-password-91"}')"
  echo "http_code=$code" | tee "$RECORDS/A7-register-$ts.txt"
  if [ "${ACCEPTANCE_EXPECT_REGISTER_403:-0}" = "1" ] && [ "$code" != "403" ]; then
    echo "A7: expected 403 after registration closed, got $code" >&2
    exit 1
  fi

  echo "acceptance-http ok"
}

cmd="${1:-run}"
shift || true
case "$cmd" in
  run) run_http ;;
  a3) run_a3 "$@" ;;
  -h|--help) usage ;;
  *) echo "unknown command: $cmd" >&2; usage >&2; exit 1 ;;
esac
