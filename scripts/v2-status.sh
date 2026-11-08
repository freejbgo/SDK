#!/usr/bin/env bash
# P930: print second-edition closure status + lightweight checks (no CDN product code).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

cat <<'EOF'
§18 second edition (main): P900–P930 documented; CDN/DNS/OSS not in scope.

  Handoff:     docs/v2-handoff.md
  §15 field:   ./scripts/acceptance-field-kit.sh
  Platform:    docs/platform-integration.md
  Harmony:     demo/harmonyos/clink_entry/ (DevEco Open)

Product-only changes (e.g. CDN): amend 施工报告 §1 + §18 from P931+ — see docs/v2-product-boundary.md
EOF

echo "=== harmony-deveco-tree-check ==="
./scripts/harmony-deveco-tree-check.sh
