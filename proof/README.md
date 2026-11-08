# Proof stack (Docker)

The `compose.yaml` stack exercises TLS-forwarding and network isolation between `client`, `node-a`, `node-b`, `origin`, and `honeypot`.

**Port numbers** are fixed inside the containers (client local listeners, node TLS ports, origin/honeypot service ports). If you change them in `compose.yaml`, update the same values in `test.sh` — the script defines `CLIENT_LOCAL_*`, `NODE_TLS_PORT`, `ORIGIN_PORT`, and `HONEYPOT_PORT` at the top for a single place to edit.

Also keep **`client.template.yaml`**, **`node.template.yaml`**, and **`services.sample.json`** aligned with those compose ports (gost snapshot / API list fixtures; see header comments on the YAML files and `docs/施工报告.md`).

Run checks after `docker compose -f compose.yaml up --build -d`:

```bash
./test.sh
```

§15 与控制面栈一起验收：仓库根 `./scripts/compose-smoke.sh`（见 `docs/acceptance-A1-A8.md`）。第二版索引：`./scripts/v2-status.sh` · [docs/v2-handoff.md](../docs/v2-handoff.md)。

**P908 可选**两跳回源实验室：`compose-origin-shield.example.yaml`（与默认 `compose.yaml` 叠加，**不**被 `test.sh` / CI 使用）。见 [docs/deploy-origin-shield-topology.md](../docs/deploy-origin-shield-topology.md)。
