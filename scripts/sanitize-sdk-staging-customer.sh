#!/usr/bin/env sh
# Remove repo/CI/P-number references from files that ship inside shield-sdk.zip.
set -eu

target="${1:-}"
if [ -z "$target" ]; then
  echo "sanitize-sdk-staging-customer: usage: $0 <staging-dir>" >&2
  exit 1
fi

patch_line1() {
  file="$1"
  line="$2"
  if [ -f "$file" ]; then
    # shellcheck disable=SC2016
    sed -i "1s|.*|$line|" "$file"
  fi
}

patch_line1 "$target/unity/Runtime/ShieldTunnel.cs" \
  "// Shield SDK Unity binding — see docs/sdk-integration-guide.md (F. Unity)."
patch_line1 "$target/unity/Plugins/iOS/ShieldUnityBridge.mm" \
  "// Unity iOS bridge — embed ios/ShieldMobile.xcframework; see docs/sdk-integration-guide.md."

if [ -f "$target/flutter/shield_clink/ios/shield_clink.podspec" ]; then
  sed -i "s|s.homepage.*|s.homepage         = 'https://example.com'|" \
    "$target/flutter/shield_clink/ios/shield_clink.podspec"
  sed -i 's|.*sdk-core bind_ios.*|  # Embed ios/ShieldMobile.xcframework in the host app (see integration guide E).|' \
    "$target/flutter/shield_clink/ios/shield_clink.podspec"
fi

if [ -f "$target/flutter/shield_clink/android/build.gradle" ]; then
  sed -i 's|.*sdk-core/shield-mobile.*|        // Add shield-mobile.aar per docs/sdk-integration-guide.md (E. Flutter).|' \
    "$target/flutter/shield_clink/android/build.gradle"
fi

if [ -f "$target/harmonyos/clink_entry/oh-package.json5" ]; then
  sed -i 's|"description":.*|"description": "Shield HarmonyOS sample — see docs/sdk-integration-guide.md"|' \
    "$target/harmonyos/clink_entry/oh-package.json5"
fi

patch_line1 "$target/harmonyos/napi/shield_napi_bridge.cpp.example" \
  "// NAPI bridge sample — link shield-mobile.aar; see docs/sdk-integration-guide.md (G)."
patch_line1 "$target/harmonyos/napi/shield_jni_stub.cpp.example" \
  "// JNI shim to mobile.Shield — same AAR as android/shield-mobile.aar."
patch_line1 "$target/harmonyos/clink_entry/entry/src/main/cpp/shield_jni_stub.cpp" \
  "// JNI stub; replace with shield_jni_mobile.cpp per integration guide G."
patch_line1 "$target/harmonyos/clink_entry/entry/src/main/cpp/shield_jni_mobile.cpp.example" \
  "// Copy to shield_jni_mobile.cpp and enable SHIELD_HAVE_JNI in CMakeLists.txt."
patch_line1 "$target/harmonyos/clink_entry/entry/src/main/cpp/shield_jni_mobile_stub.cpp" \
  "// Stub when shield_jni_mobile.cpp is not linked; enable JNI for production."

# Second-line demo reference in napi bridge example
if [ -f "$target/harmonyos/napi/shield_napi_bridge.cpp.example" ] && [ "$(wc -l <"$target/harmonyos/napi/shield_napi_bridge.cpp.example")" -ge 2 ]; then
  sed -i '2s|.*|// Register NAPI in module Init(); see harmonyos/napi/README.txt.|' \
    "$target/harmonyos/napi/shield_napi_bridge.cpp.example"
fi

echo "sanitize-sdk-staging-customer: scrubbed staging under $target"