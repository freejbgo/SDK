#!/usr/bin/env sh
# Post-deploy smoke for deploy/compose.yaml (§15 / step6 optional). Requires stack running.
# See docs/acceptance-A1-A8.md for manual A1–A8 curls; this script checks healthz, console, nginx invariants, closed host ports.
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

if [ ! -f ../console/dist/index.html ]; then
  (cd ../console && npm ci && npm run build)
fi

if [ ! -f sdk/shield-sdk.zip ]; then
  (cd .. && ./scripts/pack-sdk.sh)
fi
if ! grep -q '/usr/share/shield/sdk' compose.yaml; then
  echo "compose.yaml: expected control SDK volume mount"
  exit 1
fi

for locale in zh-Hans.json zh-Hant.json en.json; do
  if [ ! -f "../console/src/locales/${locale}" ]; then
    echo "missing console/src/locales/${locale}"
    exit 1
  fi
done
if [ ! -d ../console/node_modules ]; then
  (cd ../console && npm ci)
fi
(cd ../console && node check-locales.mjs)
(cd ../console && node check-control-install-url.mjs)
(cd ../console && node check-node-install-command.mjs)

if ! grep -q '/usr/share/shield/console' nginx.conf; then
  echo "nginx.conf: expected console static root mount path"
  exit 1
fi
if ! grep -q 'index index.html;' nginx.conf; then
  echo "nginx.conf: expected index index.html for console / (avoid 403 directory index)"
  exit 1
fi
if ! grep -q 'client_max_body_size 1m;' nginx.conf; then
  echo "nginx.conf: expected client_max_body_size 1m"
  exit 1
fi
if ! grep -q 'include /etc/nginx/mime.types;' nginx.conf; then
  echo "nginx.conf: expected include /etc/nginx/mime.types (console .js modules)"
  exit 1
fi

if grep -q 'proxy_add_x_forwarded_for' nginx.conf; then
  echo "nginx.conf: must not use proxy_add_x_forwarded_for (P18: use \$remote_addr only)"
  exit 1
fi
# shellcheck disable=SC2016 # nginx.conf must contain this literal, not expand $remote_addr
if ! grep -q 'proxy_set_header X-Forwarded-For $remote_addr;' nginx.conf; then
  echo "nginx.conf: expected proxy_set_header X-Forwarded-For \$remote_addr;"
  exit 1
fi

proxy_pass_count="$(grep -c '^[[:space:]]*proxy_pass http://127.0.0.1:8080;$' nginx.conf || true)"
if [ "$proxy_pass_count" -ne 4 ]; then
  echo "nginx.conf: expected four proxy_pass http://127.0.0.1:8080; lines, got ${proxy_pass_count}"
  exit 1
fi
if bad_proxy_pass="$(grep 'proxy_pass http://127.0.0.1:8080/' nginx.conf | grep -v '/v1/branding/favicon;' || true)" && [ -n "$bad_proxy_pass" ]; then
  echo "nginx.conf: proxy_pass must not include a URI suffix (except /v1/branding/favicon)"
  printf '%s\n' "$bad_proxy_pass"
  exit 1
fi
if ! grep -q 'location = /favicon.ico' nginx.conf; then
  echo "nginx.conf: expected location = /favicon.ico"
  exit 1
fi

if grep -E 'image:[[:space:]]*[^[:space:]]+:latest' compose.yaml 2>/dev/null; then
  echo "compose.yaml: must not use :latest image tags"
  exit 1
fi
for img in 'postgres:16' 'redis:7' 'nginx:1.27'; do
  if ! grep -qF "image: ${img}" compose.yaml; then
    echo "compose.yaml: expected image: ${img}"
    exit 1
  fi
done
if ! grep -qF '"80:80"' compose.yaml; then
  echo "compose.yaml: expected host publish 80:80"
  exit 1
fi
if ! grep -qF '"443:443"' compose.yaml; then
  echo "compose.yaml: expected host publish 443:443"
  exit 1
fi

if ! grep -q 'listen 80;' nginx.conf; then
  echo "nginx.conf: expected listen 80"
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
if grep -E 'listen[[:space:]]+\[::\]:80' nginx.conf; then
  echo "nginx.conf: must not listen on [::]:80"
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

body="$(curl -fsS "http://127.0.0.1/healthz")"
if [ "$body" != "ok" ]; then
  echo "host http /healthz expected ok, got: $body"
  exit 1
fi

body="$(curl -fsS --cacert certs/proxy.crt "https://127.0.0.1/healthz")"
if [ "$body" != "ok" ]; then
  echo "host https /healthz expected ok, got: $body"
  exit 1
fi

for path in / /login; do
  code="$(curl -sS -o /tmp/shield-console-page.html -w '%{http_code}' --cacert certs/proxy.crt "https://127.0.0.1${path}")"
  if [ "$code" != "200" ]; then
    echo "GET ${path} expected 200, got ${code}"
    exit 1
  fi
  if ! grep -q 'shield-console-login' /tmp/shield-console-page.html; then
    echo "GET ${path} expected console login shell"
    exit 1
  fi
done

login_fail_code="$(curl -sS -o /dev/null -w '%{http_code}' --cacert certs/proxy.crt \
  -X POST "https://127.0.0.1/v1/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"email":"nobody@example.com","password":"wrong"}')"
if [ "$login_fail_code" != "401" ]; then
  echo "login failure expected 401, got ${login_fail_code}"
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

if ! bash -c "echo > /dev/tcp/127.0.0.1/80" 2>/dev/null; then
  echo "host port 80 should be open for CDN origin"
  exit 1
fi

for port in 8080 5432 6379; do
  if bash -c "echo > /dev/tcp/127.0.0.1/${port}" 2>/dev/null; then
    echo "host port ${port} should be closed on the host"
    exit 1
  fi
done

echo "deploy healthz ok"
