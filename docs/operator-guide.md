# 运维与验收指南（绿场部署）

本仓库按 **当前 main** 交付使用：此前无生产迁移包袱，按本文 **首次部署** 即可。技术规格仍以 [施工报告.md](施工报告.md) 为准；本文为 **运维/集成/验收** 入口。

## 做什么、不做什么

| 做 | 不做（须先增订施工报告 §1 / §18 **P954+**） |
| --- | --- |
| TCP 本机接入 `127.0.0.1`、双栈、金盾兼容 `clinkdll` | CDN、智能 DNS、对象存储 |
| 控面 + 节点 agent + 证明网实验室 compose | 速盾式全家桶控制台菜单 |
| §15 A1–A8 与可选 §18 开发机回归 | 在未增订 P 行前写云产品代码 |

## 一键状态

```sh
./scripts/v2-status.sh
```

## 绿场部署（首次）

### 1. 控制面（仓库根执行）

```sh
cp deploy/.env.example deploy/.env    # 编辑 POSTGRES_PASSWORD、OPERATOR_*；勿提交 .env
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
(cd deploy && ./test.sh)
```

- 栈内仅 **控制面 + Postgres + Redis + nginx**；**不含** 生产 `node-agent`（节点在单独主机安装，见 [deploy/README.md](../deploy/README.md)）。
- 宿主机只发布 **443**；数据库不暴露到宿主。

### 2. 证明网（实验室 / §15 前冒烟）

```sh
docker compose -f proof/compose.yaml up --build -d
(cd proof && ./test.sh)
```

两栈均 `up` 后：

```sh
./scripts/compose-smoke.sh
```

### 3. HTTP 留档（控面 443 已通）

```sh
export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
export SHIELD_CA='deploy/certs/proxy.crt'
./scripts/acceptance-http.sh
```

P907 配额（控制台 limits=1）：`./scripts/acceptance-field-kit.sh --http-p907`  
P948 并发 burst：`./scripts/acceptance-field-kit.sh --http-p948`（细节见 [acceptance-field-kit.md](acceptance-field-kit.md)）。

### 4. §15 真网（双节点 + 源站）

```sh
./scripts/acceptance-field-kit.sh --print-only
# 就绪后可选：
./scripts/acceptance-field-kit.sh --compose-smoke --http
# P907/P948（需实例密钥 + limits=1）：
# ./scripts/acceptance-field-kit.sh --all-local-p948
```

现场一页流程：[acceptance-field-runbook.md](acceptance-field-runbook.md)。分项索引：[acceptance-index.md](acceptance-index.md)。原始输出：`docs/acceptance-records/`（勿提交密钥）。

## 已交付能力（main）

| 范围 | 文档 |
| --- | --- |
| 金盾 C ABI / clink | [sdk-core-v2-clink.md](sdk-core-v2-clink.md) |
| 平台（含鸿蒙 DevEco） | [platform-integration.md](platform-integration.md) |
| P9xx 开发机回归 | [acceptance-v2-checklist.md](acceptance-v2-checklist.md) |
| 可选回源盾机拓扑 | [deploy-origin-shield-topology.md](deploy-origin-shield-topology.md) |

开发者门禁（非运维必跑）：[DEV-GATES.md](DEV-GATES.md)。文档地图：[README.md](README.md)。CI / race：[ci-and-race.md](ci-and-race.md)。

## 集成路径

- **v1**：`Shield_Init(instance, key)` — 各端 demo 见 `demo/windows`、`demo/android`、`demo/ios`。
- **v2 金盾**：`clinkStart` / `ClinkInit` + 链接期 `InstanceID`、`SessionURL`。
- **鸿蒙**：[clink_entry](../demo/harmonyos/clink_entry/README.md) + [INTEGRATION.md](../demo/harmonyos/clink_entry/INTEGRATION.md)。

游戏进程 **只连 `127.0.0.1`**；密钥与源站不出现在客户端 UI。

## 新增产品能力

先增订施工报告 **P954+**（§1 差异表 + §18 P 行），再写代码；一行一 PR。
