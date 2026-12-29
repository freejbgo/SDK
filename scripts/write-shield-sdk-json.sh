#!/usr/bin/env sh
# Write deploy/sdk/shield-sdk.json sidecar for a zip on disk.
set -eu

zip_path="${1:-}"
meta_path="${2:-}"
version="${SHIELD_SDK_VERSION:-dev}"

if [ -z "$zip_path" ] || [ ! -f "$zip_path" ]; then
  echo "write-shield-sdk-json: usage: $0 <shield-sdk.zip> [shield-sdk.json]" >&2
  exit 1
fi
if [ -z "$meta_path" ]; then
  meta_path="$(dirname "$zip_path")/shield-sdk.json"
fi

if command -v sha256sum >/dev/null 2>&1; then
  sum="$(sha256sum "$zip_path" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  sum="$(shasum -a 256 "$zip_path" | awk '{print $1}')"
else
  echo "write-shield-sdk-json: sha256sum or shasum required" >&2
  exit 1
fi

size_bytes="$(wc -c <"$zip_path" | tr -d ' ')"

# shellcheck disable=SC2016
printf '%s\n' \
  "{\"version\":\"${version}\",\"filename\":\"shield-sdk.zip\",\"sha256\":\"${sum}\",\"sizeBytes\":${size_bytes}}" \
  >"$meta_path"

echo "write-shield-sdk-json: wrote $meta_path"