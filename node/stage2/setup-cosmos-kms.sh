#!/usr/bin/env bash
# Stage 2 Cosmos-KMS (github.com/cosmos/kms v0.1.0) remote signer setup for CometBFT v0.40 (L30 / F-04).
#
# Upstream source & docs:
#   - https://github.com/cosmos/kms (tag v0.1.0, commit 4bd83922ee35b4d7db8e9f805bbbe3de12b22893)
#   - https://docs.cosmos.network/sdk/latest/kms/remote-signing
#
# IMPORTANT:
#   - Run this script on a SEPARATE KMS HOST (never co-located on the validator host).
#   - cosmos/kms uses a dial-out model: it connects outbound to the validator's priv_validator_laddr
#     over a private network / WireGuard tunnel (so the KMS host exposes ZERO inbound ports).
#   - Uses kms.yaml (YAML format for cosmos/kms v0.1.0), NOT legacy TMKMS TOML.
#   - Does NOT generate or commit production validator keys.
set -euo pipefail

ALLOW_LOCAL_TEST=0
for arg in "$@"; do
  case "$arg" in
    --allow-local-test) ALLOW_LOCAL_TEST=1 ;;
    *) echo "ERROR: unknown argument: $arg" >&2; exit 1 ;;
  esac
done

COSMOS_KMS_TAG="v0.1.0"
COSMOS_KMS_COMMIT="4bd83922ee35b4d7db8e9f805bbbe3de12b22893"
COSMOS_KMS_SHA256_AMD64="2dd4aa84bbf05ec85dabdaedf5b9f41fe1eeb93574248109eab5a2a2668406cc"

KMS_USER="${KMS_USER:-cosmoskms}"
KMS_HOME="${KMS_HOME:-/var/lib/cosmos-kms}"
KMS_BIN="${KMS_BIN:-/usr/local/bin/kms}"
ESI_CHAIN_ID="${ESI_CHAIN_ID:-esi-stage2-private}"
ESI_VALIDATOR_ADDR="${ESI_VALIDATOR_ADDR:-}"
SKIP_SHA_CHECK="${ESI_SKIP_KMS_SHA_CHECK:-0}"

if [ "$(id -u)" -ne 0 ]; then
  echo "ERROR: run as root (sudo)" >&2
  exit 1
fi

if [ -z "$ESI_VALIDATOR_ADDR" ]; then
  echo "ERROR: set ESI_VALIDATOR_ADDR='tcp://<VALIDATOR_PRIVATE_OR_WG_IP>:26659'" >&2
  echo "       (Cosmos-KMS must run on a SEPARATE host from the validator.)" >&2
  exit 1
fi

if [ "$ALLOW_LOCAL_TEST" -eq 0 ]; then
  case "$ESI_VALIDATOR_ADDR" in
    *127.0.0.1*|*localhost*|*\[::1\]*)
      echo "ERROR: ESI_VALIDATOR_ADDR ($ESI_VALIDATOR_ADDR) points to loopback!" >&2
      echo "Stage 2 requires Cosmos-KMS on a SEPARATE host (L30). Pass --allow-local-test only for local CI tests." >&2
      exit 1
      ;;
  esac
fi

[ -x "$KMS_BIN" ] || { echo "ERROR: $KMS_BIN not found. Build github.com/cosmos/kms @ $COSMOS_KMS_TAG ($COSMOS_KMS_COMMIT) first." >&2; exit 1; }

if [ "$SKIP_SHA_CHECK" -eq 0 ] && [ "$(uname -m)" = "x86_64" ]; then
  ACTUAL_SHA="$(sha256sum "$KMS_BIN" | awk '{print $1}')"
  if [ "$ACTUAL_SHA" != "$COSMOS_KMS_SHA256_AMD64" ]; then
    echo "FAIL: $KMS_BIN SHA-256 mismatch!" >&2
    echo "  Expected (cosmos/kms $COSMOS_KMS_TAG / $COSMOS_KMS_COMMIT): $COSMOS_KMS_SHA256_AMD64" >&2
    echo "  Actual: $ACTUAL_SHA" >&2
    echo "Rebuild from pinned tag $COSMOS_KMS_TAG with CGO_ENABLED=1 go build -trimpath -buildvcs=false -ldflags=\"-s -w\" ./cmd/kms" >&2
    exit 1
  fi
  echo "PASS: verified $KMS_BIN SHA-256 ($ACTUAL_SHA)"
fi

echo "=== [1/4] Creating dedicated cosmos-kms user & restricted directory (0700) ==="
id -u "$KMS_USER" >/dev/null 2>&1 || useradd --system --home-dir "$KMS_HOME" --shell /usr/sbin/nologin "$KMS_USER"
mkdir -p "$KMS_HOME/secrets" "$KMS_HOME/state"
chmod 700 "$KMS_HOME" "$KMS_HOME/secrets" "$KMS_HOME/state"
chown -R "$KMS_USER:$KMS_USER" "$KMS_HOME"

echo "=== [2/4] Initializing Cosmos-KMS identity key (kms init) ==="
if [ ! -f "$KMS_HOME/identity.json" ]; then
  sudo -u "$KMS_USER" "$KMS_BIN" init --home "$KMS_HOME" >/dev/null
fi
chmod 600 "$KMS_HOME/identity.json"

echo "=== [3/4] Writing kms.yaml (Cosmos-KMS v0.1.0 format for CometBFT v0.40) ==="
cat > "$KMS_HOME/kms.yaml" <<YAML
# ESI Chain Cosmos-KMS configuration (github.com/cosmos/kms $COSMOS_KMS_TAG, CometBFT v0.40)
# Docs: https://docs.cosmos.network/sdk/latest/kms/remote-signing
# Consensus key algorithm MUST remain ed25519 while IBC is active (ML-DSA-65 OFF).

chains:
  - id: "$ESI_CHAIN_ID"
    state_file: "state/${ESI_CHAIN_ID}_priv_validator_state.json"

validators:
  - chain_id: "$ESI_CHAIN_ID"
    addr: "$ESI_VALIDATOR_ADDR"
    identity_key: "identity.json"
    reconnect: true

keys:
  - chain_ids:
      - "$ESI_CHAIN_ID"
    backend: "file" # Stage 2 testnet; switch to "pkcs11" (HSM) or "awskms" for mainnet (L9)
    algorithm: "ed25519"
    key_file: "secrets/${ESI_CHAIN_ID}_priv_validator_key.json"
YAML
chmod 600 "$KMS_HOME/kms.yaml"
chown -R "$KMS_USER:$KMS_USER" "$KMS_HOME"

echo "=== [4/4] Installing cosmos-kms systemd unit ==="
cat > /etc/systemd/system/cosmos-kms.service <<UNIT
[Unit]
Description=ESI Chain Cosmos-KMS Remote Validator Signer ($COSMOS_KMS_TAG)
After=network-online.target
Wants=network-online.target

[Service]
User=$KMS_USER
Group=$KMS_USER
ExecStart=$KMS_BIN start --home $KMS_HOME
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ReadWritePaths=$KMS_HOME

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
echo ""
echo "Cosmos-KMS ($COSMOS_KMS_TAG) installed at $KMS_HOME/kms.yaml"
echo "Follow docs/stage2/COSMOS_KMS_CUTOVER.md for the ONE-SIGNER-AT-A-TIME cutover carrying priv_validator_state.json:"
echo "  1. Stop esichaind on the validator host first (NEVER run local file signing and KMS concurrently)."
echo "  2. Copy priv_validator_state.json -> $KMS_HOME/state/${ESI_CHAIN_ID}_priv_validator_state.json (chmod 600)."
echo "  3. Move priv_validator_key.json   -> $KMS_HOME/secrets/${ESI_CHAIN_ID}_priv_validator_key.json (chmod 600) and shred it on the validator host."
echo "  4. Start KMS first: sudo systemctl enable --now cosmos-kms"
echo "  5. Start validator: sudo systemctl start esichaind"
