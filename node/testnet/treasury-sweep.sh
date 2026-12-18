#!/usr/bin/env bash
# Treasury Option B Monthly Sweep Script (L4)
#
# PURPOSE:
#   Constructs, validates, signs (3-of-5 multisig), combines, and broadcasts ONLY
#   a /cosmos.distribution.v1beta1.MsgFundCommunityPool transaction from the
#   Treasury PeriodicVestingAccount into the x/distribution Community Pool.
#
# SECURITY GUARDRAILS:
#   - Never constructs or signs MsgSend or any arbitrary transaction type.
#   - Refuses zero, negative, or non-integer uesi amounts.
#   - Both "sign" and "broadcast" inspect the unsigned tx JSON and abort if it
#     contains anything other than a single MsgFundCommunityPool message from the
#     configured treasury address.
#
# USAGE:
#   node/testnet/treasury-sweep.sh generate [--amount <uesi>] [--out <unsigned.json>]
#   node/testnet/treasury-sweep.sh sign <unsigned.json> --signer <key-name> [--out <sig.json>]
#   node/testnet/treasury-sweep.sh broadcast <unsigned.json> <sig1.json> <sig2.json> <sig3.json>
#   node/testnet/treasury-sweep.sh testnet-sweep [--amount <uesi>]   # TEST KEYRING ONLY
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
source "$DIR/find-bin.sh"

DATA="${ESI_TESTNET_DATA:-$DIR/data}"
KR="${ESI_KEYRING_DIR:-$DATA/keyring-home}"
BACKEND="${ESI_KEYRING_BACKEND:-test}"
TREASURY_KEY="${ESI_TREASURY_KEY:-treasury}"
CHAIN_ID="${CHAIN_ID:-esi-testnet-local}"
RPC="${ESI_RPC:-tcp://127.0.0.1:26657}"
GAS="${ESI_GAS:-250000}"
GAS_PRICES="${ESI_GAS_PRICES:-0.005uesi}"
FEE_RESERVE_UESI="${ESI_FEE_RESERVE_UESI:-2000}"

usage() {
  cat <<'EOF'
Usage:
  treasury-sweep.sh generate [--amount <uesi>] [--out <unsigned.json>]
  treasury-sweep.sh sign <unsigned.json> --signer <key-name> [--out <sig.json>]
  treasury-sweep.sh broadcast <unsigned.json> <sig1.json> <sig2.json> <sig3.json>
  treasury-sweep.sh testnet-sweep [--amount <uesi>]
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

treasury_addr() {
  "$BIN" keys show "$TREASURY_KEY" -a --keyring-backend "$BACKEND" --home "$KR"
}

query_spendable_uesi() {
  local addr="$1"
  "$BIN" query bank spendable-balances "$addr" --node "$RPC" -o json \
    | python3 -c '
import json, sys
d = json.load(sys.stdin)
for c in d.get("balances", []):
    if c.get("denom") == "uesi":
        print(int(c["amount"]))
        sys.exit(0)
print(0)
'
}

verify_unsigned_tx() {
  local tx_file="$1"
  local expected_addr="$2"
  python3 - "$tx_file" "$expected_addr" <<'PY'
import json, sys

tx_path, expected_addr = sys.argv[1], sys.argv[2]
tx = json.load(open(tx_path))
msgs = tx.get("body", {}).get("messages", [])
if len(msgs) != 1:
    raise SystemExit(f"REFUSED: unsigned tx must contain exactly 1 message (found {len(msgs)})")
msg = msgs[0]
mtype = msg.get("@type")
if mtype != "/cosmos.distribution.v1beta1.MsgFundCommunityPool":
    raise SystemExit(f"REFUSED: only MsgFundCommunityPool is allowed (found {mtype})")
depositor = msg.get("depositor")
if depositor != expected_addr:
    raise SystemExit(f"REFUSED: depositor {depositor} does not match treasury address {expected_addr}")
amount = msg.get("amount", [])
if len(amount) != 1 or amount[0].get("denom") != "uesi":
    raise SystemExit(f"REFUSED: amount must be a single uesi coin (found {amount})")
val = int(amount[0].get("amount", "0"))
if val <= 0:
    raise SystemExit(f"REFUSED: amount must be > 0 uesi (found {val})")
PY
}

cmd_generate() {
  local amount=""
  local out_file="treasury-sweep-unsigned.json"
  while [ $# -gt 0 ]; do
    case "$1" in
      --amount) amount="${2:-}"; shift 2 ;;
      --out) out_file="${2:-}"; shift 2 ;;
      *) echo "Unknown option: $1" >&2; usage ;;
    esac
  done

  local addr
  addr="$(treasury_addr)"

  if [ -z "$amount" ]; then
    local spendable
    spendable="$(query_spendable_uesi "$addr")"
    if [ "$spendable" -le "$FEE_RESERVE_UESI" ]; then
      echo "ERROR: treasury spendable balance ($spendable uesi) <= fee reserve ($FEE_RESERVE_UESI uesi); nothing unlocked to sweep." >&2
      exit 1
    fi
    amount=$((spendable - FEE_RESERVE_UESI))
  fi

  validate_positive_int "$amount"

  "$BIN" tx distribution fund-community-pool "${amount}uesi" \
    --from "$addr" \
    --chain-id "$CHAIN_ID" \
    --node "$RPC" \
    --gas "$GAS" \
    --gas-prices "$GAS_PRICES" \
    --note "ESI Treasury monthly unlock sweep to x/distribution Community Pool (Option B)" \
    --generate-only > "$out_file"

  verify_unsigned_tx "$out_file" "$addr"
  echo "Generated verified MsgFundCommunityPool unsigned tx: $out_file (depositor=$addr, amount=${amount}uesi)"
}

cmd_sign() {
  [ $# -ge 1 ] || usage
  local unsigned="$1"; shift
  local signer=""
  local out_file=""
  while [ $# -gt 0 ]; do
    case "$1" in
      --signer) signer="${2:-}"; shift 2 ;;
      --out) out_file="${2:-}"; shift 2 ;;
      *) echo "Unknown option: $1" >&2; usage ;;
    esac
  done
  [ -n "$signer" ] || { echo "ERROR: --signer is required" >&2; usage; }
  [ -n "$out_file" ] || out_file="sig-${signer}.json"

  local addr
  addr="$(treasury_addr)"
  verify_unsigned_tx "$unsigned" "$addr"

  "$BIN" tx sign "$unsigned" \
    --multisig "$addr" \
    --from "$signer" \
    --chain-id "$CHAIN_ID" \
    --node "$RPC" \
    --keyring-backend "$BACKEND" \
    --home "$KR" \
    --output-document "$out_file"

  echo "Signed MsgFundCommunityPool tx as $signer -> $out_file"
}

cmd_broadcast() {
  [ $# -ge 4 ] || usage
  local unsigned="$1"; shift
  local addr
  addr="$(treasury_addr)"
  verify_unsigned_tx "$unsigned" "$addr"

  local tmp_signed
  tmp_signed="$(mktemp)"
  trap 'rm -f "$tmp_signed"' EXIT

  "$BIN" tx multisign "$unsigned" "$TREASURY_KEY" "$@" \
    --chain-id "$CHAIN_ID" \
    --node "$RPC" \
    --keyring-backend "$BACKEND" \
    --home "$KR" > "$tmp_signed"

  "$BIN" tx broadcast "$tmp_signed" --node "$RPC" --chain-id "$CHAIN_ID" -o json
}

cmd_testnet_sweep() {
  if [ "$BACKEND" != "test" ]; then
    echo "ERROR: testnet-sweep is restricted to --keyring-backend test" >&2
    exit 1
  fi
  local amount_args=()
  while [ $# -gt 0 ]; do
    case "$1" in
      --amount) amount_args=(--amount "${2:-}"); shift 2 ;;
      *) echo "Unknown option: $1" >&2; usage ;;
    esac
  done

  local tmp
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT

  cmd_generate "${amount_args[@]}" --out "$tmp/unsigned.json"
  for s in 1 2 3; do
    cmd_sign "$tmp/unsigned.json" --signer "treasury-signer-$s" --out "$tmp/sig$s.json"
  done
  cmd_broadcast "$tmp/unsigned.json" "$tmp/sig1.json" "$tmp/sig2.json" "$tmp/sig3.json"
}

[ $# -ge 1 ] || usage
sub="$1"; shift
case "$sub" in
  generate)      cmd_generate "$@" ;;
  sign)          cmd_sign "$@" ;;
  broadcast)     cmd_broadcast "$@" ;;
  testnet-sweep) cmd_testnet_sweep "$@" ;;
  *)             usage ;;
esac
