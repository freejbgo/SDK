#!/usr/bin/env bash
# P927/P932: verify demo/harmonyos/clink_entry DevEco tree (incl. P931 JNI stub + example).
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
need "$BASE/entry/src/main/cpp/shield_jni_mobile_stub.cpp"
need "$BASE/entry/src/main/cpp/shield_jni_mobile.cpp.example"
need "$BASE/INTEGRATION.md"
need "$BASE/README.md"

if ! grep -q 'shieldtunnel' "$BASE/entry/src/main/cpp/shield_napi_module.cpp"; then
  echo "harmony-deveco-tree: NAPI module name shieldtunnel not found" >&2
  exit 1
fi

if ! grep -q 'libshieldtunnel.so' "$BASE/entry/src/main/ets/pages/Index.ets"; then
  echo "harmony-deveco-tree: Index.ets must import libshieldtunnel.so" >&2
  exit 1
fi

if ! grep -q 'shield_jni_mobile_stub.cpp' "$BASE/entry/src/main/cpp/CMakeLists.txt"; then
  echo "harmony-deveco-tree: CMakeLists must list shield_jni_mobile_stub.cpp" >&2
  exit 1
fi

if ! grep -q 'shield_mobile_jni_clink_init' "$BASE/entry/src/main/cpp/shield_jni_stub.cpp"; then
  echo "harmony-deveco-tree: shield_jni_stub must call shield_mobile_jni_*" >&2
  exit 1
fi

if ! grep -q 'mobile/Shield' "$BASE/entry/src/main/cpp/shield_jni_mobile.cpp.example"; then
  echo "harmony-deveco-tree: JNI example must reference mobile/Shield" >&2
  exit 1
fi

echo "harmony-deveco-tree ok"
