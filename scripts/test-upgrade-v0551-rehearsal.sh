#!/usr/bin/env bash
# Automated end-to-end live x/upgrade rehearsal test on Cosmos SDK v0.55 (L20).
# Mainnet launches directly on SDK v0.55, so Stage 2 starts on v0.55.2 (pre-rehearsal binary)
# and rehearses a small, real governance-voted upgrade ("v0.55.1-rehearsal") during Days 15-30.
#
# Steps:
# 1. Builds the pre-rehearsal v0.55.2 binary from PRE_REHEARSAL_REF (default: 2420b38)
#    and ensures the new v0.55.1-rehearsal binary (HEAD) is built.
# 2. Initializes and starts a live chain directly on v0.55.2.
# 3. Executes bank send, snapshots 4 PeriodicVestingAccounts, verifies L1/L2/L6 & L8 ratelimit.
# 4. Submits & passes an on-chain governance MsgSoftwareUpgrade proposal for "v0.55.1-rehearsal"
#    and waits for the pre-rehearsal binary to halt cleanly at upgrade height.
# 5. Swaps to the new v0.55.1-rehearsal binary, executes the x/upgrade handler, and resumes blocks.
# 6. Confirms applied upgrade record, balances, vesting locks, total_ever_minted, L1/L2/L6,
#    L8 rate-limiting, and ML-DSA OFF all survive intact.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PRE_REHEARSAL_REF="${PRE_REHEARSAL_REF:-2420b38}"
NEW_BIN="${NEW_BIN:-$REPO_ROOT/build/esichaind}"

TMPDIR="$(mktemp -d)"
WORKTREE="$TMPDIR/v055-pre-src"
DATA="$TMPDIR/chain-data"
NODE_HOME="$DATA/node0"
KR="$DATA/keyring-home"
OLD_BIN="$TMPDIR/esichaind-v055-pre"
NODE_PID=""

RPC_PORT=37657
P2P_PORT=37656
ABCI_PORT=37658
API_PORT=32317
GRPC_PORT=39190
RPC_URL="tcp://127.0.0.1:$RPC_PORT"
HTTP_RPC="http://127.0.0.1:$RPC_PORT"
CHAIN_ID="esi-rehearsal-test"

cleanup() {
  if [ -n "${NODE_PID:-}" ] && kill -0 "$NODE_PID" 2>/dev/null; then
    kill "$NODE_PID" 2>/dev/null || true
    wait "$NODE_PID" 2>/dev/null || true
  fi
  if [ -d "$WORKTREE" ]; then
    git -C "$REPO_ROOT" worktree remove --force "$WORKTREE" 2>/dev/null || true
  fi
  rm -rf "$TMPDIR"
}
trap cleanup EXIT

wait_for_height() {
  local target="$1"
  local max_wait="${2:-60}"
  local log_file="${3:-$TMPDIR/node.log}"
  local elapsed=0
  while [ "$elapsed" -lt "$max_wait" ]; do
    local h
    h=$(curl -sf "$HTTP_RPC/status" 2>/dev/null | python3 -c "import sys,json; print(int(json.load(sys.stdin)['result']['sync_info']['latest_block_height']))" 2>/dev/null || echo 0)
    if [ "$h" -ge "$target" ]; then
      echo "$h"
      return 0
    fi
    sleep 1
    elapsed=$((elapsed + 1))
  done
  echo "ERROR: timed out waiting for height $target (last log lines:)" >&2
  tail -n 40 "$log_file" >&2 || true
  return 1
}

get_height() {
  curl -sf "$HTTP_RPC/status" | python3 -c "import sys,json; print(int(json.load(sys.stdin)['result']['sync_info']['latest_block_height']))"
}

get_balance() {
  local bin="$1" addr="$2"
  "$bin" query bank balances "$addr" --node "$RPC_URL" --output json | python3 -c "
import sys, json
d = json.load(sys.stdin)
for c in d.get('balances', []):
    if c.get('denom') == 'uesi':
        print(c['amount'])
        sys.exit(0)
print('0')
"
}

echo "=== [1/6] Building pre-rehearsal v0.55.2 binary ($PRE_REHEARSAL_REF) and ensuring new binary ==="
git -C "$REPO_ROOT" worktree add --detach "$WORKTREE" "$PRE_REHEARSAL_REF" >/dev/null 2>&1
(cd "$WORKTREE" && go build -o "$OLD_BIN" ./chain/cmd/esichaind)
if [ ! -x "$NEW_BIN" ]; then
  (cd "$REPO_ROOT" && go build -o "$NEW_BIN" ./chain/cmd/esichaind)
fi
echo "Pre-rehearsal SDK: $("$OLD_BIN" version --long | grep cosmos_sdk_version)"
echo "Rehearsal SDK:     $("$NEW_BIN" version --long | grep cosmos_sdk_version)"

echo "=== [2/6] Initializing live chain directly on v0.55.2 ==="
ESICHAIND="$OLD_BIN"   CHAIN_ID="$CHAIN_ID"   ESI_VALIDATORS=1   ESI_PROFILE=testnet   ESI_TESTNET_DATA="$DATA"   ESI_BASE_RPC_PORT="$RPC_PORT"   ESI_BASE_P2P_PORT="$P2P_PORT"   ESI_BASE_ABCI_PORT="$ABCI_PORT"   ESI_BASE_API_PORT="$API_PORT"   ESI_BASE_GRPC_PORT="$GRPC_PORT"   "$WORKTREE/node/testnet/init.sh" >/dev/null

# Shorten governance voting period & commit timeout for fast CI execution
python3 - "$NODE_HOME/config/genesis.json" "$NODE_HOME/config/config.toml" <<'PY'
import json, re, sys
gen_path, cfg_path = sys.argv[1], sys.argv[2]
g = json.load(open(gen_path))
gp = g["app_state"]["gov"]["params"]
gp["voting_period"] = "12s"
gp["expedited_voting_period"] = "8s"
gp["min_deposit"] = [{"denom": "uesi", "amount": "1000000"}]
gp["expedited_min_deposit"] = [{"denom": "uesi", "amount": "1000000"}]
if "ibc" in g["app_state"] and "client_genesis" in g["app_state"]["ibc"]:
    g["app_state"]["ibc"]["client_genesis"].setdefault("params", {})["allowed_clients"] = ["07-tendermint"]
json.dump(g, open(gen_path, "w"), indent=2)

cfg = open(cfg_path).read()
cfg = re.sub(r'timeout_commit\s*=\s*"[^"]+"', 'timeout_commit = "500ms"', cfg)
open(cfg_path, "w").write(cfg)
PY

VAL0_OPER=$("$OLD_BIN" keys show val0 --bech val -a --keyring-backend test --home "$KR")
FOUNDER_ADDR=$("$OLD_BIN" keys show founder -a --keyring-backend test --home "$KR")
VALDEL_ADDR=$("$OLD_BIN" keys show validator-delegation -a --keyring-backend test --home "$KR")
TREASURY_ADDR=$("$OLD_BIN" keys show treasury -a --keyring-backend test --home "$KR")
INVESTOR_ADDR=$("$OLD_BIN" keys show investor-reserve -a --keyring-backend test --home "$KR")
ECO_ADDR=$("$OLD_BIN" keys show ecosystem-development -a --keyring-backend test --home "$KR")

"$OLD_BIN" keys add test-recipient --keyring-backend test --home "$KR" >/dev/null 2>&1
RECIP_ADDR=$("$OLD_BIN" keys show test-recipient -a --keyring-backend test --home "$KR")

"$OLD_BIN" start --home "$NODE_HOME" --minimum-gas-prices "0.001uesi" > "$TMPDIR/node-pre.log" 2>&1 &
NODE_PID=$!
wait_for_height 2 45 "$TMPDIR/node-pre.log" >/dev/null
echo "v0.55.2 pre-rehearsal chain running at height $(get_height)"

echo "=== [3/6] Pre-upgrade checks (balances, vesting, L1/L2/L6, L8 ratelimit) ==="
"$OLD_BIN" tx bank send faucet "$RECIP_ADDR" 7500000uesi   --from faucet --keyring-backend test --home "$KR"   --chain-id "$CHAIN_ID" --node "$RPC_URL"   --gas auto --gas-adjustment 1.5 --fees 2000uesi -y >/dev/null
sleep 2
PRE_RECIP_BAL=$(get_balance "$OLD_BIN" "$RECIP_ADDR")
[ "$PRE_RECIP_BAL" = "7500000" ] || { echo "FAIL: expected pre-upgrade recipient balance 7500000, got $PRE_RECIP_BAL" >&2; exit 1; }
echo "Pre-upgrade recipient balance verified: $PRE_RECIP_BAL uesi"

"$OLD_BIN" tx bank send faucet "$FOUNDER_ADDR" 50000uesi   --from faucet --keyring-backend test --home "$KR"   --chain-id "$CHAIN_ID" --node "$RPC_URL"   --gas auto --gas-adjustment 1.5 --fees 2000uesi -y >/dev/null
sleep 2

check_vesting_accounts() {
  local bin="$1" out_file="$2"
  python3 - "$bin" "$RPC_URL" "$out_file" "$FOUNDER_ADDR" "$TREASURY_ADDR" "$INVESTOR_ADDR" "$ECO_ADDR" <<'PY'
import json, subprocess, sys
bin_, rpc, out_file = sys.argv[1:4]
addrs = sys.argv[4:]
snap = {}
for a in addrs:
    raw = subprocess.check_output([bin_, "query", "auth", "account", a, "--node", rpc, "--output", "json"]).decode()
    d = json.loads(raw)
    acc = d.get("account", d)
    base_v = acc.get("base_vesting_account", acc.get("value", {}).get("base_vesting_account", {}))
    orig = base_v.get("original_vesting", [])
    start = acc.get("start_time", acc.get("value", {}).get("start_time"))
    periods = acc.get("vesting_periods", acc.get("value", {}).get("vesting_periods", []))
    assert orig and int(start) > 0 and len(periods) == 36, f"invalid vesting account {a}: {acc}"
    snap[a] = {"original_vesting": orig, "start_time": str(start), "num_periods": len(periods)}
json.dump(snap, open(out_file, "w"), indent=2, sort_keys=True)
PY
}
check_vesting_accounts "$OLD_BIN" "$TMPDIR/vesting-pre.json"
echo "Pre-upgrade 4 PeriodicVestingAccounts verified"


# Strict JSON tx-rejection assertion (L16 / F-06):
# Verifies exact codespace, exact numeric error code (e.g. code=4 sdkerrors.ErrUnauthorized),
# and expected raw_log message rather than a loose substring grep.
assert_tx_rejected() {
  local label="$1" expected_codespace="$2" expected_code="$3" expected_substr="$4" raw_out="$5"
  python3 - "$label" "$expected_codespace" "$expected_code" "$expected_substr" "$raw_out" <<'PY'
import json, sys
label, exp_cs, exp_code, exp_sub, raw = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4], sys.argv[5]
# Extract JSON object from CLI output (in case stderr warnings precede it)
start = raw.find("{")
end = raw.rfind("}")
if start == -1 or end == -1 or end <= start:
    raise SystemExit(f"FAIL ({label}): expected JSON tx response, got: {raw}")
d = json.loads(raw[start:end+1])
code = int(d.get("code", 0))
cs = str(d.get("codespace", ""))
log = str(d.get("raw_log", ""))
assert code == exp_code, f"FAIL ({label}): expected code={exp_code}, got code={code} (codespace={cs}, raw_log={log})"
assert cs == exp_cs, f"FAIL ({label}): expected codespace={exp_cs!r}, got {cs!r} (code={code}, raw_log={log})"
assert exp_sub.lower() in log.lower(), f"FAIL ({label}): expected {exp_sub!r} in raw_log, got: {log}"
PY
}

verify_l1_l2_l6_l8() {
  local bin="$1" label="$2"
  local out

  out=$("$bin" tx staking delegate "$VAL0_OPER" 1000000uesi     --from founder --keyring-backend test --home "$KR"     --chain-id "$CHAIN_ID" --node "$RPC_URL"     --gas 200000 --fees 2000uesi -y --output json 2>&1 || true)
  assert_tx_rejected "$label L1" "sdk" 4 "before cliff end" "$out"

  # L29 (F-01): broadcast an UPPERCASE bech32 (ESI1...) MsgDelegate from founder vesting pool on the new (post-rehearsal) binary and assert rejection
  if [ "$label" = "post-rehearsal" ]; then
  UPPER_FOUNDER_ADDR="${FOUNDER_ADDR^^}"
  "$bin" tx staking delegate "$VAL0_OPER" 1000000uesi \
    --from founder --keyring-backend test --home "$KR" \
    --chain-id "$CHAIN_ID" --node "$RPC_URL" \
    --gas 200000 --fees 2000uesi --generate-only > "$TMPDIR/l29-upper-unsigned.json"
  python3 - "$TMPDIR/l29-upper-unsigned.json" "$FOUNDER_ADDR" "$UPPER_FOUNDER_ADDR" <<'PY'
import sys
p, lower_a, upper_a = sys.argv[1:4]
txt = open(p, encoding="utf-8").read()
assert lower_a in txt, "founder address not found in unsigned MsgDelegate"
open(p, "w", encoding="utf-8").write(txt.replace(lower_a, upper_a))
PY
  "$bin" tx sign "$TMPDIR/l29-upper-unsigned.json" \
    --from founder --keyring-backend test --home "$KR" \
    --chain-id "$CHAIN_ID" --node "$RPC_URL" > "$TMPDIR/l29-upper-signed.json"
  out=$("$bin" tx broadcast "$TMPDIR/l29-upper-signed.json" \
    --node "$RPC_URL" --broadcast-mode sync --output json 2>&1 || true)
  echo "$out" | grep -qi "before cliff end" || { echo "FAIL ($label L29 uppercase ESI1... MsgDelegate): expected 'before cliff end', got: $out" >&2; exit 1; }

  # Item 15 / L29: also prove an UPPERCASE bech32 (ESI1...) MsgVote from founder vesting pool is refused live
  "$bin" tx gov vote 1 yes \
    --from founder --keyring-backend test --home "$KR" \
    --chain-id "$CHAIN_ID" --node "$RPC_URL" \
    --gas 200000 --fees 2000uesi --generate-only > "$TMPDIR/l29-upper-vote-unsigned.json"
  python3 - "$TMPDIR/l29-upper-vote-unsigned.json" "$FOUNDER_ADDR" "$UPPER_FOUNDER_ADDR" <<'PY'
import sys
p, lower_a, upper_a = sys.argv[1:4]
txt = open(p, encoding="utf-8").read()
assert lower_a in txt, "founder address not found in unsigned MsgVote"
open(p, "w", encoding="utf-8").write(txt.replace(lower_a, upper_a))
PY
  "$bin" tx sign "$TMPDIR/l29-upper-vote-unsigned.json" \
    --from founder --keyring-backend test --home "$KR" \
    --chain-id "$CHAIN_ID" --node "$RPC_URL" > "$TMPDIR/l29-upper-vote-signed.json"
  out=$("$bin" tx broadcast "$TMPDIR/l29-upper-vote-signed.json" \
    --node "$RPC_URL" --broadcast-mode sync --output json 2>&1 || true)
  echo "$out" | grep -qi "before cliff end" || { echo "FAIL ($label L29 uppercase ESI1... MsgVote): expected 'before cliff end', got: $out" >&2; exit 1; }
  fi

  "$bin" tx gov vote 1 yes --from "$VALDEL_ADDR"     --generate-only --chain-id "$CHAIN_ID" --node "$RPC_URL"     --gas 200000 --fees 2000uesi > "$TMPDIR/l2-unsigned.json"
  read -r VALDEL_ACC_NUM VALDEL_SEQ <<< "$("$bin" query auth account "$VALDEL_ADDR" --node "$RPC_URL" --output json | python3 -c "
import sys, json
d = json.load(sys.stdin)
a = d.get('account', d)
if 'value' in a: a = a['value']
print(a.get('account_number') or '0', a.get('sequence') or '0')
")"
  for i in 1 2 3; do
    "$bin" tx sign "$TMPDIR/l2-unsigned.json" --multisig "$VALDEL_ADDR" --from "valdel-signer-$i" --sign-mode amino-json --offline --account-number "$VALDEL_ACC_NUM" --sequence "$VALDEL_SEQ" --keyring-backend test --home "$KR" --chain-id "$CHAIN_ID" --output-document "$TMPDIR/l2-sig-$i.json"
  done
  "$bin" tx multisign "$TMPDIR/l2-unsigned.json" validator-delegation "$TMPDIR/l2-sig-1.json" "$TMPDIR/l2-sig-2.json" "$TMPDIR/l2-sig-3.json" --offline --account-number "$VALDEL_ACC_NUM" --sequence "$VALDEL_SEQ" --keyring-backend test --home "$KR" --chain-id "$CHAIN_ID" > "$TMPDIR/l2-signed.json"
  out=$("$bin" tx broadcast "$TMPDIR/l2-signed.json" --node "$RPC_URL" --output json 2>&1 || true)
  assert_tx_rejected "$label L2" "sdk" 4 "permanently prohibited" "$out"

  GOV_MOD_ADDR=$("$bin" query auth module-account gov --node "$RPC_URL" --output json | python3 -c "
import sys, json
d = json.load(sys.stdin)
acc = d.get('account', d)
print(acc.get('base_account', acc.get('value', {})).get('address', ''))
")
  cat > "$TMPDIR/l6-bad-prop.json" <<JSON
{
  "messages": [
    {
      "@type": "/cosmos.bank.v1beta1.MsgSend",
      "from_address": "$GOV_MOD_ADDR",
      "to_address": "$RECIP_ADDR",
      "amount": [{"denom": "uesi", "amount": "1"}]
    }
  ],
  "deposit": "1000000uesi",
  "title": "Forbidden expedited spend",
  "summary": "Must be rejected by L6",
  "expedited": true
}
JSON
  out=$("$bin" tx gov submit-proposal "$TMPDIR/l6-bad-prop.json"     --from val0 --keyring-backend test --home "$KR"     --chain-id "$CHAIN_ID" --node "$RPC_URL"     --gas 300000 --fees 2000uesi -y --output json 2>&1 || true)
  assert_tx_rejected "$label L6" "sdk" 4 "expedited governance proposals may only contain MsgSoftwareUpgrade or MsgCancelUpgrade" "$out"

  # L8: verify ratelimiting module returns valid JSON rate_limits state & IBC allowed_clients is strictly ['07-tendermint']
  RL_JSON=$("$bin" query ratelimiting list-rate-limits --node "$RPC_URL" --output json)
  python3 - "$RL_JSON" <<'PY'
import json, sys
d = json.loads(sys.argv[1])
assert "rate_limits" in d and isinstance(d["rate_limits"], list), f"unexpected ratelimiting response: {d}"
PY
  IBC_PARAMS=$("$bin" query ibc client params --node "$RPC_URL" --output json)
  python3 - "$IBC_PARAMS" <<'PY'
import json, sys
d = json.loads(sys.argv[1])
allowed = d.get("params", d).get("allowed_clients", [])
assert allowed == ["07-tendermint"], f"expected allowed_clients == ['07-tendermint'], got: {allowed}"
PY
  echo "$label L1, L2, L6, and L8 live checks verified"
}

verify_l1_l2_l6_l8 "$OLD_BIN" "pre-rehearsal"

echo "=== [4/6] Submitting & passing governance MsgSoftwareUpgrade for 'v0.55.1-rehearsal' ==="
GOV_MOD_ADDR=$("$OLD_BIN" query auth module-account gov --node "$RPC_URL" --output json | python3 -c "
import sys, json
d = json.load(sys.stdin)
acc = d.get('account', d)
print(acc.get('base_account', acc.get('value', {})).get('address', ''))
")
CUR_H=$(get_height)
UPGRADE_HEIGHT=$((CUR_H + 35))
echo "Current height: $CUR_H -> scheduling 'v0.55.1-rehearsal' upgrade at height $UPGRADE_HEIGHT"

cat > "$TMPDIR/upgrade-prop.json" <<JSON
{
  "messages": [
    {
      "@type": "/cosmos.upgrade.v1beta1.MsgSoftwareUpgrade",
      "authority": "$GOV_MOD_ADDR",
      "plan": {
        "name": "v0.55.1-rehearsal",
        "height": "$UPGRADE_HEIGHT",
        "info": "Stage 2 Days 15-30 live upgrade rehearsal (L20)"
      }
    }
  ],
  "deposit": "1000000uesi",
  "title": "Rehearsal Upgrade v0.55.1-rehearsal",
  "summary": "Execute harmless verifiable v0.55.1-rehearsal x/upgrade migration (L20)",
  "expedited": true
}
JSON

"$OLD_BIN" tx gov submit-proposal "$TMPDIR/upgrade-prop.json"   --from val0 --keyring-backend test --home "$KR"   --chain-id "$CHAIN_ID" --node "$RPC_URL"   --gas 300000 --fees 2000uesi -y >/dev/null
sleep 2

"$OLD_BIN" tx gov vote 1 yes   --from val0 --keyring-backend test --home "$KR"   --chain-id "$CHAIN_ID" --node "$RPC_URL"   --gas 200000 --fees 2000uesi -y >/dev/null

echo "Waiting for pre-rehearsal node to reach height $UPGRADE_HEIGHT and halt..."
HALTED=0
for _ in $(seq 1 90); do
  if grep -q 'UPGRADE "v0.55.1-rehearsal" NEEDED' "$TMPDIR/node-pre.log" 2>/dev/null; then
    HALTED=1
    break
  fi
  sleep 1
done
[ "$HALTED" = "1" ] || { echo "FAIL: pre-rehearsal node did not halt for upgrade v0.55.1-rehearsal" >&2; tail -n 40 "$TMPDIR/node-pre.log" >&2; exit 1; }
echo "Pre-rehearsal node halted cleanly at upgrade height $UPGRADE_HEIGHT!"

kill "$NODE_PID" 2>/dev/null || true
wait "$NODE_PID" 2>/dev/null || true
NODE_PID=""

echo "=== [5/6] Swapping to v0.55.1-rehearsal binary and running x/upgrade handler ==="
"$NEW_BIN" start --home "$NODE_HOME" --minimum-gas-prices "0.001uesi" > "$TMPDIR/node-post.log" 2>&1 &
NODE_PID=$!

TARGET_POST_H=$((UPGRADE_HEIGHT + 3))
POST_H=$(wait_for_height "$TARGET_POST_H" 60 "$TMPDIR/node-post.log")
echo "Rehearsal binary upgraded cleanly and is producing blocks at height $POST_H!"

grep -q "L20 v0.55.1-rehearsal upgrade migration verified" "$TMPDIR/node-post.log" || {
  echo "FAIL: expected L20 rehearsal verification log line in node-post.log" >&2
  tail -n 40 "$TMPDIR/node-post.log" >&2
  exit 1
}
APPLIED_OUT=$("$NEW_BIN" query upgrade applied v0.55.1-rehearsal --node "$RPC_URL" --output json)
echo "$APPLIED_OUT" | grep -q "$UPGRADE_HEIGHT" || { echo "FAIL: upgrade applied height mismatch: $APPLIED_OUT" >&2; exit 1; }
echo "x/upgrade applied record verified: $APPLIED_OUT"

echo "=== [6/6] Post-rehearsal state & rule verification ==="
POST_RECIP_BAL=$(get_balance "$NEW_BIN" "$RECIP_ADDR")
[ "$POST_RECIP_BAL" = "$PRE_RECIP_BAL" ] || { echo "FAIL: recipient balance changed ($PRE_RECIP_BAL -> $POST_RECIP_BAL)" >&2; exit 1; }
echo "Post-rehearsal recipient balance preserved: $POST_RECIP_BAL uesi"

check_vesting_accounts "$NEW_BIN" "$TMPDIR/vesting-post.json"
diff -u "$TMPDIR/vesting-pre.json" "$TMPDIR/vesting-post.json"
echo "Post-rehearsal 4 PeriodicVestingAccounts identical to pre-rehearsal"

verify_l1_l2_l6_l8 "$NEW_BIN" "post-rehearsal"

# L37 (Founder Decision): live Treasury Option B verification on post-rehearsal binary.
# Fund treasury with spendable uesi for gas + community pool test, then prove:
#  1. MsgSend from treasury (3-of-5 multisig) is REFUSED by TreasuryOptionBDecorator (code != 0).
#  2. MsgFundCommunityPool from treasury (3-of-5 multisig) SUCCEEDS on-chain (code == 0).
TREASURY_ADDR=$("$NEW_BIN" keys show treasury -a --keyring-backend test --home "$KR")
"$NEW_BIN" tx bank send val0 "$TREASURY_ADDR" 100000uesi \
  --keyring-backend test --home "$KR" --chain-id "$CHAIN_ID" --node "$RPC_URL" \
  --gas auto --gas-adjustment 1.4 --fees 2000uesi -y >/dev/null
sleep 3

read -r TR_ACC_NUM TR_SEQ <<< "$("$NEW_BIN" query auth account "$TREASURY_ADDR" --node "$RPC_URL" --output json | python3 -c "
import sys, json
d = json.load(sys.stdin)
a = d.get('account', d)
if 'value' in a: a = a['value']
if 'base_vesting_account' in a: a = a['base_vesting_account']
if 'base_account' in a: a = a['base_account']
print(a.get('account_number') or '0', a.get('sequence') or '0')
")"

# 1. Forbidden MsgSend from treasury must be REFUSED
"$NEW_BIN" tx bank send "$TREASURY_ADDR" "$RECIP_ADDR" 1000uesi \
  --generate-only --chain-id "$CHAIN_ID" --node "$RPC_URL" \
  --gas 250000 --fees 2000uesi > "$TMPDIR/l37-send-unsigned.json"
for i in 1 2 3; do
  "$NEW_BIN" tx sign "$TMPDIR/l37-send-unsigned.json" --multisig "$TREASURY_ADDR" --from "treasury-signer-$i" \
    --sign-mode amino-json --offline --account-number "$TR_ACC_NUM" --sequence "$TR_SEQ" \
    --keyring-backend test --home "$KR" --chain-id "$CHAIN_ID" --output-document "$TMPDIR/l37-send-sig-$i.json"
done
"$NEW_BIN" tx multisign "$TMPDIR/l37-send-unsigned.json" treasury \
  "$TMPDIR/l37-send-sig-1.json" "$TMPDIR/l37-send-sig-2.json" "$TMPDIR/l37-send-sig-3.json" \
  --offline --account-number "$TR_ACC_NUM" --sequence "$TR_SEQ" \
  --keyring-backend test --home "$KR" --chain-id "$CHAIN_ID" > "$TMPDIR/l37-send-signed.json"
L37_SEND_OUT=$("$NEW_BIN" tx broadcast "$TMPDIR/l37-send-signed.json" --node "$RPC_URL" --output json 2>&1 || true)
python3 - "$L37_SEND_OUT" <<'PY'
import json, sys
raw = sys.argv[1]
s, e = raw.find("{"), raw.rfind("}")
assert s != -1 and e > s, f"FAIL (L37 MsgSend): non-JSON response: {raw}"
d = json.loads(raw[s:e+1])
assert int(d.get("code", 0)) != 0, f"FAIL (L37 MsgSend): expected non-zero error code, got: {d}"
assert "treasury option b (l37)" in str(d.get("raw_log", "")).lower(), f"FAIL (L37 MsgSend): unexpected raw_log: {d}"
print("L37 live check 1/2: MsgSend from treasury REFUSED as expected (code=" + str(d["code"]) + ")")
PY

# 2. Allowed MsgFundCommunityPool from treasury must SUCCEED
"$NEW_BIN" tx distribution fund-community-pool 10000uesi \
  --from "$TREASURY_ADDR" --generate-only --chain-id "$CHAIN_ID" --node "$RPC_URL" \
  --gas 250000 --fees 2000uesi > "$TMPDIR/l37-fund-unsigned.json"
for i in 1 2 3; do
  "$NEW_BIN" tx sign "$TMPDIR/l37-fund-unsigned.json" --multisig "$TREASURY_ADDR" --from "treasury-signer-$i" \
    --sign-mode amino-json --offline --account-number "$TR_ACC_NUM" --sequence "$TR_SEQ" \
    --keyring-backend test --home "$KR" --chain-id "$CHAIN_ID" --output-document "$TMPDIR/l37-fund-sig-$i.json"
done
"$NEW_BIN" tx multisign "$TMPDIR/l37-fund-unsigned.json" treasury \
  "$TMPDIR/l37-fund-sig-1.json" "$TMPDIR/l37-fund-sig-2.json" "$TMPDIR/l37-fund-sig-3.json" \
  --offline --account-number "$TR_ACC_NUM" --sequence "$TR_SEQ" \
  --keyring-backend test --home "$KR" --chain-id "$CHAIN_ID" > "$TMPDIR/l37-fund-signed.json"
L37_FUND_OUT=$("$NEW_BIN" tx broadcast "$TMPDIR/l37-fund-signed.json" --node "$RPC_URL" --output json 2>&1)
L37_TXHASH=$(python3 - "$L37_FUND_OUT" <<'PY'
import json, sys
raw = sys.argv[1]
s, e = raw.find("{"), raw.rfind("}")
assert s != -1 and e > s, f"FAIL (L37 MsgFundCommunityPool): non-JSON response: {raw}"
d = json.loads(raw[s:e+1])
assert int(d.get("code", 0)) == 0, f"FAIL (L37 MsgFundCommunityPool): broadcast failed: {d}"
print(d["txhash"])
PY
)
sleep 3
L37_QTX=$("$NEW_BIN" query tx "$L37_TXHASH" --node "$RPC_URL" --output json)
python3 - "$L37_QTX" <<'PY'
import json, sys
d = json.loads(sys.argv[1])
assert int(d.get("code", 0)) == 0, f"FAIL (L37 MsgFundCommunityPool): tx failed on-chain: {d}"
print("L37 live check 2/2: MsgFundCommunityPool from treasury SUCCEEDED on-chain (txhash=" + d["txhash"] + ")")
PY

PUB_KEY_TYPES=$(curl -sf "$HTTP_RPC/consensus_params" | python3 -c "
import sys, json
cp = json.load(sys.stdin)['result']['consensus_params']
pts = cp['validator']['pub_key_types']
assert pts == ['ed25519'], f'unexpected pub_key_types: {pts}'
print(','.join(pts))
")
echo "Post-rehearsal validator pub_key_types verified (ML-DSA OFF): $PUB_KEY_TYPES"

kill "$NODE_PID" 2>/dev/null || true
wait "$NODE_PID" 2>/dev/null || true
NODE_PID=""

"$NEW_BIN" export --home "$NODE_HOME" > "$TMPDIR/exported-post.json" 2>/dev/null
python3 - "$TMPDIR/exported-post.json" <<'PY'
import json, sys
g = json.load(open(sys.argv[1]))
es = g["app_state"]["esistate"]
minted = int(es["total_ever_minted"])
assert 1_200_000_000_000_000 <= minted <= 1_500_000_000_000_000, f"bad total_ever_minted: {minted}"
assert int(es["vesting_cliff_end_time"]) > 0, "vesting_cliff_end_time lost"
assert len(es["vesting_restricted_addresses"]) == 4, f"expected 4 restricted addrs, got {es['vesting_restricted_addresses']}"
assert es["validator_delegation_address"], "validator_delegation_address lost"
assert es.get("treasury_address"), "treasury_address lost"
print(f"Exported post-rehearsal state verified: total_ever_minted={minted} uesi, esistate intact")
PY

echo "=== PASS: Automated v0.55.1-rehearsal live upgrade test (L20) succeeded! ==="
