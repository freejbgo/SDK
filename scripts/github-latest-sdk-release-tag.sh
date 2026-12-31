#!/usr/bin/env sh
# Print the newest published GitHub Release tag (e.g. v1.0.0). Empty on failure.
set -eu

api="${SHIELD_GITHUB_RELEASES_API:-https://api.github.com/repos/freejbgo/SDK/releases/latest}"

if ! command -v curl >/dev/null 2>&1; then
  exit 0
fi

curl -fsSL --connect-timeout 15 --max-time "${SHIELD_CURL_MAX_TIME:-120}" \
  -H "Accept: application/vnd.github+json" \
  "$api" 2>/dev/null \
  | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' \
  | head -n 1