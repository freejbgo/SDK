#!/usr/bin/env sh
# Read shield-sdk.json "version" field (empty if missing).
set -eu
meta_path="${1:-}"
if [ -z "$meta_path" ] || [ ! -f "$meta_path" ]; then
  exit 0
fi
sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$meta_path" | head -1