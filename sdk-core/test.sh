#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.0}"
go test ./...
