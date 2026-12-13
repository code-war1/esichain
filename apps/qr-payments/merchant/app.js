import { DENOMS, FEE, RATES, formatBase, withSymbol, buildPayURI, fiatToBase, shortAddr } from "/shared/esi.mjs";

const $ = (s) => document.querySelector(s);
const main = $("#main");
const esc = (s) => String(s == null ? "" : s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const api = async (p, opt) => { const r = await fetch(p, opt && opt.body ? { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(opt.body) } : undefined); const j = await r.json(); if (!r.ok) throw Object.assign(new Error(j.error || "Request failed"), { status: r.status }); return j; };

let account = null, poll = null, cfg = null;
const form = { currency: "GHS", denom: "uesi", fee_payer: "merchant" };
const MERCHANT_NAME = () => localStorage.getItem("esi_merchant_name") || "Ama’s Market Stall";

async function ensureAccount() {
  const saved = localStorage.getItem("esi_merchant_addr");
  account = await api("/api/account", { body: saved ? { role: "merchant", address: saved, label: MERCHANT_NAME() } : { role: "merchant", label: MERCHANT_NAME() } });
  localStorage.setItem("esi_merchant_addr", account.address);
}
const stop = () => { if (poll) clearInterval(poll); poll = null; };

function qrDataUrl(text) { const q = window.qrcode(0, "M"); q.addData(text); q.make(); return q.createDataURL(8, 16); }

function quote(fiat, cur, denom) {
  const base = fiatToBase(fiat || "0", cur, denom); if (!base || base === "0") return null;
  return { base, text: formatBase(base, denom, 4) + " " + DENOMS[denom].symbol };
}

// ---------- NEW SALE ----------
async function saleView() {
  stop(); account = await api("/api/account/" + account.address);
  const invs = await api("/api/invoices?to=" + account.address);
  const paid = invs.filter((i) => i.status === "paid");
  main.innerHTML =
    '<div class="card hero"><div class="label">Merchant</div><div class="mid gold" id="mname">' + esc(MERCHANT_NAME()) + '</div>' +
    '<div class="mono" style="color:var(--muted)">' + esc(shortAddr(account.address)) + '</div>' +
    '<div style="margin-top:8px"><b id="m-bal">' + esc(formatBase(account.uesi, "uesi", 4)) + ' ESI</b> · <b class="good">' + esc(formatBase(account.ustable, "ustable", 2)) + ' tUSDC</b></div>' +
    '<div class="note">Part of the ESI balance doubles as this shop’s fee allowance for customers.</div></div>' +
    '<div class="card"><label for="amt">Amount to charge</label>' +
    '<div style="display:flex;gap:8px"><input id="amt" inputmode="decimal" placeholder="0.00" value="' + esc(form.amount || "") + '" style="flex:2">' +
    '<select id="cur" style="flex:1">' + Object.keys(RATES.fiatPerUsd).map((c) => '<option' + (c === form.currency ? " selected" : "") + '>' + c + '</option>').join("") + '</select></div>' +
    '<label>Customer pays in</label><div class="seg"><button data-d="uesi" class="' + (form.denom === "uesi" ? "on" : "") + '">ESI</button><button data-d="ustable" class="' + (form.denom === "ustable" ? "on" : "") + '">Stablecoin (tUSDC)</button></div>' +
    '<div id="quote" class="mid good" style="min-height:30px"></div><div class="note" id="rate"></div>' +
    '<label for="memo" style="display:block;margin-top:12px">Memo (optional)</label><input id="memo" maxlength="120" placeholder="e.g. 3 kg tomatoes" value="' + esc(form.memo || "") + '">' +
    '<label style="display:flex;gap:10px;align-items:center;text-transform:none;font-size:14px;color:var(--text)"><input type="checkbox" id="feem" style="width:22px;margin:0"' + (form.fee_payer === "merchant" ? " checked" : "") + '> I cover the network fee (fee allowance)</label>' +
    '<div class="note">Fee ≈ ' + esc(formatBase(FEE.uesi, "uesi", 6)) + ' ESI per payment (proposed target).</div></div>' +
    '<button class="btn" id="gen">Generate payment QR</button><p class="note bad" id="err"></p>' +
    '<div class="card"><div class="label">Today’s sales</div>' +
    (paid.length ? paid.map((i) => '<div class="tx"><div>' + esc(i.memo || i.ref) + '</div><div class="good">+' + esc(withSymbol(i.amount, i.denom, 4)) + '</div></div>').join("") : '<p class="note">No sales yet.</p>') + '</div>';
  const upd = () => {
    form.amount = $("#amt").value; form.currency = $("#cur").value; form.memo = $("#memo").value; form.fee_payer = $("#feem").checked ? "merchant" : "payer";
    const q = quote(form.amount, form.currency, form.denom);
    $("#quote").textContent = q ? "≈ " + q.text : "";
    $("#rate").textContent = "Mock rate: 1 ESI = US$" + RATES.esiUsd.toFixed(2) + " · US$1 = " + form.currency + " " + RATES.fiatPerUsd[form.currency] + " · stablecoin = US$1";
  };
  ["amt", "cur", "memo", "feem"].forEach((id) => $("#" + id).addEventListener("input", upd));
  document.querySelectorAll(".seg button").forEach((b) => b.onclick = () => { form.denom = b.dataset.d; document.querySelectorAll(".seg button").forEach((x) => x.classList.toggle("on", x === b)); upd(); });
  upd();
  $("#gen").onclick = async () => {
    upd(); const q = quote(form.amount, form.currency, form.denom);
    if (!q) { $("#err").textContent = "Enter an amount greater than zero."; return; }
    try {
      const inv = await api("/api/invoices", { body: { to: account.address, name: MERCHANT_NAME(), denom: form.denom, fiat: { amount: form.amount, currency: form.currency }, memo: form.memo, fee_payer: form.fee_payer } });
      qrView(inv);
    } catch (e) { $("#err").textContent = e.message; }
  };
}

// ---------- QR ----------
function qrView(inv) {
  const uri = buildPayURI({ to: inv.to, amount: inv.amount, denom: inv.denom, ref: inv.ref, fee_payer: inv.fee_payer, name: inv.name, memo: inv.memo, cur: inv.fiat && inv.fiat.currency, famt: inv.fiat && inv.fiat.amount, exp: inv.exp });
  main.innerHTML =
    '<div class="card center"><div class="label">Ask the customer to scan</div><div class="gold" style="font-weight:700">' + esc(inv.name) + '</div>' +
    '<div class="big" id="q-amt">' + esc(formatBase(inv.amount, inv.denom, 6)) + ' <span style="font-size:20px">' + esc(DENOMS[inv.denom].symbol) + '</span></div>' +
    (inv.fiat ? '<div class="note">≈ ' + esc(inv.fiat.currency) + ' ' + esc(inv.fiat.amount) + '</div>' : '') + '</div>' +
    '<div class="qrbox"><img id="qr" alt="Payment QR code" src="' + qrDataUrl(uri) + '"></div>' +
    '<div class="card center" id="status"><span class="pulse"></span><b>Waiting for payment…</b><div class="note" id="timer"></div></div>' +
    '<div class="note center">Fee: ' + (inv.fee_payer === "merchant" ? "you cover it (≈ " + esc(formatBase(FEE.uesi, "uesi", 6)) + " ESI)" : "customer pays it") + ' · Invoice <span class="mono">' + esc(inv.ref) + '</span></div>' +
    '<details style="margin:12px 0"><summary>Show payment code (URI)</summary><textarea id="uri" rows="5" class="mono" readonly>' + esc(uri) + '</textarea></details>' +
    '<button class="btn ghost" id="cancel">Cancel sale</button>';
  $("#cancel").onclick = saleView;
  window.__lastURI = uri;
  const tick = async () => {
    const left = inv.exp - Math.floor(Date.now() / 1000); const t = $("#timer"); if (t) t.textContent = left > 0 ? "Code valid for " + Math.floor(left / 60) + ":" + String(left % 60).padStart(2, "0") : "Code expired";
    try {
      const cur = await api("/api/invoices/" + inv.ref);
      if (cur.status === "paid") { stop(); paidView(cur); } else if (cur.status === "expired") { stop(); $("#status").innerHTML = '<b class="bad">Expired</b><div class="note">Start a new sale.</div>'; }
    } catch (e) { /* keep polling */ }
  };
  stop(); poll = setInterval(tick, 1000); tick();
}

// ---------- PAID ----------
function paidView(inv) {
  const tx = inv.tx;
  main.innerHTML =
    '<div class="check">✓</div><h1 class="center good" id="paid" style="margin:0">Paid</h1>' +
    '<div class="card center"><div class="big" id="p-amt">' + esc(formatBase(inv.amount, inv.denom, 6)) + ' <span style="font-size:20px">' + esc(DENOMS[inv.denom].symbol) + '</span></div>' +
    (inv.fiat ? '<div class="note">≈ ' + esc(inv.fiat.currency) + ' ' + esc(inv.fiat.amount) + '</div>' : '') + '</div>' +
    '<div class="card">' +
    '<div class="row"><span>From</span><span class="mono">' + esc(shortAddr(tx.from)) + '</span></div>' +
    (inv.memo ? '<div class="row"><span>Memo</span><span>' + esc(inv.memo) + '</span></div>' : '') +
    '<div class="row"><span>Network fee</span><span>' + esc(formatBase(tx.fee, "uesi", 6)) + ' ESI · ' + (tx.fee_payer === "merchant" ? "you covered" : "customer paid") + '</span></div>' +
    '<div class="row"><span>Invoice</span><span class="mono">' + esc(inv.ref) + '</span></div>' +
    '<div class="row"><span>Tx hash</span><span class="mono">' + esc(tx.hash.slice(0, 16)) + '…' + esc(tx.hash.slice(-8)) + '</span></div></div>' +
    '<button class="btn" id="new">New sale</button><p class="note center">' + (inv.tx && inv.tx.onchain ? 'Settled on the ESI test chain (block #' + inv.tx.height + '). Test coins, no real value.' : 'TEST MODE – simulated settlement, no real funds.') + '</p>';
  $("#new").onclick = () => { form.amount = ""; form.memo = ""; saleView(); };
}

window.__esiMerchant = { getLastURI: () => window.__lastURI };
(async () => { await ensureAccount(); cfg = await api("/api/config"); $("#chain").textContent = cfg.chain; saleView(); })();
