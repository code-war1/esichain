// Optional: tests the LIVE camera scan path using Chrome's fake camera fed with a QR image (needs ffmpeg).
import { chromium } from "playwright-core";
import { spawn, execFileSync } from "node:child_process";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const PORT = 8798, BASE = "http://127.0.0.1:" + PORT;
const ledger = path.join(os.tmpdir(), "esi-cam-" + Date.now() + ".json");
const srv = spawn("node", [path.join(ROOT, "server/server.mjs")], { env: { ...process.env, PORT: String(PORT), LEDGER_FILE: ledger, LEDGER: "mock" }, stdio: ["ignore", "pipe", "inherit"] });
await new Promise((r) => srv.stdout.on("data", (d) => /on http/.test(String(d)) && r()));
const j = async (p, b) => (await fetch(BASE + p, b ? { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(b) } : undefined)).json();
const mer = await j("/api/account", { role: "merchant", label: "Cam Test" });
const inv = await j("/api/invoices", { to: mer.address, name: "Camera Cafe", denom: "uesi", fiat: { amount: "7.5", currency: "GHS" }, fee_payer: "merchant" });
const { buildPayURI } = await import("../shared/esi.mjs");
const uri = buildPayURI({ to: inv.to, amount: inv.amount, denom: inv.denom, ref: inv.ref, fee_payer: "merchant", name: inv.name, exp: inv.exp });
// Render the QR to a PNG using the merchant page, then convert to a y4m video for the fake camera.
const b0 = await chromium.launch({ executablePath: process.env.CHROME_PATH || "/usr/bin/google-chrome", args: ["--no-sandbox"] });
const p0 = await b0.newPage({ viewport: { width: 640, height: 480 } });
await p0.goto(BASE + "/merchant/"); await p0.addScriptTag({ url: "/vendor/qrcode.js" });
await p0.setContent('<body style="margin:0;background:#fff;display:flex;justify-content:center;align-items:center;height:100vh"><img id=q style="height:90vh">');
await p0.addScriptTag({ url: BASE + "/vendor/qrcode.js" });
await p0.evaluate((u) => { const q = window.qrcode(0, "M"); q.addData(u); q.make(); document.getElementById("q").src = q.createDataURL(8, 16); }, uri);
await p0.waitForTimeout(300); const png = path.join(os.tmpdir(), "cam-qr.png"); await p0.screenshot({ path: png }); await b0.close();
const y4m = path.join(os.tmpdir(), "cam-qr.y4m");
execFileSync("ffmpeg", ["-y", "-loglevel", "error", "-loop", "1", "-i", png, "-t", "2", "-r", "10", "-pix_fmt", "yuv420p", y4m]);

const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH || "/usr/bin/google-chrome", args: ["--no-sandbox", "--use-fake-ui-for-media-stream", "--use-fake-device-for-media-stream", "--use-file-for-fake-video-capture=" + y4m] });
const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, permissions: ["camera"] });
const W = await ctx.newPage();
await W.goto(BASE + "/wallet/"); await W.click("#scan");
await W.waitForSelector("#pay", { timeout: 15000 });
assert.match(await W.textContent("main"), /Camera Cafe/);
await W.click("#pay"); await W.waitForSelector("#r-hash");
assert.equal((await j("/api/invoices/" + inv.ref)).status, "paid");
console.log("PASS  live camera scan (Chrome fake camera feeding the QR) -> confirm -> paid");
await W.screenshot({ path: path.join(ROOT, "screenshots", "6-wallet-camera-scan-paid.png") });
await browser.close(); srv.kill();
