#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

compose() {
  docker compose -f compose.yaml "$@"
}

for svc in origin honeypot node-a node-b client; do
  if ! compose ps --status running --format '{{.Name}}' | grep -qx "proof-${svc}-1"; then
    if ! compose ps --status running --format '{{.Name}}' | grep -q "${svc}"; then
      echo "service ${svc} is not running; start with: docker compose -f compose.yaml up --build -d"
      exit 1
    fi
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
