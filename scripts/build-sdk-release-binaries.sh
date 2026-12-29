#!/usr/bin/env sh
# Compile SDK shared libraries into a pack staging tree (sdk-release layout).
# Used by pack-sdk.sh and deploy/Dockerfile sdkpack stage.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
dest="${1:-}"
if [ -z "$dest" ]; then
  echo "build-sdk-release-binaries: usage: $0 <staging-dir>" >&2
  exit 1
fi

mkdir -p "$dest/windows" "$dest/linux-x64" "$dest/android" "$dest/ios"

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"
export CGO_ENABLED=1

ldflags=""
if [ -n "${SHIELD_SDK_SESSION_URL:-}" ]; then
  ldflags="-X shield/sdk-core.SessionURL=${SHIELD_SDK_SESSION_URL}"
fi

sdk_core="$root/sdk-core"
build_linux() {
  local tag="$1" out_name="$2" out_dir="$3"
  (
    cd "$sdk_core"
    if [ -n "$ldflags" ]; then
      go build -tags "$tag" -buildmode=c-shared -ldflags "$ldflags" -o "$out_dir/$out_name" "./cmd/$4"
    else
      go build -tags "$tag" -buildmode=c-shared -o "$out_dir/$out_name" "./cmd/$4"
    fi
  )
}

built=0
if build_linux clinkcompat libclink.so "$dest/linux-x64" clinkdll 2>/dev/null; then
  built=1
else
  echo "build-sdk-release-binaries: skip linux libclink.so (need CGO/gcc)" >&2
fi

if command -v x86_64-w64-mingw32-gcc >/dev/null 2>&1; then
  for pair in "shielddll:shield.dll:shielddll" "clinkcompat:libclink.dll:clinkdll"; do
    tag="${pair%%:*}"
    rest="${pair#*:}"
    dll="${rest%%:*}"
    cmd="${rest#*:}"
    (
      cd "$sdk_core"
      export GOOS=windows GOARCH=amd64
      export CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++
      if [ -n "$ldflags" ]; then
        go build -tags "$tag" -buildmode=c-shared -ldflags "$ldflags" -o "$dest/windows/$dll" "./cmd/$cmd"
      else
        go build -tags "$tag" -buildmode=c-shared -o "$dest/windows/$dll" "./cmd/$cmd"
      fi
    ) && built=1
    # c-shared leaves a .h next to the requested basename
    h="$dest/windows/${dll%.dll}.h"
    if [ -f "$h" ]; then
      :
    elif [ -f "$dest/windows/${dll}.h" ]; then
      :
    fi
  done
else
  echo "build-sdk-release-binaries: skip windows DLLs (install gcc-mingw-w64-x86-64 or use Docker sdkpack)" >&2
fi

if [ -n "${SHIELD_SDK_ANDROID_AAR:-}" ] && [ -f "${SHIELD_SDK_ANDROID_AAR}" ]; then
  cp "${SHIELD_SDK_ANDROID_AAR}" "$dest/android/shield-mobile.aar"
  built=1
fi

if [ -n "${SHIELD_SDK_IOS_XCFRAMEWORK:-}" ] && [ -d "${SHIELD_SDK_IOS_XCFRAMEWORK}" ]; then
  rm -rf "$dest/ios/ShieldMobile.xcframework"
  cp -a "${SHIELD_SDK_IOS_XCFRAMEWORK}" "$dest/ios/ShieldMobile.xcframework"
  built=1
fi

if [ "$built" -eq 0 ] && [ "${SHIELD_SDK_ALLOW_EMPTY:-}" != "1" ]; then
  echo "build-sdk-release-binaries: no binaries produced (set SHIELD_SDK_ALLOW_EMPTY=1 to continue)" >&2
  exit 1
fi

echo "build-sdk-release-binaries: staged under $dest"