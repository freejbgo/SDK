#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"
mkdir -p certs

# Prints why an address cannot go in the certificate. No output means it can.
# Returns 1 when the address is a usable IPv4 so callers can use `|| true`.
bad_ipv4_reason() {
  ip=$1
  case "$ip" in
    *[!0-9.]*)
      printf '%s' "含有数字和点以外的字符"
      return 0
      ;;
  esac
  rest=$ip
  n=0
  while [ -n "$rest" ]; do
    case "$rest" in
      *.*) o=${rest%%.*}; rest=${rest#*.} ;;
      *) o=$rest; rest= ;;
    esac
    n=$((n + 1))
    if [ -z "$o" ]; then
      printf '%s' "第 ${n} 段是空的"
      return 0
    fi
    case "$o" in
      *[!0-9]*)
        printf '%s' "第 ${n} 段「${o}」不是数字"
        return 0
        ;;
    esac
    case "$o" in
      0*)
        if [ "$o" != 0 ]; then
          printf '%s' "第 ${n} 段是 ${o}，不能有前导 0"
          return 0
        fi
        ;;
    esac
    if [ "${#o}" -gt 3 ] || [ "$o" -gt 255 ]; then
      printf '%s' "第 ${n} 段是 ${o}，超过 255"
      return 0
    fi
  done
  if [ "$n" -ne 4 ]; then
    printf '%s' "有 ${n} 段，IPv4 须是四段"
    return 0
  fi
  return 1
}

# DNS:localhost plus IP:127.0.0.1 so curl https://127.0.0.1 and browsers match.
# SHIELD_CERT_IPS is an optional comma-separated IPv4 list (install.sh sets the host address).
san="DNS:localhost,IP:127.0.0.1"
extra=$(printf '%s' "${SHIELD_CERT_IPS:-}" | tr -d '[:space:]')
bad=0
while [ -n "$extra" ]; do
  ip="${extra%%,*}"
  case "$extra" in
    *,*) extra="${extra#*,}" ;;
    *) extra="" ;;
  esac
  if [ -z "$ip" ] || [ "$ip" = "127.0.0.1" ]; then
    continue
  fi
  reason=$(bad_ipv4_reason "$ip" || true)
  if [ -n "$reason" ]; then
    echo "gencerts: SHIELD_CERT_IPS 里的「${ip}」不能写入试用证书：${reason}。" >&2
    bad=1
    continue
  fi
  san="${san},IP:${ip}"
done
if [ "$bad" -ne 0 ]; then
  exit 1
fi

openssl genrsa -out certs/proxy.key 2048 2>/dev/null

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
