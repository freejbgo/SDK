# node-agent 停服示例（A4 / A5）

A4、A5 要求停 **node-agent** 且在外层 **勿自动拉起**（仅停 gost、由进程管理器秒级拉起 **不能** 当作 A4 通过）。以下为绿场新系统可参考的 systemd 做法；k8s/其他编排见各自「禁止重启」等价配置。

## A4 — 停 agent ≥90s

**目标**：进程不在线；编排不会在 120s 内把它拉回来。

```sh
# 一次性停服并禁止开机/故障拉起（按你的 unit 名调整）
sudo systemctl stop shield-node-agent.service
sudo systemctl mask shield-node-agent.service   # 防止 start/enable 被拉起

# 确认已停
systemctl is-active shield-node-agent.service || true
ps aux | grep -F '[n]ode-agent'
```

验收期间在另一终端跑 [acceptance-a4-sample.sh](../scripts/acceptance-a4-sample.sh) 或手工 `curl` 采样。

**恢复**（A4 录完后）：

```sh
sudo systemctl unmask shield-node-agent.service
sudo systemctl start shield-node-agent.service
```

## A5 — 停 agent ≤5s 窗口内勿拉起

**目标**：旧连接断开后，新 `ping` 在 5s 内走另一节点；停的是**当前承载流量**的那台 agent。

```sh
sudo systemctl stop shield-node-agent.service
# A5 勿 mask 过久：只需保证 failover 测完的数秒内没有秒级 restart
# 若 unit 带 Restart=always，临时 drop-in：
sudo mkdir -p /etc/systemd/system/shield-node-agent.service.d
printf '%s\n' '[Service]' 'Restart=no' | sudo tee /etc/systemd/system/shield-node-agent.service.d/no-restart.conf
sudo systemctl daemon-reload
sudo systemctl stop shield-node-agent.service
```

测完后删除 drop-in 并 `daemon-reload`，再 `start`。

## 勿混淆

| 操作 | 适用 |
| --- | --- |
| 只杀 gost / 监督 30s 内拉起 | **不能** 作为 A4 停 agent 证据 |
| `systemctl stop node-agent` + mask | A4 推荐 |
| `stop` + 临时 `Restart=no` | A5 短窗口 |

更多引导采样见 [acceptance-playbook-A4-A5.md](../acceptance-playbook-A4-A5.md)。
