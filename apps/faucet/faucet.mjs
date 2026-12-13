// ESI test-coin faucet ("Get test coins" button). TEST NETWORK ONLY - coins have no value.
// Zero dependencies. Sends from the "faucet" key in the local test keyring using esichaind.
// Rate limits (env overridable): one claim per address per FAUCET_ADDR_COOLDOWN_S (default 24 h),
// FAUCET_IP_MAX claims per IP per 24 h (default 5), FAUCET_GLOBAL_MAX per hour (default 300).
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { execFile } from "node:child_process";
import { fileURLToPath } from "node:url";

const HERE = path.dirname(fileURLToPath(import.meta.url));
// Repository root (this file lives in apps/faucet/).
const KIT = path.resolve(HERE, "../..");
const BIN = process.env.ESICHAIND || [path.join(KIT, "bin/esichaind"), path.join(KIT, "build/esichaind")].find((p) => fs.existsSync(p)) || "esichaind";
const KR = process.env.ESI_KEYRING || path.join(KIT, "node/testnet/data/keyring-home");
const NODE = process.env.ESI_NODE || "tcp://127.0.0.1:26657";
const REST = process.env.ESI_REST || "http://127.0.0.1:1317";
const CHAIN_ID = process.env.CHAIN_ID || "esi-testnet-local";
const PORT = Number(process.env.FAUCET_PORT || 8789);
const HOST = process.env.FAUCET_HOST || "127.0.0.1";
const STATE = process.env.FAUCET_STATE || path.join(HERE, "data/faucet-state.json");
const ADDR_COOLDOWN = Number(process.env.FAUCET_ADDR_COOLDOWN_S || 86400);
const IP_MAX = Number(process.env.FAUCET_IP_MAX || 5);
const GLOBAL_MAX = Number(process.env.FAUCET_GLOBAL_MAX || 300);
const TOKEN_FILE = process.env.ESI_FAUCET_TOKEN || path.join(HERE, "data/internal-token");
fs.mkdirSync(path.dirname(STATE), { recursive: true });
if (!fs.existsSync(TOKEN_FILE)) fs.writeFileSync(TOKEN_FILE, crypto.randomBytes(24).toString("hex"), { mode: 0o600 });
const INTERNAL_TOKEN = fs.readFileSync(TOKEN_FILE, "utf8").trim();

// What each claim sends. "topup" is the public button; the start-up profiles are only for the
// local QR server (internal token) when it creates a brand-new demo wallet or merchant.
const PROFILES = {
  topup: "5000000uesi,10000000ustable",
  "wallet-start": "25000000uesi,50000000ustable",
  "merchant-start": "2000000uesi",
};

// ---- bech32 check (BIP-173) so typos are refused before anything is sent ----
const CH = "qpzry9x8gf2tvdw0s3jn54khce6mua7l";
function polymod(v) { const G = [0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3]; let c = 1; for (const x of v) { const b = c >> 25; c = ((c & 0x1ffffff) << 5) ^ x; for (let i = 0; i < 5; i++) if ((b >> i) & 1) c ^= G[i]; } return c; }
export function validEsiAddr(a) {
  if (typeof a !== "string" || a !== a.toLowerCase() || !/^esi1[02-9ac-hj-np-z]{38}$/.test(a)) return false;
  const hrp = "esi", data = [...a.slice(4)].map((c) => CH.indexOf(c));
  const exp = [...[...hrp].map((c) => c.charCodeAt(0) >> 5), 0, ...[...hrp].map((c) => c.charCodeAt(0) & 31)];
  return polymod([...exp, ...data]) === 1;
}

let st = { addr: {}, ip: {}, log: [] };
try { st = JSON.parse(fs.readFileSync(STATE, "utf8")); } catch {}
const save = () => fs.writeFileSync(STATE, JSON.stringify(st));
const now = () => Math.floor(Date.now() / 1000);

const run = (args) => new Promise((res, rej) => execFile(BIN, args, { maxBuffer: 1 << 22 }, (e, out, err) => e ? rej(new Error((err || e.message).split("\n").filter((l) => !/sonic/.test(l)).join(" ").slice(0, 400))) : res(out)));
let queue = Promise.resolve();
const serial = (fn) => { const p = queue.then(fn, fn); queue = p.catch(() => {}); return p; };

async function waitTx(hash) {
  for (let i = 0; i < 40; i++) {
    const r = await fetch(REST + "/cosmos/tx/v1beta1/txs/" + hash).catch(() => null);
    if (r && r.ok) { const j = await r.json(); return j.tx_response; }
    await new Promise((s) => setTimeout(s, 500));
  }
  throw new Error("transaction not included in time");
}
async function sendCoins(to, coins) {
  const out = await run(["tx", "bank", "send", "faucet", to, coins, "--chain-id", CHAIN_ID, "--node", NODE, "--keyring-backend", "test", "--home", KR,
    "--gas", "auto", "--gas-adjustment", "1.4", "--gas-prices", "0.005uesi", "--note", "esi-faucet", "-y", "-o", "json"]);
  const j = JSON.parse(out.slice(out.indexOf("{")));
  if (j.code) throw new Error("rejected: " + j.raw_log);
  const tr = await waitTx(j.txhash);
  if (tr.code) throw new Error("failed on-chain: " + tr.raw_log);
  return { hash: j.txhash, height: tr.height };
}

function clientIp(req) {
  const direct = req.socket.remoteAddress || "";
  const local = direct === "127.0.0.1" || direct === "::1" || direct === "::ffff:127.0.0.1";
  const xff = req.headers["x-forwarded-for"];
  return local && xff ? String(xff).split(",")[0].trim() : direct;
}
function json(res, code, obj) { res.writeHead(code, { "content-type": "application/json", "access-control-allow-origin": "*", "access-control-allow-headers": "content-type" }); res.end(JSON.stringify(obj)); }

http.createServer(async (req, res) => {
  try {
    const url = new URL(req.url, "http://x");
    if (req.method === "OPTIONS") return json(res, 204, {});
    if (url.pathname === "/status") {
      const r = await fetch(REST + "/cosmos/bank/v1beta1/balances/" + (await run(["keys", "show", "faucet", "-a", "--keyring-backend", "test", "--home", KR])).trim()).then((x) => x.json()).catch(() => null);
      return json(res, 200, { ok: true, chain: CHAIN_ID, profiles: PROFILES, limits: { addressCooldownSeconds: ADDR_COOLDOWN, perIpPerDay: IP_MAX, globalPerHour: GLOBAL_MAX }, faucetBalance: r && r.balances });
    }
    if (url.pathname !== "/claim" || req.method !== "POST") return json(res, 404, { error: "not found" });
    let body = ""; for await (const c of req) { body += c; if (body.length > 4096) return json(res, 413, { error: "too large" }); }
    const b = body ? JSON.parse(body) : {};
    const address = String(b.address || "").trim();
    if (!validEsiAddr(address)) return json(res, 400, { error: "That is not a valid ESI address (esi1...)." });
    const profile = PROFILES[b.profile] ? b.profile : "topup";
    if (profile !== "topup" && req.headers["x-esi-internal"] !== INTERNAL_TOKEN) return json(res, 403, { error: "profile not allowed" });
    const ip = clientIp(req), t = now();
    const isTopup = profile === "topup"; // start-up grants for brand-new demo accounts don't use up the address's daily top-up
    const last = isTopup ? (st.addr[address] || 0) : 0;
    if (t - last < ADDR_COOLDOWN) return json(res, 429, { error: "This address already got test coins. Try again in " + Math.ceil((ADDR_COOLDOWN - (t - last)) / 3600) + " h.", retryAfter: ADDR_COOLDOWN - (t - last) });
    st.ip[ip] = (st.ip[ip] || []).filter((x) => t - x < 86400);
    if (st.ip[ip].length >= IP_MAX) return json(res, 429, { error: "Too many requests from your network today. Try again tomorrow." });
    st.log = st.log.filter((x) => t - x < 3600);
    if (st.log.length >= GLOBAL_MAX) return json(res, 429, { error: "The faucet is busy. Try again in an hour." });
    if (isTopup) st.addr[address] = t; st.ip[ip].push(t); st.log.push(t); save();   // reserve before sending (no double claims)
    try {
      const tx = await serial(() => sendCoins(address, PROFILES[profile]));
      console.log(new Date().toISOString(), "sent", PROFILES[profile], "to", address, tx.hash);
      return json(res, 200, { ok: true, address, sent: PROFILES[profile], txhash: tx.hash, height: tx.height });
    } catch (e) {
      if (isTopup) delete st.addr[address]; st.ip[ip].pop(); st.log.pop(); save();
      return json(res, 502, { error: "Faucet could not send: " + e.message });
    }
  } catch (e) { json(res, 500, { error: String(e.message || e) }); }
}).listen(PORT, HOST, () => console.log("ESI faucet on http://" + HOST + ":" + PORT + " (chain " + CHAIN_ID + ")"));
