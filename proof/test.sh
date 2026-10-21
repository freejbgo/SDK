#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

compose() {
  docker compose -f compose.yaml "$@"
}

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
