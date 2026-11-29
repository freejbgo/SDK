#!/usr/bin/env bash
# Optional dev gate: shellcheck scripts/, deploy/, proof/ top-level *.sh and install.sh.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if ! command -v shellcheck >/dev/null 2>&1; then
  echo "shellcheck: not installed; skip (install from https://github.com/koalaman/shellcheck)" >&2
  exit 0
fi

mapfile -t files < <(find scripts deploy proof -maxdepth 1 -type f -name '*.sh' | sort)
if [[ -f install.sh ]]; then
  files+=(install.sh)
fi
if [[ -f node.sh ]]; then
  files+=(node.sh)
fi
shellcheck -S style "${files[@]}"
echo "shellcheck ok (${#files[@]} files)"
bash ./install.sh --self-test
bash ./node.sh --self-test
