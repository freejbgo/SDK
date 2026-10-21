#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"
mkdir -p certs

openssl genrsa -out certs/ca.key 4096 2>/dev/null

cat > certs/ca.cnf <<'EOF'
[req]
distinguished_name = dn
prompt = no
[dn]
CN = proof-ca
[v3_ca]
basicConstraints = critical, CA:TRUE
keyUsage = critical, keyCertSign, cRLSign
EOF

openssl req -x509 -new -nodes -key certs/ca.key -sha256 -days 3650 \
  -out certs/ca.crt -config certs/ca.cnf -extensions v3_ca

cp certs/ca.crt certs/server-ca.crt
cp certs/ca.crt certs/client-ca.crt

openssl genrsa -out certs/server.key 2048 2>/dev/null
cat > certs/server.cnf <<'EOF'
[req]
distinguished_name = dn
prompt = no
[dn]
CN = node-a
[v3_server]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = DNS:node-a
EOF

openssl req -new -key certs/server.key -out certs/server.csr -config certs/server.cnf
openssl x509 -req -in certs/server.csr -CA certs/ca.crt -CAkey certs/ca.key \
  -CAcreateserial -out certs/server.crt -days 3650 -sha256 \
  -extfile certs/server.cnf -extensions v3_server

openssl genrsa -out certs/server-b.key 2048 2>/dev/null
cat > certs/server-b.cnf <<'EOF'
[req]
distinguished_name = dn
prompt = no
[dn]
CN = node-b
[v3_server]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = DNS:node-b
EOF

openssl req -new -key certs/server-b.key -out certs/server-b.csr -config certs/server-b.cnf
openssl x509 -req -in certs/server-b.csr -CA certs/ca.crt -CAkey certs/ca.key \
  -CAcreateserial -out certs/server-b.crt -days 3650 -sha256 \
  -extfile certs/server-b.cnf -extensions v3_server

openssl genrsa -out certs/client.key 2048 2>/dev/null
cat > certs/client.cnf <<'EOF'
[req]
distinguished_name = dn
prompt = no
[dn]
CN = proof-client
[v3_client]
basicConstraints = CA:FALSE
keyUsage = digitalSignature
extendedKeyUsage = clientAuth
EOF

openssl req -new -key certs/client.key -out certs/client.csr -config certs/client.cnf
openssl x509 -req -in certs/client.csr -CA certs/ca.crt -CAkey certs/ca.key \
  -CAcreateserial -out certs/client.crt -days 3650 -sha256 \
  -extfile certs/client.cnf -extensions v3_client

rm -f certs/*.csr certs/*.cnf certs/ca.srl

echo "wrote certs under $(pwd)/certs"
