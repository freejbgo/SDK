#!/usr/bin/env sh
# Ensure every platform directory in the SDK zip has a one-line README.txt → integration guide.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
target="${1:-}"

if [ -z "$target" ]; then
  echo "overlay-sdk-customer-platform-docs: usage: $0 <staging-dir>" >&2
  exit 1
fi

cp "$root/sdk-release/README.md" "$target/README.md"
mkdir -p "$target/docs"
cp "$root/docs/sdk-integration-guide.md" "$target/docs/sdk-integration-guide.md"
rm -f \
  "$target/docs/platform-integration.md" \
  "$target/docs/mobile-unity-uniapp.md" \
  "$target/docs/sdk-core-v2-clink.md"

for sub in linux-x64 windows android ios uni-app; do
  mkdir -p "$target/$sub"
  if [ -f "$root/sdk-release/$sub/README.txt" ]; then
    cp "$root/sdk-release/$sub/README.txt" "$target/$sub/README.txt"
  fi
  rm -f "$target/$sub/README.md"
done

mkdir -p "$target/cocos"
if [ -d "$root/sdk-release/cocos" ]; then
  cp -a "$root/sdk-release/cocos/." "$target/cocos/"
else
  echo "overlay-sdk-customer-platform-docs: warn: missing sdk-release/cocos (upgrade sdk-release?)" >&2
fi
rm -f "$target/cocos/README.md"

mkdir -p "$target/uni-app"
[ -f "$root/sdk-release/uni-app/README.txt" ] && \
  cp "$root/sdk-release/uni-app/README.txt" "$target/uni-app/README.txt"

for sub in flutter unity harmonyos; do
  if [ -f "$root/sdk-release/$sub/README.txt" ]; then
    mkdir -p "$target/$sub"
    cp "$root/sdk-release/$sub/README.txt" "$target/$sub/README.txt"
  fi
  rm -f "$target/$sub/README.md"
done

if [ -d "$target/harmonyos/clink_entry" ]; then
  [ -f "$root/sdk-release/harmonyos/clink_entry/README.txt" ] && \
    cp "$root/sdk-release/harmonyos/clink_entry/README.txt" "$target/harmonyos/clink_entry/README.txt"
  rm -f "$target/harmonyos/clink_entry/README.md" "$target/harmonyos/clink_entry/INTEGRATION.md"
fi

if [ -d "$target/harmonyos/napi" ]; then
  [ -f "$root/sdk-release/harmonyos/napi/README.txt" ] && \
    cp "$root/sdk-release/harmonyos/napi/README.txt" "$target/harmonyos/napi/README.txt"
  rm -f "$target/harmonyos/napi/README.md"
fi

if [ -d "$target/flutter/shield_clink" ]; then
  [ -f "$root/sdk-release/flutter/shield_clink/README.txt" ] && \
    cp "$root/sdk-release/flutter/shield_clink/README.txt" "$target/flutter/shield_clink/README.txt"
  rm -f "$target/flutter/shield_clink/README.md"
fi
if [ -d "$target/flutter/shield_clink/example" ]; then
  [ -f "$root/sdk-release/flutter/shield_clink/example/README.txt" ] && \
    cp "$root/sdk-release/flutter/shield_clink/example/README.txt" \
    "$target/flutter/shield_clink/example/README.txt"
  rm -f "$target/flutter/shield_clink/example/README.md"
fi

if [ -x "$root/scripts/sanitize-sdk-staging-customer.sh" ]; then
  "$root/scripts/sanitize-sdk-staging-customer.sh" "$target"
fi

echo "overlay-sdk-customer-platform-docs: platform README.txt under $target"