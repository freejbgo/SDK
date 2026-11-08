#!/usr/bin/env bash
# P927: verify demo/harmonyos/clink_entry DevEco tree is complete (no DevEco SDK required).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BASE="$ROOT/demo/harmonyos/clink_entry"

need() {
  if [ ! -e "$1" ]; then
    echo "harmony-deveco-tree: missing $1" >&2
    exit 1
  fi
}

need "$BASE/build-profile.json5"
need "$BASE/AppScope/app.json5"
need "$BASE/entry/src/main/module.json5"
need "$BASE/entry/src/main/ets/pages/Index.ets"
need "$BASE/entry/src/main/cpp/shield_napi_module.cpp"
need "$BASE/entry/src/main/cpp/CMakeLists.txt"
need "$BASE/README.md"

if ! grep -q 'shieldtunnel' "$BASE/entry/src/main/cpp/shield_napi_module.cpp"; then
  echo "harmony-deveco-tree: NAPI module name shieldtunnel not found" >&2
  exit 1
fi

if ! grep -q 'libshieldtunnel.so' "$BASE/entry/src/main/ets/pages/Index.ets"; then
  echo "harmony-deveco-tree: Index.ets must import libshieldtunnel.so" >&2
  exit 1
fi

echo "harmony-deveco-tree ok"
