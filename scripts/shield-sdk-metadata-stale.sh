#!/usr/bin/env sh
# Exit 0 if deploy/sdk should be refreshed from GitHub Release; 1 if current zip+json look usable.
set -eu

root="${1:-.}"
zip_path="$root/deploy/sdk/shield-sdk.zip"
meta_path="$root/deploy/sdk/shield-sdk.json"
script_dir="$(cd "$(dirname "$0")" && pwd)"

if [ ! -s "$zip_path" ]; then
  exit 0
fi
if [ ! -s "$meta_path" ]; then
  exit 0
fi

ver=""
if [ -x "$script_dir/shield-sdk-meta-version.sh" ]; then
  ver="$("$script_dir/shield-sdk-meta-version.sh" "$meta_path")"
fi
case "$(printf '%s' "$ver" | tr '[:upper:]' '[:lower:]')" in
  '' | main | master | dev | head) exit 0 ;;
esac

sha="$(sed -n 's/.*"sha256"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$meta_path" | head -n 1)"
if [ -n "$sha" ]; then
  actual=""
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$zip_path" | awk '{print $1}')"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$zip_path" | awk '{print $1}')"
  fi
  if [ -n "$actual" ] && [ "$sha" != "$actual" ]; then
    exit 0
  fi
fi

exit 1