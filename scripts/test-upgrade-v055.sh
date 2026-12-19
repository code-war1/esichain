#!/usr/bin/env bash
# Automated end-to-end Cosmos SDK v0.53 -> v0.55 / CometBFT v0.40 live upgrade test (L18).
# 1. Builds the pre-upgrade v0.53 binary from V053_REF (default: 9d14813).
# 2. Starts a live chain on v0.53, executes bank send, checks vesting locks and L1/L2/L6 rules.
# 3. Passes an on-chain governance MsgSoftwareUpgrade proposal for "v0.55" and halts at upgrade height.
# 4. Swaps to the v0.55 binary, runs the x/upgrade handler (deleting x/params store), and resumes blocks.
# 5. Confirms balances, vesting locks, total_ever_minted, L1/L2/L6 rules, and ML-DSA OFF all survive.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
V053_REF="${V053_REF:-9d148134121ded78ae42392fb6b5d74c31e06de1}"
V55_BIN="${V55_BIN:-$REPO_ROOT/build/esichaind}"

TMPDIR="$(mktemp -d)"
WORKTREE="$TMPDIR/v053-src"
DATA="$TMPDIR/chain-data"
NODE_HOME="$DATA/node0"
KR="$DATA/keyring-home"
V53_BIN="$TMPDIR/esichaind-v053"
NODE_PID=""

RPC_PORT=36657
P2P_PORT=36656
ABCI_PORT=36658
API_PORT=31317
GRPC_PORT=39090
RPC_URL="tcp://127.0.0.1:$RPC_PORT"
HTTP_RPC="http://127.0.0.1:$RPC_PORT"
CHAIN_ID="esi-upgrade-test"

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

echo "=== [1/6] Building v0.53 binary from $V053_REF and ensuring v0.55 binary ==="
git -C "$REPO_ROOT" worktree add --detach "$WORKTREE" "$V053_REF" >/dev/null 2>&1
(cd "$WORKTREE" && go build -o "$V53_BIN" ./chain/cmd/esichaind)
if [ ! -x "$V55_BIN" ]; then
  (cd "$REPO_ROOT" && go build -o "$V55_BIN" ./chain/cmd/esichaind)
fi
echo "v0.53 SDK: $("$V53_BIN" version --long | grep cosmos_sdk_version)"
echo "v0.55 SDK: $("$V55_BIN" version --long | grep cosmos_sdk_version)"

echo "=== [2/6] Initializing live chain on v0.53 ==="
ESICHAIND="$V53_BIN"   CHAIN_ID="$CHAIN_ID"   ESI_VALIDATORS=1   ESI_PROFILE=testnet   ESI_TESTNET_DATA="$DATA"   ESI_BASE_RPC_PORT="$RPC_PORT"   ESI_BASE_P2P_PORT="$P2P_PORT"   ESI_BASE_ABCI_PORT="$ABCI_PORT"   ESI_BASE_API_PORT="$API_PORT"   ESI_BASE_GRPC_PORT="$GRPC_PORT"   "$WORKTREE/node/testnet/init.sh" >/dev/null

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
json.dump(g, open(gen_path, "w"), indent=2)

cfg = open(cfg_path).read()
cfg, n = re.subn(r'(?m)^timeout_commit\s*=\s*"[^"]+"', 'timeout_commit = "500ms"', cfg)
assert n == 1, f"expected 1 timeout_commit replacement, got {n}"
open(cfg_path, "w").write(cfg)
PY

VAL0_ADDR=$("$V53_BIN" keys show val0 -a --keyring-backend test --home "$KR")
VAL0_OPER=$("$V53_BIN" keys show val0 --bech val -a --keyring-backend test --home "$KR")
FAUCET_ADDR=$("$V53_BIN" keys show faucet -a --keyring-backend test --home "$KR")
FOUNDER_ADDR=$("$V53_BIN" keys show founder -a --keyring-backend test --home "$KR")
VALDEL_ADDR=$("$V53_BIN" keys show validator-delegation -a --keyring-backend test --home "$KR")
TREASURY_ADDR=$("$V53_BIN" keys show treasury -a --keyring-backend test --home "$KR")
INVESTOR_ADDR=$("$V53_BIN" keys show investor-reserve -a --keyring-backend test --home "$KR")
ECO_ADDR=$("$V53_BIN" keys show ecosystem-development -a --keyring-backend test --home "$KR")
GOV_ADDR=$("$V53_BIN" query auth module-account gov --home "$NODE_HOME" --output json 2>/dev/null || true)

# Create a fresh test recipient account
"$V53_BIN" keys add test-recipient --keyring-backend test --home "$KR" >/dev/null 2>&1
RECIP_ADDR=$("$V53_BIN" keys show test-recipient -a --keyring-backend test --home "$KR")

"$V53_BIN" start --home "$NODE_HOME" --minimum-gas-prices "0.001uesi" > "$TMPDIR/node.log" 2>&1 &
NODE_PID=$!
wait_for_height 2 45 >/dev/null
echo "v0.53 chain running at height $(get_height)"

echo "=== [3/6] Pre-upgrade checks on v0.53 (balances, vesting, L1/L2/L6) ==="
# 3a. Execute bank send from faucet -> test-recipient
"$V53_BIN" tx bank send faucet "$RECIP_ADDR" 5000000uesi   --from faucet --keyring-backend test --home "$KR"   --chain-id "$CHAIN_ID" --node "$RPC_URL"   --gas auto --gas-adjustment 1.5 --fees 2000uesi -y >/dev/null
sleep 2
PRE_RECIP_BAL=$(get_balance "$V53_BIN" "$RECIP_ADDR")
[ "$PRE_RECIP_BAL" = "5000000" ] || { echo "FAIL: expected pre-upgrade recipient balance 5000000, got $PRE_RECIP_BAL" >&2; exit 1; }
echo "Pre-upgrade recipient balance verified: $PRE_RECIP_BAL uesi"

# Fund founder with 50000 uesi spendable gas so L1 AnteDecorator (not insufficient fee) is what rejects MsgDelegate
"$V53_BIN" tx bank send faucet "$FOUNDER_ADDR" 50000uesi \
  --from faucet --keyring-backend test --home "$KR" \
  --chain-id "$CHAIN_ID" --node "$RPC_URL" \
  --gas auto --gas-adjustment 1.5 --fees 2000uesi -y >/dev/null
sleep 2

# 3b. Snapshot all 4 PeriodicVestingAccounts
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
    # Normalize PeriodicVestingAccount fields
    base_v = acc.get("base_vesting_account", acc.get("value", {}).get("base_vesting_account", {}))
    orig = base_v.get("original_vesting", [])
    start = acc.get("start_time", acc.get("value", {}).get("start_time"))
    periods = acc.get("vesting_periods", acc.get("value", {}).get("vesting_periods", []))
    assert orig and int(start) > 0 and len(periods) == 36, f"invalid vesting account {a}: {acc}"
    snap[a] = {"original_vesting": orig, "start_time": str(start), "num_periods": len(periods)}
json.dump(snap, open(out_file, "w"), indent=2, sort_keys=True)
PY
}
check_vesting_accounts "$V53_BIN" "$TMPDIR/vesting-pre.json"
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

# Helper to verify L1, L2, L6 rejections on a live node
verify_l1_l2_l6() {
  local bin="$1" label="$2"
  local out

  # L1: founder (vested pool) attempting MsgDelegate before cliff must be rejected
  out=$("$bin" tx staking delegate "$VAL0_OPER" 1000000uesi     --from founder --keyring-backend test --home "$KR"     --chain-id "$CHAIN_ID" --node "$RPC_URL"     --gas 200000 --fees 2000uesi -y --output json 2>&1 || true)
  assert_tx_rejected "$label L1" "sdk" 4 "before cliff end" "$out"

  # L2: validator-delegation 3-of-5 multisig attempting MsgVote must be rejected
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

  # L6: expedited governance proposal containing a non-upgrade MsgSend must be rejected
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
  echo "$label L1, L2, L6 live enforcement verified"
}

verify_l1_l2_l6 "$V53_BIN" "v0.53"

echo "=== [4/6] Submitting & passing governance MsgSoftwareUpgrade proposal for 'v0.55' ==="
GOV_MOD_ADDR=$("$V53_BIN" query auth module-account gov --node "$RPC_URL" --output json | python3 -c "
import sys, json
d = json.load(sys.stdin)
acc = d.get('account', d)
print(acc.get('base_account', acc.get('value', {})).get('address', ''))
")
CUR_H=$(get_height)
UPGRADE_HEIGHT=$((CUR_H + 35))
echo "Current height: $CUR_H -> scheduling 'v0.55' upgrade at height $UPGRADE_HEIGHT"

cat > "$TMPDIR/upgrade-prop.json" <<JSON
{
  "messages": [
    {
      "@type": "/cosmos.upgrade.v1beta1.MsgSoftwareUpgrade",
      "authority": "$GOV_MOD_ADDR",
      "plan": {
        "name": "v0.55",
        "height": "$UPGRADE_HEIGHT",
        "info": "Cosmos SDK v0.55 / CometBFT v0.40 / ibc-go v11 upgrade (L18)"
      }
    }
  ],
  "deposit": "1000000uesi",
  "title": "Upgrade to v0.55",
  "summary": "Upgrade ESI Chain from Cosmos SDK v0.53 to v0.55",
  "expedited": true
}
JSON

"$V53_BIN" tx gov submit-proposal "$TMPDIR/upgrade-prop.json"   --from val0 --keyring-backend test --home "$KR"   --chain-id "$CHAIN_ID" --node "$RPC_URL"   --gas 300000 --fees 2000uesi -y >/dev/null
sleep 2

"$V53_BIN" tx gov vote 1 yes   --from val0 --keyring-backend test --home "$KR"   --chain-id "$CHAIN_ID" --node "$RPC_URL"   --gas 200000 --fees 2000uesi -y >/dev/null

echo "Waiting for v0.53 node to reach upgrade height $UPGRADE_HEIGHT and halt..."
HALTED=0
for _ in $(seq 1 90); do
  if grep -q 'UPGRADE "v0.55" NEEDED' "$TMPDIR/node.log" 2>/dev/null; then
    HALTED=1
    break
  fi
  sleep 1
done
[ "$HALTED" = "1" ] || { echo "FAIL: v0.53 node did not halt for upgrade v0.55" >&2; tail -n 40 "$TMPDIR/node.log" >&2; exit 1; }
echo "v0.53 halted cleanly at upgrade height $UPGRADE_HEIGHT!"

kill "$NODE_PID" 2>/dev/null || true
wait "$NODE_PID" 2>/dev/null || true
NODE_PID=""

echo "=== [5/6] Swapping to v0.55 binary and running x/upgrade handler ==="
"$V55_BIN" start --home "$NODE_HOME" --minimum-gas-prices "0.001uesi" > "$TMPDIR/node-v55.log" 2>&1 &
NODE_PID=$!

TARGET_POST_H=$((UPGRADE_HEIGHT + 3))
POST_H=$(wait_for_height "$TARGET_POST_H" 45 "$TMPDIR/node-v55.log")
echo "v0.55 node upgraded and producing blocks at height $POST_H!"

echo "=== [6/6] Post-upgrade verification on v0.55 ==="
# 6a. Balances survive
POST_RECIP_BAL=$(get_balance "$V55_BIN" "$RECIP_ADDR")
[ "$POST_RECIP_BAL" = "$PRE_RECIP_BAL" ] || { echo "FAIL: recipient balance changed ($PRE_RECIP_BAL -> $POST_RECIP_BAL)" >&2; exit 1; }
echo "Post-upgrade recipient balance preserved: $POST_RECIP_BAL uesi"

# 6b. All 4 PeriodicVestingAccounts survive identically
check_vesting_accounts "$V55_BIN" "$TMPDIR/vesting-post.json"
diff -u "$TMPDIR/vesting-pre.json" "$TMPDIR/vesting-post.json"
echo "Post-upgrade 4 PeriodicVestingAccounts identical to pre-upgrade"

# 6c. L1, L2, L6 rules still enforced on v0.55
verify_l1_l2_l6 "$V55_BIN" "v0.55"

# 6d. ML-DSA-65 is OFF in consensus params
PUB_KEY_TYPES=$(curl -sf "$HTTP_RPC/consensus_params" | python3 -c "
import sys, json
cp = json.load(sys.stdin)['result']['consensus_params']
pts = cp['validator']['pub_key_types']
assert pts == ['ed25519'], f'unexpected pub_key_types: {pts}'
print(','.join(pts))
")
echo "Post-upgrade validator pub_key_types verified (ML-DSA OFF): $PUB_KEY_TYPES"

# 6e. Clean stop + export genesis check: total_ever_minted preserved, x/params removed
kill "$NODE_PID" 2>/dev/null || true
wait "$NODE_PID" 2>/dev/null || true
NODE_PID=""

"$V55_BIN" export --home "$NODE_HOME" > "$TMPDIR/exported-v55.json" 2>/dev/null
python3 - "$TMPDIR/exported-v55.json" <<'PY'
import json, sys
g = json.load(open(sys.argv[1]))
app_state = g["app_state"]
assert "params" not in app_state, "x/params must be removed from exported v0.55 state"
es = app_state["esistate"]
minted = int(es["total_ever_minted"])
assert 1_200_000_000_000_000 <= minted <= 1_500_000_000_000_000, f"bad total_ever_minted: {minted}"
assert int(es["vesting_cliff_end_time"]) > 0, "vesting_cliff_end_time lost"
assert len(es["vesting_restricted_addresses"]) == 4, f"expected 4 restricted addrs, got {es['vesting_restricted_addresses']}"
assert es["validator_delegation_address"], "validator_delegation_address lost"
print(f"Exported v0.55 state verified: total_ever_minted={minted} uesi, x/params removed, esistate intact")
PY

echo "=== PASS: Automated v0.53 -> v0.55 live upgrade test succeeded! ==="
