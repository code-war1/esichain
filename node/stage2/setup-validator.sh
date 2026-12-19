#!/usr/bin/env bash
# Non-expert Stage 2 Validator setup script (SDK v0.55.2 + cosmos-kms Day 1 + full server hardening).
# Hardening applied by default:
#   - SSH keys only (PasswordAuthentication no, PermitRootLogin prohibit-password)
#   - UFW firewall (public RPC/API/P2P CLOSED; validator P2P reachable ONLY from its own sentry IP)
#   - fail2ban (automatic blocking of repeated failed SSH logins)
#   - unattended-upgrades (automatic OS security updates)
#   - chrony NTP (prevents CometBFT consensus clock drift)
#   - Strict post-edit TOML verification (verify-node-config.py); aborts before service install if anything mismatches.
# Pass --config-only to run only config editing + strict verification against an existing initialized ESI_HOME (used in CI).
# Does NOT generate or store production keys in git and does NOT provision any cloud servers.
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
ESI_MONIKER="${ESI_MONIKER:-esi-val-1}"
ESI_CHAIN_ID="${ESI_CHAIN_ID:-esi-stage2-private}"
ESI_SENTRY_PEER="${ESI_SENTRY_PEER:-}"
ESI_SENTRY_IP="${ESI_SENTRY_IP:-}"
ESI_KMS_IP="${ESI_KMS_IP:-127.0.0.1}"
ESI_MONITORING_IP="${ESI_MONITORING_IP:-}"
ESI_KMS_PORT="${ESI_KMS_PORT:-26659}"
ESI_RPC_LADDR="${ESI_RPC_LADDR:-tcp://127.0.0.1:26657}"
ESI_MIN_GAS_PRICES="${ESI_MIN_GAS_PRICES:-0.005uesi}"

[ -n "$ESI_SENTRY_PEER" ] || { echo "ERROR: set ESI_SENTRY_PEER='<node_id>@<sentry_ip>:26656'" >&2; exit 1; }
ESI_SENTRY_ID="${ESI_SENTRY_PEER%%@*}"
if [ -z "$ESI_SENTRY_ID" ] || [ "$ESI_SENTRY_ID" = "$ESI_SENTRY_PEER" ]; then
  echo "ERROR: ESI_SENTRY_PEER must have format '<node_id>@<sentry_ip>:26656'" >&2
  exit 1
fi

if [ "$CONFIG_ONLY" -eq 0 ]; then
  if [ "$(id -u)" -ne 0 ]; then
    echo "ERROR: run as root (sudo)" >&2
    exit 1
  fi
  [ -x "$ESI_BIN" ] || { echo "ERROR: $ESI_BIN not found or not executable" >&2; exit 1; }
  [ -n "$ESI_SENTRY_IP" ] || { echo "ERROR: set ESI_SENTRY_IP='<sentry_ip>'" >&2; exit 1; }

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

  echo "=== [3/6] Initializing node config ==="
  if [ ! -f "$ESI_HOME/config/config.toml" ]; then
    sudo -u "$ESI_USER" "$ESI_BIN" init "$ESI_MONIKER" --chain-id "$ESI_CHAIN_ID" --default-denom uesi --home "$ESI_HOME" >/dev/null
  fi
fi

echo "=== [4/6] Hardening config.toml & app.toml (pex=false, private sentry peer, cosmos-kms Day 1) ==="
python3 - "$ESI_HOME/config/config.toml" "$ESI_HOME/config/app.toml" "$ESI_SENTRY_PEER" "$ESI_SENTRY_ID" "$ESI_RPC_LADDR" "$ESI_KMS_PORT" "$ESI_MIN_GAS_PRICES" <<'PY'
import re, sys

cfg_path, app_path, sentry_peer, sentry_id, rpc_laddr, kms_port, min_gas = sys.argv[1:8]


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
        (None, "priv_validator_laddr", f'"tcp://127.0.0.1:{kms_port}"'),
        ("rpc", "laddr", f'"{rpc_laddr}"'),
        ("p2p", "pex", "false"),
        ("p2p", "persistent_peers", f'"{sentry_peer}"'),
        ("p2p", "unconditional_peer_ids", f'"{sentry_id}"'),
        ("p2p", "seeds", '""'),
        ("p2p", "addr_book_strict", "false"),
        ("instrumentation", "prometheus", "true"),
    ],
)

set_toml_values(
    app_path,
    [
        (None, "minimum-gas-prices", f'"{min_gas}"'),
        ("api", "enable", "false"),
    ],
)
PY

# Strict post-edit verification (L21): abort immediately if any setting is not exact.
python3 "$SCRIPT_DIR/verify-node-config.py" \
  --home "$ESI_HOME" \
  --role validator \
  --rpc-laddr "$ESI_RPC_LADDR" \
  --persistent-peers "$ESI_SENTRY_PEER" \
  --unconditional-peer-ids "$ESI_SENTRY_ID" \
  --priv-validator-laddr "tcp://127.0.0.1:${ESI_KMS_PORT}" \
  --min-gas-prices "$ESI_MIN_GAS_PRICES"

if [ "$CONFIG_ONLY" -eq 1 ]; then
  exit 0
fi

chown -R "$ESI_USER:$ESI_USER" "$ESI_HOME"

echo "=== [5/6] Configuring UFW firewall (public RPC/API/P2P CLOSED) ==="
if command -v ufw >/dev/null 2>&1; then
  ufw default deny incoming
  ufw default allow outgoing
  ufw allow 22/tcp comment 'SSH (key-only + fail2ban)'
  ufw allow from "$ESI_SENTRY_IP" to any port 26656 proto tcp comment 'ESI Sentry P2P only'
  ufw allow from "$ESI_KMS_IP" to any port "$ESI_KMS_PORT" proto tcp comment 'cosmos-kms remote signer'
  if [ -n "$ESI_MONITORING_IP" ]; then
    ufw allow from "$ESI_MONITORING_IP" to any port 26660 proto tcp comment 'Prometheus CometBFT metrics'
    ufw allow from "$ESI_MONITORING_IP" to any port 9100 proto tcp comment 'Prometheus node_exporter'
  fi
  ufw --force enable
else
  echo "WARNING: ufw not installed — allow ONLY Sentry ($ESI_SENTRY_IP:26656), cosmos-kms ($ESI_KMS_IP:$ESI_KMS_PORT), and Monitoring ($ESI_MONITORING_IP:26660)"
fi

echo "=== [6/6] Installing systemd service ==="
cat > /etc/systemd/system/esichaind.service <<UNIT
[Unit]
Description=ESI Chain Validator Node
After=network-online.target
Wants=network-online.target

[Service]
User=$ESI_USER
Group=$ESI_USER
ExecStartPre=/usr/bin/env python3 $SCRIPT_DIR/verify-node-config.py --home $ESI_HOME --role validator --rpc-laddr $ESI_RPC_LADDR --persistent-peers $ESI_SENTRY_PEER --unconditional-peer-ids $ESI_SENTRY_ID --priv-validator-laddr tcp://127.0.0.1:$ESI_KMS_PORT --min-gas-prices $ESI_MIN_GAS_PRICES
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
echo "Validator setup & hardening complete!"
echo "  Validator Node ID : $NODE_ID"
echo "  Add this ID to private_peer_ids on your paired Sentry node."
echo "  Next: copy verified genesis.json to $ESI_HOME/config/genesis.json, configure cosmos-kms (setup-cosmos-kms.sh), then run:"
echo "    sudo systemctl enable --now esichaind"
