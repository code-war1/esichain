#!/usr/bin/env bash
# ESI Chain one-click home node (Linux, or Windows via WSL2 Ubuntu).
#   curl -fsSL <URL-to-this-file> | bash         (when published; nothing is published yet)
#   ./install.sh                                  (from a copy of this repository)
# It: gets esichaind, sets up a pruned full node, starts it as a service, and opens a status page
# on http://127.0.0.1:8800 (synced? peers? rewards?). It never becomes a validator unless you run
# become-validator.sh yourself.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
ESI_HOME="${ESI_HOME:-$HOME/.esichain}"
CHAIN_ID="${CHAIN_ID:-esi-testnet-local}"
MONIKER="${ESI_MONIKER:-esi-home-$(hostname | tr -cd 'a-zA-Z0-9-' | head -c 20)}"
OFF="${ESI_PORT_OFFSET:-0}"        # set e.g. 1000 to run next to another node on the same computer
P2P=$((26656+OFF)); RPC=$((26657+OFF)); ABCI=$((26658+OFF)); API=$((1317+OFF)); GRPC=$((9090+OFF)); STATUS_PORT="${ESI_STATUS_PORT:-$((8800+OFF))}"
say() { printf '\n\033[1;33m==> %s\033[0m\n' "$*"; }

say "1/6 Checking this computer"
arch=$(uname -m); case "$arch" in x86_64) A=amd64;; aarch64|arm64) A=arm64;; *) echo "Unsupported CPU: $arch"; exit 1;; esac
mem=$(awk '/MemTotal/{print int($2/1024)}' /proc/meminfo); disk=$(df -Pm "$HOME" | awk 'NR==2{print $4}')
echo "CPU: $arch ($(nproc) cores)  RAM: ${mem} MB  free disk: ${disk} MB"
[ "$mem" -lt 900 ] && echo "WARNING: under 1 GB RAM. The node may be slow or stop."
[ "$disk" -lt 5000 ] && echo "WARNING: under 5 GB free disk."
for c in curl python3; do command -v $c >/dev/null || { echo "Please install $c first (sudo apt install $c)"; exit 1; }; done

say "2/6 Getting esichaind"
mkdir -p "$ESI_HOME/bin"; BIN="$ESI_HOME/bin/esichaind"
if [ -n "${ESI_BINARY:-}" ]; then cp "$ESI_BINARY" "$BIN"
elif [ -x "$HERE/../../bin/esichaind-linux-$A" ]; then cp "$HERE/../../bin/esichaind-linux-$A" "$BIN"
elif [ "$A" = amd64 ] && [ -x "$HERE/../../bin/esichaind" ]; then cp "$HERE/../../bin/esichaind" "$BIN"
elif [ "$A" = amd64 ] && [ -x "$HERE/../../build/esichaind" ]; then cp "$HERE/../../build/esichaind" "$BIN"
elif command -v esichaind >/dev/null; then cp "$(command -v esichaind)" "$BIN"
elif [ -n "${ESI_BINARY_URL:-}" ]; then curl -fL "$ESI_BINARY_URL" -o "$BIN"
else echo "No esichaind found. Build it first: (go build -o build/esichaind ./chain/cmd/esichaind), or set ESI_BINARY=/path/to/esichaind."; exit 1; fi
if [ -n "${ESI_BINARY_SHA256:-}" ]; then echo "$ESI_BINARY_SHA256  $BIN" | sha256sum -c - || { echo "Checksum mismatch: do not run this file."; exit 1; }; fi
chmod +x "$BIN"; "$BIN" version 2>/dev/null || true

say "3/6 Setting up the node in $ESI_HOME"
if [ ! -f "$ESI_HOME/config/genesis.json" ]; then
  "$BIN" init "$MONIKER" --chain-id "$CHAIN_ID" --default-denom uesi --home "$ESI_HOME" >/dev/null 2>&1
fi
if [ -n "${ESI_GENESIS:-}" ]; then cp "$ESI_GENESIS" "$ESI_HOME/config/genesis.json"
elif [ -n "${ESI_GENESIS_URL:-}" ]; then curl -fL "$ESI_GENESIS_URL" -o "$ESI_HOME/config/genesis.json"
elif [ -f "$HERE/../testnet/data/genesis.json" ]; then cp "$HERE/../testnet/data/genesis.json" "$ESI_HOME/config/genesis.json"
else echo "No genesis file. Set ESI_GENESIS_URL."; exit 1; fi
PEERS="${ESI_PEERS:-$(cat "$HERE/../testnet/data/peers.txt" 2>/dev/null || true)}"
python3 - "$ESI_HOME" "$RPC" "$P2P" "$ABCI" "$API" "$GRPC" "$PEERS" <<'PY'
import sys
h, rpc, p2p, abci, api, grpc, peers = sys.argv[1:8]
def edit(path, subs):
    lines = open(path).read().split("\n")
    for sect, key, val in subs:
        cur = None
        for i, l in enumerate(lines):
            s = l.strip()
            if s.startswith("[") and s.endswith("]"): cur = s[1:-1]
            elif s.startswith(key + " = ") and cur == sect:
                lines[i] = key + " = " + val; break
        else: raise SystemExit("cannot set %s %s" % (sect, key))
    open(path, "w").write("\n".join(lines))
edit(h + "/config/config.toml", [("rpc", "laddr", '"tcp://127.0.0.1:%s"' % rpc), ("p2p", "laddr", '"tcp://0.0.0.0:%s"' % p2p),
  ("p2p", "persistent_peers", '"%s"' % peers), ("p2p", "addr_book_strict", "false"), ("p2p", "allow_duplicate_ip", "true"),
  (None, "proxy_app", '"tcp://127.0.0.1:%s"' % abci), ("rpc", "pprof_laddr", '""'), ("tx_index", "indexer", '"null"')])
edit(h + "/config/app.toml", [(None, "minimum-gas-prices", '"0.005uesi"'), (None, "pruning", '"custom"'),
  (None, "pruning-keep-recent", '"1000"'), (None, "pruning-interval", '"50"'),
  ("api", "enable", "true"), ("api", "address", '"tcp://127.0.0.1:%s"' % api), ("grpc", "address", '"127.0.0.1:%s"' % grpc)])
PY
cp "$HERE/status.py" "$ESI_HOME/bin/status.py" 2>/dev/null || true
cp "$HERE/become-validator.sh" "$ESI_HOME/bin/become-validator.sh" 2>/dev/null || true
cat > "$ESI_HOME/node.env" <<EOF
ESI_HOME=$ESI_HOME
CHAIN_ID=$CHAIN_ID
RPC=$RPC
API=$API
STATUS_PORT=$STATUS_PORT
EOF

say "4/6 Starting the node as a background service"
if command -v systemctl >/dev/null && systemctl --user show-environment >/dev/null 2>&1; then
  mkdir -p "$HOME/.config/systemd/user"
  cat > "$HOME/.config/systemd/user/esichaind.service" <<EOF
[Unit]
Description=ESI Chain node
After=network-online.target
[Service]
ExecStart=$BIN start --home $ESI_HOME
Restart=always
RestartSec=10
LimitNOFILE=65535
[Install]
WantedBy=default.target
EOF
  cat > "$HOME/.config/systemd/user/esi-status.service" <<EOF
[Unit]
Description=ESI node status page
[Service]
ExecStart=/usr/bin/env python3 $ESI_HOME/bin/status.py $ESI_HOME/node.env
Restart=always
[Install]
WantedBy=default.target
EOF
  systemctl --user daemon-reload; systemctl --user enable --now esichaind esi-status
  loginctl enable-linger "$USER" 2>/dev/null || echo "(Tip: run 'sudo loginctl enable-linger $USER' so the node keeps running after you log out.)"
  echo "Service: systemctl --user status esichaind   Logs: journalctl --user -u esichaind -f"
else
  echo "(systemd user services not available: using a simple background process instead)"
  [ -f "$ESI_HOME/node.pid" ] && kill "$(cat "$ESI_HOME/node.pid")" 2>/dev/null || true
  [ -f "$ESI_HOME/status.pid" ] && kill "$(cat "$ESI_HOME/status.pid")" 2>/dev/null || true
  nohup "$BIN" start --home "$ESI_HOME" > "$ESI_HOME/node.log" 2>&1 & echo $! > "$ESI_HOME/node.pid"
  nohup python3 "$ESI_HOME/bin/status.py" "$ESI_HOME/node.env" > "$ESI_HOME/status.log" 2>&1 & echo $! > "$ESI_HOME/status.pid"
  echo "Logs: $ESI_HOME/node.log   Stop: kill \$(cat $ESI_HOME/node.pid)"
fi

say "5/6 Waiting for the node to answer"
for i in $(seq 1 60); do curl -s "http://127.0.0.1:$RPC/status" >/dev/null && break; sleep 1; done
say "6/6 Done"
echo "Status page:  http://127.0.0.1:$STATUS_PORT"
echo "Your node ID: $("$BIN" comet show-node-id --home "$ESI_HOME")"
echo "To also become a validator (optional, read the guide first): $ESI_HOME/bin/become-validator.sh"
