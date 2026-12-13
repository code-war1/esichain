// Shared helpers for the ESI QR-payment prototype (browser + Node).
// EVERYTHING HERE IS A TEST-MODE PROPOSAL. No real funds, no real chain.

export const CHAIN_ID = "esi-testnet-local";

export const DENOMS = {
  uesi:    { symbol: "ESI",   decimals: 6, name: "ESI (test coin)" },
  ustable: { symbol: "tUSDC", decimals: 6, name: "Test stablecoin (stands in for IBC-bridged USDC)" },
};

// Proposed fee parameters (targets, not measured).
export const FEE = {
  gas: 110000,              // measured on the local test chain: bank send ~77k gas x 1.4 safety margin
  minGasPrice: 0.005,       // uesi per gas unit (proposal)
  get uesi() { return Math.ceil(this.gas * this.minGasPrice); }, // 400 uesi = 0.0004 ESI
};

// Mock rates. Real versions would come from an oracle / merchant-chosen provider.
export const RATES = {
  esiUsd: 0.10,                                  // 1 ESI = 0.10 USD (mock)
  fiatPerUsd: { USD: 1, GHS: 15.0, EUR: 0.92, NGN: 1500 },
};

export const REWARD = { bps: 50, capUesi: 1000000 }; // 0.5% of purchase value in ESI, max 1 ESI (proposal)

export const ADDR_RE = /^esi1[02-9ac-hj-np-z]{38}$/;

export function randomAddr() {
  const alpha = "qpzry9x8gf2tvdw0s3jn54khce6mua7l";
  let s = "esi1";
  const bytes = new Uint8Array(38);
  globalThis.crypto.getRandomValues(bytes);
  for (const b of bytes) s += alpha[b % 32];
  return s; // NOTE: prototype addresses carry no real bech32 checksum
}

export function shortAddr(a) { return a ? a.slice(0, 9) + "…" + a.slice(-6) : ""; }

// ---- amounts (BigInt-safe string math) ----
export function formatBase(base, denom, maxFrac) {
  const d = DENOMS[denom]; if (!d) return String(base);
  let n = BigInt(base);
  const neg = n < 0n; if (neg) n = -n;
  const unit = 10n ** BigInt(d.decimals);
  const whole = n / unit; let frac = (n % unit).toString().padStart(d.decimals, "0");
  frac = frac.replace(/0+$/, "");
  if (maxFrac != null) frac = frac.slice(0, maxFrac);
  const w = whole.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  return (neg ? "-" : "") + w + (frac ? "." + frac : "");
}
export function withSymbol(base, denom, maxFrac) { return formatBase(base, denom, maxFrac) + " " + (DENOMS[denom]?.symbol || denom); }

export function toBase(decimalStr, denom) {
  const d = DENOMS[denom];
  const m = /^(\d+)(?:\.(\d+))?$/.exec(String(decimalStr).trim());
  if (!m || !d) return null;
  const frac = (m[2] || "").padEnd(d.decimals, "0").slice(0, d.decimals);
  return (BigInt(m[1]) * 10n ** BigInt(d.decimals) + BigInt(frac || "0")).toString();
}

// fiat amount (string/number) -> base units of denom at mock rates
export function fiatToBase(fiat, currency, denom, rates = RATES) {
  const perUsd = rates.fiatPerUsd[currency]; if (!perUsd) return null;
  const usd = Number(fiat) / perUsd;
  const units = denom === "uesi" ? usd / rates.esiUsd : usd;
  return Math.round(units * 1e6).toString();
}
export function baseToFiat(base, denom, currency, rates = RATES) {
  const units = Number(base) / 1e6;
  const usd = denom === "uesi" ? units * rates.esiUsd : units;
  return usd * rates.fiatPerUsd[currency];
}
export function rewardFor(base, denom, rates = RATES) {
  // integer math: reward (uesi) = value * bps / 10000, converted to ESI at the mock rate
  const amt = BigInt(base), bps = BigInt(REWARD.bps);
  let r = denom === "uesi" ? (amt * bps) / 10000n : (amt * bps * 1000000n) / (10000n * BigInt(Math.round(rates.esiUsd * 1e6)));
  const cap = BigInt(REWARD.capUesi); if (r > cap) r = cap;
  return Number(r);
}

// ---- payment URI (see README "Payment URI spec") ----
export function buildPayURI(p) {
  const q = [];
  const add = (k, v) => { if (v !== undefined && v !== null && v !== "") q.push(k + "=" + encodeURIComponent(String(v))); };
  add("v", 1); add("to", p.to); add("amount", p.amount); add("denom", p.denom);
  add("ref", p.ref); add("fee_payer", p.fee_payer || "payer"); add("name", p.name);
  add("memo", p.memo); add("cur", p.cur); add("famt", p.famt); add("exp", p.exp); add("chain", p.chain || CHAIN_ID);
  return "esi:pay?" + q.join("&");
}

export function parsePayURI(input, nowSec = Math.floor(Date.now() / 1000)) {
  const errors = [];
  const s = String(input || "").trim();
  if (!/^esi:pay\?/i.test(s)) return { ok: false, errors: ["Not an ESI payment code (must start with esi:pay?)"] };
  const params = {};
  for (const part of s.slice(s.indexOf("?") + 1).split("&")) {
    if (!part) continue;
    const i = part.indexOf("=");
    const k = i < 0 ? part : part.slice(0, i);
    let v = i < 0 ? "" : part.slice(i + 1);
    try { v = decodeURIComponent(v.replace(/\+/g, " ")); } catch { errors.push("Bad encoding in " + k); }
    if (k in params) errors.push("Duplicate field: " + k);
    params[k] = v;
  }
  if (params.v !== "1") errors.push("Unsupported version (need v=1)");
  if (!ADDR_RE.test(params.to || "")) errors.push("Invalid recipient address");
  if (!/^[1-9]\d{0,17}$/.test(params.amount || "")) errors.push("Invalid amount (must be whole base units)");
  if (!DENOMS[params.denom]) errors.push("Unsupported denom: " + params.denom);
  if (!/^[A-Za-z0-9_-]{4,64}$/.test(params.ref || "")) errors.push("Missing or invalid invoice reference");
  const fp = params.fee_payer || "payer";
  if (fp !== "payer" && fp !== "merchant") errors.push("fee_payer must be payer or merchant");
  if ((params.memo || "").length > 256) errors.push("Memo too long");
  if (params.exp && (!/^\d+$/.test(params.exp))) errors.push("Bad expiry");
  const expired = !!(params.exp && Number(params.exp) < nowSec);
  if (expired) errors.push("This payment request has expired");
  return { ok: errors.length === 0, errors, expired, value: { ...params, fee_payer: fp } };
}
