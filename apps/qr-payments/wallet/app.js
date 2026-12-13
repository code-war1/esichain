import { DENOMS, FEE, formatBase, withSymbol, parsePayURI, shortAddr, baseToFiat, toBase } from "/shared/esi.mjs";

const $ = (s) => document.querySelector(s);
const main = $("#main");
const esc = (s) => String(s == null ? "" : s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const api = async (p, opt) => { const r = await fetch(p, opt && opt.body ? { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(opt.body) } : undefined); const j = await r.json(); if (!r.ok) throw Object.assign(new Error(j.error || "Request failed"), { status: r.status }); return j; };

let account = null, stream = null, scanTimer = null, pending = null;

async function ensureAccount() {
  const saved = localStorage.getItem("esi_wallet_addr");
  account = await api("/api/account", { body: saved ? { role: "wallet", address: saved, label: "My test wallet" } : { role: "wallet", label: "My test wallet" } });
  localStorage.setItem("esi_wallet_addr", account.address);
}
async function refresh() { account = await api("/api/account/" + account.address); }
function stopCamera() { if (scanTimer) cancelAnimationFrame(scanTimer); scanTimer = null; if (stream) { stream.getTracks().forEach((t) => t.stop()); stream = null; } }

// ---------- HOME ----------
async function home() {
  stopCamera(); await refresh();
  const txs = await api("/api/txs?addr=" + account.address);
  main.innerHTML =
    '<div class="card hero"><div class="label">Balance (test coins)</div>' +
    '<div class="big" id="bal-esi">' + esc(formatBase(account.uesi, "uesi", 4)) + ' <span style="font-size:20px">ESI</span></div>' +
    '<div class="mid good" id="bal-stable">' + esc(formatBase(account.ustable, "ustable", 2)) + ' tUSDC</div>' +
    '<div class="mono" style="margin-top:10px;color:var(--muted)" id="addr">' + esc(account.address) + '</div></div>' +
    '<button class="btn" id="scan">Scan to pay</button>' +
    '<button class="btn teal" id="earn">Earn: stake your ESI</button>' +
    '<button class="btn ghost" id="faucet">Get test coins</button><p class="note bad center" id="ferr"></p>' +
    '<div class="card"><div class="label">Recent activity</div>' +
    (txs.length ? txs.map((t) => {
      const out = t.from === account.address;
      return '<div class="tx"><div><div>' + esc(t.name) + '</div><div class="note">' + new Date(t.time * 1000).toLocaleString() + '</div></div>' +
        '<div class="' + (out ? "" : "good") + '">' + (out ? "−" : "+") + esc(withSymbol(t.amount, t.denom, 4)) + '</div></div>';
    }).join("") : '<p class="note">No payments yet. Tap “Scan to pay” and scan a merchant’s QR code.</p>') + '</div>' +
    '<p class="note center">Test coins have no value. Local ESI test network only.</p>';
  $("#scan").onclick = scanView;
  $("#earn").onclick = () => earnView();
  $("#faucet").onclick = async () => { const b = $("#faucet"); b.disabled = true; b.textContent = "Sending test coins…";
    try { await api("/api/faucet", { body: { address: account.address } }); home(); } catch (e) { $("#ferr").textContent = e.message; b.disabled = false; b.textContent = "Get test coins"; } };
}

// ---------- SCAN ----------
function decodeImageData(img) { const r = window.jsQR(img.data, img.width, img.height, { inversionAttempts: "attemptBoth" }); return r && r.data; }

async function decodeFile(file) {
  const bmp = await createImageBitmap(file);
  const scale = Math.min(1, 1400 / Math.max(bmp.width, bmp.height));
  const c = document.createElement("canvas"); c.width = Math.round(bmp.width * scale); c.height = Math.round(bmp.height * scale);
  const ctx = c.getContext("2d", { willReadFrequently: true }); ctx.fillStyle = "#fff"; ctx.fillRect(0, 0, c.width, c.height); ctx.drawImage(bmp, 0, 0, c.width, c.height);
  return decodeImageData(ctx.getImageData(0, 0, c.width, c.height));
}

function scanView() {
  main.innerHTML =
    '<button class="back" id="back">← Back</button><h2 style="margin:4px 0 10px">Scan to pay</h2>' +
    '<div class="frame"><video id="vid" playsinline muted></video></div>' +
    '<p class="note" id="camstatus">Starting camera…</p>' +
    '<label class="btn teal" style="margin:10px 0;text-align:center">Upload or take a photo of the QR<input id="file" type="file" accept="image/*" capture="environment" style="display:none"></label>' +
    '<div class="card"><label for="paste">Or paste a payment code</label>' +
    '<textarea id="paste" rows="3" placeholder="esi:pay?v=1&to=esi1…"></textarea>' +
    '<button class="btn ghost" id="usepaste" style="margin:0">Use this code</button></div>' +
    '<p class="note" id="err" style="color:var(--bad)"></p>';
  $("#back").onclick = home;
  const handle = (text) => {
    if (!text) { $("#err").textContent = "No QR code found in that image. Try a clearer, closer photo."; return; }
    const r = parsePayURI(text);
    if (!r.value || !r.value.to) { $("#err").textContent = r.errors.join(" · "); return; }
    stopCamera(); confirmView(text, r);
  };
  $("#file").onchange = async (e) => { try { $("#err").textContent = ""; handle(await decodeFile(e.target.files[0])); } catch (x) { $("#err").textContent = "Could not read that image: " + x.message; } };
  $("#usepaste").onclick = () => { $("#err").textContent = ""; handle($("#paste").value.trim()); };
  startCamera(handle);
}

async function startCamera(handle) {
  const st = $("#camstatus");
  try {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) throw new Error("Camera API unavailable (needs https or localhost)");
    stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: { ideal: "environment" } }, audio: false });
    const v = $("#vid"); v.srcObject = stream; await v.play(); st.textContent = "Point the camera at the merchant’s QR code.";
    const c = document.createElement("canvas"), ctx = c.getContext("2d", { willReadFrequently: true });
    const tick = () => {
      if (!stream) return;
      if (v.videoWidth) {
        const s = Math.min(1, 640 / v.videoWidth); c.width = v.videoWidth * s; c.height = v.videoHeight * s; ctx.drawImage(v, 0, 0, c.width, c.height);
        const t = decodeImageData(ctx.getImageData(0, 0, c.width, c.height)); if (t) { handle(t); return; }
      }
      scanTimer = requestAnimationFrame(tick);
    };
    tick();
  } catch (e) { st.innerHTML = 'Camera not available (' + esc(e.message) + '). Use the photo upload or paste option below.'; const v = $("#vid"); if (v) v.style.display = "none"; }
}

// ---------- CONFIRM ----------
function confirmView(raw, parsed) {
  stopCamera();
  const p = parsed.value, d = DENOMS[p.denom];
  const fee = FEE.uesi, payerPays = p.fee_payer === "payer";
  const needUesi = (p.denom === "uesi" ? BigInt(p.amount) : 0n) + (payerPays ? BigInt(fee) : 0n);
  const have = BigInt(account[p.denom]);
  const enough = parsed.ok && BigInt(account.uesi) >= needUesi && (p.denom === "uesi" || have >= BigInt(p.amount));
  const after = p.denom === "uesi" ? BigInt(account.uesi) - needUesi : have - BigInt(p.amount);
  pending = { p };
  main.innerHTML =
    '<button class="back" id="back">← Cancel</button>' +
    '<div class="card hero center"><div class="label">Pay</div><div class="gold" style="font-size:20px;font-weight:700">' + esc(p.name || "Unnamed merchant") + '</div>' +
    '<div class="big" id="c-amt">' + esc(formatBase(p.amount, p.denom, 6)) + ' <span style="font-size:20px">' + esc(d ? d.symbol : p.denom) + '</span></div>' +
    (p.famt && p.cur ? '<div class="note">≈ ' + esc(p.cur) + ' ' + esc(p.famt) + ' (as quoted by merchant)</div>' : '') + '</div>' +
    (parsed.ok ? '' : '<div class="card" style="border-color:var(--bad)"><b class="bad">Can’t pay this code</b><br>' + parsed.errors.map(esc).join("<br>") + '</div>') +
    '<div class="card">' +
    '<div class="row"><span>To</span><span class="mono">' + esc(shortAddr(p.to)) + '</span></div>' +
    (p.memo ? '<div class="row"><span>Memo</span><span>' + esc(p.memo) + '</span></div>' : '') +
    '<div class="row"><span>Invoice</span><span class="mono">' + esc(p.ref) + '</span></div>' +
    '<div class="row"><span>Network fee</span><span id="c-fee">' + esc(formatBase(fee, "uesi", 6)) + ' ESI · ' + (payerPays ? 'you pay' : '<b class="good">paid by merchant</b>') + '</span></div>' +
    '<div class="row"><span>You pay in total</span><span id="c-total"><b>' + esc(formatBase(p.amount, p.denom, 6)) + ' ' + esc(d ? d.symbol : p.denom) + '</b>' + (payerPays ? ' + ' + esc(formatBase(fee, "uesi", 6)) + ' ESI fee' : '') + '</span></div>' +
    '<div class="row"><span>Balance after</span><span>' + esc(formatBase(after < 0n ? 0n : after, p.denom, 4)) + ' ' + esc(d ? d.symbol : p.denom) + '</span></div>' +
    '</div>' +
    (enough ? '' : (parsed.ok ? '<p class="bad">Not enough test balance for this payment.</p>' : '')) +
    '<button class="btn" id="pay"' + (enough ? '' : ' disabled') + '>Confirm and pay</button>' +
    '<p class="note center">TEST MODE – no real funds. Check the merchant name and amount before confirming.</p><p class="note bad" id="err"></p>';
  $("#back").onclick = home;
  $("#pay").onclick = async () => {
    $("#pay").disabled = true; $("#pay").textContent = "Paying…";
    try { const r = await api("/api/pay", { body: { ref: p.ref, from: account.address, to: p.to, amount: p.amount, denom: p.denom, memo: p.memo || "" } }); account = r.balance; receiptView(r.tx); }
    catch (e) { $("#err").textContent = e.message; $("#pay").disabled = false; $("#pay").textContent = "Confirm and pay"; }
  };
}

// ---------- RECEIPT ----------
function receiptView(tx) {
  main.innerHTML =
    '<div class="check">✓</div><h2 class="center" style="margin:0">Payment sent</h2><p class="center note">Receipt · TEST MODE</p>' +
    '<div class="card center"><div class="gold" style="font-weight:700">' + esc(tx.name) + '</div><div class="big" id="r-amt">' + esc(formatBase(tx.amount, tx.denom, 6)) + ' <span style="font-size:20px">' + esc(DENOMS[tx.denom].symbol) + '</span></div>' +
    (tx.fiat ? '<div class="note">≈ ' + esc(tx.fiat.currency) + ' ' + esc(tx.fiat.amount) + '</div>' : '') + '</div>' +
    '<div class="card">' +
    '<div class="row"><span>Status</span><span class="good">' + (tx.onchain ? 'Confirmed on ESI test chain' : 'Confirmed (simulated)') + '</span></div>' +
    '<div class="row"><span>Network fee</span><span>' + esc(formatBase(tx.fee, "uesi", 6)) + ' ESI · ' + (tx.fee_payer === "merchant" ? "paid by merchant" : "paid by you") + '</span></div>' +
    '<div class="row"><span>Reward earned</span><span class="gold" id="r-reward">+' + esc(formatBase(tx.reward, "uesi", 6)) + ' ESI</span></div>' +
    (tx.memo ? '<div class="row"><span>Memo</span><span>' + esc(tx.memo) + '</span></div>' : '') +
    '<div class="row"><span>Invoice</span><span class="mono">' + esc(tx.ref) + '</span></div>' +
    '<div class="row"><span>Block</span><span class="mono">#' + tx.height + '</span></div>' +
    '<div class="row"><span>Time</span><span>' + new Date(tx.time * 1000).toLocaleString() + '</span></div>' +
    '<div class="row"><span>Tx hash</span><span class="mono" id="r-hash">' + esc(tx.hash.slice(0, 16)) + '…' + esc(tx.hash.slice(-8)) + '</span></div></div>' +
    '<button class="btn" id="done">Done</button>';
  $("#done").onclick = home;
}

// ---------- EARN (staking) ----------
const pct = (x) => (x * 100).toFixed(x < 0.1 ? 2 : 1) + "%";
const sane = (x) => x > 0 && x <= 0.5;   // above 50%/yr the estimate is meaningless (e.g. almost nothing staked yet): say "Rewards vary"
async function earnView(msg) {
  stopCamera();
  main.innerHTML = '<button class="back" id="back">← Back</button><h2 style="margin:4px 0 4px">Earn</h2><p class="note">Loading…</p>';
  $("#back").onclick = home;
  let info, mine;
  try { [info, mine] = await Promise.all([api("/api/staking/validators"), api("/api/staking/" + account.address)]); await refresh(); }
  catch (e) { main.innerHTML += '<p class="bad">Earn needs the real test chain (' + esc(e.message) + ').</p>'; return; }
  const staked = mine.delegations.reduce((a, d) => a + BigInt(d.amount), 0n);
  const yearly = (amt, apr) => formatBase(BigInt(Math.floor(Number(amt) * apr)), "uesi", 2);
  main.innerHTML =
    '<button class="back" id="back">← Back</button><h2 style="margin:4px 0 4px">Earn</h2>' +
    '<p class="note">Lend (“stake”) your ESI to a validator, a volunteer computer that keeps ESI running. You earn new ESI every few seconds. You can take it back any time (it unlocks after the waiting period).</p>' +
    (msg ? '<div class="card" id="earn-msg" style="border-color:var(--teal)">' + msg + '</div>' : '') +
    '<div class="card hero"><div class="row"><span>Available</span><span id="e-avail"><b>' + esc(formatBase(account.uesi, "uesi", 4)) + ' ESI</b></span></div>' +
    '<div class="row"><span>Staked</span><span id="e-staked"><b>' + esc(formatBase(staked, "uesi", 4)) + ' ESI</b></span></div>' +
    '<div class="row"><span>Rewards ready</span><span class="gold" id="e-rew"><b>' + esc(formatBase(mine.totalReward, "uesi", 6)) + ' ESI</b></span></div></div>' +
    '<label for="amt">Amount to stake or unstake (ESI)</label><input id="amt" inputmode="decimal" value="10">' +
    '<p class="note" id="est"></p>' +
    info.validators.map((v, i) => {
      const d = mine.delegations.find((x) => x.validator === v.operator);
      return '<div class="card val" data-i="' + i + '"><div style="display:flex;justify-content:space-between;align-items:center"><b>' + esc(v.moniker) + '</b>' +
        '<span class="badge">' + (v.jailed ? "paused" : v.status === "BONDED" ? "active" : "standby") + '</span></div>' +
        '<div class="row"><span>Estimated reward per year</span><span class="good">' + (sane(v.estApr) ? "about " + pct(v.estApr) : "Rewards vary") + '</span></div>' +
        '<div class="row"><span>Validator’s fee</span><span>' + pct(v.commission) + '</span></div>' +
        (d ? '<div class="row"><span>You staked</span><span>' + esc(formatBase(d.amount, "uesi", 4)) + ' ESI · reward ' + esc(formatBase(d.reward, "uesi", 6)) + '</span></div>' : '') +
        '<div style="display:flex;gap:8px"><button class="btn act" data-a="delegate" data-i="' + i + '" style="margin:8px 0 0">Stake</button>' +
        (d ? '<button class="btn ghost act" data-a="undelegate" data-i="' + i + '" style="margin:8px 0 0">Unstake</button><button class="btn teal act" data-a="claim" data-i="' + i + '" style="margin:8px 0 0">Claim</button>' : '') + '</div></div>';
    }).join("") +
    (mine.unbonding.length ? '<div class="card"><div class="label">Unlocking</div>' + mine.unbonding.map((u) => '<div class="row"><span>' + esc(formatBase(u.amount, "uesi", 4)) + ' ESI</span><span>ready ' + new Date(u.completes).toLocaleString() + '</span></div>').join("") + '</div>' : '') +
    '<p class="note">Estimates are not promises. They change as more people stake. A validator that goes offline for a long time can be penalised, and a small part of the coins staked with it can be lost. Spread your stake across validators. Test coins have no value.</p><p class="note bad" id="err"></p>';
  $("#back").onclick = home;
  const showEst = () => { const v = $("#amt").value; const b = toBase(v || "0", "uesi"); const apr = info.validators[0] ? info.validators[0].estApr : 0; $("#est").textContent = !b ? "Enter an amount like 10 or 2.5" : sane(apr) ? "Staking " + v + " ESI for a year would earn about " + yearly(b, apr) + " ESI at today’s rate. Rewards vary." : "Rewards vary with how much everyone stakes."; };
  $("#amt").oninput = showEst; showEst();
  main.querySelectorAll(".act").forEach((b) => b.onclick = async () => {
    const v = info.validators[Number(b.dataset.i)], a = b.dataset.a, amount = toBase($("#amt").value || "0", "uesi");
    if (a !== "claim" && (!amount || amount === "0")) { $("#err").textContent = "Enter an amount first."; return; }
    main.querySelectorAll(".act").forEach((x) => x.disabled = true); b.textContent = "Working…";
    try {
      const r = await api("/api/staking/" + a, { body: { address: account.address, validator: v.operator, amount } });
      const words = { delegate: "Staked " + formatBase(amount, "uesi", 4) + " ESI with " + v.moniker, undelegate: "Unstaking " + formatBase(amount, "uesi", 4) + " ESI (unlocks after the waiting period)", claim: "Rewards claimed into your balance" };
      earnView('<b class="good">✓ ' + esc(words[a]) + '</b><div class="note mono">tx ' + esc(r.txhash.slice(0, 16)) + '… · block ' + esc(r.height) + '</div>');
    } catch (e) { $("#err").textContent = e.message; main.querySelectorAll(".act").forEach((x) => x.disabled = false); }
  });
}

// Test hook so automated tests can inject a payment code without a camera.
window.__esiWallet = { openURI: (u) => confirmView(u, parsePayURI(u)), earn: () => earnView() };
if ("serviceWorker" in navigator) navigator.serviceWorker.register("/wallet/sw.js").catch(() => {});
(async () => { await ensureAccount(); const c = await api("/api/config"); $("#chain").textContent = c.chain; home(); })();
