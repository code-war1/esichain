#!/usr/bin/env bash
# Non-expert Stage 2 Sentry Node setup script (public P2P, validator shielding, full OS hardening).
# Hardening applied by default: SSH keys only, UFW firewall, fail2ban, unattended-upgrades, chrony NTP,
# and strict post-edit TOML verification (verify-node-config.py).
# Pass --config-only to run only config editing + strict verification against an existing initialized ESI_HOME (used in CI).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_ONLY=0
for arg in "$@"; do
  case "$arg" in
    --config-only) CONFIG_ONLY=1 ;;
    *) echo "ERROR: unknown argument: $arg" >&2; exit 1 ;;
  esac
done

ESI_USER="${ESI_USER:-esichain}"
ESI_HOME="${ESI_HOME:-/var/lib/esichain}"
ESI_BIN="${ESI_BIN:-/usr/local/bin/esichaind}"
ESI_MONIKER="${ESI_MONIKER:-esi-sentry-1}"
ESI_CHAIN_ID="${ESI_CHAIN_ID:-esi-stage2-private}"
ESI_VALIDATOR_IP="${ESI_VALIDATOR_IP:-}"
ESI_VALIDATOR_ID="${ESI_VALIDATOR_ID:-}"
ESI_MONITORING_IP="${ESI_MONITORING_IP:-}"
ESI_RPC_LADDR="${ESI_RPC_LADDR:-tcp://127.0.0.1:26657}"
ESI_MIN_GAS_PRICES="${ESI_MIN_GAS_PRICES:-0.005uesi}"

ESI_PERSISTENT_PEERS=""
if [ -n "$ESI_VALIDATOR_ID" ] && [ -n "$ESI_VALIDATOR_IP" ]; then
  ESI_PERSISTENT_PEERS="${ESI_VALIDATOR_ID}@${ESI_VALIDATOR_IP}:26656"
fi

if [ "$CONFIG_ONLY" -eq 0 ]; then
  if [ "$(id -u)" -ne 0 ]; then
    echo "ERROR: run as root (sudo)" >&2
    exit 1
  fi
  [ -x "$ESI_BIN" ] || { echo "ERROR: $ESI_BIN not found or not executable" >&2; exit 1; }

  echo "=== [1/6] Applying baseline OS hardening (SSH keys only, fail2ban, unattended-upgrades, chrony) ==="
  if command -v apt-get >/dev/null 2>&1; then
    export DEBIAN_FRONTEND=noninteractive
    apt-get update -qq
    apt-get install -y -qq ufw fail2ban unattended-upgrades chrony curl python3 >/dev/null
    systemctl enable --now chrony fail2ban unattended-upgrades >/dev/null 2>&1 || true
    cat > /etc/apt/apt.conf.d/20auto-upgrades <<'AUTO'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
AUTO
  fi

  mkdir -p /etc/ssh/sshd_config.d
  cat > /etc/ssh/sshd_config.d/99-esichain-hardening.conf <<'SSH'
# ESI Chain Stage 2 SSH hardening (keys only — no password logins)
PasswordAuthentication no
PermitRootLogin prohibit-password
PubkeyAuthentication yes
ChallengeResponseAuthentication no
KbdInteractiveAuthentication no
X11Forwarding no
SSH
  if command -v sshd >/dev/null 2>&1 && sshd -t 2>/dev/null; then
    systemctl reload ssh 2>/dev/null || systemctl reload sshd 2>/dev/null || true
  fi

  echo "=== [2/6] Creating dedicated user and data directory ==="
  id -u "$ESI_USER" >/dev/null 2>&1 || useradd --system --home-dir "$ESI_HOME" --shell /usr/sbin/nologin "$ESI_USER"
  mkdir -p "$ESI_HOME"
  chown -R "$ESI_USER:$ESI_USER" "$ESI_HOME"

  echo "=== [3/6] Initializing sentry config ==="
  if [ ! -f "$ESI_HOME/config/config.toml" ]; then
    sudo -u "$ESI_USER" "$ESI_BIN" init "$ESI_MONIKER" --chain-id "$ESI_CHAIN_ID" --default-denom uesi --home "$ESI_HOME" >/dev/null
  fi
fi

echo "=== [4/6] Configuring sentry peering & private_peer_ids ==="
python3 - "$ESI_HOME/config/config.toml" "$ESI_HOME/config/app.toml" "$ESI_VALIDATOR_ID" "$ESI_PERSISTENT_PEERS" "$ESI_RPC_LADDR" "$ESI_MIN_GAS_PRICES" <<'PY'
import re, sys

cfg_path, app_path, val_id, persistent_peers, rpc_laddr, min_gas = sys.argv[1:7]


def set_toml_values(path: str, updates: list[tuple[str | None, str, str]]) -> None:
    lines = open(path, encoding="utf-8").read().splitlines()
    for section, key, value in updates:
        cur = None
        replaced = False
        pattern = re.compile(rf'^(\s*){re.escape(key)}\s*=\s*.*$')
        for idx, line in enumerate(lines):
            stripped = line.strip()
            if stripped.startswith("[") and stripped.endswith("]") and not stripped.startswith("[["):
                cur = stripped[1:-1].strip()
                continue
            if cur == section and pattern.match(line):
                lines[idx] = f"{key} = {value}"
                replaced = True
                break
        if not replaced:
            raise RuntimeError(f"Key {key!r} in section {section!r} not found in {path}")
    open(path, "w", encoding="utf-8").write("\n".join(lines) + "\n")


set_toml_values(
    cfg_path,
    [
        (None, "priv_validator_laddr", '""'),
        ("rpc", "laddr", f'"{rpc_laddr}"'),
        ("p2p", "pex", "true"),
        ("p2p", "addr_book_strict", "false"),
        ("p2p", "private_peer_ids", f'"{val_id}"'),
        ("p2p", "unconditional_peer_ids", f'"{val_id}"'),
        ("p2p", "persistent_peers", f'"{persistent_peers}"'),
        ("instrumentation", "prometheus", "true"),
    ],
)

set_toml_values(
    app_path,
    [
        (None, "minimum-gas-prices", f'"{min_gas}"'),
    ],
)
PY

# Strict post-edit verification (L21): abort immediately if any setting is not exact.
python3 "$SCRIPT_DIR/verify-node-config.py" \
  --home "$ESI_HOME" \
  --role sentry \
  --rpc-laddr "$ESI_RPC_LADDR" \
  --persistent-peers "$ESI_PERSISTENT_PEERS" \
  --private-peer-ids "$ESI_VALIDATOR_ID" \
  --unconditional-peer-ids "$ESI_VALIDATOR_ID" \
  --priv-validator-laddr "" \
  --min-gas-prices "$ESI_MIN_GAS_PRICES"

if [ "$CONFIG_ONLY" -eq 1 ]; then
  exit 0
fi

chown -R "$ESI_USER:$ESI_USER" "$ESI_HOME"

echo "=== [5/6] Configuring UFW firewall (public P2P 26656 open, metrics restricted) ==="
if command -v ufw >/dev/null 2>&1; then
  ufw default deny incoming
  ufw default allow outgoing
  ufw allow 22/tcp comment 'SSH (key-only + fail2ban)'
  ufw allow 26656/tcp comment 'ESI Public P2P'
  if [ -n "$ESI_MONITORING_IP" ]; then
    ufw allow from "$ESI_MONITORING_IP" to any port 26660 proto tcp comment 'Prometheus CometBFT metrics'
    ufw allow from "$ESI_MONITORING_IP" to any port 9100 proto tcp comment 'Prometheus node_exporter'
  fi
  ufw --force enable
fi

echo "=== [6/6] Installing systemd service ==="
cat > /etc/systemd/system/esichaind.service <<UNIT
[Unit]
Description=ESI Chain Sentry Node
After=network-online.target
Wants=network-online.target

[Service]
User=$ESI_USER
Group=$ESI_USER
ExecStartPre=/usr/bin/env python3 $SCRIPT_DIR/verify-node-config.py --home $ESI_HOME --role sentry --rpc-laddr $ESI_RPC_LADDR --persistent-peers "$ESI_PERSISTENT_PEERS" --private-peer-ids "$ESI_VALIDATOR_ID" --unconditional-peer-ids "$ESI_VALIDATOR_ID" --priv-validator-laddr "" --min-gas-prices $ESI_MIN_GAS_PRICES
ExecStart=$ESI_BIN start --home $ESI_HOME
Restart=on-failure
RestartSec=5
LimitNOFILE=65535
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=full

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
NODE_ID=$(sudo -u "$ESI_USER" "$ESI_BIN" comet show-node-id --home "$ESI_HOME")
echo ""
echo "Sentry setup & hardening complete!"
echo "  Sentry Node ID : $NODE_ID"
echo "  Pass ESI_SENTRY_PEER='$NODE_ID@<THIS_SENTRY_IP>:26656' when running setup-validator.sh."
echo "  After validator setup, add the validator Node ID to private_peer_ids in $ESI_HOME/config/config.toml."
