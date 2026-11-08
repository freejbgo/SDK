#!/usr/bin/env bash
# P930: print second-edition closure status + lightweight checks (no CDN product code).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

cat <<'EOF'
§18 第二版（main）：P900–P931 文档与 demo；不含 CDN/DNS/对象存储。

  收尾：        docs/v2-handoff.md
  §15 真网：    ./scripts/acceptance-field-kit.sh
  全平台：      docs/platform-integration.md
  鸿蒙 DevEco： demo/harmonyos/clink_entry/

产品向（如 CDN）须施工报告 §1 + §18 从 P932+ 增订 — docs/v2-product-boundary.md
EOF

echo "=== harmony-deveco-tree-check ==="
./scripts/harmony-deveco-tree-check.sh
