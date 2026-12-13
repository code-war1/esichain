#!/usr/bin/env bash
# Checks that the arm64 esichaind binary used by the Android app works as a phone node: runs it under qemu-aarch64 on an x86 machine
# with the same settings the app's NodeService writes (pruned, state sync, no tx index, small peer limits).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$HERE/../.."   # repository root
H="$HERE/phone-node-test"; BIN="${ESI_ARM64_BINARY:-$ROOT/bin/esichaind-linux-arm64}"; Q="qemu-aarch64-static"
RPC1="127.0.0.1:26757"; RPC2="127.0.0.1:26857"     # state-sync snapshot servers (testnet node1, node2)
[ -f "$H/pid" ] && kill "$(cat "$H/pid")" 2>/dev/null || true
rm -rf "$H"; mkdir -p "$H"
$Q "$BIN" init phone-sim --chain-id esi-testnet-local --default-denom uesi --home "$H" >/dev/null 2>&1
cp "$ROOT/node/testnet/data/genesis.json" "$H/config/genesis.json"
LATEST=$(curl -s "http://$RPC1/status" | python3 -c 'import sys,json;print(json.load(sys.stdin)["result"]["sync_info"]["latest_block_height"])')
TRUST=$((LATEST-50)); HASH=$(curl -s "http://$RPC1/block?height=$TRUST" | python3 -c 'import sys,json;print(json.load(sys.stdin)["result"]["block_id"]["hash"])')
python3 - "$H" "$(cat "$ROOT/node/testnet/data/peers.txt")" "$RPC1,$RPC2" "$TRUST" "$HASH" <<'PY'
import sys
h, peers, rpcs, th, hh = sys.argv[1:6]
def edit(path, subs):
    L = open(path).read().split("\n")
    for sect, key, val in subs:
        cur = None
        for i, l in enumerate(L):
            s = l.strip()
            if s.startswith("[") and s.endswith("]"): cur = s[1:-1]
            elif s.startswith(key + " = ") and cur == sect: L[i] = key + " = " + val; break
        else: raise SystemExit("missing %s %s" % (sect, key))
    open(path, "w").write("\n".join(L))
edit(h + "/config/config.toml", [("rpc", "laddr", '"tcp://127.0.0.1:28657"'), ("p2p", "laddr", '"tcp://127.0.0.1:28656"'), (None, "proxy_app", '"tcp://127.0.0.1:28658"'),
  ("p2p", "persistent_peers", '"%s"' % peers), ("p2p", "addr_book_strict", "false"), ("p2p", "allow_duplicate_ip", "true"),
  ("p2p", "max_num_inbound_peers", "10"), ("p2p", "max_num_outbound_peers", "5"),
  ("statesync", "enable", "true"), ("statesync", "rpc_servers", '"%s"' % rpcs), ("statesync", "trust_height", th), ("statesync", "trust_hash", '"%s"' % hh),
  ("tx_index", "indexer", '"null"'), ("rpc", "pprof_laddr", '""')])
edit(h + "/config/app.toml", [(None, "minimum-gas-prices", '"0.005uesi"'), (None, "pruning", '"custom"'), (None, "pruning-keep-recent", '"100"'),
  (None, "pruning-interval", '"10"'), (None, "min-retain-blocks", "1000"), ("api", "enable", "false"), ("grpc", "address", '"127.0.0.1:29090"')])
PY
echo "trust height $TRUST hash $HASH"
nohup $Q "$BIN" start --home "$H" > "$H/node.log" 2>&1 & echo $! > "$H/pid"
echo "started arm64 node under qemu (pid $(cat "$H/pid"))"
