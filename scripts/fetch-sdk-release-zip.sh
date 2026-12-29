#!/usr/bin/env sh
# Download a pre-built unified shield-sdk.zip (includes iOS/Android from CI).
# Main-control Linux cannot build iOS; install.sh downloads CI/GitHub Release zip only.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
dest="${1:-$root/deploy/sdk/shield-sdk-prefetch.zip}"

if ! command -v curl >/dev/null 2>&1; then
  echo "fetch-sdk-release-zip: curl required" >&2
  exit 1
fi

urls=""
if [ -n "${SHIELD_SDK_PREFETCH_URL:-}" ]; then
  urls="${SHIELD_SDK_PREFETCH_URL}"
fi
if [ -n "${SHIELD_SDK_RELEASE_TAG:-}" ]; then
  urls="${urls}
https://github.com/freejbgo/SDK/releases/download/${SHIELD_SDK_RELEASE_TAG}/shield-sdk.zip"
fi
if [ -z "$urls" ]; then
  urls="https://github.com/freejbgo/SDK/releases/latest/download/shield-sdk.zip"
fi

mkdir -p "$(dirname "$dest")"
tmp="$(mktemp "${dest}.XXXXXX")"
trap 'rm -f "$tmp"' EXIT HUP INT TERM

for url in $urls; do
  [ -z "$url" ] && continue
  if curl -fsSL --connect-timeout 15 --max-time 600 -o "$tmp" "$url" 2>/dev/null; then
    if command -v unzip >/dev/null 2>&1; then
      if unzip -l "$tmp" 2>/dev/null | grep -q 'ios/ShieldMobile.xcframework'; then
        mv "$tmp" "$dest"
        echo "fetch-sdk-release-zip: saved $dest from $url"
        trap - EXIT HUP INT TERM
        exit 0
      fi
      echo "fetch-sdk-release-zip: skip $url (zip missing ios/ShieldMobile.xcframework)" >&2
    else
      mv "$tmp" "$dest"
      echo "fetch-sdk-release-zip: saved $dest from $url (unzip not available to verify)"
      trap - EXIT HUP INT TERM
      exit 0
    fi
  fi
  rm -f "$tmp"
  : >"$tmp"
done

echo "fetch-sdk-release-zip: no usable prefetched zip (set SHIELD_SDK_PREFETCH_URL or publish a GitHub Release)" >&2
exit 1