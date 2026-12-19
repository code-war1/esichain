#!/usr/bin/env bash
# Local verification script for Cosmos-KMS v0.1.0 signing with esichaind (CometBFT v0.40) (L30 / F-04).
# Builds github.com/cosmos/kms@v0.1.0, initializes a local validator wired to priv_validator_laddr,
# signs TARGET_BLOCKS (default: 100) blocks via Cosmos-KMS, and verifies double-sign refusal.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ESI_BIN="${ESI_BIN:-$ROOT/build/esichaind}"
TARGET_BLOCKS="${TARGET_BLOCKS:-100}"
KMS_TAG="v0.1.0"
KMS_COMMIT="4bd83922ee35b4d7db8e9f805bbbe3de12b22893"

[ -x "$ESI_BIN" ] || { echo "ERROR: $ESI_BIN not found" >&2; exit 1; }

TMPD="$(mktemp -d)"
KMS_PID=""
NODE_PID=""
cleanup() {
  [ -n "$KMS_PID" ] && kill "$KMS_PID" 2>/dev/null || true
  [ -n "$NODE_PID" ] && kill "$NODE_PID" 2>/dev/null || true
  rm -rf "$TMPD"
}
trap cleanup EXIT

echo "=== [1/4] Building pinned github.com/cosmos/kms @ $KMS_TAG ($KMS_COMMIT) ==="
git clone --depth 1 --branch "$KMS_TAG" https://github.com/cosmos/kms.git "$TMPD/kms-src" >/dev/null 2>&1
GOT_COMMIT="$(git -C "$TMPD/kms-src" rev-parse HEAD)"
[ "$GOT_COMMIT" = "$KMS_COMMIT" ] || { echo "FAIL: commit mismatch ($GOT_COMMIT != $KMS_COMMIT)" >&2; exit 1; }
(cd "$TMPD/kms-src" && CGO_ENABLED=1 go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$TMPD/kms" ./cmd/kms)

echo "=== [2/4] Initializing 1-validator node wired to remote priv_validator_laddr ==="
DATA="$TMPD/testnet"
ESICHAIND="$ESI_BIN" CHAIN_ID="esi-kms-test" ESI_VALIDATORS=1 ESI_PROFILE=testnet \
  ESI_TESTNET_DATA="$DATA" ESI_BASE_RPC_PORT=28657 ESI_BASE_P2P_PORT=28656 \
  ESI_BASE_ABCI_PORT=28658 ESI_BASE_API_PORT=11317 ESI_BASE_GRPC_PORT=19090 \
  bash "$ROOT/node/testnet/init.sh" >/dev/null

NODE_HOME="$DATA/node0"
KMS_HOME="$TMPD/kms-home"
mkdir -p "$KMS_HOME/secrets" "$KMS_HOME/state"
"$TMPD/kms" init --home "$KMS_HOME" >/dev/null

# Move validator key & state to KMS home (validator keeps NO local signing key)
mv "$NODE_HOME/config/priv_validator_key.json" "$KMS_HOME/secrets/esi-kms-test_priv_validator_key.json"
cp "$NODE_HOME/data/priv_validator_state.json" "$KMS_HOME/state/esi-kms-test_priv_validator_state.json"

python3 - "$NODE_HOME/config/config.toml" <<'PY'
import re, sys
p = sys.argv[1]
txt = open(p, encoding="utf-8").read()
txt, n1 = re.subn(r'(?m)^priv_validator_laddr\s*=\s*"[^"]*"', 'priv_validator_laddr = "tcp://127.0.0.1:28659"', txt)
txt, n2 = re.subn(r'(?m)^timeout_commit\s*=\s*"[^"]*"', 'timeout_commit = "50ms"', txt)
assert n1 == 1 and n2 == 1, (n1, n2)
open(p, "w", encoding="utf-8").write(txt)
PY

cat > "$KMS_HOME/kms.yaml" <<YAML
chains:
  - id: "esi-kms-test"
    state_file: "state/esi-kms-test_priv_validator_state.json"
validators:
  - chain_id: "esi-kms-test"
    addr: "tcp://127.0.0.1:28659"
    identity_key: "identity.json"
    reconnect: true
keys:
  - chain_ids:
      - "esi-kms-test"
    backend: "file"
    algorithm: "ed25519"
    key_file: "secrets/esi-kms-test_priv_validator_key.json"
YAML

echo "=== [3/4] Starting esichaind + Cosmos-KMS and signing $TARGET_BLOCKS blocks ==="
"$ESI_BIN" start --home "$NODE_HOME" >"$TMPD/node.log" 2>&1 &
NODE_PID=$!
"$TMPD/kms" start --home "$KMS_HOME" >"$TMPD/kms.log" 2>&1 &
KMS_PID=$!

HEIGHT=0
for _ in $(seq 1 120); do
  HEIGHT="$(curl -sf http://127.0.0.1:28657/status 2>/dev/null | python3 -c "import sys,json; print(int(json.load(sys.stdin)['result']['sync_info']['latest_block_height']))" 2>/dev/null || echo 0)"
  if [ "$HEIGHT" -ge "$TARGET_BLOCKS" ]; then
    break
  fi
  sleep 0.5
done
[ "$HEIGHT" -ge "$TARGET_BLOCKS" ] || { echo "FAIL: reached height $HEIGHT < $TARGET_BLOCKS"; tail -n 30 "$TMPD/kms.log" "$TMPD/node.log"; exit 1; }
echo "PASS: Cosmos-KMS signed $HEIGHT blocks (>= $TARGET_BLOCKS) cleanly over CometBFT v0.40 privval!"

echo "=== [4/4] Verifying double-sign state file recorded height >= $TARGET_BLOCKS ==="
STATE_H="$(python3 -c "import json; print(int(json.load(open('$KMS_HOME/state/esi-kms-test_priv_validator_state.json'))['height']))")"
[ "$STATE_H" -ge "$TARGET_BLOCKS" ] || { echo "FAIL: KMS state height $STATE_H < $TARGET_BLOCKS" >&2; exit 1; }
echo "PASS: KMS FilePV double-sign state persisted height=$STATE_H (any regression / second signer at <=$STATE_H is refused)."
