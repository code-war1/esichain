#!/usr/bin/env bash
# Validator Delegation Pool Operational Script (L2)
#
# PURPOSE:
#   Enforces the 5% per-validator delegation cap operationally for the
#   validator-delegation 3-of-5 multisig pool and supports quarterly rebalancing.
#   NEVER generates MsgVote or MsgVoteWeighted (governance voting from this pool
#   is also permanently blocked on-chain by ValidatorPoolNoVoteDecorator).
#
# BOOTSTRAP NOTE (L2):
#   On-chain 5% cap enforcement stays OFF until at least 20 active validators
#   are bonded. When fewer than 20 validators are active, 100%/N > 5%, so the
#   script prints an explicit bootstrap warning and still refuses any delegation
#   that would push a validator above 5% of total bonded stake.
#
# USAGE:
#   node/testnet/validator-delegate.sh delegate --validator <valoper> --amount <uesi> [--out <unsigned.json>]
#   node/testnet/validator-delegate.sh rebalance [--dry-run] [--out-dir <dir>]
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
source "$DIR/find-bin.sh"

DATA="${ESI_TESTNET_DATA:-$DIR/data}"
KR="${ESI_KEYRING_DIR:-$DATA/keyring-home}"
BACKEND="${ESI_KEYRING_BACKEND:-test}"
POOL_KEY="${ESI_VALDEL_KEY:-validator-delegation}"
CHAIN_ID="${CHAIN_ID:-esi-testnet-local}"
RPC="${ESI_RPC:-tcp://127.0.0.1:26657}"
GAS="${ESI_GAS:-250000}"
GAS_PRICES="${ESI_GAS_PRICES:-0.005uesi}"
MAX_VALIDATOR_BPS=500   # 5.00% hard cap (500 / 10000)
MIN_ACTIVE_VALIDATORS_FOR_ONCHAIN_CAP=20

usage() {
  cat <<'EOF'
Usage:
  validator-delegate.sh delegate --validator <valoper> --amount <uesi> [--out <unsigned.json>]
  validator-delegate.sh rebalance [--dry-run] [--out-dir <dir>]
EOF
  exit 2
}

validate_positive_int() {
  local val="$1"
  if [[ ! "$val" =~ ^[1-9][0-9]*$ ]]; then
    echo "ERROR: amount must be a strictly positive integer in uesi (got: '$val')" >&2
    exit 1
  fi
}

pool_addr() {
  "$BIN" keys show "$POOL_KEY" -a --keyring-backend "$BACKEND" --home "$KR"
}

cmd_delegate() {
  local valoper=""
  local amount=""
  local out_file="valdel-delegate-unsigned.json"

  while [ $# -gt 0 ]; do
    case "$1" in
      --validator) valoper="$2"; shift 2 ;;
      --amount)    amount="$2"; shift 2 ;;
      --out)       out_file="$2"; shift 2 ;;
      *) usage ;;
    esac
  done

  [ -n "$valoper" ] || { echo "ERROR: --validator <valoper> is required" >&2; exit 1; }
  validate_positive_int "$amount"

  local paddr
  paddr="$(pool_addr)"

  local pool_json vals_json
  pool_json="$("$BIN" query staking pool --node "$RPC" -o json)"
  vals_json="$("$BIN" query staking validators --status BOND_STATUS_BONDED --limit 500 --node "$RPC" -o json)"

  ESI_POOL_JSON="$pool_json" ESI_VALS_JSON="$vals_json" python3 - "$valoper" "$amount" "$MAX_VALIDATOR_BPS" "$MIN_ACTIVE_VALIDATORS_FOR_ONCHAIN_CAP" <<'PY'
import json, os, sys

valoper = sys.argv[1]
amount = int(sys.argv[2])
max_bps = int(sys.argv[3])
min_vals = int(sys.argv[4])

pool = json.loads(os.environ["ESI_POOL_JSON"])
validators = json.loads(os.environ["ESI_VALS_JSON"]).get("validators", [])
active_count = len(validators)

total_bonded = int(pool.get("pool", pool).get("bonded_tokens", 0))
if active_count < min_vals:
    print(
        f"WARNING: only {active_count} active bonded validator(s) (< {min_vals}); "
        "on-chain 5% cap remains OFF during bootstrap, operational 5% check still enforced.",
        file=sys.stderr,
    )

target = next((v for v in validators if v.get("operator_address") == valoper), None)
if target is None:
    raise SystemExit(f"ERROR: validator {valoper} not found in active bonded validator set")

val_tokens = int(target.get("tokens", 0))
new_val_tokens = val_tokens + amount
new_total_bonded = total_bonded + amount
if new_total_bonded <= 0:
    raise SystemExit("ERROR: total bonded stake is zero")

if new_val_tokens * 10000 > new_total_bonded * max_bps:
    pct = (new_val_tokens / new_total_bonded) * 100.0
    raise SystemExit(
        f"REFUSED (L2 5% cap): delegating {amount} uesi to {valoper} would bring its stake to "
        f"{new_val_tokens} / {new_total_bonded} ({pct:.2f}% > 5.00% cap)"
    )

pct = (new_val_tokens / new_total_bonded) * 100.0
print(f"OK (L2 5% cap): {valoper} post-delegation stake = {pct:.2f}% <= 5.00%")
PY

  "$BIN" tx staking delegate "$valoper" "${amount}uesi" \
    --from "$paddr" \
    --chain-id "$CHAIN_ID" \
    --node "$RPC" \
    --gas "$GAS" \
    --gas-prices "$GAS_PRICES" \
    --generate-only > "$out_file"

  echo "Unsigned MsgDelegate tx written to $out_file (requires 3-of-5 multisig signing by valdel-signer-1..5)."
}

cmd_rebalance() {
  local dry_run=0
  local out_dir="./valdel-rebalance-txs"

  while [ $# -gt 0 ]; do
    case "$1" in
      --dry-run) dry_run=1; shift ;;
      --out-dir) out_dir="$2"; shift 2 ;;
      *) usage ;;
    esac
  done

  local paddr
  paddr="$(pool_addr)"

  local pool_json vals_json dels_json
  pool_json="$("$BIN" query staking pool --node "$RPC" -o json)"
  vals_json="$("$BIN" query staking validators --status BOND_STATUS_BONDED --limit 500 --node "$RPC" -o json)"
  dels_json="$("$BIN" query staking delegations "$paddr" --limit 500 --node "$RPC" -o json)"

  local plan
  plan="$(ESI_POOL_JSON="$pool_json" ESI_VALS_JSON="$vals_json" ESI_DELS_JSON="$dels_json" python3 - "$MAX_VALIDATOR_BPS" "$MIN_ACTIVE_VALIDATORS_FOR_ONCHAIN_CAP" <<'PY'
import json, os, sys

max_bps = int(sys.argv[1])
min_vals = int(sys.argv[2])

pool = json.loads(os.environ["ESI_POOL_JSON"])
vals = json.loads(os.environ["ESI_VALS_JSON"]).get("validators", [])
dels = json.loads(os.environ["ESI_DELS_JSON"]).get("delegation_responses", [])

total_bonded = int(pool.get("pool", pool).get("bonded_tokens", 0))
cap_tokens = (total_bonded * max_bps) // 10000

if len(vals) < min_vals:
    print(
        f"WARNING: only {len(vals)} active bonded validator(s) (< {min_vals}); "
        "full <=5% rebalance requires >= 20 active validators.",
        file=sys.stderr,
    )

pool_del_by_val = {}
for d in dels:
    vaddr = d.get("delegation", {}).get("validator_address", "")
    amt = int(d.get("balance", {}).get("amount", 0))
    if vaddr and amt > 0:
        pool_del_by_val[vaddr] = amt

over = []
under = []
for v in vals:
    vaddr = v["operator_address"]
    toks = int(v.get("tokens", 0))
    if toks > cap_tokens and pool_del_by_val.get(vaddr, 0) > 0:
        excess = min(toks - cap_tokens, pool_del_by_val[vaddr])
        over.append([vaddr, excess])
    elif toks < cap_tokens:
        headroom = cap_tokens - toks
        under.append([vaddr, headroom])

over.sort(key=lambda x: -x[1])
under.sort(key=lambda x: -x[1])

moves = []
ui = 0
for src, excess in over:
    rem = excess
    while rem > 0 and ui < len(under):
        dst, headroom = under[ui]
        if headroom <= 0:
            ui += 1
            continue
        amt = min(rem, headroom)
        moves.append({"src": src, "dst": dst, "amount": amt})
        rem -= amt
        under[ui][1] -= amt
        if under[ui][1] == 0:
            ui += 1

print(json.dumps({"total_bonded": total_bonded, "cap_tokens": cap_tokens, "moves": moves}))
PY
)"

  echo "Quarterly rebalance plan: $plan"
  if [ "$dry_run" -eq 1 ]; then
    echo "DRY-RUN: no transaction files written."
    return 0
  fi

  mkdir -p "$out_dir"
  local count=0
  while IFS=$'\t' read -r src dst amt; do
    [ -n "$src" ] || continue
    count=$((count + 1))
    local out_file="$out_dir/rebalance-${count}.unsigned.json"
    "$BIN" tx staking redelegate "$src" "$dst" "${amt}uesi" \
      --from "$paddr" \
      --chain-id "$CHAIN_ID" \
      --node "$RPC" \
      --gas "$GAS" \
      --gas-prices "$GAS_PRICES" \
      --generate-only > "$out_file"
    echo "Generated $out_file: redelegate ${amt}uesi from $src -> $dst"
  done < <(ESI_PLAN="$plan" python3 -c 'import json, os; [print(f"{m['src']}\t{m['dst']}\t{m['amount']}") for m in json.loads(os.environ["ESI_PLAN"])["moves"]]')

  echo "Generated $count unsigned MsgBeginRedelegate tx(s) in $out_dir for 3-of-5 multisig signing."
}

[ $# -ge 1 ] || usage
SUB="$1"; shift
case "$SUB" in
  delegate)  cmd_delegate "$@" ;;
  rebalance) cmd_rebalance "$@" ;;
  *) usage ;;
esac
