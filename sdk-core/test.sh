#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"
go test ./... -count=2 -short
go test -tags devhttp ./... -count=2 -short -p 1
