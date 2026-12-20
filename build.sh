#!/usr/bin/env bash
# Builds a release binary into bin/linux, or the application into bin/macos on
# a Mac.
set -euo pipefail

cd "$(dirname "$0")"

if [[ "$(uname -s)" == Darwin ]]; then
	exec packaging/macos/build-app.sh
fi

mkdir -p bin/linux
go build -trimpath -ldflags "-s -w" -o bin/linux/pdx-flag-builder ./cmd/pdx-flag-builder

echo "built bin/linux/pdx-flag-builder"
