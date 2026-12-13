#!/usr/bin/env python3
"""Tiny status page for an ESI home node: synced? peers? height? rewards? (http://127.0.0.1:8800)"""
import http.server, json, sys, urllib.request, html
env = dict(l.strip().split("=", 1) for l in open(sys.argv[1]) if "=" in l)
RPC, API, PORT = env["RPC"], env["API"], int(env["STATUS_PORT"])
def get(u):
    try: return json.load(urllib.request.urlopen(u, timeout=3))
    except Exception: return None
def info():
    s = get("http://127.0.0.1:%s/status" % RPC); n = get("http://127.0.0.1:%s/net_info" % RPC)
    if not s: return {"running": False}
    r = s["result"]; si = r["sync_info"]
    d = {"running": True, "synced": not si["catching_up"], "height": si["latest_block_height"], "time": si["latest_block_time"][:19],
         "peers": int(n["result"]["n_peers"]) if n else 0, "moniker": r["node_info"]["moniker"], "network": r["node_info"]["network"],
         "validator_power": r["validator_info"]["voting_power"]}
    try:
        val = open(env["ESI_HOME"] + "/validator-address").read().split()
        oper = val[1]
        c = get("http://127.0.0.1:%s/cosmos/distribution/v1beta1/validators/%s/commission" % (API, oper))
        o = get("http://127.0.0.1:%s/cosmos/distribution/v1beta1/delegators/%s/rewards" % (API, val[0]))
        amt = lambda lst: sum(float(x["amount"]) for x in (lst or []) if x["denom"] == "uesi") / 1e6
        d["rewards_esi"] = round(amt(c and c["commission"]["commission"]) + amt(o and o["total"]), 6)
    except Exception: d["rewards_esi"] = None
    return d
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        d = info()
        if self.path == "/json":
            b = json.dumps(d).encode(); self.send_response(200); self.send_header("content-type", "application/json")
        else:
            ok = lambda x: "<b style='color:#00866F'>yes</b>" if x else "<b style='color:#D7263D'>no</b>"
            rows = [("Node running", ok(d["running"]))]
            if d["running"]:
                rows += [("Synced", ok(d["synced"]) + ("" if d["synced"] else " (catching up, this is normal at first)")), ("Peers connected", d["peers"]),
                         ("Block height", d["height"]), ("Last block", d["time"] + " UTC"), ("Network", d["network"]), ("Name", html.escape(d["moniker"])),
                         ("Validator", "yes (power %s)" % d["validator_power"] if d["validator_power"] != "0" else "no (helping as a full node)"),
                         ("Rewards waiting", "%s ESI" % d["rewards_esi"] if d["rewards_esi"] is not None else "-")]
            b = ("<!doctype html><meta name=viewport content='width=device-width,initial-scale=1'><meta http-equiv=refresh content=10>"
                 "<title>ESI node</title><body style='font-family:sans-serif;background:#FFFBF2;color:#16213A;border-top:6px solid #F5B800;padding:20px;max-width:520px;margin:auto'>"
                 "<h2 style='color:#16213A'><span style='color:#F5B800'>●</span> My ESI node</h2><table style='width:100%;font-size:17px;border-collapse:collapse'>" +
                 "".join("<tr><td style='color:#5E6A80;padding:10px 0;border-bottom:1px solid #F0E2BC'>%s</td><td style='text-align:right;font-weight:700;border-bottom:1px solid #F0E2BC'>%s</td></tr>" % r for r in rows) +
                 "</table><p style='color:#5E6A80;font-size:13px'>Refreshes every 10 s. Test network: coins have no value.</p>").encode()
            self.send_response(200); self.send_header("content-type", "text/html; charset=utf-8")
        self.end_headers(); self.wfile.write(b)
http.server.ThreadingHTTPServer(("127.0.0.1", PORT), H).serve_forever()
