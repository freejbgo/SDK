#!/usr/bin/env sh
# Fail if shield-sdk.zip text files still contain internal dev references.
set -eu

zip="${1:-}"
if [ -z "$zip" ] || [ ! -f "$zip" ]; then
  echo "verify-sdk-zip-customer-leaks: usage: $0 <shield-sdk.zip>" >&2
  exit 1
fi
if ! command -v unzip >/dev/null 2>&1; then
  echo "verify-sdk-zip-customer-leaks: unzip required" >&2
  exit 1
fi

tmpdir="$(mktemp -d)"
cleanup() { rm -rf "$tmpdir"; }
trap cleanup EXIT HUP INT TERM

unzip -q "$zip" -d "$tmpdir"

pattern='P9[0-9]{2}|platform-integration|sdk-core/|github\.com/freejbgo|demo/|施工|§15'
hits=""

if command -v rg >/dev/null 2>&1; then
  hits="$(rg -n \
    -e 'P9[0-9]{2}' \
    -e 'platform-integration' \
    -e 'sdk-core/' \
    -e 'github\.com/freejbgo' \
    -e 'demo/' \
    -e '施工' \
    -e '§15' \
    "$tmpdir" \
    --glob '*.md' --glob '*.txt' --glob '*.dart' --glob '*.kt' --glob '*.kts' \
    --glob '*.cs' --glob '*.ets' --glob '*.cpp' --glob '*.mm' --glob '*.gradle' \
    --glob '*.podspec' --glob '*.json5' \
    --glob '!**/LaunchImage.imageset/README.md' \
    2>/dev/null || true)"
else
  find "$tmpdir" -type f \( \
    -name '*.md' -o -name '*.txt' -o -name '*.dart' -o -name '*.kt' -o -name '*.kts' \
    -o -name '*.cs' -o -name '*.ets' -o -name '*.cpp' -o -name '*.mm' -o -name '*.gradle' \
    -o -name '*.podspec' -o -name '*.json5' \
    \) ! -path '*/LaunchImage.imageset/README.md' | while IFS= read -r f; do
    if grep -nE "$pattern" "$f" >/dev/null 2>&1; then
      grep -nE "$pattern" "$f" | sed "s|^|${f}:|"
    fi
  done >"${tmpdir}.leaks" || true
  hits="$(cat "${tmpdir}.leaks" 2>/dev/null || true)"
  rm -f "${tmpdir}.leaks"
fi

if [ -n "$hits" ]; then
  echo "verify-sdk-zip-customer-leaks: forbidden internal references in zip:" >&2
  printf '%s\n' "$hits" >&2
  exit 1
fi

echo "verify-sdk-zip-customer-leaks: ok"