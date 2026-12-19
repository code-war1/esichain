#!/usr/bin/env bash
# Stage 2 cosmos-kms remote signer setup template (replaces deprecated TMKMS from Cosmos SDK v0.55+).
# Creates config directory, hardened systemd unit, and template config WITHOUT any real keys.
set -euo pipefail

KMS_USER="${KMS_USER:-cosmoskms}"
KMS_HOME="${KMS_HOME:-/var/lib/cosmos-kms}"
KMS_BIN="${KMS_BIN:-/usr/local/bin/cosmos-kms}"
ESI_CHAIN_ID="${ESI_CHAIN_ID:-esi-stage2-private}"
ESI_VALIDATOR_ADDR="${ESI_VALIDATOR_ADDR:-tcp://127.0.0.1:26659}"

if [ "$(id -u)" -ne 0 ]; then
  echo "ERROR: run as root (sudo)" >&2
  exit 1
fi

echo "=== [1/3] Creating dedicated cosmos-kms user & restricted directory (0700) ==="
id -u "$KMS_USER" >/dev/null 2>&1 || useradd --system --home-dir "$KMS_HOME" --shell /usr/sbin/nologin "$KMS_USER"
mkdir -p "$KMS_HOME/secrets" "$KMS_HOME/state"
chmod 700 "$KMS_HOME" "$KMS_HOME/secrets" "$KMS_HOME/state"

echo "=== [2/3] Writing cosmos-kms.toml template (ed25519; ML-DSA-65 OFF while IBC active) ==="
cat > "$KMS_HOME/cosmos-kms.toml" <<TOML
# ESI Chain cosmos-kms remote signer configuration (Cosmos SDK v0.55+ / CometBFT v0.40+)
# NOTE: TMKMS is deprecated from Cosmos SDK v0.55. Do NOT use TMKMS on v0.55+.
# NOTE: Keep consensus key type as ed25519 while IBC is active (ML-DSA-65 OFF).

[[chain]]
id = "$ESI_CHAIN_ID"
key_format = { type = "bech32", account_key_prefix = "esipub", consensus_key_prefix = "esivalconspub" }
state_file = "$KMS_HOME/state/${ESI_CHAIN_ID}_priv_validator_state.json"

[[validator]]
chain_id = "$ESI_CHAIN_ID"
addr = "$ESI_VALIDATOR_ADDR"
secret_key = "$KMS_HOME/secrets/kms-identity.key"
protocol_version = "v0.38"
reconnect = true

[[providers.softsign]]
chain_ids = ["$ESI_CHAIN_ID"]
key_type = "consensus"
path = "$KMS_HOME/secrets/${ESI_CHAIN_ID}-consensus.key"
# For mainnet (L9), replace softsign with hardware HSM / YubiHSM2 provider.
TOML
chmod 600 "$KMS_HOME/cosmos-kms.toml"
chown -R "$KMS_USER:$KMS_USER" "$KMS_HOME"

echo "=== [3/3] Installing cosmos-kms systemd unit ==="
cat > /etc/systemd/system/cosmos-kms.service <<UNIT
[Unit]
Description=ESI Chain cosmos-kms Remote Validator Signer
After=network-online.target
Wants=network-online.target

[Service]
User=$KMS_USER
Group=$KMS_USER
ExecStart=$KMS_BIN start -c $KMS_HOME/cosmos-kms.toml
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
echo "cosmos-kms template installed at $KMS_HOME/cosmos-kms.toml"
echo "Manual operator steps before starting (NO real keys are generated automatically):"
echo "  1. Install verified cosmos-kms binary to $KMS_BIN"
echo "  2. Generate kms-identity.key and import/generate consensus key in $KMS_HOME/secrets/ (chmod 600)"
echo "  3. Set priv_validator_laddr = '$ESI_VALIDATOR_ADDR' in validator config.toml"
echo "  4. Remove priv_validator_key.json from the validator host after verifying remote signing"
echo "  5. Start: sudo systemctl enable --now cosmos-kms"
