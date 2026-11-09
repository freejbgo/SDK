# 证明网（实验室 compose）

模拟 client / 双 node / origin / honeypot，验证 TLS 转发与三网隔离。**非生产拓扑**。

**与控面一起部署**：[docs/operator-guide.md](../docs/operator-guide.md)

```sh
docker compose -f proof/compose.yaml up --build -d
(cd proof && ./test.sh)
```

deploy 与 proof **均已 up** 时：

```sh
./scripts/compose-smoke.sh
```

## 维护约定

- 端口与 `test.sh` 顶部常量、`*.template.yaml` 保持一致（见 `compose.yaml` 注释）。
- 镜像钉版本（如 `gogost/gost:3.3.0`），禁止 `:latest`。

可选 P908 示例：[compose-origin-shield.example.yaml](compose-origin-shield.example.yaml)（默认 CI 不跑）。
