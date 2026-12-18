// ESI test-coin faucet ("Get test coins" button). TEST NETWORK ONLY - coins have no value.
// Zero dependencies. Sends from the "faucet" key in the local test keyring using esichaind.
// Hardened (L12):
//   - Never trusts x-forwarded-for unless TRUSTED_PROXY_IPS is explicitly configured and matches req.socket.remoteAddress.
//   - Restricts CORS to explicit FAUCET_ALLOWED_ORIGINS allowlist (default: https://esichain.org; never "*").
//   - Enforces a per-address daily limit (FAUCET_ADDR_DAILY_LIMIT=1 per FAUCET_ADDR_WINDOW_MS=86400000 ms).
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { execFile } from "node:child_process";
import { fileURLToPath } from "node:url";

const HERE = path.dirname(fileURLToPath(import.meta.url));
const KIT = path.resolve(HERE, "../..");

// ---- bech32 check (BIP-173) so typos are refused before anything is sent ----
const CH = "qpzry9x8gf2tvdw0s3jn54khce6mua7l";
function polymod(v) {
  const G = [0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3];
  let c = 1;
  for (const x of v) {
    const b = c >> 25;
    c = ((c & 0x1ffffff) << 5) ^ x;
    for (let i = 0; i < 5; i++) if ((b >> i) & 1) c ^= G[i];
  }
  return c;
}
export function validEsiAddr(a) {
  if (typeof a !== "string" || a !== a.toLowerCase() || !/^esi1[02-9ac-hj-np-z]{38}$/.test(a)) return false;
  const hrp = "esi";
  const data = [...a.slice(4)].map((c) => CH.indexOf(c));
  const exp = [...[...hrp].map((c) => c.charCodeAt(0) >> 5), 0, ...[...hrp].map((c) => c.charCodeAt(0) & 31)];
  return polymod([...exp, ...data]) === 1;
}

export function normalizeIp(ip) {
  const s = String(ip || "").trim();
  return s.startsWith("::ffff:") ? s.slice(7) : s;
}

export function parseTrustedProxies(raw) {
  if (!raw) return new Set();
  return new Set(
    String(raw)
      .split(",")
      .map((x) => normalizeIp(x))
      .filter(Boolean)
  );
}

export function parseAllowedOrigins(raw) {
  const src = raw !== undefined && String(raw).trim() !== "" ? String(raw) : "https://esichain.org";
  return new Set(
    src
      .split(",")
      .map((x) => x.trim().replace(/\/+$/, ""))
      .filter((x) => x && x !== "*")
  );
}

export function resolveClientIp(req, trustedProxies) {
  const direct = normalizeIp(req.socket?.remoteAddress || "");
  if (trustedProxies && trustedProxies.size > 0 && trustedProxies.has(direct)) {
    const xff = req.headers["x-forwarded-for"];
    if (xff) {
      const first = normalizeIp(String(xff).split(",")[0]);
      if (first) return first;
    }
  }
  return direct;
}

export function createFaucetServer(opts = {}) {
  const BIN = opts.bin || process.env.ESICHAIND || [path.join(KIT, "bin/esichaind"), path.join(KIT, "build/esichaind")].find((p) => fs.existsSync(p)) || "esichaind";
  const KR = opts.keyringDir || process.env.ESI_KEYRING || path.join(KIT, "node/testnet/data/keyring-home");
  const NODE = opts.node || process.env.ESI_NODE || "tcp://127.0.0.1:26657";
  const REST = opts.rest || process.env.ESI_REST || "http://127.0.0.1:1317";
  const CHAIN_ID = opts.chainId || process.env.CHAIN_ID || "esi-testnet-local";
  const STATE = opts.stateFile || process.env.FAUCET_STATE || path.join(HERE, "data/faucet-state.json");
  const ADDR_DAILY_LIMIT = Number(opts.addrDailyLimit ?? process.env.FAUCET_ADDR_DAILY_LIMIT ?? 1);
  const ADDR_WINDOW_MS = Number(opts.addrWindowMs ?? process.env.FAUCET_ADDR_WINDOW_MS ?? (Number(process.env.FAUCET_ADDR_COOLDOWN_S || 86400) * 1000));
  const IP_MAX = Number(opts.ipMax ?? process.env.FAUCET_IP_MAX ?? 5);
  const GLOBAL_MAX = Number(opts.globalMax ?? process.env.FAUCET_GLOBAL_MAX ?? 300);
  const trustedProxies = parseTrustedProxies(opts.trustedProxyIps ?? process.env.TRUSTED_PROXY_IPS ?? "");
  const allowedOrigins = parseAllowedOrigins(opts.allowedOrigins ?? process.env.FAUCET_ALLOWED_ORIGINS);
  const nowMs = opts.nowMs || (() => Date.now());

  const TOKEN_FILE = opts.tokenFile || process.env.ESI_FAUCET_TOKEN || path.join(HERE, "data/internal-token");
  let INTERNAL_TOKEN = opts.internalToken || "";
  if (!INTERNAL_TOKEN) {
    fs.mkdirSync(path.dirname(TOKEN_FILE), { recursive: true });
    if (!fs.existsSync(TOKEN_FILE)) fs.writeFileSync(TOKEN_FILE, crypto.randomBytes(24).toString("hex"), { mode: 0o600 });
    INTERNAL_TOKEN = fs.readFileSync(TOKEN_FILE, "utf8").trim();
  }

  const PROFILES = {
    topup: "5000000uesi",
    "wallet-start": "25000000uesi",
    "merchant-start": "2000000uesi",
  };

  let st = { addr: {}, ip: {}, log: [] };
  if (!opts.inMemoryState) {
    fs.mkdirSync(path.dirname(STATE), { recursive: true });
    try { st = JSON.parse(fs.readFileSync(STATE, "utf8")); } catch {}
  }
  const save = () => {
    if (!opts.inMemoryState) fs.writeFileSync(STATE, JSON.stringify(st));
  };

  const run = (args) => new Promise((res, rej) => execFile(BIN, args, { maxBuffer: 1 << 22 }, (e, out, err) =>
    e ? rej(new Error((err || e.message).split("\n").filter((l) => !/sonic/.test(l)).join(" ").slice(0, 400))) : res(out)
  ));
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

  const sendCoins = opts.sendCoins || (async (to, coins) => {
    const out = await run([
      "tx", "bank", "send", "faucet", to, coins,
      "--chain-id", CHAIN_ID, "--node", NODE,
      "--keyring-backend", "test", "--home", KR,
      "--gas", "auto", "--gas-adjustment", "1.5", "--gas-prices", "0.005uesi",
      "--note", "esi-faucet", "-y", "-o", "json",
    ]);
    const j = JSON.parse(out.slice(out.indexOf("{")));
    if (j.code) throw new Error("rejected: " + j.raw_log);
    const tr = await waitTx(j.txhash);
    if (tr.code) throw new Error("failed on-chain: " + tr.raw_log);
    return { hash: j.txhash, height: tr.height };
  });

  const getFaucetBalance = opts.getFaucetBalance || (async () => {
    const addr = (await run(["keys", "show", "faucet", "-a", "--keyring-backend", "test", "--home", KR])).trim();
    const r = await fetch(REST + "/cosmos/bank/v1beta1/balances/" + addr).then((x) => x.json()).catch(() => null);
    return r && r.balances;
  });

  function corsHeaders(req) {
    const origin = req.headers.origin ? String(req.headers.origin).trim().replace(/\/+$/, "") : "";
    if (!origin) return { allowed: true, headers: {} };
    if (allowedOrigins.has(origin)) {
      return {
        allowed: true,
        headers: {
          "access-control-allow-origin": origin,
          "access-control-allow-methods": "GET, POST, OPTIONS",
          "access-control-allow-headers": "content-type",
          "vary": "Origin",
        },
      };
    }
    return { allowed: false, headers: { "vary": "Origin" } };
  }

  function json(req, res, code, obj) {
    const cors = corsHeaders(req);
    res.writeHead(code, { "content-type": "application/json", ...cors.headers });
    res.end(JSON.stringify(obj));
  }

  return http.createServer(async (req, res) => {
    try {
      const cors = corsHeaders(req);
      if (!cors.allowed) {
        res.writeHead(403, { "content-type": "application/json", "vary": "Origin" });
        res.end(JSON.stringify({ error: "origin not allowed" }));
        return;
      }
      if (req.method === "OPTIONS") return json(req, res, 204, {});
      const url = new URL(req.url, "http://x");
      if (url.pathname === "/status") {
        const bal = await getFaucetBalance();
        return json(req, res, 200, {
          ok: true,
          chain: CHAIN_ID,
          profiles: PROFILES,
          limits: {
            perAddressPerWindow: ADDR_DAILY_LIMIT,
            addressWindowMs: ADDR_WINDOW_MS,
            perIpPerDay: IP_MAX,
            globalPerHour: GLOBAL_MAX,
          },
          faucetBalance: bal,
        });
      }
      if (url.pathname !== "/claim" || req.method !== "POST") return json(req, res, 404, { error: "not found" });
      let body = "";
      for await (const c of req) {
        body += c;
        if (body.length > 4096) return json(req, res, 413, { error: "too large" });
      }
      const b = body ? JSON.parse(body) : {};
      const address = String(b.address || "").trim();
      if (!validEsiAddr(address)) return json(req, res, 400, { error: "That is not a valid ESI address (esi1...)." });
      const profile = PROFILES[b.profile] ? b.profile : "topup";
      if (profile !== "topup" && req.headers["x-esi-internal"] !== INTERNAL_TOKEN) return json(req, res, 403, { error: "profile not allowed" });

      const ip = resolveClientIp(req, trustedProxies);
      const tMs = nowMs();
      const tSec = Math.floor(tMs / 1000);

      // Per-address daily limit (supports legacy numeric timestamps gracefully)
      const rawAddr = st.addr[address];
      const prevAddrMs = Array.isArray(rawAddr)
        ? rawAddr
        : (typeof rawAddr === "number" ? [rawAddr * 1000] : []);
      const recentAddr = prevAddrMs.filter((x) => tMs - x < ADDR_WINDOW_MS);
      st.addr[address] = recentAddr;
      if (recentAddr.length >= ADDR_DAILY_LIMIT) {
        const oldest = recentAddr[0];
        const retryAfterSec = Math.max(1, Math.ceil((ADDR_WINDOW_MS - (tMs - oldest)) / 1000));
        return json(req, res, 429, {
          error: "This address reached its daily faucet limit. Try again in " + Math.ceil(retryAfterSec / 3600) + " h.",
          retryAfter: retryAfterSec,
        });
      }

      st.ip[ip] = (st.ip[ip] || []).filter((x) => tSec - x < 86400);
      if (st.ip[ip].length >= IP_MAX) return json(req, res, 429, { error: "Too many requests from your network today. Try again tomorrow." });
      st.log = st.log.filter((x) => tSec - x < 3600);
      if (st.log.length >= GLOBAL_MAX) return json(req, res, 429, { error: "The faucet is busy. Try again in an hour." });

      st.addr[address].push(tMs);
      st.ip[ip].push(tSec);
      st.log.push(tSec);
      save();
      try {
        const tx = await serial(() => sendCoins(address, PROFILES[profile]));
        return json(req, res, 200, { ok: true, address, sent: PROFILES[profile], txhash: tx.hash, height: tx.height });
      } catch (e) {
        st.addr[address].pop();
        st.ip[ip].pop();
        st.log.pop();
        save();
        return json(req, res, 502, { error: "Faucet could not send: " + e.message });
      }
    } catch (e) {
      json(req, res, 500, { error: String(e.message || e) });
    }
  });
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  const PORT = Number(process.env.FAUCET_PORT || 8789);
  const HOST = process.env.FAUCET_HOST || "127.0.0.1";
  const CHAIN_ID = process.env.CHAIN_ID || "esi-testnet-local";
  createFaucetServer().listen(PORT, HOST, () =>
    console.log("ESI faucet on http://" + HOST + ":" + PORT + " (chain " + CHAIN_ID + ")")
  );
}
