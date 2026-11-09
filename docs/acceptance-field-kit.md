# §15 真网留档套件（P925）

运维 **一页怎么跑**：[acceptance-field-runbook.md](acceptance-field-runbook.md)。

把 A1–A8 的 **推荐阅读顺序** 与仓库脚本收敛到一处。主记录表仍为 [acceptance-A1-A8.md](acceptance-A1-A8.md)；第二版 P900+ 见 [acceptance-v2-checklist.md](acceptance-v2-checklist.md)，**勿混表**。

## 一键打印顺序

```sh
./scripts/acceptance-field-kit.sh --print-only
```

## 环境就绪后（有 Docker）

```sh
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
docker compose -f proof/compose.yaml up --build -d
./scripts/acceptance-field-kit.sh --compose-smoke
```

## HTTP 留档（A1 / A7 / 可选 P907）

```sh
export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
export SHIELD_CA='deploy/certs/proxy.crt'
./scripts/acceptance-field-kit.sh --http
# 或合并：
./scripts/acceptance-field-kit.sh --compose-smoke --http
```

P907 / P948（实例 `device_limit=1` 或 `concurrency_limit=1`）：

```sh
./scripts/acceptance-field-kit.sh --http-p907    # 连续两次 session
./scripts/acceptance-field-kit.sh --http-p948    # P948 并发 burst（P951）
./scripts/acceptance-field-kit.sh --all-local-p948   # 冒烟 + P948（P953，需密钥）
```

亦可手动 `export ACCEPTANCE_P907_QUOTA=1`（可加 `ACCEPTANCE_P907_CONCURRENT=1`）后 `--http`。

## A3 检索

```sh
export ORIGIN_HOST='origin-9f3c.example'
./scripts/acceptance-field-kit.sh --a3 path/to/bootstrap.json path/to/logs/
```

## 分项手册

| 项 | 手册 |
| --- | --- |
| A1 | [acceptance-playbook-A1.md](acceptance-playbook-A1.md) |
| A2 | [acceptance-playbook-A2.md](acceptance-playbook-A2.md) |
| A3 | [acceptance-playbook-A3.md](acceptance-playbook-A3.md) |
| A4 / A5 | [acceptance-playbook-A4-A5.md](acceptance-playbook-A4-A5.md) |
| A6 | [acceptance-playbook-A6.md](acceptance-playbook-A6.md) |
| A7 / A8 | [acceptance-playbook-A7-A8.md](acceptance-playbook-A7-A8.md) |

## 无 Docker

```sh
./scripts/no-docker-gate.sh
```

不替代 §15 真网；仅开发机深挖（见 A1-A8 表头）。

## 产品边界

绿场部署：[operator-guide.md](operator-guide.md)。CDN/DNS/OSS 不做；产品向 **P954+**。

```sh
./scripts/acceptance-field-kit.sh --deveco-tree   # 鸿蒙 DevEco 目录结构检查
```
