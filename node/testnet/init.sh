#!/usr/bin/env bash
# Creates a fresh ESI Chain local test network matching the 18 Dec 2026 Master Brief.
# - 1,500,000,000 ESI max supply: 1,200,000,000 ESI at genesis + 300,000,000 ESI x/mint reserve (0 unassigned).
# - PeriodicVestingAccount (12-month cliff + 36 equal monthly unlocks) for Founder, Treasury (Option B 3-of-5),
#   Investor reserve, and Ecosystem development.
# - 3-of-5 multi-signature pools (Ecosystem, Treasury, Community, Validator delegation, Investor, Liquidity)
#   and 2-of-3 multi-signature Bug Bounty sub-wallet inside Community.
# - Confirmed governance params: 7d voting (604800s), 10,000 ESI min deposit, 50,000 ESI expedited min deposit.
# - TEST ONLY: all keys use the unencrypted "test" keyring. Never reuse these keys for anything real.
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
source "$DIR/find-bin.sh"

CHAIN_ID="${CHAIN_ID:-esi-testnet-local}"
DATA="${ESI_TESTNET_DATA:-$DIR/data}"
KR="$DATA/keyring-home"
N="${ESI_VALIDATORS:-3}"
BOUNTY_POOL_ESI="${ESI_BOUNTY_POOL_ESI:-10000000}"
PROFILE="${ESI_PROFILE:-testnet}"
PROFILE_FILE="$DIR/../profiles/${PROFILE}.json"
if [ ! -f "$PROFILE_FILE" ]; then
  echo "ERROR: unknown ESI_PROFILE='$PROFILE' (missing $PROFILE_FILE)" >&2
  exit 1
fi
if [[ "$PROFILE" == *DRAFT* ]]; then
  echo "WARNING: Using DRAFT parameter profile ($PROFILE_FILE) — NOT FOR PRODUCTION (dry-run / genesis check only)" >&2
fi
BASE_RPC_PORT="${ESI_BASE_RPC_PORT:-26657}"
BASE_P2P_PORT="${ESI_BASE_P2P_PORT:-26656}"
BASE_ABCI_PORT="${ESI_BASE_ABCI_PORT:-26658}"
BASE_API_PORT="${ESI_BASE_API_PORT:-1317}"
BASE_GRPC_PORT="${ESI_BASE_GRPC_PORT:-9090}"

if [ "$N" -lt 1 ] || [ "$N" -gt 4 ]; then
  echo "ESI_VALIDATORS must be between 1 and 4 (got $N)" >&2
  exit 1
fi

if [ -n "${ESI_ALLOCATION_FILE:-}" ]; then
  ALLOC_FILE="$ESI_ALLOCATION_FILE"
elif [ "$N" -eq 4 ]; then
  ALLOC_FILE="$DIR/../stage2/allocation-stage2.json"
else
  ALLOC_FILE="$DIR/allocation.json"
fi
if [ ! -f "$ALLOC_FILE" ]; then
  echo "ERROR: allocation file not found: $ALLOC_FILE" >&2
  exit 1
fi

[ "$DATA" = "$DIR/data" ] && { "$DIR/stop.sh" >/dev/null 2>&1 || true; }
rm -rf "$DATA"; mkdir -p "$DATA"
[ "${ESI_SAVE_MNEMONICS:-0}" = 1 ] && mkdir -p "$DATA/mnemonics"

k() { "$BIN" keys "$@" --keyring-backend test --home "$KR"; }

add_key() {
  local name="$1"
  if [ "${ESI_SAVE_MNEMONICS:-0}" = 1 ]; then
    k add "$name" --output json > "$DATA/mnemonics/$name.json" 2>&1
  else
    k add "$name" >/dev/null 2>&1
  fi
}

for i in $(seq 0 $((N-1))); do
  "$BIN" init "node$i" --chain-id "$CHAIN_ID" --default-denom uesi --home "$DATA/node$i" >/dev/null 2>&1
done
H0="$DATA/node0"

# 1. Single test keys (validators, faucet, founder)
VAL_KEYS="val0 val1 val2"
if [ "$N" -eq 4 ]; then
  VAL_KEYS="val0 val1 val2 val3"
fi
for name in $VAL_KEYS faucet founder; do
  add_key "$name"
done

# 2. Multi-sig signer keys (TEST ONLY)
for prefix in eco treasury comm inv valdel liq; do
  for idx in 1 2 3 4 5; do
    add_key "${prefix}-signer-${idx}"
  done
done
for idx in 1 2 3; do
  add_key "bounty-signer-${idx}"
done

# 3. Create 3-of-5 and 2-of-3 multi-signature keys
k add ecosystem-development --multisig "eco-signer-1,eco-signer-2,eco-signer-3,eco-signer-4,eco-signer-5" --multisig-threshold 3 >/dev/null 2>&1
k add treasury              --multisig "treasury-signer-1,treasury-signer-2,treasury-signer-3,treasury-signer-4,treasury-signer-5" --multisig-threshold 3 >/dev/null 2>&1
k add community             --multisig "comm-signer-1,comm-signer-2,comm-signer-3,comm-signer-4,comm-signer-5" --multisig-threshold 3 >/dev/null 2>&1
k add bounty-pool           --multisig "bounty-signer-1,bounty-signer-2,bounty-signer-3" --multisig-threshold 2 >/dev/null 2>&1
k add investor-reserve      --multisig "inv-signer-1,inv-signer-2,inv-signer-3,inv-signer-4,inv-signer-5" --multisig-threshold 3 >/dev/null 2>&1
k add validator-delegation  --multisig "valdel-signer-1,valdel-signer-2,valdel-signer-3,valdel-signer-4,valdel-signer-5" --multisig-threshold 3 >/dev/null 2>&1
k add liquidity-reserve     --multisig "liq-signer-1,liq-signer-2,liq-signer-3,liq-signer-4,liq-signer-5" --multisig-threshold 3 >/dev/null 2>&1

# 4. Add genesis accounts & convert vested pools to PeriodicVestingAccount
python3 - "$ALLOC_FILE" "$PROFILE_FILE" "$KR" "$BIN" "$H0" "$BOUNTY_POOL_ESI" <<'PY'
import datetime, json, subprocess, sys

alloc_path, profile_path, kr, bin_, h0, bounty_esi_str = sys.argv[1:7]
prof = json.load(open(profile_path))
bounty_esi = int(bounty_esi_str)
if bounty_esi < 0 or bounty_esi > 200_000_000:
    raise SystemExit(f"ESI_BOUNTY_POOL_ESI out of range (0..200000000): {bounty_esi}")

a = json.load(open(alloc_path))
vsched = a["vesting_schedule"]
cliff_seconds = int(vsched["cliff_seconds"])      # 31536000 (365 days)
unlock_months = int(vsched["unlock_months"])      # 36
period_seconds = int(vsched["period_seconds"])    # 2628000 (365*86400/12)

def addr(name):
    return subprocess.check_output(
        [bin_, "keys", "show", name, "-a", "--keyring-backend", "test", "--home", kr]
    ).decode().strip()

# Build resolved account list (adjusting community / bounty-pool if ESI_BOUNTY_POOL_ESI overridden)
accounts = []
for row in a["genesis_accounts"]:
    item = dict(row)
    if item["name"] == "bounty-pool":
        item["esi"] = bounty_esi
    elif item["name"] == "community":
        item["esi"] = 210_000_000 - 10_000_000 - bounty_esi
    accounts.append(item)

total_esi = sum(item["esi"] for item in accounts)
assert total_esi == 1_200_000_000, f"expected 1,200,000,000 ESI at genesis, got {total_esi}"

book = {}
vesting_targets = {}
for item in accounts:
    name = item["name"]
    address = addr(name)
    uesi = item["esi"] * 1_000_000
    book[name] = {
        "address": address,
        "bucket": item["bucket"],
        "esi": item["esi"],
        "uesi": str(uesi),
        "control": item["control"],
        "vesting": item["vesting"],
    }
    if uesi > 0:
        subprocess.check_call(
            [bin_, "genesis", "add-genesis-account", address, f"{uesi}uesi", "--home", h0, "--keyring-backend", "test"],
            stdout=subprocess.DEVNULL,
        )
    if item["vesting"] == "periodic_12m_cliff_36m_monthly":
        vesting_targets[address] = (name, uesi)

# Patch genesis.json: convert vested BaseAccounts into PeriodicVestingAccounts + apply brief params
gen_path = f"{h0}/config/genesis.json"
g = json.load(open(gen_path))
gen_time_str = g["genesis_time"]
if gen_time_str.endswith("Z"):
    gen_dt = datetime.datetime.fromisoformat(gen_time_str[:-1] + "+00:00")
else:
    gen_dt = datetime.datetime.fromisoformat(gen_time_str)
genesis_unix = int(gen_dt.timestamp())

start_time = genesis_unix + cliff_seconds
end_time = start_time + unlock_months * period_seconds

new_auth_accounts = []
converted = 0
for acc in g["app_state"]["auth"]["accounts"]:
    acc_addr = acc.get("address")
    if acc_addr in vesting_targets:
        name, uesi = vesting_targets[acc_addr]
        base_tranche = uesi // unlock_months
        remainder = uesi - base_tranche * (unlock_months - 1)
        periods = []
        for idx in range(unlock_months):
            amt = remainder if idx == unlock_months - 1 else base_tranche
            periods.append({
                "length": str(period_seconds),
                "amount": [{"denom": "uesi", "amount": str(amt)}],
            })
        assert sum(int(p["amount"][0]["amount"]) for p in periods) == uesi
        pva = {
            "@type": "/cosmos.vesting.v1beta1.PeriodicVestingAccount",
            "base_vesting_account": {
                "base_account": {
                    "address": acc_addr,
                    "pub_key": acc.get("pub_key", None),
                    "account_number": acc.get("account_number", "0"),
                    "sequence": acc.get("sequence", "0"),
                },
                "original_vesting": [{"denom": "uesi", "amount": str(uesi)}],
                "delegated_free": [],
                "delegated_vesting": [],
                "end_time": str(end_time),
            },
            "start_time": str(start_time),
            "vesting_periods": periods,
        }
        new_auth_accounts.append(pva)
        converted += 1
    else:
        new_auth_accounts.append(acc)

assert converted == len(vesting_targets), f"converted {converted} != expected {len(vesting_targets)}"
g["app_state"]["auth"]["accounts"] = new_auth_accounts

g.setdefault("consensus", {}).setdefault("params", {}).setdefault("block", {})
g["consensus"]["params"]["block"]["max_bytes"] = str(prof["consensus"]["block"]["max_bytes"])
g["consensus"]["params"]["block"]["max_gas"] = str(prof["consensus"]["block"]["max_gas"])

s = g["app_state"]
s["staking"]["params"]["bond_denom"] = prof["staking"]["bond_denom"]
s["staking"]["params"]["unbonding_time"] = prof["staking"]["unbonding_time"]
s["mint"]["params"]["mint_denom"] = prof["mint"]["mint_denom"]
s["mint"]["params"]["blocks_per_year"] = str(prof["mint"]["blocks_per_year"])
s["mint"]["minter"]["inflation"] = prof["mint"]["initial_inflation"]
s["distribution"]["params"]["community_tax"] = prof["distribution"]["community_tax"]
s["slashing"]["params"]["signed_blocks_window"] = str(prof["slashing"]["signed_blocks_window"])
s["slashing"]["params"]["min_signed_per_window"] = prof["slashing"]["min_signed_per_window"]
s["slashing"]["params"]["downtime_jail_duration"] = prof["slashing"]["downtime_jail_duration"]
s["slashing"]["params"]["slash_fraction_downtime"] = prof["slashing"]["slash_fraction_downtime"]
s["slashing"]["params"]["slash_fraction_double_sign"] = prof["slashing"]["slash_fraction_double_sign"]

gov_cfg = prof["gov"]
s["gov"]["params"]["quorum"] = gov_cfg["quorum"]
s["gov"]["params"]["threshold"] = gov_cfg["threshold"]
s["gov"]["params"]["veto_threshold"] = gov_cfg["veto_threshold"]
s["gov"]["params"]["voting_period"] = gov_cfg["voting_period"]
s["gov"]["params"]["min_deposit"] = [{"denom": "uesi", "amount": gov_cfg["min_deposit_uesi"]}]
s["gov"]["params"]["expedited_min_deposit"] = [{"denom": "uesi", "amount": gov_cfg["expedited_min_deposit_uesi"]}]
s["gov"]["params"]["expedited_voting_period"] = gov_cfg["expedited_voting_period"]
if "expedited_threshold" in gov_cfg:
    s["gov"]["params"]["expedited_threshold"] = gov_cfg["expedited_threshold"]

s["esistate"] = {
    "total_ever_minted": str(total_esi * 1_000_000),
    "vesting_cliff_end_time": start_time,
    "vesting_restricted_addresses": sorted(vesting_targets.keys()),
    "validator_delegation_address": book["validator-delegation"]["address"],
    "treasury_address": book["treasury"]["address"],
    "on_chain_five_pct_cap_enabled": False,
}

if "ibc" in s and "client_genesis" in s["ibc"]:
    s["ibc"]["client_genesis"].setdefault("params", {})["allowed_clients"] = ["07-tendermint"]

s["bank"]["denom_metadata"] = [
    {
        "description": "ESI Chain native coin",
        "base": "uesi",
        "display": "esi",
        "name": "ESI",
        "symbol": "ESI",
        "denom_units": [
            {"denom": "uesi", "exponent": 0},
            {"denom": "esi", "exponent": 6},
        ],
    }
]

json.dump(g, open(gen_path, "w"), indent=1)
json.dump(book, open(h0 + "/../addresses.json", "w"), indent=2)
print(
    f"genesis accounts: {len(accounts)} | vested: {converted} | "
    f"total ESI at genesis: {total_esi:,} ({total_esi * 1_000_000} uesi)"
)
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
  id=$("$BIN" comet show-node-id --home "$DATA/node$i"); PEERS="$PEERS${PEERS:+,}$id@127.0.0.1:$((BASE_P2P_PORT+100*i))"
done
echo "$PEERS" > "$DATA/peers.txt"
for i in $(seq 0 $((N-1))); do
  H="$DATA/node$i"; cp "$DATA/genesis.json" "$H/config/genesis.json"
  python3 "$DIR/../scripts/set-config.py" "$H" \
     --rpc $((BASE_RPC_PORT+100*i)) \
     --p2p $((BASE_P2P_PORT+100*i)) \
     --abci $((BASE_ABCI_PORT+100*i)) \
     --api $((BASE_API_PORT+i)) \
     --grpc $((BASE_GRPC_PORT+2*i)) \
     --peers "$PEERS"
  python3 "$DIR/../stage2/set-mempool-limits.py" "$H/config/config.toml" 67108864
done
echo "Initialised $N validator(s). Chain ID: $CHAIN_ID"
echo "Node 0: RPC http://127.0.0.1:$BASE_RPC_PORT  REST http://127.0.0.1:$BASE_API_PORT"
