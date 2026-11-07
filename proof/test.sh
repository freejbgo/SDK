#!/usr/bin/env sh
# Proof compose smoke (§11 T1–T3 + connectivity). Requires proof/compose.yaml stack running.
# Port constants below must stay aligned with compose.yaml (see file header there).
set -eu

cd "$(dirname "$0")"

# Listener ports for the proof Docker stack (must match proof/compose.yaml and docs).
CLIENT_LOCAL_FIRST=10000
CLIENT_LOCAL_SECOND=10001
T3_RELAY_PORT=15003
NODE_TLS_PORT=20001
ORIGIN_PORT=7000
HONEYPOT_PORT=7001

compose() {
  docker compose -f compose.yaml "$@"
}

in_net() {
  svc=$1
  shift
  cid="$(compose ps -q "$svc")"
  docker run --rm -i --network "container:${cid}" busybox:1.36 sh -c "$*"
}

POLL_INTERVAL=0.25

wait_client_tcp() {
  port=$1
  deadline=$(($(date +%s) + 30))
  while [ "$(date +%s)" -lt "$deadline" ]; do
    if in_net client "nc -z -w1 127.0.0.1 $port" 2>/dev/null; then
      return 0
    fi
    sleep "$POLL_INTERVAL"
  done
  return 1
}

log_match_count() {
  svc=$1
  pattern=$2
  compose logs --no-color "$svc" 2>/dev/null | grep -c "$pattern" || true
}

wait_log_match_unchanged() {
  svc=$1
  pattern=$2
  secs=$3
  msg=$4
  before="$(log_match_count "$svc" "$pattern")"
  deadline=$(($(date +%s) + secs))
  while [ "$(date +%s)" -lt "$deadline" ]; do
    cur="$(log_match_count "$svc" "$pattern")"
    if [ "$cur" != "$before" ]; then
      echo "$msg"
      exit 1
    fi
    sleep "$POLL_INTERVAL"
  done
}

if [ ! -f certs/server.crt ] || [ ! -f certs/server-b.crt ]; then
  ./gencerts.sh
fi

if grep -E 'image:[[:space:]]*[^[:space:]]+:latest' compose.yaml 2>/dev/null; then
  echo "compose.yaml: must not use :latest image tags"
  exit 1
fi
gost_count="$(grep -c 'gogost/gost:3.3.0' compose.yaml || true)"
if [ "$gost_count" -lt 3 ]; then
  echo "compose.yaml: expected gogost/gost:3.3.0 on node-a, node-b, client (got ${gost_count} refs)"
  exit 1
fi
for needle in \
  "127.0.0.1:${CLIENT_LOCAL_FIRST}" \
  "127.0.0.1:${CLIENT_LOCAL_SECOND}" \
  ":${NODE_TLS_PORT}/" \
  "origin:${ORIGIN_PORT}"; do
  if ! grep -qF "$needle" compose.yaml; then
    echo "compose.yaml: missing expected fragment $needle (sync with proof/test.sh ports)"
    exit 1
  fi
done

running="$(compose ps --status running --format '{{.Service}}')"
for svc in origin honeypot node-a node-b client; do
  if ! printf '%s\n' "$running" | grep -qx "$svc"; then
    echo "service ${svc} is not running; start with: docker compose -f compose.yaml up --build -d"
    exit 1
  fi
done

if in_net client "nc -z -w2 origin $ORIGIN_PORT" 2>/dev/null; then
  echo "client reached origin:${ORIGIN_PORT}"
  exit 1
fi

if in_net client "nc -z -w2 honeypot $HONEYPOT_PORT" 2>/dev/null; then
  echo "client reached honeypot:${HONEYPOT_PORT}"
  exit 1
fi

in_net node-a "nc -z -w2 origin $ORIGIN_PORT"
in_net node-a "nc -z -w2 honeypot $HONEYPOT_PORT"

in_net node-b "nc -z -w2 origin $ORIGIN_PORT"

if in_net node-b "nc -z -w2 honeypot $HONEYPOT_PORT" 2>/dev/null; then
  echo "node-b reached honeypot:${HONEYPOT_PORT}"
  exit 1
fi

resp="$(in_net node-a "printf 'ping\n' | nc -w2 origin $ORIGIN_PORT" | tr -d '\r\n')"
if [ "$resp" != "pong" ]; then
  echo "node-a ping expected pong, got: $resp"
  exit 1
fi

echo "connectivity ok"

client_cid="$(compose ps -q client)"
if docker run --rm --network "container:${client_cid}" -v "$(pwd)/certs:/certs:ro" alpine:3.20 \
  sh -c "openssl s_client -connect node-a:${NODE_TLS_PORT} -CAfile /certs/server-ca.crt -verify_return_error -brief </dev/null" >/dev/null 2>&1; then
  echo "T1 expected TLS handshake without client certificate to fail"
  exit 1
fi
wait_log_match_unchanged origin 'peer .* ping' 5 \
  "T1 expected no new origin peer log lines within 5 seconds"

echo "T1 ok"

wait_client_tcp "$CLIENT_LOCAL_FIRST" || {
  echo "client gost did not open 127.0.0.1:${CLIENT_LOCAL_FIRST}"
  exit 1
}

client_cmd="$(compose exec -T client sh -c 'tr "\0" " " < /proc/1/cmdline')"
case "$client_cmd" in
  *origin*) echo "client forward mentions origin"; exit 1 ;;
  *"${ORIGIN_PORT}"*) echo "client forward mentions origin service port ${ORIGIN_PORT}"; exit 1 ;;
esac

before="$(compose logs --no-color origin 2>/dev/null | wc -l | tr -d ' ')"
resp="$(in_net client "printf 'ping\n' | nc -w5 127.0.0.1 $CLIENT_LOCAL_FIRST" | tr -d '\r\n')"
if [ "$resp" != "pong" ]; then
  echo "T2 expected pong, got: $resp"
  exit 1
fi
after="$(compose logs --no-color origin 2>/dev/null | wc -l | tr -d ' ')"
if [ "$after" -le "$before" ]; then
  echo "T2 expected new origin peer log line"
  exit 1
fi
if ! compose logs --no-color origin | tail -n 5 | grep -q 'peer .* ping'; then
  echo "T2 expected peer ping in origin logs"
  exit 1
fi

echo "T2 ok"

t3_cid="$(compose ps -q client)"
t3_name="proof-t3-relay-gost"
docker rm -f "$t3_name" 2>/dev/null || true
docker run -d --name "$t3_name" --network "container:${t3_cid}" \
  -v "$(pwd)/certs:/certs:ro" \
  -w /var/empty \
  gogost/gost:3.3.0 \
  /bin/sh -c \
  "exec gost -L \"tcp://127.0.0.1:${T3_RELAY_PORT}/honeypot:${HONEYPOT_PORT}\" \
    -F \"relay+tls://node-a:${NODE_TLS_PORT}?certFile=/certs/client.crt&keyFile=/certs/client.key&caFile=/certs/server-ca.crt&secure=true&serverName=node-a&nodelay=true\""

wait_client_tcp "$T3_RELAY_PORT" || {
  docker rm -f "$t3_name" 2>/dev/null || true
  echo "T3 relay gost did not open 127.0.0.1:${T3_RELAY_PORT}"
  exit 1
}

in_net client "printf 'probe\n' | nc -w3 127.0.0.1 $T3_RELAY_PORT" >/dev/null 2>&1 || true
docker rm -f "$t3_name" 2>/dev/null || true

wait_log_match_unchanged honeypot 'peer .* accepted' 5 \
  "T3 expected honeypot to receive no connections within 5 seconds"

echo "T3 ok"

wait_client_tcp "$CLIENT_LOCAL_SECOND" || {
  echo "client gost did not open 127.0.0.1:${CLIENT_LOCAL_SECOND}"
  exit 1
}

peer_count_before="$(compose logs --no-color origin 2>/dev/null | grep -c 'peer .* ping' || true)"

resp="$(in_net client "printf 'ping\n' | nc -w5 127.0.0.1 $CLIENT_LOCAL_FIRST" | tr -d '\r\n')"
if [ "$resp" != "pong" ]; then
  echo "dual-node ping on ${CLIENT_LOCAL_FIRST} expected pong, got: $resp"
  exit 1
fi
resp="$(in_net client "printf 'ping\n' | nc -w5 127.0.0.1 $CLIENT_LOCAL_SECOND" | tr -d '\r\n')"
if [ "$resp" != "pong" ]; then
  echo "dual-node ping on ${CLIENT_LOCAL_SECOND} expected pong, got: $resp"
  exit 1
fi

peer_count_after="$(compose logs --no-color origin 2>/dev/null | grep -c 'peer .* ping' || true)"
if [ "$peer_count_after" -ne "$((peer_count_before + 2))" ]; then
  echo "expected two new origin peer lines, before=$peer_count_before after=$peer_count_after"
  exit 1
fi

last_two="$(compose logs --no-color origin 2>/dev/null | grep 'peer .* ping' | tail -n 2)"
if [ "$(printf '%s\n' "$last_two" | wc -l | tr -d ' ')" -ne 2 ]; then
  echo "expected two peer ping lines in origin logs"
  exit 1
fi
ip1="$(printf '%s\n' "$last_two" | sed -n '1s/^peer \(.*\) ping$/\1/p')"
ip2="$(printf '%s\n' "$last_two" | sed -n '2s/^peer \(.*\) ping$/\1/p')"
if [ -z "$ip1" ] || [ -z "$ip2" ]; then
  echo "could not parse peer addresses from origin logs"
  exit 1
fi
if [ "$ip1" = "$ip2" ]; then
  echo "expected different origin peer addresses, both were $ip1"
  exit 1
fi

echo "dual-node ok"
