#!/usr/bin/env bash
# TEST ONLY: stakes 300M ESI from the community bucket across the 3 local validators (100M each),
# so the local test network has a realistic share of coins staked (~25%) and the Earn screen shows a
# realistic reward estimate (~11-12%/yr) instead of a huge number caused by almost nothing being staked.
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"; source "$DIR/find-bin.sh"; KR="$DIR/data/keyring-home"
[ -f "$DIR/data/seed-stake.done" ] && { echo "already seeded"; exit 0; }
for i in 0 1 2; do
  V=$("$BIN" keys show "val$i" -a --bech val --keyring-backend test --home "$KR")
  "$BIN" tx staking delegate "$V" 100000000000000uesi --from community --chain-id esi-testnet-local --node tcp://127.0.0.1:26657 \
    --keyring-backend test --home "$KR" --gas auto --gas-adjustment 1.4 --gas-prices 0.005uesi -y -o json 2>/dev/null | python3 -c 'import sys,json;j=json.load(sys.stdin);print("delegate tx",j["txhash"],"code",j["code"])'
  sleep 5
done
touch "$DIR/data/seed-stake.done"
