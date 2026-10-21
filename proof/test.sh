#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

compose() {
  docker compose -f compose.yaml "$@"
}

if [ ! -f certs/server.crt ]; then
  ./gencerts.sh
fi

running="$(compose ps --status running --format '{{.Service}}')"
for svc in origin honeypot node-a node-b client; do
  if ! printf '%s\n' "$running" | grep -qx "$svc"; then
    echo "service ${svc} is not running; start with: docker compose -f compose.yaml up --build -d"
    exit 1
  fi
done

if ! compose exec -T client sh -c 'nc -z -w2 origin 7000' 2>/dev/null; then
  :
else
  echo "client reached origin:7000"
  exit 1
fi

if ! compose exec -T client sh -c 'nc -z -w2 honeypot 7001' 2>/dev/null; then
  :
else
  echo "client reached honeypot:7001"
  exit 1
fi

compose exec -T node-a sh -c 'nc -z -w2 origin 7000'
compose exec -T node-a sh -c 'nc -z -w2 honeypot 7001'

compose exec -T node-b sh -c 'nc -z -w2 origin 7000'

if compose exec -T node-b sh -c 'nc -z -w2 honeypot 7001' 2>/dev/null; then
  echo "node-b reached honeypot:7001"
  exit 1
fi

resp="$(compose exec -T node-a sh -c "printf 'ping\n' | nc -w2 origin 7000" | tr -d '\r\n')"
if [ "$resp" != "pong" ]; then
  echo "node-a ping expected pong, got: $resp"
  exit 1
fi

echo "connectivity ok"

client_cmd="$(compose exec -T client sh -c 'tr "\0" " " < /proc/1/cmdline')"
case "$client_cmd" in
  *origin*) echo "client forward mentions origin"; exit 1 ;;
  *7000*) echo "client forward mentions port 7000"; exit 1 ;;
esac

before="$(compose logs --no-color origin 2>/dev/null | wc -l | tr -d ' ')"
resp="$(compose exec -T client sh -c "printf 'ping\n' | nc -w5 127.0.0.1 10000" | tr -d '\r\n')"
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
