#!/usr/bin/env bash
# Deterministic Stage 2 binary builder & SHA-256 manifest verifier (L24).
# Usage:
#   ./scripts/build-stage2-release.sh [--arch amd64|arm64|all] [--out-dir DIR] [--write-manifest] [--verify]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ARCH="all"
OUT_DIR="$ROOT/build/stage2-release"
WRITE_MANIFEST=0
VERIFY=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --arch) ARCH="$2"; shift 2 ;;
    --out-dir) OUT_DIR="$2"; shift 2 ;;
    --write-manifest) WRITE_MANIFEST=1; shift ;;
    --verify) VERIFY=1; shift ;;
    *) echo "ERROR: unknown argument: $1" >&2; exit 1 ;;
  esac
done

mkdir -p "$OUT_DIR"
COMMIT="$(git -C "$ROOT" rev-parse HEAD)"
GOV="$(go version)"
echo "Building Stage 2 release binaries from commit: $COMMIT ($GOV)"

build_one() {
  local target_arch="$1"
  local out_bin="$OUT_DIR/esichaind-linux-${target_arch}"
  echo "  -> building esichaind-linux-${target_arch} ..."
  (
    cd "$ROOT"
    CGO_ENABLED=0 GOOS=linux GOARCH="$target_arch" \
      go build -trimpath -buildvcs=false -ldflags="-s -w" \
      -o "$out_bin" ./chain/cmd/esichaind
  )
}

case "$ARCH" in
  amd64) build_one amd64 ;;
  arm64) build_one arm64 ;;
  all)   build_one amd64; build_one arm64 ;;
  *) echo "ERROR: --arch must be amd64, arm64, or all (got $ARCH)" >&2; exit 1 ;;
esac

echo "=== Computed SHA-256 checksums ==="
(
  cd "$OUT_DIR"
  for f in esichaind-linux-amd64 esichaind-linux-arm64; do
    [ -f "$f" ] && sha256sum "$f"
  done
)

if [ "$WRITE_MANIFEST" -eq 1 ]; then
  if [ "$ARCH" != "all" ]; then
    echo "ERROR: --write-manifest requires --arch all" >&2
    exit 1
  fi
  (cd "$OUT_DIR" && sha256sum esichaind-linux-amd64 esichaind-linux-arm64) > "$ROOT/docs/stage2/SHA256SUMS.txt"
  echo "Updated $ROOT/docs/stage2/SHA256SUMS.txt"
fi

if [ "$VERIFY" -eq 1 ]; then
  echo "=== Verifying against $ROOT/docs/stage2/SHA256SUMS.txt ==="
  (cd "$OUT_DIR" && sha256sum -c "$ROOT/docs/stage2/SHA256SUMS.txt" --ignore-missing)
fi
