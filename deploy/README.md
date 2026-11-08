# 控制面 compose（§15 deploy 栈）

首次起栈（开发机 / 验收机）：

```sh
cd deploy
cp .env.example .env   # 编辑 POSTGRES_PASSWORD、OPERATOR_*（勿提交 .env）
./gencerts.sh          # 测试用 proxy 证书（已在 .gitignore）
docker compose --env-file .env up --build -d
./test.sh
```

`compose.yaml` 仅发布宿主 `443:443`；Postgres/Redis/control 不经宿主端口暴露。`test.sh` 会校验 `nginx.conf`（P18–P24）与 compose 镜像钉版本。

与证明网一起验收时，在仓库根执行：

```sh
./scripts/compose-smoke.sh
```

控制面 compose 跑通后，可用仓库根 [`scripts/acceptance-http.sh`](../scripts/acceptance-http.sh) 生成 A1/A7 等 HTTP 原始输出（见 [docs/acceptance-A1-A8.md](../docs/acceptance-A1-A8.md)）。§15 真网顺序：[acceptance-field-kit.sh](../scripts/acceptance-field-kit.sh)（P925）；第二版状态：`./scripts/v2-status.sh`（P930）· [v2-handoff.md](../docs/v2-handoff.md)。P907 配额验收：`ACCEPTANCE_P907_QUOTA=1`（实例 limits 须为 1）。

## 可选：回源拆盾机（P908）

本目录 **仅** 起控制面。若要把客户源站与接入节点隔离到单独「回源盾机」，见 [docs/deploy-origin-shield-topology.md](../docs/deploy-origin-shield-topology.md)；实验室示例 compose 为 [`proof/compose-origin-shield.example.yaml`](../proof/compose-origin-shield.example.yaml)（**不**替换默认 `proof/compose.yaml`）。
