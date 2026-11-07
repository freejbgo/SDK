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

控制面 compose 跑通后，可用仓库根 [`scripts/acceptance-http.sh`](../scripts/acceptance-http.sh) 生成 A1/A7 等 HTTP 原始输出（见 [docs/acceptance-A1-A8.md](../docs/acceptance-A1-A8.md)）。
