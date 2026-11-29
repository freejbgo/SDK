# 运维与验收指南

本文是 **绿场首次部署** 的唯一运维入口：控制面 compose、证明网、HTTP 留档、真网 A1–A8 顺序。技术规格见 [施工报告.md](施工报告.md)（审计/研发用，不必通读）。

## 能力边界

| 包含 | 不包含 |
| --- | --- |
| TCP 本机 `127.0.0.1`、双栈、金盾 `clinkdll` | CDN、智能 DNS、对象存储 |
| 控面 + 自管 node-agent + 会话配额 | 未在施工报告增订前的云产品功能 |
| §15 真网验收 + 开发机脚本留档 | 历史环境迁移、旧版二次开发交接 |

新增产品能力：**先改施工报告 §1/§18，再写代码**。

## 状态

```sh
./scripts/status.sh
```

## 部署步骤

### 一条命令

在仓库根目录：

```sh
sudo bash install.sh
```

脚本会安装 Docker（若还没有）、生成 `deploy/.env`（随机口令，已存在则不覆盖）、签发试用证书、构建控制台，并 `docker compose up --build -d`。成功后打印面板地址和运营账号。宿主机重启后控制面会拉起（`restart: unless-stopped`）。

新机器（需能克隆本私有仓库）：

```sh
git clone git@github.com:freejbgo/SDK.git /opt/shield && sudo bash /opt/shield/install.sh
```

实验室证明网：`sudo bash install.sh --with-proof`。节点不在这台机器上安装，见下文第 3 步。

试用证书只适合先打开面板。节点和玩家要校验正式证书时，替换 `deploy/certs/proxy.crt` 与 `proxy.key` 后再执行一次 `sudo bash install.sh`。

### 1. 控制面（手工，与上面等价）

```sh
cp deploy/.env.example deploy/.env
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
(cd deploy && ./test.sh)
```

- 栈内：**Postgres + Redis + control + nginx**（无 node-agent）。
- 对外仅 **443**；DB 不映射到宿主机。  
  详见 [deploy/README.md](../deploy/README.md)。

### 2. 证明网（实验室）

```sh
docker compose -f proof/compose.yaml up --build -d
(cd proof && ./test.sh)
```

两栈运行后：`./scripts/compose-smoke.sh` · [proof/README.md](../proof/README.md)

### 3. node-agent（生产节点）

在 **独立主机** 安装 node-agent，在控制台登记并信任。  
真网 **A4/A5** 建议 **≥2 台** 节点；单台可先跑通 A1/A2。

### 4. HTTP 留档（可选）

```sh
export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
export SHIELD_CA='deploy/certs/proxy.crt'
./scripts/acceptance-field-kit.sh --http
```

配额 / 并发：`--http-p907`、`--http-p948` 或  
`./scripts/acceptance-field-kit.sh --all-local-p948`（需 limits=1）。  
说明：[acceptance-field-runbook.md](acceptance-field-runbook.md)。

### 5. §15 真网

```sh
./scripts/acceptance-field-kit.sh --print-only
```

按序打开 [acceptance-index.md](acceptance-index.md) 中 A1–A8 手册。留档目录：`docs/acceptance-records/`（勿提交密钥）。

## 集成速查

| SDK | 说明 |
| --- | --- |
| `Shield_*` | Windows/Android/iOS demo：`demo/windows` 等 |
| 金盾 clink | [sdk-core-v2-clink.md](sdk-core-v2-clink.md) |
| 鸿蒙 | [demo/harmonyos/clink_entry](../demo/harmonyos/clink_entry/README.md) |
| 矩阵 | [platform-integration.md](platform-integration.md) |

游戏 **只连本机**；密钥与源站不进客户端 UI。

## 研发（非运维必跑）

[DEV-GATES.md](DEV-GATES.md) · [release-checklist.md](release-checklist.md)
