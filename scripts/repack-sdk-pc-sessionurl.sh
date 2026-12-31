#!/bin/sh
# Re-link Win/Linux libs in deploy/sdk/shield-sdk.zip with a new SessionURL (on the main-control host).
# Invoked as `sh` from the control container (Alpine).
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
zip_path="${SHIELD_SDK_PACKAGE_PATH:-$root/deploy/sdk/shield-sdk.zip}"
json_path="${SHIELD_SDK_JSON_PATH:-$(dirname "$zip_path")/shield-sdk.json}"
session_url="${1:-${SHIELD_SDK_SESSION_URL:-}}"

if [ -z "$session_url" ] && [ -n "${SHIELD_CONSOLE_PUBLIC_URL:-}" ]; then
  # shellcheck disable=SC1091
  . "$root/scripts/sdk-session-url.sh"
  session_url=$(sdk_session_url_from_console_public_url "$SHIELD_CONSOLE_PUBLIC_URL") || true
fi

if [ -z "$session_url" ]; then
  echo "repack-sdk-pc-sessionurl: set SHIELD_SDK_SESSION_URL or SHIELD_CONSOLE_PUBLIC_URL or pass URL argument" >&2
  exit 1
fi

if [ ! -s "$zip_path" ]; then
  echo "repack-sdk-pc-sessionurl: missing $zip_path" >&2
  exit 1
fi

export SHIELD_SDK_SESSION_URL="$session_url"
export SHIELD_SDK_MERGE_ZIP="$zip_path"
export SHIELD_SDK_SKIP_MOBILE=1

echo "==> 重链 PC SDK SessionURL（覆盖 $zip_path）: $session_url"

if command -v docker >/dev/null 2>&1; then
  zip_dir="$(cd "$(dirname "$zip_path")" && pwd)"
  zip_base="$(basename "$zip_path")"
  # When this script runs inside the control container, docker -v sources are host paths.
  docker_src_root="${SHIELD_HOST_INSTALL_ROOT:-$root}"
  docker_zip_dir="${SHIELD_HOST_SDK_OUT_DIR:-$zip_dir}"
  go_image=golang:1.26.12-alpine
  # configure-docker-mirror.sh is bash-only; control Alpine image has sh, not bash.
  if command -v bash >/dev/null 2>&1 && [ -f "$root/deploy/configure-docker-mirror.sh" ]; then
  # shellcheck disable=SC1091
    bash -c '. "$1/deploy/configure-docker-mirror.sh" && shield_docker_pull "$2"' bash "$root" "$go_image"
  else
    docker pull "$go_image"
  fi
  docker run --rm \
    -v "$docker_src_root:/src:ro" \
    -v "$docker_zip_dir:/sdk-out:rw" \
    -w /src \
    -e "SHIELD_SDK_SESSION_URL=${SHIELD_SDK_SESSION_URL}" \
    -e "SHIELD_SDK_MERGE_ZIP=/sdk-out/$zip_base" \
    -e "SHIELD_SDK_SKIP_MOBILE=1" \
    "$go_image" sh -ce '
      apk add --no-cache zip unzip build-base mingw-w64-gcc
      chmod +x scripts/pack-sdk.sh scripts/build-sdk-release-binaries.sh scripts/stage-sdk-engine-bindings.sh \
        scripts/overlay-sdk-customer-platform-docs.sh scripts/sanitize-sdk-staging-customer.sh \
        scripts/write-shield-sdk-json.sh scripts/verify-sdk-zip-customer-leaks.sh
      export GOTOOLCHAIN=go1.26.12 CGO_ENABLED=1
      (cd sdk-core && go mod download)
      ./scripts/pack-sdk.sh
    '
elif [ -x "$root/scripts/pack-sdk.sh" ] && command -v go >/dev/null 2>&1 && command -v gcc >/dev/null 2>&1; then
  (cd "$root" && ./scripts/pack-sdk.sh)
else
  echo "repack-sdk-pc-sessionurl: need Docker or host Go+gcc" >&2
  exit 1
fi

if [ -x "$root/scripts/write-shield-sdk-json.sh" ]; then
  SHIELD_SDK_VERSION="${SHIELD_SDK_VERSION:-}" \
    "$root/scripts/write-shield-sdk-json.sh" "$zip_path" "$json_path"
fi

if [ -x "$root/scripts/verify-sdk-zip-contents.sh" ]; then
  "$root/scripts/verify-sdk-zip-contents.sh" "$zip_path"
fi

echo "==> 完成。控制台下载的将为此文件（同名替换，sha256 已更新）。"