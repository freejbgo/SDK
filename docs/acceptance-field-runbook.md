# 现场验收怎么跑（运维一页）

给 **运维 / 集成** 用：§15 **真网 A1–A8** 与可选 **HTTP 留档**，不替代 [施工报告.md](施工报告.md) 规格。

| 区分 | §15 A1–A8 | §18 P900+（开发机） |
| --- | --- | --- |
| 目的 | 真网 `Shield_*` 接入（A1–A8） | 开发机回归 + CI 已覆盖 |
| 记录 | [acceptance-A1-A8.md](acceptance-A1-A8.md) | [release-checklist.md](release-checklist.md) |
| 留档目录 | `docs/acceptance-records/A*` | `docs/acceptance-records/v2-*` |

**勿混表**：v2 文件名用 `v2-` 前缀，不要写进 A1–A8 主表的「通过」列。

---

## 0. 前提（真网前）

1. 按 [operator-guide.md](operator-guide.md) 起 **deploy** + **proof** compose（绿场会自动 `control migrate` 至当前 schema，含 IP 访问表）。 
2. **两台节点** 已安装 node-agent、控面里 **已信任**。 
3. 有 **活跃实例** 与 **实例密钥**（HTTP 留档用）。 
4. 本机已装 Docker、能访问控面 **HTTPS（默认 443）**。

状态：`./scripts/status.sh`

---

## 1. 只看顺序（不执行）

```sh
./scripts/acceptance-field-kit.sh --print-only
```

然后按项打开 [acceptance-index.md](acceptance-index.md) 里的 A1–A8 手册。

---

## 2. 有 Docker：冒烟 + HTTP（无游戏也可）

```sh
export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
export SHIELD_CA='deploy/certs/proxy.crt' # 默认即可

# 双栈冒烟 + 常规 A1 类 HTTP 留档
./scripts/acceptance-field-kit.sh --all-local
```

输出在 `docs/acceptance-records/`（目录已 gitignore，**勿提交密钥**）。

---

## 3. 配额 P907 / 并发 P948（可选）

控制台把实例 **device_limit=1** 或 **concurrency_limit=1**，并尽量无其它未过期会话。

| 目的 | 命令 |
| --- | --- |
| 连续两次 session（第二次 `code` 0） | `./scripts/acceptance-field-kit.sh --http-p907` |
| 16 路并发（仅 1 次 `code` 150） | `./scripts/acceptance-field-kit.sh --http-p948` |
| 冒烟 + P948 一步 | `./scripts/acceptance-field-kit.sh --all-local-p948` |

`--all-local-p948` **必须** 设置 `SHIELD_INSTANCE_ID` / `SHIELD_INSTANCE_KEY`，否则脚本 **exit 1**。

留档：`v2-P907-session*.json` 或 `v2-P907-concurrent-*`。

---

## 4. 真网 A1–A8（必须分项做）

脚本 **不能代替** A2 换节点、A4 断链、A6 客户端等手工步骤。

| 项 | 手册 |
| --- | --- |
| A1 | [acceptance-playbook-A1.md](acceptance-playbook-A1.md) |
| A2 | [acceptance-playbook-A2.md](acceptance-playbook-A2.md) |
| A3 | [acceptance-playbook-A3.md](acceptance-playbook-A3.md) |
| A4 / A5 | [acceptance-playbook-A4-A5.md](acceptance-playbook-A4-A5.md) |
| A6 | [acceptance-playbook-A6.md](acceptance-playbook-A6.md) |
| A7 / A8 | [acceptance-playbook-A7-A8.md](acceptance-playbook-A7-A8.md) |

A3 日志检索示例：

```sh
export ORIGIN_HOST='origin-9f3c.example'
./scripts/acceptance-field-kit.sh --a3 path/to/logs/
```

---

## 5. 开发机深挖（非运维必跑）

```sh
./scripts/no-docker-gate.sh
```

见 [DEV-GATES.md](DEV-GATES.md)。**CDN / DNS / 对象存储** 当前不做；要做须施工报告增订（见 operator-guide）。

---

## 6. 常见失败

| 现象 | 处理 |
| --- | --- |
| `missing CA` | 先 `(cd deploy && ./gencerts.sh)`，compose 已 up |
| skip --http | 未 export 实例 ID/密钥；P907/P948 模式会 **直接失败** |
| P948 非 1×150 | limits 不是 1，或已有会话占满配额 |
| compose-smoke 失败 | 检查 deploy/proof 是否都在跑 |

更多：[acceptance-field-kit.md](acceptance-field-kit.md)。
