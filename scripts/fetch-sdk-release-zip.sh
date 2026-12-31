#!/usr/bin/env sh
# Download a pre-built unified shield-sdk.zip (includes iOS/Android from CI).
# Main-control Linux cannot build iOS; install.sh downloads CI/GitHub Release zip only.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
dest="${1:-$root/deploy/sdk/shield-sdk.zip}"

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

curl_retries="${SHIELD_CURL_RETRIES:-5}"
curl_sleep="${SHIELD_CURL_RETRY_SLEEP:-15}"
curl_max_time="${SHIELD_CURL_MAX_TIME:-1800}"

mkdir -p "$(dirname "$dest")"
tmp="$(mktemp "${dest}.XXXXXX")"
trap 'rm -f "$tmp"' EXIT HUP INT TERM

try_fetch() {
  url="$1"
  attempt=1
  while [ "$attempt" -le "$curl_retries" ]; do
    if curl -fsSL --connect-timeout 30 --max-time "$curl_max_time" -o "$tmp" "$url" 2>/dev/null; then
      return 0
    fi
    echo "fetch-sdk-release-zip: attempt ${attempt}/${curl_retries} failed for ${url}" >&2
    if [ "$attempt" -lt "$curl_retries" ]; then
      sleep "$curl_sleep"
    fi
    attempt=$((attempt + 1))
  done
  return 1
}

for url in $urls; do
  [ -z "$url" ] && continue
  rm -f "$tmp"
  : >"$tmp"
  if try_fetch "$url"; then
    if command -v unzip >/dev/null 2>&1; then
      if unzip -l "$tmp" 2>/dev/null | grep -q 'ios/ShieldMobile.xcframework'; then
        mv "$tmp" "$dest"
        echo "fetch-sdk-release-zip: saved $dest from $url"
        script_dir="$(cd "$(dirname "$0")" && pwd)"
        sdk_root="$(cd "$(dirname "$dest")/.." && pwd)"
        if [ -x "$script_dir/fetch-sdk-release-metadata.sh" ]; then
          "$script_dir/fetch-sdk-release-metadata.sh" "$sdk_root" "$dest" || true
        fi
        trap - EXIT HUP INT TERM
        exit 0
      fi
      echo "fetch-sdk-release-zip: skip $url (zip missing ios/ShieldMobile.xcframework)" >&2
    else
      mv "$tmp" "$dest"
      echo "fetch-sdk-release-zip: saved $dest from $url (unzip not available to verify)"
      script_dir="$(cd "$(dirname "$0")" && pwd)"
      sdk_root="$(cd "$(dirname "$dest")/.." && pwd)"
      if [ -x "$script_dir/fetch-sdk-release-metadata.sh" ]; then
        "$script_dir/fetch-sdk-release-metadata.sh" "$sdk_root" "$dest" || true
      fi
      trap - EXIT HUP INT TERM
      exit 0
    fi
  fi
done

echo "fetch-sdk-release-zip: no usable prefetched zip (set SHIELD_SDK_PREFETCH_URL or publish a GitHub Release)" >&2
exit 1