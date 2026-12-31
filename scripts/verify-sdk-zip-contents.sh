#!/usr/bin/env sh
# Sanity-check a shield-sdk.zip before ship or after download.
set -eu

zip="${1:-}"
if [ -z "$zip" ] || [ ! -f "$zip" ]; then
  echo "verify-sdk-zip-contents: usage: $0 <shield-sdk.zip>" >&2
  exit 1
fi
if ! command -v unzip >/dev/null 2>&1; then
  echo "verify-sdk-zip-contents: unzip required" >&2
  exit 1
fi

list="$(unzip -l "$zip")"
missing=0
for path in \
  README.md \
  docs/sdk-integration-guide.md \
  linux-x64/README.txt \
  windows/README.txt \
  android/README.txt \
  ios/README.txt \
  cocos/README.txt \
  cocos/native-bridge/android/ShieldBridge.kt \
  uni-app/README.txt \
  flutter/README.txt \
  unity/README.txt \
  harmonyos/README.txt \
  android/shield-mobile.aar \
  ios/ShieldMobile.xcframework \
  linux-x64/libclink.so \
  windows/shield.dll \
  windows/libclink.dll \
  flutter/shield_clink/pubspec.yaml \
  unity/Runtime/ShieldTunnel.cs \
  harmonyos/clink_entry/README.txt
do
  if ! printf '%s\n' "$list" | grep -qF "$path"; then
    echo "verify-sdk-zip-contents: missing $path" >&2
    missing=1
  fi
done

if [ "$missing" -ne 0 ]; then
  exit 1
fi

size="$(wc -c <"$zip" | tr -d ' ')"
if [ "$size" -lt 100000 ]; then
  echo "verify-sdk-zip-contents: zip only ${size} bytes; expected full CI build (>>100KiB)" >&2
  exit 1
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
if [ -x "$root/scripts/verify-sdk-zip-customer-leaks.sh" ]; then
  "$root/scripts/verify-sdk-zip-customer-leaks.sh" "$zip"
fi

echo "verify-sdk-zip-contents: ok ($size bytes)"