#!/usr/bin/env bash
# 绿场状态：文档入口 + 轻量检查（非产品功能验收）。
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

cat <<'EOF'
Shield SDK — 当前 main 绿场交付

  一条命令安装：  curl -fsSL https://github.com/freejbgo/SDK/raw/main/install.sh -o install.sh && chmod +x install.sh && ./install.sh
  首次部署：  docs/operator-guide.md
  IP/地区防护：  docs/edge-protection-proposal.md
  现场验收：  docs/acceptance-field-runbook.md
  开发门禁：  docs/DEV-GATES.md
  文档地图：  docs/README.md

  真网顺序：  ./scripts/acceptance-field-kit.sh --print-only
  冒烟+留档：  ./scripts/acceptance-field-kit.sh --all-local-p948  （需实例密钥与 limits=1）
  无 Docker：  ./scripts/no-docker-gate.sh

  规格全书：  docs/施工报告.md（研发/审计用）

本产品不做 CDN / 智能 DNS / 对象存储；新增能力须先增订施工报告。
EOF

echo "=== dev gate (optional) ==="
echo "  ./scripts/no-docker-gate.sh"

echo "=== harmony-deveco-tree-check ==="
./scripts/harmony-deveco-tree-check.sh
