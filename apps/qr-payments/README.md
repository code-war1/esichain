# ESI Chain QR payments: wallet and merchant apps (prototype)

> **Test network; test coins have no monetary value; nothing here is an offer to sell tokens.**

A local prototype of the "scan a QR code and pay" feature: a customer scans a merchant's QR code, confirms, and the payment is recorded. By default (`LEDGER=chain`) payments settle on a local ESI Chain test network. `LEDGER=mock` uses the original in-memory mock ledger instead.

Chain facts: Cosmos SDK + Ignite, CometBFT proof of stake; binary `esichaind`; coin ESI; base denom `uesi` (1 ESI = 1,000,000 uesi); address prefix `esi`.

## What's here

```
apps/qr-payments/
├── README.md                 ← this file (how to run + payment URI spec)
├── package.json              ← `npm start` runs the server
├── server/server.mjs         ← zero-dependency Node server: API + serves both apps
├── server/chain.mjs          ← talks to a local esichaind node (LEDGER=chain)
├── shared/esi.mjs            ← payment URI build/parse/validate, amount math, fee + rate constants
├── shared/brand.css          ← styling
├── wallet/                   ← mobile wallet prototype (scan to pay, Earn/staking screen)
├── merchant/                 ← merchant app prototype (create QR, see "Paid")
├── vendor/                   ← local copies of jsQR (decoder) and qrcode-generator
├── docs/fee-design.md        ← fee design (proposal)
├── docs/stablecoin-plan.md   ← stablecoin integration plan
└── test/                     ← end-to-end tests (Playwright + Chrome)
```

## Run it

Needs **Node 20+**. No install step for the apps themselves.

For chain mode, first build `esichaind`, start the local test network and the faucet (see the [top-level README](../../README.md#quick-start-build-and-run-a-local-testnet)), then:

```bash
cd apps/qr-payments
npm start            # or: node server/server.mjs
```

Mock mode (no chain needed): `LEDGER=mock npm start`.

Then open:

- Merchant app: http://127.0.0.1:8787/merchant/
- Wallet app:   http://127.0.0.1:8787/wallet/

Try it: in the merchant app type an amount (e.g. 30 GHS) → **Generate payment QR**. In the wallet → **Scan to pay** → point the camera at the merchant screen (or **upload/take a photo** of the QR, or paste the code shown under "Show payment code (URI)") → **Confirm and pay**. The merchant screen flips to **Paid**.

Notes:
- In mock mode, state is stored in `server/data/ledger.json` (created on first run). In chain mode the account list is kept in `server/data/chain-ledger.json`; reset the chain with `node/testnet/init.sh`.
- Wallets start with 25 ESI + 50 tUSDC of test coins; merchants with 2 ESI (fee allowance). "Get test coins" tops up a wallet.
- Browsers only allow the **live camera** on `localhost` or https. On a phone over plain http the live camera is blocked, but the **upload / take a photo** button still works. Only expose the server on a network you trust: it has no authentication (test prototype).
- Port and host: `PORT=9000 HOST=0.0.0.0 npm start`.
- Paths to `esichaind`, the test keyring and the faucet can be overridden with `ESICHAIND`, `ESI_KEYRING`, `ESI_ROOT`, `ESI_FAUCET` and `ESI_FAUCET_TOKEN`.

## Run the tests

```bash
cd apps/qr-payments/test && npm install   # installs playwright-core only (uses your installed Chrome/Chromium)
node e2e.mjs                             # mock-ledger flow + tamper/replay/expiry checks
node camera.mjs                          # optional: live camera scan using Chrome's fake camera (needs ffmpeg)
```

Set `CHROME_PATH` if Chrome isn't at /usr/bin/google-chrome. Tests use a throwaway ledger and ports 8799/8798.

## Payment URI spec (v1, proposal)

A QR code simply contains this text. Any wallet can parse it.

```
esi:pay?v=1&to=esi1...&amount=20000000&denom=uesi&ref=inv_96683baadd&fee_payer=merchant&name=Ama%27s%20Market%20Stall&memo=3%20kg%20tomatoes&cur=GHS&famt=30.00&exp=1797000000&chain=esi-testnet-local
```

| Field | Required | Meaning |
|---|---|---|
| `v` | yes | Spec version. Must be `1`. |
| `to` | yes | Merchant's ESI address (`esi1…` bech32). |
| `amount` | yes | **Whole base units** (integer, no decimals, 1–18 digits). `20000000` uesi = 20 ESI. Avoids rounding errors. |
| `denom` | yes | `uesi` (ESI) or `ustable` (prototype stand-in for bridged USDC; on a real chain `ibc/<hash>`). Both have 6 decimals. |
| `ref` | yes | Invoice reference (4–64 chars `A-Za-z0-9_-`). One-time; ends up in the transaction memo so the merchant can match the payment. |
| `fee_payer` | no | `payer` (default) or `merchant` (merchant sponsors the network fee). |
| `name` | no | Merchant display name. **Display only**, unverified. |
| `memo` | no | Short note (max 256 chars) shown to the customer and recorded with the payment. |
| `cur`, `famt` | no | Display hint: the local-currency price the merchant quoted (e.g. GHS 30.00). **Informational only**, the binding amount is `amount`+`denom`. |
| `exp` | no | Expiry, Unix seconds. Wallets refuse expired codes. |
| `chain` | no | Chain ID the request is for. Wallets must refuse a mismatch. |

Rules: values are percent-encoded UTF-8; each field appears at most once; unknown fields are ignored (but must not change meaning); wallets must show merchant name, amount, denom, fee and who pays it **before** the customer confirms; wallets must reject a code whose address, amount, denom or version is invalid.

## How payments settle

- **Chain mode (default):** the merchant creates an invoice on the server. When the customer confirms, the server signs and broadcasts a real `MsgSend` on the local test chain (with the invoice ref as memo), checks the settled transaction really moved the right amount to the right merchant, and, if the merchant sponsors the fee, uses `x/feegrant` so the merchant pays it. A 0.5% ESI cashback (max 1 ESI) is paid from a test rewards account.
- **Mock mode:** an in-memory ledger plays the role of the chain: it issues invoices, checks a payment matches the invoice, moves balances, charges the fee to the right party, pays the reward from a mock pool, and refuses double-payment or expired invoices.

## Known limitations (honest list)
- **Prototype limitation:** in chain mode the server keeps the demo wallets' keys in a local *test* keyring and signs for them (custodial). A real wallet must sign on the user's own device (e.g. with CosmJS) and never hand keys to a server.
- Mock exchange rates for display (1 ESI = US$0.10), no authentication. Not for any real money.
- The wallet's "balance" is tied to the browser (localStorage address); clearing storage creates a new wallet.
- No refunds, partial payments, tips, or receipts export yet. UI texts are English only.
- Live camera scanning was verified only with Chrome's fake camera, not on real phones.

## Documents
- Fee design: [docs/fee-design.md](docs/fee-design.md)
- Stablecoin plan: [docs/stablecoin-plan.md](docs/stablecoin-plan.md)
