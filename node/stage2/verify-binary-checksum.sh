#!/usr/bin/env bash
# Verifies an installed esichaind binary against docs/stage2/SHA256SUMS.txt (L24).
# Exits non-zero and refuses to proceed if the SHA-256 checksum does not match.
# Usage: bash node/stage2/verify-binary-checksum.sh [/usr/local/bin/esichaind] [amd64|arm64]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BIN_PATH="${1:-/usr/local/bin/esichaind}"
ARCH="${2:-}"
MANIFEST="${ESI_SHA256_MANIFEST:-$ROOT/docs/stage2/SHA256SUMS.txt}"

if [ -z "$ARCH" ]; then
  case "$(uname -m)" in
    x86_64|amd64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *) echo "ERROR: unsupported architecture $(uname -m); pass amd64 or arm64 explicitly" >&2; exit 1 ;;
  esac
fi

[ -x "$BIN_PATH" ] || { echo "ERROR: binary not found or not executable: $BIN_PATH" >&2; exit 1; }
[ -f "$MANIFEST" ] || { echo "ERROR: checksum manifest not found: $MANIFEST" >&2; exit 1; }

TARGET_NAME="esichaind-linux-${ARCH}"
EXPECTED="$(awk -v name="$TARGET_NAME" '$2 == name { print $1 }' "$MANIFEST")"
if [ -z "$EXPECTED" ]; then
  echo "ERROR: no checksum entry for $TARGET_NAME in $MANIFEST" >&2
  exit 1
fi

ACTUAL="$(sha256sum "$BIN_PATH" | awk '{ print $1 }')"
if [ "$ACTUAL" != "$EXPECTED" ]; then
  echo "FAIL: SHA-256 mismatch for $BIN_PATH ($TARGET_NAME)!" >&2
  echo "  Expected: $EXPECTED" >&2
  echo "  Actual  : $ACTUAL" >&2
  echo "Refusing to start node with unverified binary." >&2
  exit 1
fi

echo "PASS: $BIN_PATH matches published $TARGET_NAME SHA-256 ($ACTUAL)"
