# node-agent 停服示例（Kubernetes，A4 / A5）

与 [node-agent-stop.example.md](node-agent-stop.example.md)（systemd）等价；A4 需 **≥90s** 不拉起，A5 需 **failover 测完的数秒内** 勿秒级重建 Pod。

## A4 — 下线节点约 90s

```yaml
# 将 <ns> / deployment 名换成你的值
kubectl scale deployment/shield-node-agent -n <ns> --replicas=0
kubectl patch deployment shield-node-agent -n <ns> -p '{"spec":{"replicas":0}}'
```

确认无 Pod：

```sh
kubectl get pods -n <ns> -l app=shield-node-agent
```

在仓库或跳板机跑 [acceptance-a4-sample.sh](../../scripts/acceptance-a4-sample.sh)。

**恢复**（录完后）：

```sh
kubectl scale deployment/shield-node-agent -n <ns> --replicas=1
```

勿用「删 Pod 让 ReplicaSet 立刻起新 Pod」代替 **scale 0** 作为 A4 停 agent 证据。

## A5 — 5s failover 窗口

1. 对**当前承载流量**的节点所在 Deployment：`kubectl scale ... --replicas=0`（或 `kubectl delete pod` **且** 临时把 replicas/fix 为 0，避免立即顶替）。
2. 在 5s 内完成新 `ping`（见 [acceptance-playbook-A4-A5.md](../acceptance-playbook-A4-A5.md)）。
3. 测完后 scale 回 1。

若使用 HPA / Operator 自动扩容，验收前在平台侧关闭对该 Deployment 的自动修复，否则与 systemd `Restart=always` 同理，不能作 A4/A5 通过依据。
