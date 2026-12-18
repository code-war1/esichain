#!/usr/bin/env bash
# TEST ONLY: delegates 30M ESI from the 3-of-5 validator-delegation multisig pool to each local
# validator (90M ESI total across 3 validators) using 3 test signers (valdel-signer-1..3),
# exercising multi-sig signing and giving the local test network realistic staking participation.
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
source "$DIR/find-bin.sh"

DATA="${ESI_TESTNET_DATA:-$DIR/data}"
KR="$DATA/keyring-home"
CHAIN_ID="${CHAIN_ID:-esi-testnet-local}"
RPC="${ESI_RPC:-tcp://127.0.0.1:26657}"

[ -f "$DATA/seed-stake.done" ] && { echo "already seeded"; exit 0; }

POOL_ADDR=$("$BIN" keys show validator-delegation -a --keyring-backend test --home "$KR")
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

for H in "$DATA"/node*; do
  [ -d "$H" ] || continue
  idx=$(basename "$H" | tr -dc '0-9')
  V=$("$BIN" keys show "val$idx" -a --bech val --keyring-backend test --home "$KR")

  "$BIN" tx staking delegate "$V" 30000000000000uesi \
    --from "$POOL_ADDR" --chain-id "$CHAIN_ID" --node "$RPC" \
    --gas 250000 --gas-prices 0.005uesi --generate-only > "$TMP/unsigned.json"

  for s in 1 2 3; do
    "$BIN" tx sign "$TMP/unsigned.json" \
      --multisig "$POOL_ADDR" --from "valdel-signer-$s" \
      --chain-id "$CHAIN_ID" --node "$RPC" \
      --keyring-backend test --home "$KR" \
      --output-document "$TMP/sig$s.json" >/dev/null
  done

  "$BIN" tx multisign "$TMP/unsigned.json" validator-delegation \
    "$TMP/sig1.json" "$TMP/sig2.json" "$TMP/sig3.json" \
    --chain-id "$CHAIN_ID" --node "$RPC" \
    --keyring-backend test --home "$KR" > "$TMP/signed.json"

  "$BIN" tx broadcast "$TMP/signed.json" --node "$RPC" --chain-id "$CHAIN_ID" -o json 2>/dev/null \
    | python3 -c 'import sys,json;j=json.load(sys.stdin);print("multisig delegate val'"$idx"' tx",j["txhash"],"code",j["code"])'
  sleep 4
done

touch "$DATA/seed-stake.done"
