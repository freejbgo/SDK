#!/usr/bin/env sh
# Compile SDK shared libraries into a pack staging tree (sdk-release layout).
# Used by pack-sdk.sh (CI sdk-release and install.sh PC repack).
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
dest="${1:-}"
if [ -z "$dest" ]; then
  echo "build-sdk-release-binaries: usage: $0 <staging-dir>" >&2
  exit 1
fi

mkdir -p "$dest/windows" "$dest/linux-x64" "$dest/android" "$dest/ios"

export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"
export CGO_ENABLED=1

ldflags=""
append_ldflag() {
  # shellcheck disable=SC2120
  if [ -n "${1:-}" ]; then
    if [ -n "$ldflags" ]; then
      ldflags="$ldflags $1"
    else
      ldflags="$1"
    fi
  fi
}
if [ -n "${SHIELD_SDK_SESSION_URL:-}" ]; then
  append_ldflag "-X shield/sdk-core.SessionURL=${SHIELD_SDK_SESSION_URL}"
fi
if [ -n "${SHIELD_SDK_VERSION:-}" ]; then
  ver="${SHIELD_SDK_VERSION#v}"
  append_ldflag "-X shield/sdk-core.Version=${ver}"
fi

sdk_core="$root/sdk-core"

built=0
if (
  cd "$sdk_core"
  if [ -n "$ldflags" ]; then
    go build -tags clinkcompat -buildmode=c-shared -ldflags "$ldflags" \
      -o "$dest/linux-x64/libclink.so" ./cmd/clinkdll
  else
    go build -tags clinkcompat -buildmode=c-shared \
      -o "$dest/linux-x64/libclink.so" ./cmd/clinkdll
  fi
) 2>/dev/null; then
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
  done
else
  echo "build-sdk-release-binaries: skip windows DLLs (install mingw or run install.sh PC repack via Docker)" >&2
fi

if [ "${SHIELD_SDK_SKIP_MOBILE:-}" = "1" ]; then
  if [ -f "$dest/android/shield-mobile.aar" ]; then
    built=1
  fi
elif [ -n "${SHIELD_SDK_ANDROID_AAR:-}" ] && [ -f "${SHIELD_SDK_ANDROID_AAR}" ]; then
  cp "${SHIELD_SDK_ANDROID_AAR}" "$dest/android/shield-mobile.aar"
  built=1
elif [ -n "${ANDROID_HOME:-}" ] && command -v javac >/dev/null 2>&1 && command -v gomobile >/dev/null 2>&1; then
  if (cd "$root/sdk-core" && ./bind_android.sh); then
    cp "$root/sdk-core/shield-mobile.aar" "$dest/android/shield-mobile.aar"
    built=1
  else
    echo "build-sdk-release-binaries: android bind failed" >&2
  fi
fi

if [ "${SHIELD_SDK_SKIP_MOBILE:-}" = "1" ]; then
  if [ -f "$dest/android/shield-mobile.aar" ] || [ -d "$dest/ios/ShieldMobile.xcframework" ]; then
    built=1
  fi
elif [ -n "${SHIELD_SDK_IOS_XCFRAMEWORK:-}" ] && [ -d "${SHIELD_SDK_IOS_XCFRAMEWORK}" ]; then
  rm -rf "$dest/ios/ShieldMobile.xcframework"
  cp -a "${SHIELD_SDK_IOS_XCFRAMEWORK}" "$dest/ios/ShieldMobile.xcframework"
  built=1
elif [ -n "${SHIELD_SDK_IOS_ARTIFACT_ZIP:-}" ] && [ -f "${SHIELD_SDK_IOS_ARTIFACT_ZIP}" ]; then
  rm -rf "$dest/ios/ShieldMobile.xcframework"
  unzip -q -o "${SHIELD_SDK_IOS_ARTIFACT_ZIP}" -d "$dest/ios"
  built=1
fi

if [ "$built" -eq 0 ] && [ "${SHIELD_SDK_ALLOW_EMPTY:-}" != "1" ]; then
  echo "build-sdk-release-binaries: no binaries produced (set SHIELD_SDK_ALLOW_EMPTY=1 to continue)" >&2
  exit 1
fi

echo "build-sdk-release-binaries: staged under $dest"