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

# Customer zip layout (2.x): per-platform README.txt + single integration guide.
if command -v unzip >/dev/null 2>&1; then
  list="$(unzip -l "$zip_path" 2>/dev/null || true)"
  if ! printf '%s\n' "$list" | grep -qF 'docs/sdk-integration-guide.md'; then
    exit 0
  fi
  for marker in \
    linux-x64/README.txt \
    cocos/README.txt \
    uni-app/README.txt \
    harmonyos/clink_entry/README.txt
  do
    if ! printf '%s\n' "$list" | grep -qF "$marker"; then
      exit 0
    fi
  done
fi

latest=""
if [ -x "$script_dir/github-latest-sdk-release-tag.sh" ]; then
  latest="$("$script_dir/github-latest-sdk-release-tag.sh" || true)"
fi
if [ -n "$latest" ] && [ -n "$ver" ] && [ "$ver" != "$latest" ]; then
  exit 0
fi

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