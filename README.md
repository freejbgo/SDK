# SDK 接入系统

玩家侧 TCP 隧道：游戏只连 **`127.0.0.1`**，接入节点用 GOST TLS 回源。规格见 [docs/施工报告.md](docs/施工报告.md)；文档地图见 [docs/README.md](docs/README.md)。

## 运维（绿场首次部署）

**入口**：[docs/operator-guide.md](docs/operator-guide.md)

```sh
./scripts/v2-status.sh
cp deploy/.env.example deploy/.env
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
docker compose -f proof/compose.yaml up --build -d
./scripts/compose-smoke.sh
```

§15 真网留档：`./scripts/acceptance-field-kit.sh` · [acceptance-index.md](docs/acceptance-index.md)

## 开发

[docs/DEV-GATES.md](docs/DEV-GATES.md) · `./scripts/ci.sh` · `./proof/step6.sh`

GitHub **CI**（每 PR/main）：`proof/step6.sh` + `shellcheck.sh`。**Race**（`go test -race`）见 [ci-and-race.md](docs/ci-and-race.md)。

## 集成

| 路径 | 文档 |
| --- | --- |
| 金盾 clink | [sdk-core-v2-clink.md](docs/sdk-core-v2-clink.md) |
| 全平台 | [platform-integration.md](docs/platform-integration.md) |
| P9xx 回归 | [acceptance-v2-checklist.md](docs/acceptance-v2-checklist.md) |

**不做**：CDN / DNS / 对象存储（见 operator-guide）。
