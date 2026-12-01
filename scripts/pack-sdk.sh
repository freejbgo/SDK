#!/usr/bin/env sh
# Build the unified Shield SDK zip + sidecar metadata for console download.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
outdir="$root/deploy/sdk"
mkdir -p "$outdir"

if ! command -v zip >/dev/null 2>&1; then
  echo "pack-sdk: zip command required"
  exit 1
fi

staging="$(mktemp -d)"
cleanup() { rm -rf "$staging"; }
trap cleanup EXIT HUP INT TERM

cp -r "$root/sdk-release/." "$staging/"
mkdir -p "$staging/docs"
cp "$root/docs/platform-integration.md" "$staging/docs/platform-integration.md"
cp "$root/docs/sdk-core-v2-clink.md" "$staging/docs/sdk-core-v2-clink.md"

version="${SHIELD_SDK_VERSION:-dev}"
if [ -n "${PACK_SDK_CLINK_SO:-}" ] && [ -f "$PACK_SDK_CLINK_SO" ]; then
  mkdir -p "$staging/linux-x64"
  cp "$PACK_SDK_CLINK_SO" "$staging/linux-x64/libclink.so"
fi

zip_path="$outdir/shield-sdk.zip"
rm -f "$zip_path"
(
  cd "$staging"
  zip -r -q "$zip_path" .
)

if command -v sha256sum >/dev/null 2>&1; then
  sum="$(sha256sum "$zip_path" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  sum="$(shasum -a 256 "$zip_path" | awk '{print $1}')"
else
  echo "pack-sdk: sha256sum or shasum required"
  exit 1
fi

size_bytes="$(wc -c <"$zip_path" | tr -d ' ')"

# shellcheck disable=SC2016
printf '%s\n' \
  "{\"version\":\"${version}\",\"filename\":\"shield-sdk.zip\",\"sha256\":\"${sum}\",\"sizeBytes\":${size_bytes}}" \
  >"$outdir/shield-sdk.json"

echo "pack-sdk: wrote $zip_path (${size_bytes} bytes, version=${version})"