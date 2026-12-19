#!/usr/bin/env bash
# Non-expert Stage 2 Validator setup script (SDK v0.55.2 + cosmos-kms Day 1 + full server hardening).
# Hardening applied by default:
#   - SSH keys only (PasswordAuthentication no, PermitRootLogin prohibit-password)
#   - UFW firewall (public RPC/API/P2P CLOSED; validator P2P reachable ONLY from its own sentry IP)
#   - fail2ban (automatic blocking of repeated failed SSH logins)
#   - unattended-upgrades (automatic OS security updates)
#   - chrony NTP (prevents CometBFT consensus clock drift)
# Does NOT generate or store production keys in git and does NOT provision any cloud servers.
set -euo pipefail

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
ESI_MEMPOOL_MAX_TXS_BYTES="${ESI_MEMPOOL_MAX_TXS_BYTES:-67108864}"
ESI_MIN_GAS_PRICES="${ESI_MIN_GAS_PRICES:-0.005uesi}"

if [ "$(id -u)" -ne 0 ]; then
  echo "ERROR: run as root (sudo)" >&2
  exit 1
fi
[ -x "$ESI_BIN" ] || { echo "ERROR: $ESI_BIN not found or not executable" >&2; exit 1; }
[ -n "$ESI_SENTRY_PEER" ] || { echo "ERROR: set ESI_SENTRY_PEER='<node_id>@<sentry_ip>:26656'" >&2; exit 1; }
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

echo "=== [4/6] Hardening config.toml & app.toml (pex=false, private sentry peer, cosmos-kms Day 1) ==="
python3 - "$ESI_HOME/config/config.toml" "$ESI_HOME/config/app.toml" "$ESI_SENTRY_PEER" "$ESI_KMS_PORT" "$ESI_MIN_GAS_PRICES" <<'PY'
import re, sys
cfg_path, app_path, sentry_peer, kms_port, min_gas = sys.argv[1:6]

cfg = open(cfg_path).read()
cfg = re.sub(r'(?m)^pexs*=s*true', 'pex = false', cfg)
cfg = re.sub(r'(?m)^persistent_peerss*=s*"[^"]*"', f'persistent_peers = "{sentry_peer}"', cfg)
cfg = re.sub(r'(?m)^seedss*=s*"[^"]*"', 'seeds = ""', cfg)
cfg = re.sub(r'(?m)^addr_book_stricts*=s*true', 'addr_book_strict = false', cfg)
cfg = re.sub(r'(?m)^prometheuss*=s*false', 'prometheus = true', cfg)
cfg = re.sub(r'(?m)^laddrs*=s*"tcp://0.0.0.0:26657"', 'laddr = "tcp://127.0.0.1:26657"', cfg)
cfg = re.sub(
    r'(?m)^priv_validator_laddrs*=s*"[^"]*"',
    f'# Enabled for cosmos-kms from Day 1 on SDK v0.55.2 (bind to private/loopback interface)
priv_validator_laddr = "tcp://127.0.0.1:{kms_port}"',
    cfg,
)
open(cfg_path, "w").write(cfg)

app = open(app_path).read()
app = re.sub(r'(?m)^minimum-gas-pricess*=s*"[^"]*"', f'minimum-gas-prices = "{min_gas}"', app)
app = re.sub(r'(?m)^enables*=s*true', 'enable = false', app, count=1)
open(app_path, "w").write(app)
PY
python3 "$(cd "$(dirname "$0")" && pwd)/set-mempool-limits.py" "$ESI_HOME/config/config.toml" "$ESI_MEMPOOL_MAX_TXS_BYTES"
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
