#!/usr/bin/env sh
# Copy engine thin-bindings into sdk-release staging and wire android/ios artifacts.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
dest="${1:-}"
mode="${2:-stage}"

if [ -z "$dest" ]; then
  echo "stage-sdk-engine-bindings: usage: $0 <staging-dir> [stage|wire]" >&2
  exit 1
fi

wire_mobile_into_engines() {
  if [ -f "$dest/android/shield-mobile.aar" ]; then
    mkdir -p \
      "$dest/flutter/shield_clink/example/android/app/libs" \
      "$dest/harmonyos/clink_entry/entry/libs" \
      "$dest/unity/Plugins/Android/libs"
    cp "$dest/android/shield-mobile.aar" \
      "$dest/flutter/shield_clink/example/android/app/libs/shield-mobile.aar"
    cp "$dest/android/shield-mobile.aar" \
      "$dest/harmonyos/clink_entry/entry/libs/shield-mobile.aar"
    cp "$dest/android/shield-mobile.aar" \
      "$dest/unity/Plugins/Android/libs/shield-mobile.aar"
  fi
  if [ -d "$dest/ios/ShieldMobile.xcframework" ]; then
    mkdir -p \
      "$dest/flutter/shield_clink/ios/Frameworks" \
      "$dest/unity/Plugins/iOS"
    rm -rf "$dest/flutter/shield_clink/ios/Frameworks/ShieldMobile.xcframework"
    cp -a "$dest/ios/ShieldMobile.xcframework" \
      "$dest/flutter/shield_clink/ios/Frameworks/ShieldMobile.xcframework"
    rm -rf "$dest/unity/Plugins/iOS/ShieldMobile.xcframework"
    cp -a "$dest/ios/ShieldMobile.xcframework" \
      "$dest/unity/Plugins/iOS/ShieldMobile.xcframework"
  fi
}

if [ "$mode" = "wire" ]; then
  wire_mobile_into_engines
  echo "stage-sdk-engine-bindings: wired mobile artifacts under $dest"
  exit 0
fi

mkdir -p "$dest/docs" "$dest/flutter" "$dest/unity" "$dest/harmonyos" "$dest/cocos"

rm -rf "$dest/flutter/shield_clink"
cp -a "$root/demo/flutter/shield_clink" "$dest/flutter/shield_clink"
mkdir -p "$dest/flutter/shield_clink/example"
if [ -f "$root/sdk-release/flutter/shield_clink/README.md" ]; then
  cp "$root/sdk-release/flutter/shield_clink/README.md" "$dest/flutter/shield_clink/README.md"
fi
if [ -f "$root/sdk-release/flutter/shield_clink/example/README.md" ]; then
  cp "$root/sdk-release/flutter/shield_clink/example/README.md" \
    "$dest/flutter/shield_clink/example/README.md"
fi

mkdir -p "$dest/unity/Runtime" "$dest/unity/Plugins/iOS" "$dest/unity/Plugins/Android"
cp "$root/sdk-release/unity/README.md" "$dest/unity/README.md"
cp -a "$root/demo/unity/Runtime/." "$dest/unity/Runtime/"
cp -a "$root/demo/unity/Plugins/iOS/." "$dest/unity/Plugins/iOS/"
if [ -d "$root/demo/unity/Plugins/Android" ]; then
  cp -a "$root/demo/unity/Plugins/Android/." "$dest/unity/Plugins/Android/" 2>/dev/null || true
fi

cp "$root/sdk-release/harmonyos/README.md" "$dest/harmonyos/README.md"
rm -rf "$dest/harmonyos/clink_entry"
cp -a "$root/demo/harmonyos/clink_entry" "$dest/harmonyos/clink_entry"
rm -rf "$dest/harmonyos/napi"
cp -a "$root/demo/harmonyos/napi" "$dest/harmonyos/napi"
if [ -f "$root/sdk-release/harmonyos/napi/README.md" ]; then
  cp "$root/sdk-release/harmonyos/napi/README.md" "$dest/harmonyos/napi/README.md"
fi
if [ -f "$root/sdk-release/harmonyos/clink_entry/README.md" ]; then
  cp "$root/sdk-release/harmonyos/clink_entry/README.md" "$dest/harmonyos/clink_entry/README.md"
fi
if [ -f "$root/sdk-release/harmonyos/clink_entry/INTEGRATION.md" ]; then
  cp "$root/sdk-release/harmonyos/clink_entry/INTEGRATION.md" \
    "$dest/harmonyos/clink_entry/INTEGRATION.md"
fi

mkdir -p "$dest/cocos" "$dest/uni-app"
cp -a "$root/sdk-release/cocos/." "$dest/cocos/"
if [ -f "$root/sdk-release/uni-app/README.txt" ]; then
  cp "$root/sdk-release/uni-app/README.txt" "$dest/uni-app/README.txt"
fi

wire_mobile_into_engines
echo "stage-sdk-engine-bindings: staged flutter/unity/harmonyos/cocos under $dest"