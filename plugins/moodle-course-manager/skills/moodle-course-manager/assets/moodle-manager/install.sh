#!/usr/bin/env bash
# install.sh — Build moodle-manager CLI from source.
#
# Usage:
#   ./install.sh [TARGET_DIR]
#
# TARGET_DIR defaults to ./bin. The directory is created if it does not exist.
# Requires Go 1.20+ on PATH. Fails clearly if go is unavailable.
# Safe to re-run: overwrites only its own moodle-manager binary.

set -euo pipefail

TARGET_DIR="${1:-./bin}"

# Check Go availability
if ! command -v go &>/dev/null; then
  echo "ERROR: 'go' is not installed or not on PATH." >&2
  echo "Install Go 1.20+ from https://go.dev/dl/ and retry." >&2
  exit 1
fi

# Verify Go version >= 1.20
GO_VERSION="$(go version | grep -oE 'go[0-9]+\.[0-9]+' | head -1)"
if [ -z "$GO_VERSION" ]; then
  echo "ERROR: unable to determine Go version from: $(go version)" >&2
  exit 1
fi

MAJOR="$(echo "$GO_VERSION" | cut -d. -f1 | tr -d 'go')"
MINOR="$(echo "$GO_VERSION" | cut -d. -f2)"
if [ "$MAJOR" -lt 1 ] || { [ "$MAJOR" -eq 1 ] && [ "$MINOR" -lt 20 ]; }; then
  echo "ERROR: Go 1.20+ is required (found $GO_VERSION)." >&2
  exit 1
fi

# Create target directory
mkdir -p "$TARGET_DIR"

# Resolve absolute path for the output binary
ABS_TARGET="$(cd "$TARGET_DIR" && pwd)/moodle-manager"

# Build from this script's directory (the asset directory)
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

echo "Building moodle-manager → $ABS_TARGET"
go build -o "$ABS_TARGET" .

echo "Done: $ABS_TARGET"
echo "Run with: $ABS_TARGET --help"
