#!/usr/bin/env bash
# CI verification for L21: runs Stage 2 validator & sentry setup config editing and
# strict TOML verification against freshly initialized esichaind node homes, plus
# negative tamper tests proving misconfigurations are rejected.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${ESI_BIN:-$ROOT/build/esichaind}"
[ -x "$BIN" ] || { echo "ERROR: $BIN not found or not executable" >&2; exit 1; }

TMPDIR_ROOT="$(mktemp -d)"
trap 'rm -rf "$TMPDIR_ROOT"' EXIT

VAL_HOME="$TMPDIR_ROOT/validator"
SENTRY_HOME="$TMPDIR_ROOT/sentry"
SENTRY_ID="1111111111111111111111111111111111111111"
VAL_ID="2222222222222222222222222222222222222222"
SENTRY_PEER="${SENTRY_ID}@10.0.0.10:26656"

echo "=== Initializing fresh validator and sentry homes ==="
"$BIN" init esi-val-ci --chain-id esi-stage2-private --default-denom uesi --home "$VAL_HOME" >/dev/null 2>&1
"$BIN" init esi-sentry-ci --chain-id esi-stage2-private --default-denom uesi --home "$SENTRY_HOME" >/dev/null 2>&1

# Deliberately pre-poison validator RPC laddr to 0.0.0.0 to prove setup-validator.sh rewrites it to 127.0.0.1
python3 - "$VAL_HOME/config/config.toml" <<'PY'
import sys
p = sys.argv[1]
txt = open(p, encoding="utf-8").read().replace('laddr = "tcp://127.0.0.1:26657"', 'laddr = "tcp://0.0.0.0:26657"', 1)
open(p, "w", encoding="utf-8").write(txt)
PY

echo "=== Running setup-validator.sh --config-only ==="
ESI_HOME="$VAL_HOME" \
ESI_SENTRY_PEER="$SENTRY_PEER" \
ESI_KMS_PORT="26659" \
ESI_MIN_GAS_PRICES="0.005uesi" \
  bash "$ROOT/node/stage2/setup-validator.sh" --config-only

echo "=== Running setup-sentry.sh --config-only ==="
ESI_HOME="$SENTRY_HOME" \
ESI_VALIDATOR_ID="$VAL_ID" \
ESI_VALIDATOR_IP="10.0.0.20" \
ESI_MIN_GAS_PRICES="0.005uesi" \
  bash "$ROOT/node/stage2/setup-sentry.sh" --config-only

echo "=== Running negative tamper tests (must fail closed) ==="
expect_fail() {
  local label="$1"; shift
  if "$@" >/dev/null 2>&1; then
    echo "FAIL: tamper test '$label' unexpectedly succeeded!" >&2
    exit 1
  fi
  echo "PASS (rejected as expected): $label"
}

# Tamper 1: validator pex = true
BAD1="$TMPDIR_ROOT/bad1"; cp -r "$VAL_HOME" "$BAD1"
sed -i 's/^pex = false/pex = true/' "$BAD1/config/config.toml"
expect_fail "validator pex=true" python3 "$ROOT/node/stage2/verify-node-config.py" \
  --home "$BAD1" --role validator --persistent-peers "$SENTRY_PEER" --unconditional-peer-ids "$SENTRY_ID" --priv-validator-laddr "tcp://127.0.0.1:26659"

# Tamper 2: validator RPC bound to 0.0.0.0
BAD2="$TMPDIR_ROOT/bad2"; cp -r "$VAL_HOME" "$BAD2"
sed -i 's|tcp://127.0.0.1:26657|tcp://0.0.0.0:26657|' "$BAD2/config/config.toml"
expect_fail "validator RPC 0.0.0.0" python3 "$ROOT/node/stage2/verify-node-config.py" \
  --home "$BAD2" --role validator --persistent-peers "$SENTRY_PEER" --unconditional-peer-ids "$SENTRY_ID" --priv-validator-laddr "tcp://127.0.0.1:26659"

# Tamper 3: validator missing priv_validator_laddr
BAD3="$TMPDIR_ROOT/bad3"; cp -r "$VAL_HOME" "$BAD3"
sed -i 's|^priv_validator_laddr = .*|priv_validator_laddr = ""|' "$BAD3/config/config.toml"
expect_fail "validator empty priv_validator_laddr" python3 "$ROOT/node/stage2/verify-node-config.py" \
  --home "$BAD3" --role validator --persistent-peers "$SENTRY_PEER" --unconditional-peer-ids "$SENTRY_ID" --priv-validator-laddr "tcp://127.0.0.1:26659"

# Tamper 4: validator empty minimum-gas-prices
BAD4="$TMPDIR_ROOT/bad4"; cp -r "$VAL_HOME" "$BAD4"
sed -i 's|^minimum-gas-prices = .*|minimum-gas-prices = ""|' "$BAD4/config/app.toml"
expect_fail "validator empty minimum-gas-prices" python3 "$ROOT/node/stage2/verify-node-config.py" \
  --home "$BAD4" --role validator --persistent-peers "$SENTRY_PEER" --unconditional-peer-ids "$SENTRY_ID" --priv-validator-laddr "tcp://127.0.0.1:26659"

# Tamper 5: sentry with priv_validator_laddr set
BAD5="$TMPDIR_ROOT/bad5"; cp -r "$SENTRY_HOME" "$BAD5"
sed -i 's|^priv_validator_laddr = ""|priv_validator_laddr = "tcp://127.0.0.1:26659"|' "$BAD5/config/config.toml"
expect_fail "sentry non-empty priv_validator_laddr" python3 "$ROOT/node/stage2/verify-node-config.py" \
  --home "$BAD5" --role sentry --persistent-peers "${VAL_ID}@10.0.0.20:26656" --private-peer-ids "$VAL_ID" --unconditional-peer-ids "$VAL_ID" --priv-validator-laddr ""

echo "ALL L21 Stage 2 config & tamper checks PASSED."
