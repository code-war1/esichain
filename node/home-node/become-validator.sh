#!/usr/bin/env bash
# Optional: turn your synced ESI home node into a validator with one command.
# Read VALIDATOR_GUIDE.md first: a validator that goes offline gets jailed and loses a little stake.
set -euo pipefail
ENVF="${1:-$HOME/.esichain/node.env}"; . "$ENVF"
BIN="$ESI_HOME/bin/esichaind"; KB="${ESI_KEYRING_BACKEND:-file}"   # "file" = password-protected key
NODE="tcp://127.0.0.1:$RPC"; KEY="${ESI_KEY_NAME:-validator}"; STAKE_UESI="${ESI_STAKE_UESI:-1000000}"   # default 1 ESI
FAUCET="${ESI_FAUCET_URL:-}"
echo "Checking the node is synced..."
until curl -s "http://127.0.0.1:$RPC/status" | python3 -c 'import sys,json;sys.exit(0 if not json.load(sys.stdin)["result"]["sync_info"]["catching_up"] else 1)'; do echo "  still catching up, waiting 15 s"; sleep 15; done
if ! "$BIN" keys show "$KEY" --keyring-backend "$KB" --home "$ESI_HOME" >/dev/null 2>&1; then
  echo "Creating your validator key. WRITE DOWN the 24 secret words shown below and keep them offline."
  "$BIN" keys add "$KEY" --keyring-backend "$KB" --home "$ESI_HOME"
fi
ADDR=$("$BIN" keys show "$KEY" -a --keyring-backend "$KB" --home "$ESI_HOME")
VALOPER=$("$BIN" keys show "$KEY" -a --bech val --keyring-backend "$KB" --home "$ESI_HOME")
echo "$ADDR $VALOPER" > "$ESI_HOME/validator-address"
bal() { curl -s "http://127.0.0.1:$API/cosmos/bank/v1beta1/balances/$ADDR/by_denom?denom=uesi" | python3 -c 'import sys,json
try: print(json.load(sys.stdin)["balance"]["amount"])
except Exception: print(0)'; }
if [ "$(bal)" -lt $((STAKE_UESI+200000)) ]; then
  if [ -n "$FAUCET" ]; then echo "Asking the test faucet for coins..."; curl -s -X POST "$FAUCET/claim" -H 'content-type: application/json' -d "{\"address\":\"$ADDR\"}"; echo; sleep 6
  else echo "Your address $ADDR needs at least $(( (STAKE_UESI+200000) / 1000000 )) ESI. Get test coins, then run this again."; exit 1; fi
fi
PUB=$("$BIN" comet show-validator --home "$ESI_HOME")
cat > "$ESI_HOME/validator.json" <<EOF
{"pubkey": $PUB, "amount": "${STAKE_UESI}uesi", "moniker": "$(grep '^moniker' "$ESI_HOME/config/config.toml" | cut -d'"' -f2)",
 "commission-rate": "0.05", "commission-max-rate": "0.20", "commission-max-change-rate": "0.01", "min-self-delegation": "1"}
EOF
"$BIN" tx staking create-validator "$ESI_HOME/validator.json" --from "$KEY" --chain-id "$CHAIN_ID" --node "$NODE" \
  --keyring-backend "$KB" --home "$ESI_HOME" --gas auto --gas-adjustment 1.4 --gas-prices 0.005uesi -y -o json | tee "$ESI_HOME/create-validator.json"
sleep 6
echo; echo "Your validator: $VALOPER"
curl -s "http://127.0.0.1:$API/cosmos/staking/v1beta1/validators/$VALOPER" | python3 -c 'import sys,json;v=json.load(sys.stdin)["validator"];print("status:",v["status"],"jailed:",v["jailed"],"stake:",v["tokens"],"uesi")'
