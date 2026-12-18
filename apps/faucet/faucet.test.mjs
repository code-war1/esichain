import test from "node:test";
import assert from "node:assert/strict";
import { createFaucetServer, parseAllowedOrigins, parseTrustedProxies, resolveClientIp, validEsiAddr } from "./faucet.mjs";

// Valid bech32 esi1 test addresses (computed with BIP-173)
const ADDR_A = "esi1kn8stujwclk5km5ep609sdxvdj28rl0emd5h7z";
const ADDR_B = "esi1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqg37c24";

function makeValidAddr(seedChar) {
  // Helper using validEsiAddr verification on known valid address
  return seedChar === "A" ? ADDR_A : ADDR_B;
}

async function startTestServer(opts = {}) {
  const server = createFaucetServer({
    inMemoryState: true,
    internalToken: "test-secret",
    sendCoins: async () => ({ hash: "DEADBEEF", height: "42" }),
    getFaucetBalance: async () => [{ denom: "uesi", amount: "10000000000000" }],
    ...opts,
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  const { port } = server.address();
  return { server, baseUrl: `http://127.0.0.1:${port}` };
}

test("resolveClientIp ignores x-forwarded-for when TRUSTED_PROXY_IPS is unset (even from 127.0.0.1)", () => {
  const req = { socket: { remoteAddress: "127.0.0.1" }, headers: { "x-forwarded-for": "203.0.113.9" } };
  assert.equal(resolveClientIp(req, parseTrustedProxies("")), "127.0.0.1");
});

test("resolveClientIp ignores x-forwarded-for when remoteAddress is not in TRUSTED_PROXY_IPS", () => {
  const proxies = parseTrustedProxies("10.0.0.5");
  const req = { socket: { remoteAddress: "198.51.100.7" }, headers: { "x-forwarded-for": "203.0.113.9" } };
  assert.equal(resolveClientIp(req, proxies), "198.51.100.7");
});

test("resolveClientIp honors x-forwarded-for ONLY when remoteAddress is in TRUSTED_PROXY_IPS", () => {
  const proxies = parseTrustedProxies("127.0.0.1, 10.0.0.5");
  const req = { socket: { remoteAddress: "::ffff:127.0.0.1" }, headers: { "x-forwarded-for": "203.0.113.9, 10.0.0.5" } };
  assert.equal(resolveClientIp(req, proxies), "203.0.113.9");
});

test("parseAllowedOrigins rejects wildcard * and defaults to https://esichain.org", () => {
  const def = parseAllowedOrigins(undefined);
  assert.ok(def.has("https://esichain.org"));
  assert.ok(!def.has("*"));
  const wild = parseAllowedOrigins("*, https://faucet.esichain.org/");
  assert.ok(!wild.has("*"));
  assert.ok(wild.has("https://faucet.esichain.org"));
});

test("CORS allows configured project origin and rejects unknown origins with 403", async () => {
  const { server, baseUrl } = await startTestServer({ allowedOrigins: "https://esichain.org" });
  try {
    const okRes = await fetch(`${baseUrl}/status`, { headers: { Origin: "https://esichain.org" } });
    assert.equal(okRes.status, 200);
    assert.equal(okRes.headers.get("access-control-allow-origin"), "https://esichain.org");
    assert.equal(okRes.headers.get("vary"), "Origin");

    const badOpt = await fetch(`${baseUrl}/claim`, { method: "OPTIONS", headers: { Origin: "https://evil.example" } });
    assert.equal(badOpt.status, 403);
    assert.equal(badOpt.headers.get("access-control-allow-origin"), null);

    const badPost = await fetch(`${baseUrl}/claim`, {
      method: "POST",
      headers: { "content-type": "application/json", Origin: "https://evil.example" },
      body: JSON.stringify({ address: ADDR_A }),
    });
    assert.equal(badPost.status, 403);
    assert.equal(badPost.headers.get("access-control-allow-origin"), null);
  } finally {
    server.close();
  }
});

test("per-address daily limit blocks second claim within 24h even from a different IP", async () => {
  assert.ok(validEsiAddr(ADDR_A), "test address must be valid bech32");
  let clock = 1_700_000_000_000;
  const { server, baseUrl } = await startTestServer({
    trustedProxyIps: "127.0.0.1",
    allowedOrigins: "https://esichain.org",
    addrDailyLimit: 1,
    addrWindowMs: 86_400_000,
    ipMax: 10,
    nowMs: () => clock,
  });
  try {
    const r1 = await fetch(`${baseUrl}/claim`, {
      method: "POST",
      headers: { "content-type": "application/json", Origin: "https://esichain.org", "x-forwarded-for": "198.51.100.1" },
      body: JSON.stringify({ address: ADDR_A }),
    });
    assert.equal(r1.status, 200);

    // Second claim 1 hour later from a DIFFERENT IP must be blocked (429)
    clock += 3_600_000;
    const r2 = await fetch(`${baseUrl}/claim`, {
      method: "POST",
      headers: { "content-type": "application/json", Origin: "https://esichain.org", "x-forwarded-for": "198.51.100.2" },
      body: JSON.stringify({ address: ADDR_A }),
    });
    assert.equal(r2.status, 429);

    // After 24h window elapses, claim succeeds again
    clock += 86_400_000;
    const r3 = await fetch(`${baseUrl}/claim`, {
      method: "POST",
      headers: { "content-type": "application/json", Origin: "https://esichain.org", "x-forwarded-for": "198.51.100.3" },
      body: JSON.stringify({ address: ADDR_A }),
    });
    assert.equal(r3.status, 200);
  } finally {
    server.close();
  }
});
