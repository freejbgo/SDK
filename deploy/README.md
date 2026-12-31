# 控制面 Docker 栈

Postgres、Redis、control、nginx。**不包含** node-agent（节点装在单独机器上，向本控面注册）。

**完整流程**：[docs/operator-guide.md](../docs/operator-guide.md) · **陷阱速查**：[docs/install-upgrade-pitfalls.md](../docs/install-upgrade-pitfalls.md) · 状态：`../scripts/status.sh`

**已装主控升级源码**（不要只重跑 `install.sh`；**任意目录**执行，默认 `/opt/shield`，不必 `cd` 安装目录）：`curl -fsSL https://github.com/freejbgo/SDK/raw/main/scripts/upgrade-control-source.sh -o upgrade-control-source.sh && chmod +x upgrade-control-source.sh && sudo ./upgrade-control-source.sh`

## 启动

一条命令（仓库 Public，不用登录 Git）：`curl -fsSL https://github.com/freejbgo/SDK/raw/main/install.sh -o install.sh && chmod +x install.sh && ./install.sh`。系统范围和 CentOS 7.9 见 [operator-guide.md](../docs/operator-guide.md)。

手工启动，在仓库根目录：

```sh
cp deploy/.env.example deploy/.env # 填写 POSTGRES_PASSWORD、OPERATOR_*；勿提交
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
(cd deploy && ./test.sh)
```

在本目录亦可：

```sh
cp .env.example .env
./gencerts.sh
docker compose --env-file .env up --build -d
./test.sh
```

## 约定

- Postgres / Redis 数据在 compose **命名卷** `shield-pg-data`、`shield-redis-data`（`docker compose down` 不加 `-v` 时保留；**`-v` 会删卷**）。
- 映射宿主 **80**（HTTP，CDN 回源）与 **443**（HTTPS + 试用证书）。服务 `restart: unless-stopped`，宿主机重启后会拉起。
- `test.sh` 校验 nginx 配置与镜像版本（无 `:latest`）。
- 证书由 `gencerts.sh` 生成，勿手工改 `deploy/certs/` 后长期混用旧 CA。

## 验收

| 用途 | 命令 |
| --- | --- |
| 双栈冒烟 | `../scripts/compose-smoke.sh`（需 proof 栈同时运行） |
| HTTP 留档 | [acceptance-field-runbook.md](../docs/acceptance-field-runbook.md) |
| 真网顺序 | `../scripts/acceptance-field-kit.sh --print-only` |

可选回源拓扑：[deploy-origin-shield-topology.md](../docs/deploy-origin-shield-topology.md)
