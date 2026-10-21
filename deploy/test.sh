#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

compose() {
  docker compose -f compose.yaml "$@"
}

if [ -z "${POSTGRES_PASSWORD:-}" ]; then
  export POSTGRES_PASSWORD='deployTestPass91'
fi

if [ ! -f certs/proxy.crt ]; then
  ./gencerts.sh
fi

running="$(compose ps --status running --format '{{.Service}}')"
for svc in postgres redis proxy control; do
  if ! printf '%s\n' "$running" | grep -qx "$svc"; then
    echo "service ${svc} is not running; start with: docker compose -f deploy/compose.yaml up --build -d"
    exit 1
  fi
done

body="$(curl -fsS --cacert certs/proxy.crt "https://127.0.0.1/healthz")"
if [ "$body" != "ok" ]; then
  echo "host /healthz expected ok, got: $body"
  exit 1
fi

proxy_cid="$(compose ps -q proxy)"
body="$(docker run --rm --network "container:${proxy_cid}" \
  -v "$(pwd)/certs:/certs:ro" \
  curlimages/curl:8.10.1 \
  -fsS --cacert /certs/proxy.crt "https://127.0.0.1/healthz")"
if [ "$body" != "ok" ]; then
  echo "proxy network /healthz expected ok, got: $body"
  exit 1
fi

for port in 80 8080 5432 6379; do
  if bash -c "echo > /dev/tcp/127.0.0.1/${port}" 2>/dev/null; then
    echo "host port ${port} should be closed on the host"
    exit 1
  fi
done

echo "deploy healthz ok"
