#!/usr/bin/env bash
# 兼容旧命令名；请优先使用 ./scripts/status.sh
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
exec "$ROOT/scripts/status.sh"
