// End-to-end test: merchant generates QR -> wallet decodes the QR *image* (upload fallback) -> pays -> merchant sees Paid.
// Needs: node 20+, Google Chrome/Chromium, and  npm i playwright-core  (inside test/).  Run:  cd test && npm i && node e2e.mjs
import { chromium } from "playwright-core";
import { spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";
import { parsePayURI, buildPayURI, toBase, formatBase, randomAddr } from "../shared/esi.mjs";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const SHOTS = path.join(ROOT, "screenshots"); fs.mkdirSync(SHOTS, { recursive: true });
const PORT = 8799, BASE = "http://127.0.0.1:" + PORT;
const CHROME = process.env.CHROME_PATH || "/usr/bin/google-chrome";
const results = []; const ok = (name) => { results.push(name); console.log("PASS  " + name); };

// ---- unit tests: URI + amounts ----
{
  const to = randomAddr();
  const u = buildPayURI({ to, amount: "1500000", denom: "uesi", ref: "inv_abcd1234", fee_payer: "merchant", name: "Ama & Sons", memo: "3 kg tomatoes + 2 onions", exp: 4102444800 });
  const r = parsePayURI(u); assert.ok(r.ok, r.errors.join()); assert.equal(r.value.name, "Ama & Sons"); assert.equal(r.value.memo, "3 kg tomatoes + 2 onions");
  assert.ok(!parsePayURI("https://example.com").ok); assert.ok(!parsePayURI(u.replace("amount=1500000", "amount=-5")).ok);
  assert.ok(!parsePayURI(u.replace("denom=uesi", "denom=ubtc")).ok); assert.ok(!parsePayURI(u.replace(to, "cosmos1abc")).ok);
  assert.ok(!parsePayURI(u.replace("fee_payer=merchant", "fee_payer=bob")).ok); assert.ok(!parsePayURI(u + "&amount=1").ok);
  assert.ok(parsePayURI(u, 4102444801).expired);
  assert.equal(toBase("12.5", "uesi"), "12500000"); assert.equal(formatBase("400", "uesi"), "0.0004");
  ok("URI build/parse + validation + amount math (unit)");
}

// ---- start server on a throwaway ledger ----
const ledger = path.join(os.tmpdir(), "esi-e2e-ledger-" + Date.now() + ".json");
const srv = spawn("node", [path.join(ROOT, "server/server.mjs")], { env: { ...process.env, LEDGER: "mock", PORT: String(PORT), LEDGER_FILE: ledger }, stdio: ["ignore", "pipe", "inherit"] });
await new Promise((res, rej) => { srv.stdout.on("data", (d) => /on http/.test(String(d)) && res()); setTimeout(() => rej(new Error("server did not start")), 8000); });
const j = async (p, body) => { const r = await fetch(BASE + p, body ? { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(body) } : undefined); return { status: r.status, body: await r.json() }; };

const browser = await chromium.launch({ executablePath: CHROME, args: ["--no-sandbox"] });
const ctxOpts = { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true };
const mCtx = await browser.newContext(ctxOpts), wCtx = await browser.newContext(ctxOpts);
const M = await mCtx.newPage(), W = await wCtx.newPage();
const errs = []; for (const [n, pg] of [["merchant", M], ["wallet", W]]) { pg.on("pageerror", (e) => errs.push(n + ": " + e.message)); pg.on("console", (m) => m.type() === "error" && !/getUserMedia|media|Permission|NotFound/i.test(m.text()) && errs.push(n + " console: " + m.text())); }

try {
  // 1. wallet home
  await W.goto(BASE + "/wallet/"); await W.waitForSelector("#bal-esi");
  assert.match(await W.textContent("#bal-esi"), /25 ESI/); assert.match(await W.textContent(".testbar"), /TEST MODE/);
  await W.screenshot({ path: path.join(SHOTS, "1-wallet-home.png") }); ok("wallet home shows 25 ESI test balance + TEST MODE banner");

  // 2. merchant creates a sale (150 GHS in ESI, merchant covers fee)
  await M.goto(BASE + "/merchant/"); await M.waitForSelector("#amt");
  await M.fill("#amt", "30"); await M.fill("#memo", "3 kg tomatoes + yams");
  assert.match(await M.textContent("#quote"), /20 ESI/);   // GHS 30 / 15 = US$2 = 20 ESI at the mock rate
  await M.click("#gen"); await M.waitForSelector("#qr");
  const uri = await M.evaluate(() => window.__esiMerchant.getLastURI());
  assert.ok(parsePayURI(uri).ok, "merchant URI parses");
  await M.screenshot({ path: path.join(SHOTS, "4-merchant-qr.png") });
  const qrPng = path.join(SHOTS, "qr-sample.png"); await M.locator("#qr").screenshot({ path: qrPng });
  ok("merchant generated QR + valid payment URI");

  // 3. wallet scan screen (no camera in headless -> fallback message) then upload the QR image
  await W.click("#scan"); await W.waitForSelector("#file", { state: "attached" });
  await W.waitForFunction(() => /Camera not available|Point the camera/.test(document.querySelector("#camstatus").textContent));
  await W.screenshot({ path: path.join(SHOTS, "1b-wallet-scan.png") });
  await W.setInputFiles("#file", qrPng);
  await W.waitForSelector("#pay");
  assert.match(await W.textContent("#c-amt"), /^\s*20 ESI/); assert.match(await W.textContent("#c-fee"), /paid by merchant/);
  await W.screenshot({ path: path.join(SHOTS, "2-wallet-confirm.png") }); ok("wallet decoded the QR IMAGE and shows merchant/amount/fee on confirm");

  // 4. pay
  const merchantBefore = await j("/api/account/" + (await M.evaluate(() => localStorage.getItem("esi_merchant_addr"))));
  await W.click("#pay"); await W.waitForSelector("#r-hash");
  await W.screenshot({ path: path.join(SHOTS, "3-wallet-receipt.png") }); ok("wallet receipt shown after confirm");

  // 5. merchant sees Paid
  await M.waitForSelector("#paid", { timeout: 6000 });
  assert.match(await M.textContent("#paid"), /Paid/);
  await M.screenshot({ path: path.join(SHOTS, "5-merchant-paid.png") }); ok("merchant app flipped to Paid by polling the shared mock ledger");

  // 6. ledger accounting
  const mAddr = await M.evaluate(() => localStorage.getItem("esi_merchant_addr")), wAddr = await W.evaluate(() => localStorage.getItem("esi_wallet_addr"));
  const m = (await j("/api/account/" + mAddr)).body, w = (await j("/api/account/" + wAddr)).body;
  assert.equal(BigInt(m.uesi) - BigInt(merchantBefore.body.uesi), 20000000n - 400n, "merchant gets amount minus the fee it sponsored");
  assert.equal(BigInt(w.uesi), 25000000n - 20000000n + 100000n, "wallet: -20 ESI, +0.1 ESI reward, no fee");
  ok("ledger balances correct (merchant +20 -0.0004 fee; wallet -20 +0.1 reward, paid no fee)");

  // 7. replay / tamper / expiry / insufficient funds (API level, what a hostile client could try)
  const tx0 = (await j("/api/txs?addr=" + wAddr)).body[0];
  const inv0 = (await j("/api/invoices/" + tx0.ref)).body;
  let r = await j("/api/pay", { ref: tx0.ref, from: wAddr, to: inv0.to, amount: inv0.amount, denom: inv0.denom }); assert.equal(r.status, 409); ok("double-pay of the same invoice rejected (409)");
  const mk = async (b) => (await j("/api/invoices", { to: mAddr, name: "Ama", denom: "uesi", fiat: { amount: "15", currency: "GHS" }, fee_payer: "merchant", ...b })).body;
  let inv = await mk({}); r = await j("/api/pay", { ref: inv.ref, from: wAddr, to: inv.to, amount: "1", denom: "uesi" }); assert.equal(r.status, 400); ok("tampered amount rejected (400)");
  r = await j("/api/pay", { ref: inv.ref, from: wAddr, to: randomAddr(), amount: inv.amount, denom: "uesi" }); assert.equal(r.status, 400); ok("tampered recipient rejected (400)");
  inv = await mk({ fiat: { amount: "9000", currency: "GHS" } }); r = await j("/api/pay", { ref: inv.ref, from: wAddr, to: inv.to, amount: inv.amount, denom: inv.denom }); assert.equal(r.status, 402); ok("insufficient balance rejected (402)");

  // 8. stablecoin + customer pays the fee, via the real UI (paste fallback)
  const sInv = await mk({ denom: "ustable", fiat: { amount: "45", currency: "GHS" }, fee_payer: "payer", memo: "stablecoin sale" });
  const sUri = buildPayURI({ to: sInv.to, amount: sInv.amount, denom: sInv.denom, ref: sInv.ref, fee_payer: sInv.fee_payer, name: sInv.name, memo: sInv.memo, cur: "GHS", famt: "45.00", exp: sInv.exp });
  await W.click("#done"); await W.waitForSelector("#scan"); await W.click("#scan"); await W.waitForSelector("#paste");
  await W.fill("#paste", sUri); await W.click("#usepaste"); await W.waitForSelector("#pay");
  assert.match(await W.textContent("#c-amt"), /3 tUSDC/); assert.match(await W.textContent("#c-fee"), /you pay/);
  await W.screenshot({ path: path.join(SHOTS, "2b-wallet-confirm-stablecoin.png") });
  const w1 = (await j("/api/account/" + wAddr)).body; await W.click("#pay"); await W.waitForSelector("#r-hash");
  const w2 = (await j("/api/account/" + wAddr)).body;
  assert.equal(BigInt(w1.ustable) - BigInt(w2.ustable), 3000000n); assert.equal(BigInt(w2.uesi) - BigInt(w1.uesi), 150000n - 400n, "paid 0.0004 fee, earned 0.15 ESI reward (0.5% of US$3)");
  ok("stablecoin payment (3 tUSDC) with customer-paid fee via paste fallback; fee charged in ESI, reward earned");

  // 9. expired code is refused by the wallet UI
  const expUri = buildPayURI({ to: sInv.to, amount: "1000", denom: "uesi", ref: "inv_deadbeef", name: "Old", exp: 1000000000 });
  await W.click("#done"); await W.click("#scan"); await W.fill("#paste", expUri); await W.click("#usepaste"); await W.waitForSelector("#pay");
  assert.ok(await W.isDisabled("#pay")); assert.match(await W.textContent("main"), /expired/); ok("expired payment code: wallet disables Pay and says expired");
} catch (e) { console.error("FAIL", e); await W.screenshot({ path: path.join(SHOTS, "debug-wallet.png") }); await M.screenshot({ path: path.join(SHOTS, "debug-merchant.png") }); process.exitCode = 1; }
await browser.close(); srv.kill();
console.log(results.length + " checks passed; page errors: " + (errs.length ? errs.join(" | ") : "none"));
