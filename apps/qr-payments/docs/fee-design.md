# ESI Chain — QR Payment Fee Design (v0.1, proposal)

> **Status: design proposal.** Every number below is a *target or proposal*, not a measurement and not a promise. Nothing here is deployed. The local prototype in this folder *simulates* these ideas with a mock ledger (TEST MODE, no real funds).

## 1. What we want

A customer scans a shop's QR code and pays. For a market stall selling a US$2 snack, the network fee must be invisible:

| Goal (proposed target) | Value |
|---|---|
| Fee paid by the *customer* when they pay it themselves | ≤ US$0.001 (a tenth of a cent) |
| Fee paid by the *merchant* when they sponsor it | same, charged to the merchant, zero for the customer |
| Fee is never zero | Prevents spam and pays validators |
| Customer needs no ESI to pay in stablecoin | Fee can be sponsored or paid in stablecoin |

## 2. How fees work in a Cosmos SDK chain (the short version)

- Every transaction carries a **fee = gas used × gas price**. A simple coin transfer uses roughly 70,000–100,000 gas (it varies with signatures, memo size and chain config). We assume **80,000 gas** for one QR payment (proposal).
- Each validator sets a **minimum gas price** in its own config (`minimum-gas-prices` in `app.toml`). A transaction below it is not accepted into that validator's mempool. Because this is a per-node setting, we also want a **chain-level floor** (see 4.2) so the floor can't quietly diverge.
- **x/feegrant** (built into the SDK) lets one account (the *granter*) pay fees for another (the *grantee*). Allowances can be: a total spend cap (`BasicAllowance`), a refilling cap per period (`PeriodicAllowance`), and restricted to certain message types (`AllowedMsgAllowance`, e.g. "only MsgSend"). The transaction names the granter in its `fee.granter` field.
- Fees are paid to the fee collector, then split by x/distribution among validators and their stakers (after any community tax).

**Important limit of plain feegrant:** a grant is made to a *specific grantee address*. A merchant cannot pre-grant to "whoever walks up and scans my QR". So we need one of the options below.

## 3. Options for who pays

### Option A — Customer pays a tiny fee (baseline)
- Wallet adds the fee automatically: 0.0004 ESI in the prototype.
- Simple, no new code. Weakness: a brand-new customer holding only stablecoin has no ESI for gas.

### Option B — Protocol onboarding allowance via x/feegrant
- A **community fee pool** account grants every new wallet a small *periodic, message-restricted* allowance (e.g. up to 30 payments per month, only `MsgSend`/`MsgPayInvoice`). Proposal.
- Solves "customer has no ESI". Cost is capped per user and paid from the community allocation. Needs wallets to request a grant on first use (one-time sponsored setup tx or an on-chain faucet module).

### Option C — Merchant-sponsored, invoice-bound fee payer (recommended for the QR feature)
- The QR payment URI carries `fee_payer=merchant` (see README spec).
- New small module **x/qrpay** (proposal): the merchant keeps a **sponsorship escrow** on-chain. The customer submits `MsgPayInvoice{payer, merchant, amount, denom, ref}`. A custom ante (pre-execution) handler sees a single-message payment tx whose merchant has enough escrow and charges the **fee to that escrow** instead of the customer.
- Why not plain feegrant: per-customer grants are impractical; invoice-bound sponsorship works for strangers and is *scoped*: it can only be used for paying *that merchant*, only once per `ref`.
- Alternative without a new module: a **fee-sponsor relayer** ("paymaster") the wallet calls to co-sign the fee. Faster to build, but adds a trusted server; we'd rather keep it on-chain.

### Option D — Fee in stablecoin
- Allow the bridged USDC denom as an accepted fee denom with its own minimum gas price. Merchants and customers who hold only USDC never need ESI. (Some Cosmos chains already accept stablecoin fees; verify the current design before copying.)

**Recommendation (phased):** A at testnet → B + D at pilot → C (invoice-bound merchant sponsorship) once the pilot proves merchants want it. The prototype shows C's *experience* (checkbox "I cover the network fee") without implementing the module.

## 4. Fee parameters (proposals)

### 4.1 Prototype defaults
| Parameter | Proposed value | Notes |
|---|---|---|
| Gas for a QR payment | 80,000 | Measure on a real testnet before fixing |
| Minimum gas price | 0.005 uesi / gas | = 400 uesi = 0.0004 ESI per payment |
| Reward rebate | 0.5% of purchase value, paid in ESI, max 1 ESI per payment | Funded from community rewards, see 6 |
| Invoice validity | 10 minutes | Limits stale-QR risk |

### 4.2 Keep the fee stable in dollar terms
If ESI's price moves 100×, a fixed ESI fee becomes either painful or free. Proposals:
1. **Governance-adjusted floor**: validators/stakers vote to re-set the minimum gas price when the dollar cost drifts outside a band (e.g. keep fee between US$0.0001 and US$0.001).
2. **Dynamic fee market** (EIP-1559-style module such as Skip's `x/feemarket` — an existing community module, evaluate): price rises when blocks are full and falls toward a *floor* when empty. Floor is the governance parameter above.
3. **Oracle-pegged floor** (later): derive the floor from an on-chain USD/ESI price feed so it self-adjusts. Adds oracle risk; not for v1.

## 5. Spam and abuse protection

| Threat | Defence (proposal) |
|---|---|
| Flooding the network with dust payments | Non-zero minimum gas price; per-block gas cap; fee-priority mempool; optional minimum payment amount (e.g. 0.01 ESI or 0.01 USDC) |
| Draining a merchant's sponsorship | Sponsorship only for `MsgPayInvoice` against an **existing invoice ref**; each ref is single-use; daily sponsorship cap per merchant; merchant can pause |
| Draining the community fee pool via many fake wallets | Periodic, message-restricted allowances; allowance expiry; first grant needs a small proof of effort (e.g. wallet creation tied to phone/KYC-lite in the app layer, or minimum stake-free deposit) — to be designed |
| Replay of a paid QR | Invoice ref is consumed on first success; memo/ref carried on-chain |
| Tampered QR (amount or recipient swapped) | Wallet shows merchant, amount and fee before signing; merchant name registry (later) and signed invoices (later) |
| Failed transactions still costing fees | Standard: fee is charged even if execution fails. Wallet runs a simulation first and warns |
| Spam through sponsor relayer (if used) | Rate limits per IP/device/address, auth tokens, cap per day |

## 6. Optional rebates in ESI rewards

- A customer who pays through the QR flow receives a **reward** of 0.5% of the purchase value, in ESI, capped at 1 ESI (proposal; prototype implements exactly this from a mock rewards pool).
- Funded from the *community and early-supporter allocation* (capped programme, see the token allocation card). If the pool is empty, rewards stop; payments still work.
- Design guard-rails: rewards only for payments above a minimum size; per-wallet daily cap; no reward for self-payments (payer = merchant or linked address); rewards paid after finality, not before.
- Honest note: rewards can attract wash-trading (people paying themselves to farm). Mitigations above reduce but do not eliminate it. Some jurisdictions may treat rewards as taxable or as an inducement; see regulatory notes in the stablecoin plan.

## 7. Example cost math (all proposals)

Assumptions: 80,000 gas; min gas price 0.005 uesi/gas → **400 uesi = 0.0004 ESI** per payment.

**Fee in US$ at different ESI prices**

| ESI price (hypothetical) | Fee per payment | Within ≤ US$0.001 target? |
|---|---|---|
| US$0.01 | US$0.000004 | Yes (floor could be lowered) |
| US$0.10 (prototype mock rate) | US$0.00004 | Yes |
| US$1 | US$0.0004 | Yes |
| US$10 | US$0.004 | **No** — floor must be lowered (see 4.2) |

**A market stall: 1,000 sales a month, average sale US$5**
- Network fees, merchant-sponsored: 1,000 × 0.0004 ESI = **0.4 ESI ≈ US$0.04** at US$0.10/ESI.
- For comparison, a card-style charge of 2.5% on the same sales would be 1,000 × US$0.125 = **US$125** (illustrative rate; real rates vary by country and provider).
- Rewards cost (if the programme pays 0.5%): US$25 in ESI-equivalent per month for this stall's customers — this is a *marketing cost*, not a network cost, and is capped.

**Validator income check:** at an *average* of 100 payments/second (a high target) × 400 uesi = 40,000 uesi/s = 3,456 ESI per day shared by validators and stakers. At low volume, fee income is tiny — security must come mainly from staking rewards (inflation) in the early years. Do not market fees as the validators' main income.

## 8. How the prototype maps to this design

| Prototype behaviour | Real design |
|---|---|
| Merchant ticks "I cover the network fee" → URI `fee_payer=merchant` | Option C: invoice-bound sponsorship from merchant escrow |
| Server deducts 400 uesi from the merchant's balance, rejects with "allowance exhausted" if empty | Escrow depleted → invoice cannot be sponsored → wallet falls back to customer-pays |
| Fee always in uesi, even for stablecoin payments | Option D would allow fee in USDC |
| 0.5% reward from a mock pool | Capped community rewards programme |
| Server-side invoice check (ref/to/amount/denom must match) | On-chain `MsgPayInvoice` validation + single-use ref |

## 9. Risks and open questions

1. **Option C needs custom chain code** (ante handler + escrow module). It must be audited; ante-handler bugs can drain escrows or halt the chain.
2. **Fee/price mismatch** if the floor isn't updated (see 4.2).
3. **Per-node minimum gas price is not consensus-enforced**; we need a chain-level check or validator social agreement.
4. **Sponsored-fee griefing**: attacker opens many invoices at a merchant they control to farm rewards or exhaust sponsor budgets of others. Invoice-bound sponsorship + caps reduce this; needs adversarial testing.
5. **Wallet UX**: a customer paying "free" must still see exactly what is paid and who pays the fee.
6. **Validator economics** are weak at low volume (see 7).
7. **Rewards programme** may create tax/regulatory obligations and wash trading.
8. Gas numbers are assumptions; must be measured with a real testnet.

## 10. Next steps
1. Measure real gas for MsgSend and a custom MsgPayInvoice on a local esichaind testnet.
2. Prototype x/qrpay escrow + ante handler on testnet; fuzz and abuse-test.
3. Decide fee denom policy (ESI-only vs ESI+USDC).
4. Pilot with a handful of merchants; publish measured fees.
