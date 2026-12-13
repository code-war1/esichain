#!/usr/bin/env bash
# Creates a fresh 3-validator ESI Chain test network on this machine.
# The esichaind binary is found via $ESICHAIND, then ../../bin/esichaind, ../../build/esichaind, then PATH.
# By default the test keys and mnemonics are NOT written to disk; set ESI_SAVE_MNEMONICS=1 to save them (test only).
# TEST ONLY: keys use the unencrypted "test" keyring. Never reuse these keys for anything real.
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="${ESICHAIND:-}"
if [ -z "$BIN" ]; then
  if [ -x "$DIR/../../bin/esichaind" ]; then BIN="$DIR/../../bin/esichaind"
  elif [ -x "$DIR/../../build/esichaind" ]; then BIN="$DIR/../../build/esichaind"
  else BIN="$(command -v esichaind || true)"; fi
fi
[ -n "$BIN" ] && [ -x "$BIN" ] || { echo "esichaind not found. Build it: (go build -o build/esichaind ./chain/cmd/esichaind) or set ESICHAIND=/path/to/esichaind"; exit 1; }
CHAIN_ID="${CHAIN_ID:-esi-testnet-local}"
DATA="${ESI_TESTNET_DATA:-$DIR/data}"
KR="$DATA/keyring-home"
N=3
[ "$DATA" = "$DIR/data" ] && { "$DIR/stop.sh" >/dev/null 2>&1 || true; }
rm -rf "$DATA"; mkdir -p "$DATA"
[ "${ESI_SAVE_MNEMONICS:-0}" = 1 ] && mkdir -p "$DATA/mnemonics"
k() { "$BIN" keys "$@" --keyring-backend test --home "$KR"; }

for i in $(seq 0 $((N-1))); do
  "$BIN" init "node$i" --chain-id "$CHAIN_ID" --default-denom uesi --home "$DATA/node$i" >/dev/null 2>&1
done
H0="$DATA/node0"
for name in val0 val1 val2 faucet qr-rewards community early-supporters treasury team liquidity advisors; do
  if [ "${ESI_SAVE_MNEMONICS:-0}" = 1 ]; then k add "$name" --output json > "$DATA/mnemonics/$name.json" 2>&1
  else k add "$name" >/dev/null 2>&1; fi
done

python3 - "$DIR/allocation.json" "$KR" "$BIN" "$H0" <<'PY'
import json, subprocess, sys
alloc, kr, bin_, h0 = sys.argv[1:5]
a = json.load(open(alloc))
def addr(n): return subprocess.check_output([bin_, "keys", "show", n, "-a", "--keyring-backend", "test", "--home", kr]).decode().strip()
rows = [(k, v) for k, v in a["local_testnet_genesis_esi"].items() if not k.startswith("_")]
total = sum(e for _, e in rows)
assert total == 1_200_000_000, total
book = {}
for key, esi in rows:
    coins = str(esi * 1000000) + "uesi"
    if key == a["test_only_extra"]["key"]:
        coins = a["test_only_extra"]["amount"] + a["test_only_extra"]["denom"] + "," + coins
    book[key] = addr(key)
    subprocess.check_call([bin_, "genesis", "add-genesis-account", book[key], coins, "--home", h0, "--keyring-backend", "test"], stdout=subprocess.DEVNULL)
json.dump(book, open(h0 + "/../addresses.json", "w"), indent=1)
print("genesis accounts:", len(rows), "total ESI at genesis:", total)
PY

python3 - "$H0/config/genesis.json" <<'PY'
import json, sys
p = sys.argv[1]; g = json.load(open(p)); s = g["app_state"]
s["staking"]["params"]["bond_denom"] = "uesi"
s["staking"]["params"]["unbonding_time"] = "600s"
s["mint"]["params"]["mint_denom"] = "uesi"
s["mint"]["params"]["blocks_per_year"] = str(365*24*3600//2)
s["mint"]["minter"]["inflation"] = "0.031250000000000000"
s["distribution"]["params"]["community_tax"] = "0.020000000000000000"
s["slashing"]["params"]["signed_blocks_window"] = "1000"
s["slashing"]["params"]["downtime_jail_duration"] = "600s"
s["gov"]["params"]["min_deposit"] = [{"denom": "uesi", "amount": "1000000000"}]
s["gov"]["params"]["expedited_min_deposit"] = [{"denom": "uesi", "amount": "5000000000"}]
s["gov"]["params"]["voting_period"] = "300s"
s["gov"]["params"]["expedited_voting_period"] = "120s"
s["bank"]["denom_metadata"] = [
 {"description": "ESI Chain native coin", "base": "uesi", "display": "esi", "name": "ESI", "symbol": "ESI",
  "denom_units": [{"denom": "uesi", "exponent": 0}, {"denom": "esi", "exponent": 6}]},
 {"description": "TEST-ONLY fake stablecoin standing in for USDC.inj via IBC", "base": "ustable", "display": "tusdc", "name": "Test USDC", "symbol": "tUSDC",
  "denom_units": [{"denom": "ustable", "exponent": 0}, {"denom": "tusdc", "exponent": 6}]}]
json.dump(g, open(p, "w"), indent=1)
PY

mkdir -p "$H0/config/gentx"
for i in $(seq 0 $((N-1))); do
  H="$DATA/node$i"
  [ "$i" -ne 0 ] && cp "$H0/config/genesis.json" "$H/config/genesis.json"
  "$BIN" genesis gentx "val$i" 1000000000000uesi --chain-id "$CHAIN_ID" --moniker "esi-local-val$i" \
     --commission-rate 0.05 --commission-max-rate 0.20 --commission-max-change-rate 0.01 \
     --keyring-backend test --keyring-dir "$KR" --home "$H" --output-document "$H0/config/gentx/val$i.json" >/dev/null
done
"$BIN" genesis collect-gentxs --home "$H0" >/dev/null 2>&1
"$BIN" genesis validate-genesis --home "$H0"
cp "$H0/config/genesis.json" "$DATA/genesis.json"

PEERS=""
for i in $(seq 0 $((N-1))); do
  id=$("$BIN" comet show-node-id --home "$DATA/node$i"); PEERS="$PEERS${PEERS:+,}$id@127.0.0.1:$((26656+100*i))"
done
echo "$PEERS" > "$DATA/peers.txt"
for i in $(seq 0 $((N-1))); do
  H="$DATA/node$i"; cp "$DATA/genesis.json" "$H/config/genesis.json"
  python3 "$DIR/../scripts/set-config.py" "$H" --rpc $((26657+100*i)) --p2p $((26656+100*i)) --abci $((26658+100*i)) \
     --api $((1317+i)) --grpc $((9090+2*i)) --peers "$PEERS"
done
echo "Initialised $N validators. Chain ID: $CHAIN_ID"
echo "Node 0: RPC http://127.0.0.1:26657  REST http://127.0.0.1:1317"
