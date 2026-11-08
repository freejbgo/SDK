# 第 15 节验收记录（A1–A8）

施工报告 **P1–P842 已合入** 后，在两台节点和一台控制面上按 [施工报告.md §15](施工报告.md#15-验收) 逐项留 **原始输出**（命令、HTTP 响应、日志片段、截图路径）。本节不是新的功能 PR，只用于运维验收归档。总索引：[acceptance-index.md](acceptance-index.md)。真网顺序（P925）：[acceptance-field-kit.md](acceptance-field-kit.md)。

## 开发机深挖（阶段 C，无 compose 亦可）

在起 `deploy` / `proof` compose 做 A1–A8 之前，可在仓库根跑通（与 P842 一致，不替代 §15）：

| 步骤 | 命令 | 说明 |
| --- | --- | --- |
| 常规门禁 | `./scripts/ci.sh` | `go.work`、`-count=2 -short`、`vet`、`staticcheck`、`govulncheck` |
| 阶段 C | `./scripts/phase-c.sh` | 含 `ci.sh` + `staticcheck -checks=all`（须零输出） |
| 含 race | `./scripts/phase-c-race.sh` | 上者 + `go test -race -p 1`（较慢，约 15–20 分钟；退出码可靠） |
| CI 手动 race | GitHub Actions **Phase C race**（`workflow_dispatch`） | 与上者相同，不挂在每次 PR |
| P842 非容器 | `./proof/step6.sh` | 含 `ci.sh`、`devhttp`、`shielddll`、console（施工报告 P842 行）；P900 合并后 step6 另增 `clinkdll` 冒烟，**不改变** §15 表 A1–A8 对第一版 `Shield_*` 的判定 |
| **无 Docker 一键** | `./scripts/no-docker-gate.sh` | `phase-c.sh` + `step6.sh`（不依赖 compose） |

更重随机：`./scripts/test-stress.sh`（默认 `-count=5`）。

**无 Docker**：无法跑 `compose-smoke` / `proof|deploy test.sh`；§15 现场项见 [acceptance-playbook-A4-A5.md](acceptance-playbook-A4-A5.md)。有控制面 HTTPS 后仍可用 `acceptance-http.sh` / `acceptance-a4-sample.sh`（不必是 compose）。

## 环境前提

- `deploy/compose.yaml` 已按运营变量起好；两台 node-agent 已登记、信任、心跳正常。
- 测试实例与规则已创建；源站使用专用主机名 **`origin-9f3c.example`**（及对应 IP），便于 A3 检索。
- SDK：`SessionURL` 指向控制面 HTTPS；Windows 用 [demo/windows/README.md](../demo/windows/README.md) 编 `shield.dll`。

### Compose（§15 与 step6 可选）

控制面栈（§15 多数项依赖此环境）：

```sh
cp deploy/.env.example deploy/.env   # 编辑密码后勿提交
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
./deploy/test.sh
```

也可不用 `.env`，改用手动 `export POSTGRES_PASSWORD` / `OPERATOR_*`（见 [deploy/README.md](../deploy/README.md)）。

`deploy/test.sh` 在 compose 已起时会额外核对：`compose.yaml`（禁止 `:latest`、固定 `postgres:16` / `redis:7` / `nginx:1.27`、仅发布 `443:443`）、`nginx.conf`（P18–P24：无 `proxy_add_x_forwarded_for`、两处无 URI 的 `proxy_pass`、`client_max_body_size 1m`、仅 `listen 443 ssl`）、宿主机 `/healthz` 与 console 壳、登录 401、以及 80/8080/5432/6379 在宿主机关闭。

第 1 步证明网（step6 可选）：

```sh
docker compose -f proof/compose.yaml up --build -d
./proof/test.sh
```

`proof/test.sh` 在 stack 已起时会核对：compose 固定端口与 `gogost/gost:3.3.0`（禁止 `:latest`）、三网隔离与 `ping`/`pong`、T1（无客户端证时不写 origin 日志）、T2（经 forward 有 `peer … ping`）、T3（relay 不进 honeypot）、双节点对端 IP 不同；轮询间隔 250ms（与 `scripts/ci.sh` 说明一致）。

一键回归（compose 已跑时才会执行上述两个 test 脚本）：

```sh
./proof/step6.sh
```

**§15 前强制 compose 冒烟**（两栈都必须已 `up -d`，否则失败退出；不会像 `step6.sh` 那样跳过）：

```sh
./scripts/compose-smoke.sh
```

**§15 HTTP 留档（控制面 443 已通后）**：自动 `curl` 并写入 `docs/acceptance-records/`（Asia/Shanghai 时间戳文件名）：

```sh
export SHIELD_INSTANCE_ID='your-instance-uuid'
export SHIELD_INSTANCE_KEY='plain-bootstrap-key'
./scripts/acceptance-http.sh
# 运营关闭注册后验收 A7：
export ACCEPTANCE_EXPECT_REGISTER_403=1
./scripts/acceptance-http.sh
# A3 检索：
./scripts/acceptance-http.sh a3 path/to/bootstrap.json path/to/stderr.log
# v2 P907 配额（运营先把 device_limit 或 concurrency_limit 设为 1）：
export ACCEPTANCE_P907_QUOTA=1
./scripts/acceptance-http.sh
```

## 记录表

每项下方粘贴 **未删节的** 终端或日志原文，并注明 **Asia/Shanghai** 时间。

### A1 — Init 150 / 170

真网步骤：[acceptance-playbook-A1.md](acceptance-playbook-A1.md)（HTTP `acceptance-http.sh`、Windows demo、PID、Flutter/Unity 脚注）。多端清单：[acceptance-playbook-A6.md](acceptance-playbook-A6.md)。

| 观察 | 原始输出 |
| --- | --- |
| 正确密钥 `Shield_Init` → 150 | |
| 错误密钥 → 170 | |
| 170 前后游戏/SDK 进程 PID 不变 | |

**HTTP 对照（可选）**：在控制面 443 上，`POST /v1/session` 体为合法 JSON；错误密钥时响应体应只有 `{"code":170}`，正确密钥为 `150` 且带证书字段（与 SDK 返回值一致）。记录 `curl -w` 的完整响应体即可。

```sh
# 将 INSTANCE_ID、KEY、CA 换成你的测试值；错误密钥时 KEY 故意写错
curl -sS --cacert deploy/certs/proxy.crt -X POST "https://127.0.0.1/v1/session" \
  -H 'Content-Type: application/json' \
  -d '{"instanceId":"INSTANCE_ID","key":"KEY","platform":"windows","sdkVersion":"0.0.0"}'
```

### A2 — 本机地址与源站对端

逐步手册：[acceptance-playbook-A2.md](acceptance-playbook-A2.md)（含 Windows demo、源站 `peer` 核对、P908 脚注）。三端清单：[acceptance-playbook-A6.md](acceptance-playbook-A6.md)。

| 观察 | 原始输出 |
| --- | --- |
| 游戏只连 `127.0.0.1` 与 `Shield_LocalPort(0)` | |
| 源站日志对端 = 当前节点 `egress_ip`（IPv4 族）或 `egress_ip6`（IPv6 族） | |

### A3 — 无源站泄漏

真网步骤：[acceptance-playbook-A3.md](acceptance-playbook-A3.md)（`acceptance-http.sh a3`、安装包/strings、移动端 APK）。

在安装包、引导 JSON、SDK stderr 中搜索 `origin-9f3c.example` 及本次源站 IP：

| 检索位置 | 命令/工具 | 结果（应为空） |
| --- | --- | --- |
| 引导 JSON 文件 | `grep -F 'origin-9f3c.example' path/to/bootstrap.json; echo exit:$?` | |
| SDK / 游戏 stderr | `grep -F 'origin-9f3c.example' path/to/stderr.log; echo exit:$?` | |
| 安装包或 DLL 目录 | `grep -rF 'origin-9f3c.example' path/to/artifact/; echo exit:$?` | |

（`grep` 无匹配时 exit 为 1 属正常；有匹配则 A3 不通过。源站 IP 同样用 `grep -F` 检索。）

归档路径示例：`docs/acceptance-records/A3-grep.txt`（该目录内容默认不提交仓库。）

### A4 — 90 秒下线

完整流程与 `STOPPED_NODE_HOST` 判定：[acceptance-playbook-A4-A5.md](acceptance-playbook-A4-A5.md#a4--90-秒下线)。自动按秒采样：`./scripts/acceptance-a4-sample.sh`。

停 **node-agent**（外层勿自动拉起）。在 89s、90s、91s 各保存一次引导响应（记录 **Asia/Shanghai** 时间戳）：

```sh
# 正确密钥；将 INSTANCE_ID / KEY 换成测试值
curl -sS --cacert deploy/certs/proxy.crt -X POST "https://127.0.0.1/v1/session" \
  -H 'Content-Type: application/json' \
  -d '{"instanceId":"INSTANCE_ID","key":"KEY","platform":"windows","sdkVersion":"0.0.0"}' \
  | tee "docs/acceptance-records/A4-$(date +%Y%m%d-%H%M%S)-CST.json"
```

对照 JSON 里 `accessPoints`（或 `code`）判断被停节点 `host` 是否在 **>90s** 后消失；**≤90s** 仍可出现。

| 时刻 | 原始输出 |
| --- | --- |
| ≤90s 仍可出现 | |
| >90s 不含该 host | |

（仅停 gost、30s 内由代理拉起 **不能** 当作 A4 通过。）

### A5 — 5 秒内 failover

步骤表与留档：[acceptance-playbook-A4-A5.md](acceptance-playbook-A4-A5.md#a5--5-秒内-failover)。

前提：两台节点均合格、心跳正常，且**都听着**被测实例的全部就绪规则端口。

1. 用 SDK 或 `127.0.0.1` + `Shield_LocalPort(0)` 建立连接并完成一次 `ping`/`pong`，记录源站日志里的对端（当前节点出口）。
2. **停掉该节点的 node-agent**（systemd/k8s/手工均可），并确保外层 **5 秒内不要拉起**。
3. 关闭旧连接后，在 **5 秒内** 再发起新的 `ping`（新 TCP/TLS 连接）。
4. 判定：新 `pong` 在 5s 内到达；源站新日志对端等于**另一台**节点在同族上的 `egress_ip`（IPv4 源站）或 `egress_ip6`（IPv6 源站）。

```sh
# 本机探测示例（PORT 来自 Shield_LocalPort(0) 或界面显示）
printf 'ping\n' | nc -w 3 127.0.0.1 PORT
# 源站侧：tail -f origin 日志，对比 peer 地址
```

| 观察 | 原始输出 |
| --- | --- |
| 5s 内收到 `pong\n` | |
| 源站对端变为另一节点同族出口 | |

### A6 — 三端演示

检查清单与留档命名：[acceptance-playbook-A6.md](acceptance-playbook-A6.md)。A4/A5 停 node-agent 见 [ops/node-agent-stop.example.md](ops/node-agent-stop.example.md)。

Windows / Android / iOS（**iOS 真机**）各保留 A1、A2 同等证据。构建与运行见：

- [demo/windows/README.md](../demo/windows/README.md)（`shield.dll` + WPF）
- [demo/android/README.md](../demo/android/README.md)（AAR + 示例 App）
- [demo/ios/README.md](../demo/ios/README.md)（xcframework + 真机）

| 平台 | A1 输出 | A2 输出 |
| --- | --- | --- |
| Windows | | |
| Android | | |
| iOS 真机 | | |

### A7 — 关闭注册

运营步骤与 HTTP 断言：[acceptance-playbook-A7-A8.md](acceptance-playbook-A7-A8.md#a7--关闭注册)。迁移默认 `registration_enabled=false`，仍须留档。

| 观察 | 原始输出 |
| --- | --- |
| 控制台无注册入口 | |
| `POST /v1/auth/register` → 403 | |
| 已有客户登录成功 | |

运营关闭注册后，匿名注册应被拒绝：

```sh
curl -sS -o /tmp/reg-body.txt -w '%{http_code}\n' --cacert deploy/certs/proxy.crt \
  -X POST "https://127.0.0.1/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{"email":"new@example.com","password":"long-enough-password"}'
cat /tmp/reg-body.txt
```

### A8 — 品牌刷新

操作清单（含标题 `PUT /v1/operator/settings`）：[acceptance-playbook-A7-A8.md](acceptance-playbook-A7-A8.md#a8--品牌刷新仅刷新不重编-console)。

更换 Logo、favicon、浏览器标题、客户/运营后台标题后 **仅刷新页面**（不重新编译）：

| 资源 | 变更说明 | 刷新后截图/描述 |
| --- | --- | --- |
| Logo | | |
| favicon | | |
| 浏览器标题 | | |
| 客户后台标题 | | |
| 运营后台标题 | | |

原始输出文件建议放在 [acceptance-records/](acceptance-records/)（已 gitignore，勿提交密钥）。

## 与 §18 第二版（脚注）

- A1 以 **`shield.dll` / `Shield_*`** 为准；金盾 `clinkdll` 见 [acceptance-v2-checklist.md](acceptance-v2-checklist.md)，**不**替代本表 A1 行。
- **P907** 配额切断、**P908** 拓扑、**P909** 控制台表头：不计入 A1–A8 通过标准；可选另存 `acceptance-records/v2-P907-session.txt` 等。
