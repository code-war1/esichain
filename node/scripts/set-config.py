#!/usr/bin/env python3
"""Edit an esichaind home's config.toml/app.toml (ports, peers, gas price, pruning)."""
import argparse, re
ap = argparse.ArgumentParser()
ap.add_argument("home"); ap.add_argument("--rpc", type=int, default=26657); ap.add_argument("--p2p", type=int, default=26656)
ap.add_argument("--abci", type=int, default=26658); ap.add_argument("--api", type=int, default=1317); ap.add_argument("--grpc", type=int, default=9090)
ap.add_argument("--peers", default=""); ap.add_argument("--public", action="store_true", help="listen on all interfaces for p2p")
ap.add_argument("--pruned", action="store_true", help="keep little history (home/phone nodes)")
a = ap.parse_args()
def edit(path, subs):
    lines = open(path).read().split("\n")
    for sect, key, val in subs:
        cur, done = None, False
        for idx, line in enumerate(lines):
            st = line.strip()
            if st.startswith("[") and st.endswith("]") and not st.startswith("[["):
                cur = st[1:-1]
            elif st.startswith(key + " = ") and (cur == sect or (sect is None and cur is None) or (sect is None and key in ("minimum-gas-prices","pruning","pruning-keep-recent","pruning-interval","proxy_app") and cur is None)):
                lines[idx] = key + " = " + val; done = True; break
        assert done, (path, sect, key)
    open(path, "w").write("\n".join(lines))
myport = ":%d" % a.p2p
peers = ",".join(p for p in a.peers.split(",") if p and not p.endswith(myport))
host = "0.0.0.0" if a.public else "127.0.0.1"
edit(a.home + "/config/config.toml", [
 ("rpc", "laddr", '"tcp://127.0.0.1:%d"' % a.rpc), ("rpc", "cors_allowed_origins", '["*"]'),
 ("p2p", "laddr", '"tcp://%s:%d"' % (host, a.p2p)), ("p2p", "persistent_peers", '"%s"' % peers),
 ("p2p", "addr_book_strict", "false"), ("p2p", "allow_duplicate_ip", "true"),
 ("consensus", "timeout_commit", '"2s"'), (None, "proxy_app", '"tcp://127.0.0.1:%d"' % a.abci),
 ("rpc", "pprof_laddr", '""'),
])
subs = [(None, "minimum-gas-prices", '"0.005uesi"'), ("api", "enable", "true"),
 ("api", "address", '"tcp://127.0.0.1:%d"' % a.api), ("api", "enabled-unsafe-cors", "true"),
 ("grpc", "address", '"127.0.0.1:%d"' % a.grpc),
 ("state-sync", "snapshot-interval", "100"), ("state-sync", "snapshot-keep-recent", "2")]
if a.pruned:
    subs += [(None, "pruning", '"custom"'), (None, "pruning-keep-recent", '"1000"'), (None, "pruning-interval", '"50"')]
edit(a.home + "/config/app.toml", subs)
