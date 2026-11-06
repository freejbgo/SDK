# Proof stack (Docker)

The `compose.yaml` stack exercises TLS-forwarding and network isolation between `client`, `node-a`, `node-b`, `origin`, and `honeypot`.

**Port numbers** are fixed inside the containers (client local listeners, node TLS ports, origin/honeypot service ports). If you change them in `compose.yaml`, update the same values in `test.sh` — the script defines `CLIENT_LOCAL_*`, `NODE_TLS_PORT`, `ORIGIN_PORT`, and `HONEYPOT_PORT` at the top for a single place to edit.

Run checks after `docker compose -f compose.yaml up --build -d`:

```bash
./test.sh
```
