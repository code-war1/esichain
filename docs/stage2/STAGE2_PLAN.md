# ESI Chain — Stage 2 Private Testnet Plan (60-Day Launch Gate)

> **Status:** Preparation pack ready. **NO servers have been provisioned.** Do not rent servers until ESI Sentinel lifts its HOLD. The Founder runs **ONE validator ONLY (25% voting power)** on a Russia-payable, non-RU **dedicated-CPU** bare-metal server (Rule P4 — Timeweb Cloud Frankfurt/Helsinki bare metal), plus 1 sentry and 1 monitoring host. **3 independent volunteer operators** run the remaining 3 validators on their own keys, infrastructure, and providers.

---

## 1. Launch Gate Requirements (Master Brief)

Stage 2 is a **time-tested gate** (no fixed calendar launch dates):

| Gate | Duration | Mandatory Exit Criteria |
|---|---|---|
| **Stage 2 — Private Testnet** (this plan) | **>= 60 continuous days** | 0 unplanned halts or forks; genesis launched directly on SDK `v0.55.2` with `cosmos-kms` from Day 1 (L20); real `"v0.55.1-rehearsal"` `x/upgrade` passed via 7-day governance vote across all 4 validators; 1 rehearsed slashing/jailing event; L7 incident halt-and-patch drill & planned break tests completed; real block time, gas/transfer, state growth, missed blocks, spam-fill cost, and monthly infra cost measured and reported. |
| Stage 3 — Public Testnet | >= 90 continuous days | Outside validators & users, bug bounty live, incident plan rehearsed, L19 IBC rate limits enforced on every channel before transfers, 0 critical/high bugs open in last 30 days. |
| Pre-Mainnet Audit Contest | Before mainnet | Every critical & high finding fixed and independently re-verified. |
| Stage 4 — Guarded Mainnet | First 90 days | Mainnet launches directly on SDK `v0.55` (L20); low IBC rate limits (L8 & L19), no Osmosis pool until 30 days stable, founder & pool votes restricted (L1, L2); then Full Mainnet raising limits via governance. |

---

## 2. Approved Stage 2 Topology (4 Validators, >= 3 Providers)

- **Validators:** **4 validators** (equal 25% voting power each) hosted across **at least 3 different cloud / bare-metal providers** and multiple countries so no single provider exceeds 33% voting power:
  - **Founder Validator (1 validator ONLY — 25% voting power):** Rented directly by the Founder on a Russia-payable, non-RU **dedicated-CPU bare-metal** server (**Rule P4** — e.g., Timeweb Cloud Frankfurt `AMD EPYC 3151` or Helsinki `Intel E3-12xx`; shared-vCPU plans such as FirstVDS `Отрыв` and Timeweb `NL-80`/`DE-80` are **disqualified** for validators and used only for sentries/monitoring — see `docs/stage2/SERVER_SPECS_AND_COSTS.md`). Running 2 of 4 validators under one operator is **forbidden** because 50% voting power would allow one person to halt consensus alone.
  - **Volunteer Operator Validators (3 validators — 25% voting power each):** Run by 3 independent volunteer operators outside Russia, each with its own signing key, infrastructure, and independent hosting provider (e.g., Hetzner dedicated, OVHcloud, Netcup dedicated, bare metal).
- **Sentry Architecture:** 1 public sentry node per validator (minimum 4 sentries across the network).
  - Validators run with `pex = false`, `persistent_peers` set **only** to their own sentry node(s), and **RPC (26657), REST (1317), gRPC (9090), and public P2P (26656) firewalled off** from the public internet.
  - Sentries expose public P2P (26656), peer with each other, and list their validator's node ID in `private_peer_ids` so the validator IP is never gossipped.
- **Genesis Stack & Remote Signer (L20):**
  - **Day 1 Genesis:** Launch Stage 2 directly on **Cosmos SDK `v0.55.2` / CometBFT `v0.40.1` / `ibc-go/v11 v11.3.0`** because mainnet will launch directly on `v0.55` (the `v0.53 -> v0.55` path will never run in production).
  - **Remote Signer (`cosmos-kms`):** Every validator runs **`cosmos-kms` from Day 1** (`node/stage2/setup-cosmos-kms.sh`). TMKMS is deprecated from SDK `v0.55` and is NOT used.
  - **ML-DSA-65 keys remain OFF** (`pub_key_types: ["ed25519"]`) while IBC is active.
- **Monitoring & Explorer Host:** 1 dedicated monitoring server running Prometheus + Grafana + Alertmanager (with **Telegram bot alerts**) + mobile-friendly **Ping.pub testnet explorer** (`node/stage2/monitoring/`), plus an outside uptime check (UptimeRobot / Healthchecks.io) pinging public sentry endpoints.

---

## 3. 60-Day Rehearsal & Measurement Schedule

### Days 1–14: `v0.55.2` Genesis Launch, `cosmos-kms`, Baseline Telemetry & Dry-Runs
1. Launch 4-validator private testnet directly on Cosmos SDK `v0.55.2` using the `testnet` profile (`node/profiles/testnet.json`) and `cosmos-kms` on every validator.
2. Verify all 4 validators, 4 sentries, server hardening (SSH keys only, UFW firewall, `fail2ban`, `unattended-upgrades`, `chrony`), Prometheus/Grafana, Telegram alerts, Ping.pub mobile explorer, and outside uptime check are green.
3. Run the daily health-report script (`node/stage2/daily-health-report.sh`) on Founder nodes (never prints keys).
4. Run Treasury Option B 3-of-5 multisig `node/testnet/treasury-sweep.sh` dry-run (`MsgFundCommunityPool`).
5. Run Validator Delegation Pool `node/testnet/validator-delegate.sh` 5% cap & quarterly rebalance dry-run.
6. Verify live on-chain enforcement of L1 (vesting cliff), L2 (validator-delegation no-vote), L6 (expedited upgrade-only proposals), and L8/L19 (`ratelimiting` module active with `x/gov` as sole authority).

### Days 15–30: Real `"v0.55.1-rehearsal"` `x/upgrade` Rehearsal (L20)
1. Submit a real on-chain **7-day governance `MsgSoftwareUpgrade` proposal** for upgrade plan **`"v0.55.1-rehearsal"`** (registered in `chain/app/upgrade_v0551_rehearsal.go`; executes `ModuleManager.RunMigrations` and verifies `esistate` invariants).
2. Vote and pass across all 4 validators through the full 7-day voting period.
3. Snapshot state before upgrade height (rollback drill verified).
4. Execute the `"v0.55.1-rehearsal"` upgrade cleanly at the scheduled height across all 4 validators.
5. Resume block production and verify:
   - `esichaind query upgrade applied v0.55.1-rehearsal` returns the exact upgrade height.
   - Account balances, 4 `PeriodicVestingAccount` locks, and `esistate.total_ever_minted` survived intact.
   - L1, L2, L6, L17, and L8/L19 rules remain enforced.
   - ML-DSA-65 keys remain OFF (`pub_key_types: ["ed25519"]`).

### Days 31–45: Slashing / Jailing Rehearsal, L7 Incident Drill & Planned Break Tests
1. **Downtime Jail & Unjail Drill:** Take 1 validator offline past `signed_blocks_window` to confirm automatic jailing and 0.01% downtime slash, then execute `unjail` and verify recovery.
2. **Double-Sign Tombstone Drill:** Spin up a disposable 5th test validator, deliberately double-sign a block, confirm automatic 5% slash and permanent tombstoning, and verify the 4 core validators never halt.
3. **L7 P0 Incident Halt-and-Patch Drill:** Execute `docs/INCIDENT_RESPONSE.md` end-to-end: issue signed P0 advisory in the private validator channel, coordinated halt at target height, apply test patch binary, and resume cleanly within SLA.
4. **Planned Alert Break Tests:** Deliberately stop a node, safely fill disk past 80% with a temporary dummy file, and block a P2P link via UFW to verify every Telegram alert and outside uptime check fires (see `docs/stage2/NON_EXPERT_SETUP_GUIDE.md`).

### Days 46–60: Continuous Stability Soak & Required Measurements
Zero restarts or configuration changes during the soak window. Collect and publish the Stage 2 Measurement Report:
1. **Real average block time (L10):** 60-day multi-validator mean & p95 block time -> calibrate `blocks_per_year` in `node/profiles/mainnet.DRAFT.json`.
2. **Gas per transfer:** Measure gas used per `MsgSend`, `MsgDelegate`, and ICS-20 `MsgTransfer`.
3. **State growth:** Measure disk growth (GB/month) for pruned vs archive nodes.
4. **Missed blocks:** Per-validator missed block count across the 60 days.
5. **24-hour spam-fill cost:** Measure actual ESI cost to saturate block gas for 24 hours at `minimum-gas-prices`.
6. **Actual monthly server cost:** Verified RUB/USD invoices per Founder validator, sentry, and monitoring host.

---

## 4. Stage 2 Exit Criteria (Sign-Off to Stage 3 Public Testnet)

- 60 consecutive days with **0 unplanned halts or consensus forks**.
- Published transcripts of the `"v0.55.1-rehearsal"` 7-day governance upgrade, slashing/jailing drill, L7 incident drill, and alert break tests.
- Calibrated `blocks_per_year` and completed cost/gas/state-growth report.
- Founder sign-off.

---

## 5. Mandatory IBC Channel Launch Gate (L19 — Stage 2, Stage 3 & Mainnet)

> **HARD RULE (L19):** **NO IBC channel may carry transfers until a governance proposal has passed and set low daily inflow and outflow limits for `uesi` on that channel.**

This rule applies to every external IBC connection (Stage 2/3 test relayers, Osmosis, or any other counterparty chain):

1. **Open channel with relayer transfer packets paused** (do not enable transfer relaying on the channel until Step 3 is confirmed on-chain).
2. **Submit and pass a governance proposal** containing `/ibc.applications.rate_limiting.v1.MsgAddRateLimit` signed by the `x/gov` module authority:
   - `denom`: `"uesi"`
   - `channel_or_client_id`: `"<channel-id>"` (e.g., `channel-0`)
   - `max_percent_send`: low initial daily outflow cap (e.g., `1`–`2` = 1%–2% of total supply per 24h)
   - `max_percent_recv`: low initial daily inflow cap (e.g., `1`–`2` = 1%–2% of total supply per 24h)
   - `duration_hours`: `24`
   ```bash
   esichaind tx gov submit-proposal rate-limit-proposal.json \
     --from <proposer-key> --chain-id <chain-id> --fees 5000uesi --yes
   ```
3. **Verify the limit is active on-chain BEFORE relaying any user transfers:**
   ```bash
   esichaind query ratelimiting rate-limit <channel-id> --denom uesi
   ```
   Confirm `max_percent_send`, `max_percent_recv`, and `duration_hours: 24` are present and non-zero.
4. **Only after Step 3 is confirmed** may relayers be enabled for ICS-20 transfers on that channel. Any transfer exceeding the configured daily inflow or outflow cap is automatically refused on-chain (`ErrQuotaExceeded`, verified by `TestL19_IBCRateLimitRefusesTransferAboveConfiguredLimit`).

## 6. Mandatory Key & Upgrade-Binary Rules (L9, L11, L24)

1. Cosmovisor MUST run with `DAEMON_ALLOW_DOWNLOAD_BINARIES=false` on every Stage 2 node. Operators always verify and install upgrade binaries by exact commit and SHA-256 checksum from the published release manifest (L24); automatic downloads are forbidden.
2. Operators must NEVER run `esichaind keys import` on any file they did not create themselves. GO-2026-5932 (`golang.org/x/crypto/openpgp`) is reachable through the keyring armor encode/decode used by `keys export` / `keys import`; it is allowlisted only temporarily (see `security/govulncheck-allowlist.json`; expiry and re-review dates are enforced in CI).
3. Real founder and validator keys stay on hardware (L9): validator consensus keys only in the remote signer, founder and multisig signer keys on hardware wallets.
