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

mkdir -p "$dest/docs" "$dest/flutter" "$dest/unity" "$dest/harmonyos" "$dest/cocos" "$dest/uni-app"

rm -rf "$dest/flutter/shield_clink"
cp -a "$root/demo/flutter/shield_clink" "$dest/flutter/shield_clink"

mkdir -p "$dest/unity/Runtime" "$dest/unity/Plugins/iOS" "$dest/unity/Plugins/Android"
cp -a "$root/demo/unity/Runtime/." "$dest/unity/Runtime/"
cp -a "$root/demo/unity/Plugins/iOS/." "$dest/unity/Plugins/iOS/"
if [ -d "$root/demo/unity/Plugins/Android" ]; then
  cp -a "$root/demo/unity/Plugins/Android/." "$dest/unity/Plugins/Android/" 2>/dev/null || true
fi
rm -f "$dest/unity/README.md"

if [ -d "$root/sdk-release/cocos" ]; then
  cp -a "$root/sdk-release/cocos/." "$dest/cocos/"
else
  echo "stage-sdk-engine-bindings: warn: missing sdk-release/cocos" >&2
fi
rm -f "$dest/cocos/README.md"

rm -rf "$dest/harmonyos/clink_entry" "$dest/harmonyos/napi"
cp -a "$root/demo/harmonyos/clink_entry" "$dest/harmonyos/clink_entry"
cp -a "$root/demo/harmonyos/napi" "$dest/harmonyos/napi"
rm -f "$dest/harmonyos/clink_entry/README.md" "$dest/harmonyos/clink_entry/INTEGRATION.md"
rm -f "$dest/harmonyos/napi/README.md"
rm -f "$dest/flutter/shield_clink/README.md" "$dest/flutter/shield_clink/example/README.md"

wire_mobile_into_engines
echo "stage-sdk-engine-bindings: staged flutter/unity/harmonyos/cocos under $dest"