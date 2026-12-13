# ESI Chain — Stablecoin Integration Plan (v0.1, plan only)

> **Status: plan, not a commitment.** Nothing here is built, deployed or legally reviewed. The local prototype uses a fake "tUSDC" (denom `ustable`) that only *stands in* for a real bridged stablecoin. **Regulatory notes are general information, not legal advice.**

## 1. The problem to solve

A market stall prices goods in cedis (GHS), naira or euros. If the customer pays in ESI and ESI moves 10% before the merchant spends it, the merchant has lost money. For everyday payments the unit of account has to be *stable*. We need: (a) a stable unit to **settle** in, (b) a trusted **price display** in the customer's and merchant's own currency, (c) optionally **auto-conversion** for merchants who never want ESI.

## 2. Options

### Option 1 — USDC.inj (Circle USDC on Injective) via IBC (primary candidate, updated 13 Dec 2026)
- **Why the change:** Noble's USDC is being sunset (around 12–13 Jan 2027), so ESI should **not** build on Noble USDC. The replacement is **USDC.inj**: Circle-issued USDC on **Injective**, a Cosmos SDK chain that ESI can reach over **IBC** (ICS-20 transfers).
- On ESI the token appears as `ibc/<hash>` (derived from the ESI↔Injective channel path); the wallet shows "USDC". The prototype's `ustable` stand-in keeps 6 decimals; **check USDC.inj's decimals and its exact on-Injective denom from Circle's and Injective's official docs before wiring it in** (do not copy denoms from third-party sites).
- **Needs:** an IBC connection + channel between ESI and Injective (permissionless to create; needs a relayer, which can be a volunteer at first), the `ibc/<hash>` entry in wallets/UIs, and liquidity/on-off-ramp paths (Injective has DEX liquidity for USDC).
- **Risks to check:** Circle's support terms for USDC.inj, what happens to USDC.inj if Injective halts, and whether an ESI→Injective→Ethereum route exists for users who want to cash out. Re-check Noble's exact sunset date and migration guidance (users holding Noble USDC must move it before the cutoff).
- **Earlier draft (superseded):** this plan previously proposed native USDC via Noble. Kept here only so reviewers can see what changed.

### Option 2 — Other IBC-reachable stablecoins
- EUR stablecoins (check whether Circle's EURC is available on Injective or another IBC-connected chain — verify current asset list), USDT variants on other Cosmos chains, and wrapped assets from bridges (e.g. Axelar-wrapped USDC).
- **Pros:** more choice, EUR for European corridors. **Cons:** wrapped assets add *bridge risk* (bridge hack = token worthless); fragmented liquidity; many "versions" of the same coin confuse users. Policy: allow-list only, governance-approved, one canonical version per currency.
- **Local-currency stablecoins** (for example cedi- or naira-pegged): check what exists and how regulated before assuming. Do not plan around them for v1.

### Option 3 — ESI-native stablecoin (algorithmic or over-collateralised)
- Minting our own. **Not recommended for v1**: large engineering and risk surface; the history of algorithmic stablecoins is bad; and it competes with, rather than builds on, trusted issuers. Revisit only after traction.

### Option 4 — Price oracle for display (works alongside any option)
- Merchants price in local currency; the wallet and merchant app need a fiat ↔ ESI ↔ USDC quote.
- **Sources:** an on-chain oracle module fed by validators (e.g. Skip's Connect/Slinky-style vote-extension oracle — evaluate), external feeds relayed over IBC (e.g. Pyth, Band, Chainlink — check availability for Cosmos), or a signed price API from the app backend for v1.
- **Rate lock:** the invoice fixes the ESI/USDC amount at creation for a short window (prototype: 10 minutes) so the customer pays exactly what was shown. The prototype's rates are hard-coded mock values.
- **Safeguards:** multiple sources, median, staleness checks (reject quotes older than N seconds), maximum deviation / circuit breaker; display-only until the oracle is battle-tested.

### Option 5 — Merchant auto-conversion
- Merchant ticks "settle in USDC" even if the customer pays in ESI. Mechanisms: (a) the wallet shows both and the merchant QR simply asks for USDC (**simplest, recommended**: no conversion needed); (b) swap on a DEX (an in-chain AMM or Osmosis through IBC hooks / packet-forward-middleware) atomically at payment; (c) conversion to fiat through a licensed off-ramp partner.
- **Risks of (b):** slippage, thin liquidity, sandwich attacks, extra gas. Cap the swap size, use a max-slippage setting, route via deep pools only.

## 3. Recommendation

1. **Settle in USDC (USDC.inj via IBC) by default for merchants**, with ESI payments as an option that is priced at an oracle quote with a short rate lock. Merchants are never exposed to ESI price swings unless they choose to be.
2. **Display prices in local currency** from a multi-source oracle (display-only first).
3. **Allow USDC as an accepted fee denom** later so a stablecoin-only user never needs ESI (see the fee design).
4. Add EUR and one more USD stablecoin only through governance, canonical versions only.
5. Auto-conversion and fiat off-ramps via licensed partners, after the pilot.

## 4. Phased plan (proposed)

| Phase | Scope | Exit criteria |
|---|---|---|
| 0 — now | Local prototype with fake `ustable` and mock rates; fee/URI design | Flow works end-to-end in test mode (done) |
| 1 — testnet | Open IBC channel to Injective's *testnet*; use testnet USDC.inj (or the test-only `ustable`); basic oracle (signed API) for display; rate lock | Transfers both ways; wallet shows correct balances; fuzzed quotes |
| 2 — closed pilot | A few merchants and households; USDC default; display oracle with 2–3 sources; fee in USDC accepted; published measurements | No rate-lock disputes; merchants report no loss; legal review done for pilot country |
| 3 — expansion | Auto-conversion via DEX or partner; EUR stablecoin; more currencies; fiat off-ramp partners | Slippage/liquidity limits tested; compliance partners signed |
| 4 — mainnet decision | Security audit, validator set, governance of asset list | Audit clean; legal opinion per market |

## 5. Mapping to the prototype

| Prototype | Real-world |
|---|---|
| Denom `ustable` / "tUSDC" | `ibc/<hash>` of USDC.inj (Circle USDC on Injective) |
| Fixed rates in `shared/esi.mjs` (1 ESI = US$0.10, GHS 15/US$) | Oracle quote with staleness + deviation checks |
| Server computes the invoice amount and locks it | Backend/oracle quote locked into the invoice; chain only sees the final amount |
| Fee always charged in uesi | Optional USDC fee denom |

## 6. Risks

1. **Issuer risk:** the issuer can freeze or blacklist addresses; policy or solvency changes could affect holders. Merchants should be told.
2. **Depeg risk:** even fiat-backed coins can briefly trade off peg. Add a circuit breaker: pause USDC-priced invoices if the oracle shows deviation beyond a threshold.
3. **IBC risk:** channel closes/timeouts, relayer outage, a bug in a counterparty chain. Keep relayers redundant; monitor.
4. **Oracle risk:** manipulation or stale quotes lead to mispricing. Multi-source median, caps, display-only start.
5. **Liquidity risk:** merchants who want to cash out locally need off-ramps; early on that may be manual or through partners.
6. **Custody & key loss** are user problems turned product problems: recovery design matters .
7. **Concentration:** relying on one issuer/one counterparty chain; mitigate with a governed asset list.
8. **Sanctions/compliance:** issuers and chains screen addresses; payments can be blocked at the issuer level.

## 7. Regulatory notes (general, flag for counsel — not legal advice)

- Rules about stablecoins, payments, and crypto services **differ widely by country** and are changing quickly. Before any pilot with real money, get local legal advice in each country involved.
- Typical areas to check: whether operating wallets, merchant services or conversions needs a **payments or virtual-asset-service-provider licence**; **KYC/AML and travel-rule** obligations (especially for fiat on/off-ramps and cross-border transfers); **consumer protection**, refunds and disclosures; **tax** treatment of payments, rewards and conversions for both merchants and customers; **data protection**; **sanctions screening**.
- Stablecoin-specific regimes exist or are emerging in several regions (for example the EU's MiCA, US stablecoin legislation, and developing frameworks in African markets such as Ghana). Details and status change; verify current text.
- Rewards and token distribution (the early-supporter programme) may be treated as securities offerings or promotions in some places. Keep the programme capped, transparent and reviewed.
- This prototype handles **no real funds**, which is why it avoids most of the above. Moving to real money is a legal milestone, not just a technical one.

## 8. Open questions
- Which jurisdiction should host the pilot, and which licensed partner handles off-ramps?
- Which oracle design: validator-run or external feeds?
- Do we accept USDC as fee token at launch or later?
- Who governs the allowed-asset list (validators, a foundation, token holders)?
