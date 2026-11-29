#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"
mkdir -p certs

openssl genrsa -out certs/proxy.key 2048 2>/dev/null

# DNS:localhost plus IP:127.0.0.1 so curl https://127.0.0.1 and browsers match.
# SHIELD_CERT_IPS is an optional comma-separated IPv4 list (install.sh sets the host address).
san="DNS:localhost,IP:127.0.0.1"
extra=$(printf '%s' "${SHIELD_CERT_IPS:-}" | tr -d '[:space:]')
while [ -n "$extra" ]; do
  ip="${extra%%,*}"
  case "$extra" in
    *,*) extra="${extra#*,}" ;;
    *) extra="" ;;
  esac
  if [ -z "$ip" ] || [ "$ip" = "127.0.0.1" ]; then
    continue
  fi
  case "$ip" in
    *[!0-9.]*)
      echo "gencerts: invalid SHIELD_CERT_IPS entry" >&2
      exit 1
      ;;
  esac
  san="${san},IP:${ip}"
done

cat > certs/proxy.cnf <<EOF
[req]
distinguished_name = dn
prompt = no
[dn]
CN = shield-proxy-test
[v3_server]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = ${san}
EOF

openssl req -new -x509 -key certs/proxy.key -out certs/proxy.crt -days 3650 \
  -config certs/proxy.cnf -extensions v3_server

rm -f certs/proxy.cnf

echo "wrote deploy/certs/proxy.crt and proxy.key (not for commit)"
