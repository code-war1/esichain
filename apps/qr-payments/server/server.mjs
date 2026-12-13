// Tiny zero-dependency mock ledger + static file server for the ESI QR-payment prototype.
// TEST MODE ONLY. No real funds, no real blockchain. State lives in server/data/ledger.json.
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { fileURLToPath } from "node:url";
import * as chain from "./chain.mjs";
import { FEE, RATES, DENOMS, CHAIN_ID, REWARD, ADDR_RE, randomAddr, rewardFor, fiatToBase } from "../shared/esi.mjs";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const PORT = Number(process.env.PORT || 8787);
const HOST = process.env.HOST || "127.0.0.1";
const DATA = path.join(ROOT, "server", "data");
// LEDGER=chain (default): real local ESI test chain. LEDGER=mock: the old in-memory mock ledger (fallback).
const MODE = process.env.LEDGER === "mock" ? "mock" : "chain";
const FILE = process.env.LEDGER_FILE || path.join(DATA, MODE === "chain" ? "chain-ledger.json" : "ledger.json");
const REWARD_POOL = "esi1rewardspool0000000000000000000000000q";
const TEST_FAUCET = { wallet: { uesi: 25000000n, ustable: 50000000n }, merchant: { uesi: 2000000n, ustable: 0n } };

let db = { accounts: {}, invoices: {}, txs: [] };
function load() {
  try { db = JSON.parse(fs.readFileSync(FILE, "utf8")); } catch { db = { accounts: {}, invoices: {}, txs: [] }; }
  db.accounts[REWARD_POOL] ||= { role: "pool", label: "Rewards pool (test)", uesi: "1000000000000", ustable: "0" };
}
function save() { fs.mkdirSync(path.dirname(FILE), { recursive: true }); fs.writeFileSync(FILE, JSON.stringify(db, null, 1)); }
load();
if (MODE === "chain") delete db.accounts[REWARD_POOL];

const bal = (a, d) => BigInt(db.accounts[a][d] || "0");
const setBal = (a, d, v) => { db.accounts[a][d] = v.toString(); };
const now = () => Math.floor(Date.now() / 1000);
const pub = (a) => ({ address: a, ...db.accounts[a] });

function send(res, code, obj) {
  res.writeHead(code, { "content-type": "application/json", "cache-control": "no-store" });
  res.end(JSON.stringify(obj));
}
async function body(req) {
  let s = ""; for await (const c of req) { s += c; if (s.length > 1e5) throw new Error("too large"); }
  return s ? JSON.parse(s) : {};
}

async function api(req, res, url) {
  if (MODE === "chain") { await chainApi(req, res, url); if (res.headersSent) return; }
  const p = url.pathname, m = req.method;
  if (p === "/api/config" && m === "GET")
    return send(res, 200, { chain: CHAIN_ID, testMode: true, fee: { gas: FEE.gas, minGasPrice: FEE.minGasPrice, uesi: FEE.uesi }, rates: RATES, denoms: DENOMS, reward: REWARD });

  if (p === "/api/account" && m === "POST") {
    const b = await body(req);
    const role = b.role === "merchant" ? "merchant" : "wallet";
    if (b.address) { // restore / re-seed a known address (e.g. after reset)
      if (!ADDR_RE.test(b.address)) return send(res, 400, { error: "bad address" });
      if (!db.accounts[b.address]) { db.accounts[b.address] = { role, label: b.label || role, uesi: TEST_FAUCET[role].uesi.toString(), ustable: TEST_FAUCET[role].ustable.toString() }; save(); }
      return send(res, 200, pub(b.address));
    }
    const addr = randomAddr();
    db.accounts[addr] = { role, label: String(b.label || role).slice(0, 60), uesi: TEST_FAUCET[role].uesi.toString(), ustable: TEST_FAUCET[role].ustable.toString() };
    save(); return send(res, 200, pub(addr));
  }
  let mm;
  if ((mm = p.match(/^\/api\/account\/(esi1[a-z0-9]+)$/)) && m === "GET") {
    if (!db.accounts[mm[1]]) return send(res, 404, { error: "unknown account" });
    return send(res, 200, pub(mm[1]));
  }
  if (p === "/api/faucet" && m === "POST") {
    const b = await body(req);
    if (!db.accounts[b.address]) return send(res, 404, { error: "unknown account" });
    setBal(b.address, "uesi", bal(b.address, "uesi") + 5000000n); setBal(b.address, "ustable", bal(b.address, "ustable") + 10000000n);
    save(); return send(res, 200, pub(b.address));
  }
  if (p === "/api/txs" && m === "GET") {
    const a = url.searchParams.get("addr");
    return send(res, 200, db.txs.filter((t) => !a || t.from === a || t.to === a).slice(-30).reverse());
  }
  if (p === "/api/invoices" && m === "POST") {
    const b = await body(req);
    if (!db.accounts[b.to] || db.accounts[b.to].role !== "merchant") return send(res, 400, { error: "unknown merchant account" });
    if (!DENOMS[b.denom]) return send(res, 400, { error: "bad denom" });
    let amount = b.amount, fiat = null;
    if (b.fiat) { // server computes the quote so merchant + wallet agree
      amount = fiatToBase(b.fiat.amount, b.fiat.currency, b.denom);
      if (!amount || !/^[1-9]\d*$/.test(amount)) return send(res, 400, { error: "bad fiat amount/currency" });
      fiat = { amount: Number(b.fiat.amount).toFixed(2), currency: b.fiat.currency };
    }
    if (!/^[1-9]\d{0,17}$/.test(String(amount))) return send(res, 400, { error: "bad amount" });
    const ref = "inv_" + crypto.randomBytes(5).toString("hex");
    const inv = { ref, to: b.to, name: String(b.name || "Merchant").slice(0, 60), amount: String(amount), denom: b.denom, memo: String(b.memo || "").slice(0, 256),
      fee_payer: b.fee_payer === "payer" ? "payer" : "merchant", fiat, exp: now() + 600, created: now(), status: "pending", tx: null };
    db.invoices[ref] = inv; save(); return send(res, 200, inv);
  }
  if ((mm = p.match(/^\/api\/invoices\/(inv_[a-f0-9]+)$/)) && m === "GET") {
    const inv = db.invoices[mm[1]]; if (!inv) return send(res, 404, { error: "unknown invoice" });
    if (inv.status === "pending" && inv.exp < now()) { inv.status = "expired"; save(); }
    return send(res, 200, inv);
  }
  if (p === "/api/invoices" && m === "GET") {
    const to = url.searchParams.get("to");
    return send(res, 200, Object.values(db.invoices).filter((i) => i.to === to).sort((a, b) => b.created - a.created).slice(0, 20));
  }
  if (p === "/api/pay" && m === "POST") {
    const b = await body(req);
    const inv = db.invoices[b.ref];
    if (!inv) return send(res, 404, { error: "Unknown invoice" });
    if (inv.status === "paid") return send(res, 409, { error: "Already paid" });
    if (inv.exp < now()) { inv.status = "expired"; save(); return send(res, 410, { error: "Invoice expired" }); }
    if (b.to !== inv.to || String(b.amount) !== inv.amount || b.denom !== inv.denom) return send(res, 400, { error: "Payment does not match invoice" });
    if (!db.accounts[b.from] || db.accounts[b.from].role !== "wallet") return send(res, 400, { error: "Unknown payer account" });
    const amount = BigInt(inv.amount), fee = BigInt(FEE.uesi);
    const payerPaysFee = inv.fee_payer === "payer";
    // Spendable check. Fee is always charged in uesi, whatever the payment denom.
    const needUesi = (inv.denom === "uesi" ? amount : 0n) + (payerPaysFee ? fee : 0n);
    const needStable = inv.denom === "ustable" ? amount : 0n;
    if (bal(b.from, "uesi") < needUesi || bal(b.from, "ustable") < needStable) return send(res, 402, { error: "Insufficient test balance" });
    if (!payerPaysFee && bal(inv.to, "uesi") < fee) return send(res, 402, { error: "Merchant fee allowance exhausted (feegrant simulation)" });
    // move funds
    setBal(b.from, inv.denom, bal(b.from, inv.denom) - amount);
    setBal(inv.to, inv.denom, bal(inv.to, inv.denom) + amount);
    const feePayerAddr = payerPaysFee ? b.from : inv.to;
    setBal(feePayerAddr, "uesi", bal(feePayerAddr, "uesi") - fee);
    const reward = BigInt(rewardFor(inv.amount, inv.denom));
    setBal(REWARD_POOL, "uesi", bal(REWARD_POOL, "uesi") - reward);
    setBal(b.from, "uesi", bal(b.from, "uesi") + reward);
    const hash = crypto.createHash("sha256").update(inv.ref + b.from + Date.now() + Math.random()).digest("hex").toUpperCase();
    const tx = { hash, ref: inv.ref, from: b.from, to: inv.to, name: inv.name, amount: inv.amount, denom: inv.denom, memo: inv.memo, fee: fee.toString(), fee_denom: "uesi",
      fee_payer: inv.fee_payer, fee_payer_addr: feePayerAddr, reward: reward.toString(), fiat: inv.fiat, time: now(), height: 1000 + db.txs.length + 1 };
    db.txs.push(tx); inv.status = "paid"; inv.tx = tx; save();
    return send(res, 200, { tx, balance: pub(b.from) });
  }
  if (p === "/api/reset" && m === "POST") { db = { accounts: {}, invoices: {}, txs: [] }; load(); save(); return send(res, 200, { ok: true }); }
  return send(res, 404, { error: "not found" });
}


// ---------------- real-chain routes ----------------
const ip = (req) => req.socket.remoteAddress;
async function cpub(a) { const acc = db.accounts[a]; return { address: a, role: acc.role, label: acc.label, ...(await chain.balances(a)) }; }
async function chainApi(req, res, url) {
  const p = url.pathname, m = req.method; let mm;
  if (p === "/api/config" && m === "GET")
    return send(res, 200, { chain: chain.CFG.chainId, testMode: true, ledger: "chain", fee: { gas: FEE.gas, minGasPrice: FEE.minGasPrice, uesi: FEE.uesi }, rates: RATES, denoms: DENOMS, reward: REWARD });
  if (p === "/api/account" && m === "POST") {
    const b = await body(req);
    const role = b.role === "merchant" ? "merchant" : "wallet";
    if (b.address && db.accounts[b.address] && db.accounts[b.address].key) return send(res, 200, await cpub(b.address));
    const k = await chain.newKey(role);
    db.accounts[k.address] = { role, label: String(b.label || role).slice(0, 60), key: k.name }; save();
    try { await chain.faucet(k.address, role + "-start", ip(req)); } catch (e) { console.error("start coins:", e.message); }
    return send(res, 200, await cpub(k.address));
  }
  if ((mm = p.match(/^\/api\/account\/(esi1[a-z0-9]+)$/)) && m === "GET") {
    if (!db.accounts[mm[1]]) return send(res, 404, { error: "unknown account" });
    return send(res, 200, await cpub(mm[1]));
  }
  if (p === "/api/faucet" && m === "POST") {
    const b = await body(req);
    if (!db.accounts[b.address]) return send(res, 404, { error: "unknown account" });
    try { const f = await chain.faucet(b.address, "topup", ip(req)); return send(res, 200, { ...(await cpub(b.address)), faucetTx: f.txhash }); }
    catch (e) { return send(res, e.status || 502, { error: e.message }); }
  }
  if (p === "/api/pay" && m === "POST") {
    const b = await body(req);
    const inv = db.invoices[b.ref];
    if (!inv) return send(res, 404, { error: "Unknown invoice" });
    if (inv.status === "paid") return send(res, 409, { error: "Already paid" });
    if (inv.status === "paying") return send(res, 409, { error: "Payment already in progress" });
    if (inv.exp < now()) { inv.status = "expired"; save(); return send(res, 410, { error: "Invoice expired" }); }
    if (b.to !== inv.to || String(b.amount) !== inv.amount || b.denom !== inv.denom) return send(res, 400, { error: "Payment does not match invoice" });
    const payer = db.accounts[b.from], merchant = db.accounts[inv.to];
    if (!payer || payer.role !== "wallet" || !payer.key) return send(res, 400, { error: "Unknown payer account" });
    inv.status = "paying"; save();
    try {
      const before = await chain.balances(b.from);
      let grantTx = null;
      if (inv.fee_payer === "merchant") grantTx = await chain.ensureFeegrant(merchant.key, inv.to, b.from);
      const tr = await chain.tx(payer.key, ["bank", "send", b.from, inv.to, inv.amount + inv.denom], { note: inv.ref, feeGranter: inv.fee_payer === "merchant" ? inv.to : "" });
      if (!chain.verifyTransfer(tr, { from: b.from, to: inv.to, amount: inv.amount, denom: inv.denom, ref: inv.ref })) throw new Error("On-chain check failed for " + tr.txhash);
      // QR cashback reward (0.5%, max 1 ESI) from the qr-rewards pool, as its own on-chain tx
      const reward = String(rewardFor(inv.amount, inv.denom));
      let rewardTx = null;
      if (reward !== "0") { try { rewardTx = await chain.tx("qr-rewards", ["bank", "send", "qr-rewards", b.from, reward + "uesi"], { note: "reward " + inv.ref }); } catch (e) { console.error("reward:", e.message); } }
      const after = await chain.balances(b.from);
      const tx = { hash: tr.txhash, ref: inv.ref, from: b.from, to: inv.to, name: inv.name, amount: inv.amount, denom: inv.denom, memo: inv.memo, fee: chain.feeOf(tr), fee_denom: "uesi",
        fee_payer: inv.fee_payer, fee_payer_addr: inv.fee_payer === "merchant" ? inv.to : b.from, reward: rewardTx ? reward : "0", reward_tx: rewardTx && rewardTx.txhash, feegrant_tx: grantTx && grantTx.txhash,
        fiat: inv.fiat, time: now(), height: Number(tr.height), onchain: true, balance_before: before, balance_after: after };
      db.txs.push(tx); inv.status = "paid"; inv.tx = tx; save();
      return send(res, 200, { tx, balance: await cpub(b.from) });
    } catch (e) { inv.status = "pending"; save(); return send(res, 502, { error: e.message }); }
  }
  if (p === "/api/staking/validators" && m === "GET") return send(res, 200, await chain.stakingInfo());
  if ((mm = p.match(/^\/api\/staking\/(esi1[a-z0-9]+)$/)) && m === "GET") return send(res, 200, await chain.myStaking(mm[1]));
  if ((mm = p.match(/^\/api\/staking\/(delegate|undelegate|claim)$/)) && m === "POST") {
    const b = await body(req); const acc = db.accounts[b.address];
    if (!acc || !acc.key) return send(res, 404, { error: "unknown account" });
    if (!/^esivaloper1[02-9ac-hj-np-z]{38}$/.test(b.validator || "")) return send(res, 400, { error: "bad validator" });
    try {
      let tr;
      if (mm[1] === "claim") tr = await chain.tx(acc.key, ["distribution", "withdraw-rewards", b.validator]);
      else { if (!/^[1-9]\d{0,17}$/.test(String(b.amount))) return send(res, 400, { error: "bad amount" });
        tr = await chain.tx(acc.key, ["staking", mm[1], b.validator, b.amount + "uesi"]); }
      return send(res, 200, { ok: true, action: mm[1], txhash: tr.txhash, height: tr.height, balance: await cpub(b.address), staking: await chain.myStaking(b.address) });
    } catch (e) { return send(res, 502, { error: e.message }); }
  }
  if (p === "/api/reset" && m === "POST") return send(res, 403, { error: "reset is mock-only; re-run node/testnet/init.sh to reset the chain" });
  return undefined;
}

const MIME = { ".html": "text/html; charset=utf-8", ".js": "text/javascript", ".mjs": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png", ".json": "application/json" };
const PUBLIC_DIRS = ["wallet", "merchant", "shared", "vendor"];
MIME[".webmanifest"] = "application/manifest+json";

const server = http.createServer(async (req, res) => {
  try {
    const url = new URL(req.url, "http://x");
    if (url.pathname.startsWith("/api/")) return await api(req, res, url);
    let rel = decodeURIComponent(url.pathname);
    if (rel === "/") { res.writeHead(200, { "content-type": "text/html" }); return res.end('<!doctype html><meta name=viewport content="width=device-width,initial-scale=1"><body style="font-family:sans-serif;background:#0B1F3A;color:#fff;padding:24px"><h2 style="color:#F5C542">ESI Chain QR payments (TEST MODE)</h2><p><a style="color:#2EC4B6" href="/merchant/">Merchant app</a></p><p><a style="color:#2EC4B6" href="/wallet/">Wallet app</a></p>'); }
    if (rel.endsWith("/")) rel += "index.html";
    const top = rel.split("/")[1];
    if (!PUBLIC_DIRS.includes(top)) return send(res, 404, { error: "not found" });
    const file = path.join(ROOT, rel);
    if (!file.startsWith(ROOT + path.sep)) return send(res, 403, { error: "forbidden" });
    const data = fs.readFileSync(file);
    res.writeHead(200, { "content-type": MIME[path.extname(file)] || "application/octet-stream", "cache-control": "no-store" });
    res.end(data);
  } catch (e) {
    if (e.code === "ENOENT") return send(res, 404, { error: "not found" });
    console.error(e); send(res, 500, { error: String(e.message || e) });
  }
});
server.listen(PORT, HOST, () => console.log("[ledger=" + MODE + "] ESI QR payments prototype (TEST MODE) on http://" + HOST + ":" + PORT + "\n  merchant: /merchant/\n  wallet:   /wallet/"));
