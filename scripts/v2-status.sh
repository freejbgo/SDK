#!/usr/bin/env bash
# P930: print second-edition closure status + lightweight checks (no CDN product code).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

cat <<'EOF'
§18（main）：P900–P953；绿场运维入口 docs/operator-guide.md；加固速查 docs/DEV-GATES.md；不含 CDN/DNS/对象存储。

  §15 真网：    docs/acceptance-field-runbook.md
  冒烟+P948：  ./scripts/acceptance-field-kit.sh --all-local-p948
  全平台：      docs/platform-integration.md
  鸿蒙 DevEco： demo/harmonyos/clink_entry/

产品向（如 CDN）须施工报告 §1 + §18 从 P954+ 增订 — docs/operator-guide.md
EOF

echo "=== dev gate hint (P950) ==="
echo "  ./scripts/no-docker-gate.sh"
echo "  docs/DEV-GATES.md (P943–P950 hardening table)"

echo "=== harmony-deveco-tree-check ==="
./scripts/harmony-deveco-tree-check.sh
