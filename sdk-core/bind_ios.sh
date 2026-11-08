#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ "$(uname -s)" != Darwin ]]; then
  echo "iOS bind requires macOS with Xcode (P746)" >&2
  exit 1
fi
if ! command -v xcrun >/dev/null 2>&1; then
  echo "xcrun not found; install Xcode command line tools" >&2
  exit 1
fi
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"
LDFLAGS="${LDFLAGS:-}"
bind_args=(-target=ios,iossimulator -iosversion 13 -o ShieldMobile.xcframework)
if [[ -n "$LDFLAGS" ]]; then
  bind_args+=(-ldflags="$LDFLAGS")
fi
gomobile bind "${bind_args[@]}" ./mobile
