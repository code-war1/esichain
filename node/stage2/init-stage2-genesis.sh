#!/usr/bin/env bash
# Stage 2 4-validator genesis workflow (L22).
# Preserves approved Master Brief tokenomics EXACTLY:
#   - 1,200,000,000 ESI (1,200,000,000,000,000 uesi) genesis supply, 0 unassigned
#   - 300M Ecosystem, 240M Treasury (3-of-5 Option B), 210M Community (190M+10M+10M),
#     150M Investor Reserve, 120M Founder, 60M Liquidity Reserve,
#     120M Validator Delegation (115.6M multisig pool + 4 x 1.1M val0..val3)
#   - 4 genesis validator gentxs (1,000,000 ESI each = 25% equal voting power)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BIN="${ESI_BIN:-$ROOT/build/esichaind}"
[ -x "$BIN" ] || { echo "ERROR: $BIN not found or not executable" >&2; exit 1; }

OUT_DIR="${ESI_STAGE2_GENESIS_DIR:-}"
CLEANUP=0
if [ -z "$OUT_DIR" ]; then
  OUT_DIR="$(mktemp -d)"
  CLEANUP=1
  trap 'rm -rf "$OUT_DIR"' EXIT
fi

CHAIN_ID="${CHAIN_ID:-esi-stage2-private}"
PROFILE="${ESI_PROFILE:-testnet}"

echo "=== Generating 4-validator Stage 2 genesis ($CHAIN_ID, profile=$PROFILE) ==="
CHAIN_ID="$CHAIN_ID" \
ESI_VALIDATORS=4 \
ESI_PROFILE="$PROFILE" \
ESI_TESTNET_DATA="$OUT_DIR" \
ESI_ALLOCATION_FILE="$ROOT/node/stage2/allocation-stage2.json" \
BIN="$BIN" \
  bash "$ROOT/node/testnet/init.sh"

echo "=== Validating genesis with esichaind ==="
"$BIN" genesis validate-genesis --home "$OUT_DIR/node0"

echo "=== Verifying exact tokenomics, 4 gentxs, vesting, esistate & multisigs ==="
python3 "$ROOT/node/testnet/verify-genesis.py" "$OUT_DIR" \
  --bin "$BIN" \
  --profile "$PROFILE" \
  --expected-validators 4

if [ "$CLEANUP" -eq 0 ]; then
  echo "Stage 2 4-validator genesis written to: $OUT_DIR/genesis.json"
fi
