# ESI Chain Treasury Monthly Sweep Procedure (Option B / L4)

**Status:** Founder-approved (18 Dec 2026 Master Brief, Cycle 4 — Item 1 / L4)
**Mechanism:** Standard Cosmos SDK `PeriodicVestingAccount` (240,000,000 ESI, 1-year cliff + 36 equal monthly unlocks) controlled by a **3-of-5 multi-signature account** (`treasury-signer-1..5`), swept each month into the `x/distribution` Community Pool via `MsgFundCommunityPool`.

Once swept into the Community Pool, funds can **only** be spent by a passed `x/gov` governance proposal (`MsgCommunityPoolSpend`) subject to the 7-day voting period, 33.4% quorum, 50% threshold, and 33.4% veto threshold. No custom `x/treasury` module is used in Phase 1.

---

## 1. Monthly Schedule

- **Year 1 (Months 1–12):** 0 ESI unlocked (365-day cliff). No sweep transaction is executed.
- **Years 2–4 (Months 13–48):** 36 monthly tranches unlock at `start_time + k * 2,628,000s` (`k = 1..36`), approximately **6,666,666.666666 ESI** (`6,666,666,666,666 uesi`) per month, with dust remainder in month 36.
- **Target SLA:** Sweep each unlocked tranche into the Community Pool within **72 hours** of unlock.

---

## 2. Step-by-Step Operational Procedure

### Step 1 — Verify Unlocked Spendable Balance
Query the Treasury address's spendable balance (vested minus already-swept funds) and compare it to the expected monthly tranche:

```bash
esichaind query bank spendable-balances <TREASURY_ADDR> --node <RPC>
esichaind query distribution community-pool --node <RPC>
```

### Step 2 — Generate the Unsigned `MsgFundCommunityPool` Transaction
Use the dedicated sweep script (`node/testnet/treasury-sweep.sh`). It can **only** generate `/cosmos.distribution.v1beta1.MsgFundCommunityPool` transactions from the `treasury` address and refuses non-positive amounts or any other message type:

```bash
node/testnet/treasury-sweep.sh generate \
  --amount <UNLOCKED_UESI> \
  --out treasury-sweep-YYYY-MM.unsigned.json
```

Omitting `--amount` automatically sweeps the current spendable `uesi` balance minus `ESI_FEE_RESERVE_UESI` (default `2000 uesi`).

### Step 3 — Collect 3-of-5 Multi-Sig Signatures
Distribute `treasury-sweep-YYYY-MM.unsigned.json` to the 5 independent Treasury signers. Each participating signer (minimum 3) verifies the JSON payload (single `MsgFundCommunityPool`, depositor == `treasury`, expected amount) and signs with their hardware wallet / keyring:

```bash
node/testnet/treasury-sweep.sh sign treasury-sweep-YYYY-MM.unsigned.json \
  --signer treasury-signer-N \
  --out sig-N.json
```

`treasury-sweep.sh sign` programmatically re-verifies the unsigned JSON before invoking `esichaind tx sign` and aborts on any non-`MsgFundCommunityPool` message.

### Step 4 — Combine Signatures and Broadcast
Once 3 valid signature files are collected, combine and broadcast:

```bash
node/testnet/treasury-sweep.sh broadcast \
  treasury-sweep-YYYY-MM.unsigned.json \
  sig-1.json sig-2.json sig-3.json
```

Verify `code: 0` and confirm the `x/distribution` Community Pool balance increased by the exact swept amount.

---

## 3. Mandatory Public Monthly Transparency Report

Within **24 hours** of broadcasting the sweep, publish a public monthly report (in the repository / governance forum) containing:

1. Unlock period number (`1..36`) and UTC timestamp of unlock.
2. Transaction hash (`txhash`) and confirmed block height.
3. Exact amount swept in `uesi` and `ESI`.
4. Post-sweep `x/distribution` Community Pool balance.
5. Remaining locked + spendable balance in the `treasury` `PeriodicVestingAccount`.
6. Signer set participation count (e.g., 3-of-5 signed; no private keys or personal PII).

---

## 4. Signer Rotation, Governance Oversight & Future Upgrade Path

- **Key security (pre-mainnet / L9):** All 5 real signers must use independent hardware wallets in separate physical locations. Test keys (`treasury-signer-1..5`) are strictly for local/testnet rehearsal.
- **No delegation / no voting pledge:** Treasury signers must not delegate or vote with locked or unlocked Treasury tokens (enforceable at protocol level if L1 is approved).
- **Signer replacement:** Because a Cosmos multi-sig address is derived from its signer public keys, rotating a lost or compromised signer requires a governance-approved migration plan (sweeping unlocked funds to the Community Pool and, if remaining vested tranches must be migrated, executing a coordinated `x/upgrade` governance proposal).
- **Future enhancement:** After mainnet stability and an independent security audit, governance may optionally migrate remaining unvested Treasury tranches into an audited automatic release module if operational overhead justifies it.
