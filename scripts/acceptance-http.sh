#!/usr/bin/env bash
# §15 HTTP helpers against live deploy compose (default https://127.0.0.1:443; origin also listens on :80). Does not replace A2/A5/A6/A8 manual steps.
# Optional: SHIELD_INSTANCE_ID + SHIELD_INSTANCE_KEY for A1 session curls.
# Set ACCEPTANCE_EXPECT_REGISTER_403=1 after operator disables registration (A7 gate).
# Set ACCEPTANCE_P907_QUOTA=1 with device_limit=1 (or concurrency_limit=1) for v2 P907 archive.
# Optional ACCEPTANCE_P907_CONCURRENT=1 (requires P907_QUOTA) fires parallel session posts (P945/P948).
# Wrappers: ./scripts/acceptance-field-kit.sh --http-p907 | --http-p948 (P951).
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
Env: SHIELD_INSTANCE_ID, SHIELD_INSTANCE_KEY, ORIGIN_HOST=origin-9f3c.example,
     ACCEPTANCE_EXPECT_REGISTER_403=1, ACCEPTANCE_P907_QUOTA=1 (instance limits must be 1),
     ACCEPTANCE_P907_CONCURRENT=1 (optional; workers via ACCEPTANCE_P907_WORKERS, default 16)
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
    if [ ! -e "$path" ]; then
      echo "acceptance-http: skip missing $path" >&2
      continue
    fi
  grep_a3() {
      local needle="$1"
      if [ -d "$path" ]; then
        grep -rF -- "$needle" "$path" 2>/dev/null
      else
        grep -F -- "$needle" "$path" 2>/dev/null
      fi
    }
    if grep_a3 "$needle_host"; then
      echo "A3 FAIL: found $needle_host in $path"
      failed=1
    else
      echo "ok: no $needle_host"
    fi
    if [ -n "${ORIGIN_IP:-}" ]; then
      if grep_a3 "$ORIGIN_IP"; then
        echo "A3 FAIL: found ORIGIN_IP in $path"
        failed=1
      else
        echo "ok: no ORIGIN_IP"
      fi
    fi
  done
  return "$failed"
}

assert_json_code() {
  local file="$1"
  local want="$2"
  if ! grep -qE '"code"[[:space:]]*:[[:space:]]*'"$want" "$file"; then
    echo "acceptance-http: $file missing \"code\":$want" >&2
    exit 1
  fi
}

post_session() {
  local instance_id="$1"
  local key="$2"
  curl -sS --cacert "$CA" -X POST "$BASE/v1/session" \
    -H 'Content-Type: application/json' \
    -d "{\"instanceId\":\"$instance_id\",\"key\":\"$key\",\"platform\":\"windows\",\"sdkVersion\":\"0.0.0\"}"
}

count_json_code_in_file() {
  local file="$1"
  local want="$2"
  grep -oE '"code"[[:space:]]*:[[:space:]]*[0-9]+' "$file" | head -1 | grep -qE ": *${want}$"
}

run_p907_concurrent() {
  local workers="${ACCEPTANCE_P907_WORKERS:-16}"
  local tmp
  tmp="$(mktemp -d)"
  local i
  for i in $(seq 1 "$workers"); do
    post_session "$SHIELD_INSTANCE_ID" "$SHIELD_INSTANCE_KEY" >"$tmp/$i.json" &
  done
  wait
  local c150=0 c0=0
  for i in $(seq 1 "$workers"); do
    if count_json_code_in_file "$tmp/$i.json" 150; then
      c150=$((c150 + 1))
    elif count_json_code_in_file "$tmp/$i.json" 0; then
      c0=$((c0 + 1))
    else
      echo "acceptance-http: worker $i unexpected body:" >&2
      cat "$tmp/$i.json" >&2
      rm -rf "$tmp"
      exit 1
    fi
  done
  local out_dir="$RECORDS/v2-P907-concurrent-$ts"
  mkdir -p "$out_dir"
  cp "$tmp"/*.json "$out_dir/"
  rm -rf "$tmp"
  printf 'P907 concurrent workers=%s code150=%s code0=%s\n' "$workers" "$c150" "$c0" | tee "$out_dir/summary-$ts.txt"
  if [ "$c150" -ne 1 ] || [ "$c0" -ne $((workers - 1)) ]; then
    echo "acceptance-http: P907 concurrent want 1x150 and $((workers - 1))x0, got ${c150}x150 ${c0}x0" >&2
    exit 1
  fi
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
    post_session "$SHIELD_INSTANCE_ID" "wrong-key-on-purpose" | tee "$RECORDS/A1-170-$ts.json"

    if [ "${ACCEPTANCE_P907_QUOTA:-0}" = "1" ]; then
      if [ "${ACCEPTANCE_P907_CONCURRENT:-0}" = "1" ]; then
        echo "=== v2 P907 concurrent burst (expect 1x code 150) ==="
        run_p907_concurrent
      else
        echo "=== v2 P907 session 1 (expect code 150; set device_limit=1 or concurrency_limit=1) ==="
        post_session "$SHIELD_INSTANCE_ID" "$SHIELD_INSTANCE_KEY" | tee "$RECORDS/v2-P907-session1-$ts.json"
        assert_json_code "$RECORDS/v2-P907-session1-$ts.json" 150

        echo "=== v2 P907 session 2 (expect code 0, no new session row) ==="
        post_session "$SHIELD_INSTANCE_ID" "$SHIELD_INSTANCE_KEY" | tee "$RECORDS/v2-P907-session2-$ts.json"
        assert_json_code "$RECORDS/v2-P907-session2-$ts.json" 0
      fi
    else
      echo "=== A1 session correct key (expect code 150) ==="
      post_session "$SHIELD_INSTANCE_ID" "$SHIELD_INSTANCE_KEY" | tee "$RECORDS/A1-150-$ts.json"
      assert_json_code "$RECORDS/A1-150-$ts.json" 150
    fi
  else
    echo "skip A1 session: set SHIELD_INSTANCE_ID and SHIELD_INSTANCE_KEY"
    if [ "${ACCEPTANCE_P907_QUOTA:-0}" = "1" ]; then
      echo "acceptance-http: ACCEPTANCE_P907_QUOTA=1 requires SHIELD_INSTANCE_ID and SHIELD_INSTANCE_KEY" >&2
      exit 1
    fi
  fi

  if [ "${ACCEPTANCE_P907_CONCURRENT:-0}" = "1" ] && [ "${ACCEPTANCE_P907_QUOTA:-0}" != "1" ]; then
    echo "acceptance-http: ACCEPTANCE_P907_CONCURRENT=1 requires ACCEPTANCE_P907_QUOTA=1" >&2
    exit 1
  fi

  echo "=== A7 POST /v1/auth/register ==="
  code="$(curl -sS -o "$RECORDS/A7-register-body-$ts.txt" -w '%{http_code}' --cacert "$CA" \
    -X POST "$BASE/v1/auth/register" \
    -H 'Content-Type: application/json' \
    -d '{"email":"new-'"$ts"'@example.com","password":"long-enough-password-91"}')"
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
