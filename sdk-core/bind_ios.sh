#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.0}"
gomobile bind -target=ios,iossimulator -iosversion 13 -o ShieldMobile.xcframework ./mobile
