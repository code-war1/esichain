// Real-chain backend for the QR prototype (LEDGER=chain, the default). TEST NETWORK ONLY.
// Talks to a local esichaind node: REST for reads, the esichaind CLI for signed transactions.
// PROTOTYPE LIMITATION: the demo wallets' keys live in the server's *test* keyring (custodial).
// A real wallet must sign on the phone (e.g. CosmJS) and never send keys to a server.
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { fileURLToPath } from "node:url";
import { execFile } from "node:child_process";

// Repository root (this file lives in apps/qr-payments/server/). Override with ESI_ROOT.
const KIT = process.env.ESI_ROOT || path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");
const findBin = () => [path.join(KIT, "bin/esichaind"), path.join(KIT, "build/esichaind")].find((p) => fs.existsSync(p)) || "esichaind";
export const CFG = {
  bin: process.env.ESICHAIND || findBin(),
  keyring: process.env.ESI_KEYRING || path.join(KIT, "node/testnet/data/keyring-home"),
  node: process.env.ESI_NODE || "tcp://127.0.0.1:26657",
  rest: process.env.ESI_REST || "http://127.0.0.1:1317",
  chainId: process.env.CHAIN_ID || "esi-testnet-local",
  faucet: process.env.ESI_FAUCET || "http://127.0.0.1:8789",
  faucetToken: () => { try { return fs.readFileSync(process.env.ESI_FAUCET_TOKEN || path.join(KIT, "apps/faucet/data/internal-token"), "utf8").trim(); } catch { return ""; } },
};

const run = (args) => new Promise((res, rej) => execFile(CFG.bin, args, { maxBuffer: 1 << 22 }, (e, out, err) => e ? rej(new Error((err || e.message).split("\n").filter((l) => l && !/sonic/.test(l)).join(" ").slice(0, 500))) : res(out)));
const KR = () => ["--keyring-backend", "test", "--home", CFG.keyring];
export const rest = async (p) => { const r = await fetch(CFG.rest + p); const j = await r.json(); if (!r.ok) throw new Error(j.message || "REST " + r.status); return j; };

let queue = Promise.resolve();
const serial = (fn) => { const p = queue.then(fn, fn); queue = p.catch(() => {}); return p; };

export async function newKey(role) {
  const name = "app-" + role + "-" + crypto.randomBytes(4).toString("hex");
  const out = await run(["keys", "add", name, "--output", "json", ...KR()]);
  const j = JSON.parse(out.slice(out.indexOf("{")));
  return { name, address: j.address };
}
export async function balances(addr) {
  const j = await rest("/cosmos/bank/v1beta1/balances/" + addr);
  const b = { uesi: "0", ustable: "0" };
  for (const c of j.balances || []) if (c.denom in b) b[c.denom] = c.amount;
  return b;
}
export async function faucet(address, profile, ip) {
  const r = await fetch(CFG.faucet + "/claim", { method: "POST", headers: { "content-type": "application/json", "x-esi-internal": CFG.faucetToken(), ...(ip ? { "x-forwarded-for": ip } : {}) }, body: JSON.stringify({ address, profile }) });
  const j = await r.json(); if (!r.ok) throw Object.assign(new Error(j.error || "faucet error"), { status: r.status }); return j;
}
async function waitTx(hash) {
  for (let i = 0; i < 40; i++) {
    const r = await fetch(CFG.rest + "/cosmos/tx/v1beta1/txs/" + hash).catch(() => null);
    if (r && r.ok) return (await r.json()).tx_response;
    await new Promise((s) => setTimeout(s, 500));
  }
  throw new Error("transaction " + hash + " not included in time");
}
// Sign + broadcast with the CLI, wait until it is in a block, return the on-chain result.
export function tx(fromKey, args, { note = "", feeGranter = "" } = {}) {
  return serial(async () => {
    const out = await run(["tx", ...args, "--from", fromKey, "--chain-id", CFG.chainId, "--node", CFG.node, ...KR(),
      "--gas", "auto", "--gas-adjustment", "1.4", "--gas-prices", "0.005uesi", "-y", "-o", "json",
      ...(note ? ["--note", note] : []), ...(feeGranter ? ["--fee-granter", feeGranter] : [])]);
    const j = JSON.parse(out.slice(out.indexOf("{")));
    if (j.code) throw new Error("Rejected by the chain: " + j.raw_log);
    const tr = await waitTx(j.txhash);
    if (tr.code) throw new Error("Failed on-chain: " + tr.raw_log);
    return tr;
  });
}
export const feeOf = (tr) => { const f = (tr.tx && tr.tx.auth_info && tr.tx.auth_info.fee && tr.tx.auth_info.fee.amount || []).find((c) => c.denom === "uesi"); return f ? f.amount : "0"; };

// Merchant pays the network fee: x/feegrant allowance merchant -> customer, then the customer's tx names the merchant as fee granter.
export async function ensureFeegrant(merchantKey, merchantAddr, payerAddr) {
  const r = await fetch(CFG.rest + "/cosmos/feegrant/v1beta1/allowance/" + merchantAddr + "/" + payerAddr);
  if (r.ok) return null;
  const exp = new Date(Date.now() + 3600e3).toISOString().replace(/\.\d+Z$/, "Z");
  return tx(merchantKey, ["feegrant", "grant", merchantAddr, payerAddr, "--spend-limit", "20000uesi", "--expiration", exp]);
}

// Checks the settled tx really moved amount+denom from -> to with the invoice ref as memo.
export function verifyTransfer(tr, { from, to, amount, denom, ref }) {
  const memo = tr.tx && tr.tx.body && tr.tx.body.memo;
  const msgs = (tr.tx && tr.tx.body && tr.tx.body.messages) || [];
  const m = msgs.find((x) => x["@type"] === "/cosmos.bank.v1beta1.MsgSend" && x.from_address === from && x.to_address === to);
  const c = m && m.amount.find((a) => a.denom === denom);
  return !!(c && c.amount === String(amount) && memo === ref && tr.code === 0);
}

// ---------- staking ("Earn") ----------
export async function stakingInfo() {
  const [vals, pool, ann, dist] = await Promise.all([
    rest("/cosmos/staking/v1beta1/validators?pagination.limit=200"), rest("/cosmos/staking/v1beta1/pool"),
    rest("/cosmos/mint/v1beta1/annual_provisions"), rest("/cosmos/distribution/v1beta1/params")]);
  const bonded = Number(pool.pool.bonded_tokens), annual = Number(ann.annual_provisions), tax = Number(dist.params.community_tax);
  const apr = bonded > 0 ? (annual * (1 - tax)) / bonded : 0;   // before commission, ignores fees
  const validators = vals.validators.map((v) => {
    const comm = Number(v.commission.commission_rates.rate);
    return { operator: v.operator_address, moniker: v.description.moniker, status: v.status.replace("BOND_STATUS_", ""), jailed: v.jailed,
      tokens: v.tokens, commission: comm, estApr: apr * (1 - comm) };
  }).sort((a, b) => Number(b.tokens) - Number(a.tokens));
  return { apr, bondedTokens: pool.pool.bonded_tokens, annualProvisions: ann.annual_provisions, validators };
}
export async function myStaking(addr) {
  const [d, r, u] = await Promise.all([
    rest("/cosmos/staking/v1beta1/delegations/" + addr).catch(() => ({ delegation_responses: [] })),
    rest("/cosmos/distribution/v1beta1/delegators/" + addr + "/rewards").catch(() => ({ rewards: [], total: [] })),
    rest("/cosmos/staking/v1beta1/delegators/" + addr + "/unbonding_delegations").catch(() => ({ unbonding_responses: [] }))]);
  const rew = {}; for (const x of r.rewards || []) rew[x.validator_address] = ((x.reward || []).find((c) => c.denom === "uesi") || { amount: "0" }).amount.split(".")[0];
  return {
    delegations: (d.delegation_responses || []).map((x) => ({ validator: x.delegation.validator_address, amount: x.balance.amount, reward: rew[x.delegation.validator_address] || "0" })),
    totalReward: (((r.total || []).find((c) => c.denom === "uesi") || { amount: "0" }).amount).split(".")[0],
    unbonding: (u.unbonding_responses || []).flatMap((x) => x.entries.map((e) => ({ validator: x.validator_address, amount: e.balance, completes: e.completion_time }))),
  };
}
