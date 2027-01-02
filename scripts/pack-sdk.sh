#!/usr/bin/env sh
# Build the unified Shield SDK zip + sidecar metadata for console download.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
outdir="$root/deploy/sdk"
if [ -n "${SHIELD_SDK_MERGE_ZIP:-}" ]; then
  merge_dir="$(dirname "$SHIELD_SDK_MERGE_ZIP")"
  if [ -d "$merge_dir" ]; then
    outdir="$(cd "$merge_dir" && pwd)"
  fi
fi
mkdir -p "$outdir"

# Docker repack may mount the install tree read-only; invoke via sh when the file exists.
run_script() {
  script="$1"
  shift
  if [ -f "$script" ]; then
    sh "$script" "$@"
  fi
}

if ! command -v zip >/dev/null 2>&1; then
  echo "pack-sdk: zip command required"
  exit 1
fi

staging="$(mktemp -d)"
cleanup() { rm -rf "$staging"; }
trap cleanup EXIT HUP INT TERM

if [ -n "${SHIELD_SDK_MERGE_ZIP:-}" ] && [ -f "${SHIELD_SDK_MERGE_ZIP}" ]; then
  if ! command -v unzip >/dev/null 2>&1; then
    echo "pack-sdk: unzip required for SHIELD_SDK_MERGE_ZIP" >&2
    exit 1
  fi
  unzip -q -o "${SHIELD_SDK_MERGE_ZIP}" -d "$staging"
  export SHIELD_SDK_SKIP_MOBILE="${SHIELD_SDK_SKIP_MOBILE:-1}"
  echo "pack-sdk: merging mobile libs from ${SHIELD_SDK_MERGE_ZIP} (rebuild PC libs only)" >&2
else
  cp -r "$root/sdk-release/." "$staging/"
fi
# Customer zip: one integration guide only (no repo / CI / internal matrices).
rm -f \
  "$staging/docs/platform-integration.md" \
  "$staging/docs/mobile-unity-uniapp.md" \
  "$staging/docs/sdk-core-v2-clink.md"
mkdir -p "$staging/docs"
cp "$root/docs/sdk-integration-guide.md" "$staging/docs/sdk-integration-guide.md"
if [ -f "$root/scripts/stage-sdk-engine-bindings.sh" ]; then
  run_script "$root/scripts/stage-sdk-engine-bindings.sh" "$staging"
fi

meta_file="$outdir/shield-sdk.json"
if [ -z "${SHIELD_SDK_VERSION:-}" ] && [ -f "$meta_file" ] && [ -f "$root/scripts/shield-sdk-meta-version.sh" ]; then
  SHIELD_SDK_VERSION="$(sh "$root/scripts/shield-sdk-meta-version.sh" "$meta_file")"
fi
version="${SHIELD_SDK_VERSION:-dev}"
if [ "${PACK_SDK_SKIP_BUILD:-}" != "1" ] && [ -f "$root/scripts/build-sdk-release-binaries.sh" ]; then
  if ! run_script "$root/scripts/build-sdk-release-binaries.sh" "$staging"; then
    if [ -n "${PACK_SDK_CLINK_SO:-}" ] && [ -f "$PACK_SDK_CLINK_SO" ]; then
      mkdir -p "$staging/linux-x64"
      cp "$PACK_SDK_CLINK_SO" "$staging/linux-x64/libclink.so"
    elif [ "${SHIELD_SDK_ALLOW_EMPTY:-}" = "1" ]; then
      echo "pack-sdk: continuing with docs only (SHIELD_SDK_ALLOW_EMPTY=1)" >&2
    else
      echo "pack-sdk: binary build failed (need gcc/mingw; install.sh repacks PC via Docker)" >&2
      exit 1
    fi
  fi
elif [ -n "${PACK_SDK_CLINK_SO:-}" ] && [ -f "$PACK_SDK_CLINK_SO" ]; then
  mkdir -p "$staging/linux-x64"
  cp "$PACK_SDK_CLINK_SO" "$staging/linux-x64/libclink.so"
fi

if [ -f "$root/scripts/stage-sdk-engine-bindings.sh" ]; then
  run_script "$root/scripts/stage-sdk-engine-bindings.sh" "$staging" wire
fi

if [ -f "$root/scripts/overlay-sdk-customer-platform-docs.sh" ]; then
  run_script "$root/scripts/overlay-sdk-customer-platform-docs.sh" "$staging"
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