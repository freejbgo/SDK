#!/usr/bin/env sh
# Download shield-sdk.json for the current release (or write from zip + tag).
set -eu

root="${1:-.}"
zip_path="${2:-$root/deploy/sdk/shield-sdk.zip}"
meta_path="${3:-$root/deploy/sdk/shield-sdk.json}"
script_dir="$(cd "$(dirname "$0")" && pwd)"

if [ ! -s "$zip_path" ]; then
  echo "fetch-sdk-release-metadata: missing zip: $zip_path" >&2
  exit 1
fi
if ! command -v curl >/dev/null 2>&1; then
  echo "fetch-sdk-release-metadata: curl required" >&2
  exit 1
fi

tag="${SHIELD_SDK_RELEASE_TAG:-}"
if [ -z "$tag" ] && [ -x "$script_dir/github-latest-sdk-release-tag.sh" ]; then
  tag="$("$script_dir/github-latest-sdk-release-tag.sh" || true)"
fi

mkdir -p "$(dirname "$meta_path")"

if [ -n "$tag" ]; then
  url="https://github.com/freejbgo/SDK/releases/download/${tag}/shield-sdk.json"
  if curl -fsSL --connect-timeout 30 --max-time "${SHIELD_CURL_MAX_TIME:-300}" -o "$meta_path" "$url" 2>/dev/null; then
    echo "fetch-sdk-release-metadata: wrote $meta_path (release ${tag})"
    exit 0
  fi
fi

if [ -n "${SHIELD_SDK_METADATA_URL:-}" ]; then
  if curl -fsSL --connect-timeout 30 --max-time "${SHIELD_CURL_MAX_TIME:-300}" -o "$meta_path" "${SHIELD_SDK_METADATA_URL}"; then
    echo "fetch-sdk-release-metadata: wrote $meta_path (SHIELD_SDK_METADATA_URL)"
    exit 0
  fi
fi

if [ -x "$script_dir/write-shield-sdk-json.sh" ]; then
  ver="${tag:-release}"
  SHIELD_SDK_VERSION="$ver" "$script_dir/write-shield-sdk-json.sh" "$zip_path" "$meta_path"
  echo "fetch-sdk-release-metadata: generated $meta_path (version=${ver})"
  exit 0
fi

echo "fetch-sdk-release-metadata: could not obtain metadata" >&2
exit 1