# 控制面 compose

本目录为 **控制面** Docker 栈（Postgres、Redis、control、nginx）。**不包含** 生产环境 node-agent；节点在独立主机安装并注册到本控面。

绿场完整步骤见 [docs/operator-guide.md](../docs/operator-guide.md)。

## 从仓库根启动（推荐）

```sh
cp deploy/.env.example deploy/.env   # 编辑 POSTGRES_PASSWORD、OPERATOR_*；勿提交
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
(cd deploy && ./test.sh)
```

## 在本目录启动

```sh
cp .env.example .env
./gencerts.sh
docker compose --env-file .env up --build -d
./test.sh
```

- 仅发布宿主 **443:443**；`test.sh` 校验 nginx（P18–P24）与镜像钉版本。

## 验收脚本

| 脚本 | 说明 |
| --- | --- |
| `../scripts/acceptance-http.sh` | A1/A7 HTTP 留档 |
| `../scripts/acceptance-field-kit.sh` | §15 顺序 |
| `../scripts/compose-smoke.sh` | 要求 deploy + proof 均已 `up` |

P907/P948：`./scripts/acceptance-field-kit.sh --http-p907` 或 `--http-p948`（limits=1；见 acceptance-field-kit.md）。

## 可选：回源盾机（P908）

[deploy-origin-shield-topology.md](../docs/deploy-origin-shield-topology.md) · [compose-origin-shield.example.yaml](../proof/compose-origin-shield.example.yaml)
