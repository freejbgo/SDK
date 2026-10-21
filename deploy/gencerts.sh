#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"
mkdir -p certs

openssl genrsa -out certs/proxy.key 2048 2>/dev/null

cat > certs/proxy.cnf <<'EOF'
[req]
distinguished_name = dn
prompt = no
[dn]
CN = shield-proxy-test
[v3_server]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = DNS:localhost
EOF

openssl req -new -x509 -key certs/proxy.key -out certs/proxy.crt -days 3650 \
  -config certs/proxy.cnf -extensions v3_server

rm -f certs/proxy.cnf

echo "wrote deploy/certs/proxy.crt and proxy.key (not for commit)"
