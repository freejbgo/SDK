#!/usr/bin/env sh
# Ensure every platform directory in the SDK zip has customer README(s) and cocos samples.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
target="${1:-}"

if [ -z "$target" ]; then
  echo "overlay-sdk-customer-platform-docs: usage: $0 <staging-dir>" >&2
  exit 1
fi

cp "$root/sdk-release/README.md" "$target/README.md"

for sub in linux-x64 windows android ios uni-app; do
  mkdir -p "$target/$sub"
  for f in README.md README.txt; do
    if [ -f "$root/sdk-release/$sub/$f" ]; then
      cp "$root/sdk-release/$sub/$f" "$target/$sub/$f"
    fi
  done
done

mkdir -p "$target/cocos"
cp -a "$root/sdk-release/cocos/." "$target/cocos/"

mkdir -p "$target/uni-app"
if [ -f "$root/sdk-release/uni-app/README.txt" ]; then
  cp "$root/sdk-release/uni-app/README.txt" "$target/uni-app/README.txt"
fi

echo "overlay-sdk-customer-platform-docs: platform READMEs under $target"