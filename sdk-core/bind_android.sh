#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ -z "${ANDROID_HOME:-}" ]]; then
  echo "ANDROID_HOME is required" >&2
  exit 1
fi
if ! command -v javac >/dev/null 2>&1; then
  echo "javac is required for gomobile bind" >&2
  exit 1
fi
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.10}"
LDFLAGS="${LDFLAGS:-}"
bind_args=(-target=android -androidapi 21 -o shield-mobile.aar)
if [[ -n "$LDFLAGS" ]]; then
  bind_args+=(-ldflags="$LDFLAGS")
fi
gomobile bind "${bind_args[@]}" ./mobile
