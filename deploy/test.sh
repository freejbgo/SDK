#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

compose() {
  docker compose -f compose.yaml "$@"
}

if [ -z "${POSTGRES_PASSWORD:-}" ]; then
  export POSTGRES_PASSWORD='deployTestPass91'
fi
export OPERATOR_EMAIL="${OPERATOR_EMAIL:-op@example.com}"
export OPERATOR_PASSWORD="${OPERATOR_PASSWORD:-op-secret-91}"

if [ ! -f certs/proxy.crt ]; then
  ./gencerts.sh
fi

if ! grep -q 'client_max_body_size 1m;' nginx.conf; then
  echo "nginx.conf: expected client_max_body_size 1m"
  exit 1
fi

proxy_pass_count="$(grep -c '^[[:space:]]*proxy_pass http://127.0.0.1:8080;$' nginx.conf || true)"
if [ "$proxy_pass_count" -ne 2 ]; then
  echo "nginx.conf: expected two proxy_pass http://127.0.0.1:8080; lines, got ${proxy_pass_count}"
  exit 1
fi
if grep -q 'proxy_pass http://127.0.0.1:8080/' nginx.conf; then
  echo "nginx.conf: proxy_pass must not include a URI suffix"
  exit 1
fi

if ! grep -q 'listen 443 ssl;' nginx.conf; then
  echo "nginx.conf: expected listen 443 ssl"
  exit 1
fi
if grep -E 'listen[[:space:]]+\[::\]:443' nginx.conf; then
  echo "nginx.conf: must not listen on [::]:443"
  exit 1
fi
if grep -E 'listen[[:space:]]+80' nginx.conf; then
  echo "nginx.conf: must not listen on port 80"
  exit 1
fi
if grep -E 'listen[[:space:]]+0\.0\.0\.0:443' nginx.conf; then
  echo "nginx.conf: must not listen on 0.0.0.0:443"
  exit 1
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
