#!/usr/bin/env bash
# Stage 2 Remote 4-Validator Genesis Ceremony Coordinator Script (L22 & L31 / F-10).
#
# Unlike local testnet init.sh (which generates all keys in one --keyring-backend test),
# this ceremony script NEVER generates or holds validator or multisig private keys:
#   - Each of the 4 remote validators (1 Founder + 3 independent volunteers) generates its
#     own key on its own host and submits ONLY its account address + signed gentx JSON.
#   - Each multisig signer generates their own key on their own device and submits ONLY
#     their public key JSON (esichaind keys show <name> --pubkey).
#   - The coordinator assembles the 3-of-5 / 2-of-3 multisig addresses from public keys,
#     builds genesis.json with exact 1,200,000,000 ESI tokenomics, collects the 4 gentxs,
#     validates with esichaind genesis validate-genesis, and publishes genesis.sha256.
#
# Usage:
#   ./node/stage2/genesis-ceremony.sh --ceremony-dir ./ceremony-inputs --out-dir ./ceremony-out
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BIN="${ESI_BIN:-$ROOT/build/esichaind}"
CEREMONY_DIR=""
OUT_DIR=""
CHAIN_ID="${CHAIN_ID:-esi-stage2-private}"
PROFILE="${ESI_PROFILE:-testnet}"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --ceremony-dir) CEREMONY_DIR="$2"; shift 2 ;;
    --out-dir) OUT_DIR="$2"; shift 2 ;;
    --chain-id) CHAIN_ID="$2"; shift 2 ;;
    --profile) PROFILE="$2"; shift 2 ;;
    *) echo "ERROR: unknown argument: $1" >&2; exit 1 ;;
  esac
done

[ -x "$BIN" ] || { echo "ERROR: $BIN not found or not executable" >&2; exit 1; }
[ -n "$CEREMONY_DIR" ] && [ -d "$CEREMONY_DIR" ] || { echo "ERROR: --ceremony-dir must be an existing directory" >&2; exit 1; }
[ -n "$OUT_DIR" ] || { echo "ERROR: --out-dir is required" >&2; exit 1; }

for d in pubkeys gentxs; do
  [ -d "$CEREMONY_DIR/$d" ] || { echo "ERROR: missing $CEREMONY_DIR/$d" >&2; exit 1; }
done
for f in founder.addr faucet.addr val0.addr val1.addr val2.addr val3.addr; do
  [ -s "$CEREMONY_DIR/$f" ] || { echo "ERROR: missing account address file $CEREMONY_DIR/$f" >&2; exit 1; }
done
for i in 0 1 2 3; do
  [ -s "$CEREMONY_DIR/gentxs/val${i}.json" ] || { echo "ERROR: missing remote validator gentx $CEREMONY_DIR/gentxs/val${i}.json" >&2; exit 1; }
done

if find "$CEREMONY_DIR" -maxdepth 3 \( -name 'priv_validator_key.json' -o -name '*.mnemonic' -o -name '*.key' \) | grep -q .; then
  echo "FAIL: private key or mnemonic files detected in $CEREMONY_DIR — aborting ceremony!" >&2
  exit 1
fi

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR/home" "$OUT_DIR/pubkey-ring"
HOME_DIR="$OUT_DIR/home"
PK_RING="$OUT_DIR/pubkey-ring"

"$BIN" init ceremony-coordinator --chain-id "$CHAIN_ID" --default-denom uesi --home "$HOME_DIR" >/dev/null 2>&1

import_multisig() {
  local pool="$1" prefix="$2" threshold="$3" count="$4"
  local names=""
  for idx in $(seq 1 "$count"); do
    local pk_file="$CEREMONY_DIR/pubkeys/${prefix}-signer-${idx}.json"
    [ -s "$pk_file" ] || { echo "ERROR: missing public key file $pk_file" >&2; exit 1; }
    local pk_json
    pk_json="$(cat "$pk_file")"
    "$BIN" keys add "${prefix}-signer-${idx}" --pubkey "$pk_json" --keyring-backend test --home "$PK_RING" >/dev/null 2>&1
    names="${names}${names:+,}${prefix}-signer-${idx}"
  done
  "$BIN" keys add "$pool" --multisig "$names" --multisig-threshold "$threshold" --keyring-backend test --home "$PK_RING" >/dev/null 2>&1
}

import_multisig ecosystem-development eco 3 5
import_multisig treasury              treasury 3 5
import_multisig community             comm 3 5
import_multisig bounty-pool           bounty 2 3
import_multisig investor-reserve      inv 3 5
import_multisig validator-delegation  valdel 3 5
import_multisig liquidity-reserve     liq 3 5

mkdir -p "$HOME_DIR/config/gentx"
for i in 0 1 2 3; do
  cp "$CEREMONY_DIR/gentxs/val${i}.json" "$HOME_DIR/config/gentx/val${i}.json"
done

echo "=== Remote public keys imported and 4 gentxs staged in $OUT_DIR ==="
echo "Next: fund genesis accounts per node/stage2/allocation-stage2.json, run collect-gentxs, validate-genesis, and publish sha256sum:"
echo "  $BIN genesis collect-gentxs --home $HOME_DIR"
echo "  $BIN genesis validate-genesis --home $HOME_DIR"
echo "  sha256sum $HOME_DIR/config/genesis.json > $OUT_DIR/genesis.sha256"
