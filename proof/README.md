# 证明网 compose（实验室）

TLS 转发与三网隔离冒烟栈（`client` / `node-a` / `node-b` / `origin` / `honeypot`）。绿场步骤见 [docs/operator-guide.md](../docs/operator-guide.md)。

```sh
docker compose -f proof/compose.yaml up --build -d
(cd proof && ./test.sh)
```

与控面一并验收（两栈均已运行）：

```sh
./scripts/compose-smoke.sh
```

**端口**：`compose.yaml` 内端口与 `test.sh` 顶部常量、`client.template.yaml` / `node.template.yaml` 须一致（见文件头注释）。

**P908**：可选 [compose-origin-shield.example.yaml](compose-origin-shield.example.yaml)（非默认 CI）。
