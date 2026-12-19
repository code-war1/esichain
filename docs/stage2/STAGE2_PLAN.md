# ESI Chain — Stage 2 Private Testnet Plan (60-Day Launch Gate)

> **Status:** Preparation pack ready. **NO servers have been provisioned.** The Founder rents the servers directly and notifies Engineering when they are online.

---

## 1. Launch Gate Requirements (Master Brief)

Stage 2 is a **time-tested gate** (no fixed calendar launch dates):

| Gate | Duration | Mandatory Exit Criteria |
|---|---|---|
| **Stage 2 — Private Testnet** (this plan) | **>= 60 continuous days** | 0 unplanned halts or forks; real `v0.55` `x/upgrade` completed across all 4 validators; `cosmos-kms` cutover completed; 1 rehearsed slashing/jailing event; L7 incident halt-and-patch drill completed; real block time, gas/transfer, state growth, missed blocks, spam-fill cost, and monthly infra cost measured and reported. |
| Stage 3 — Public Testnet | >= 90 continuous days | Outside validators & users, bug bounty live, incident plan rehearsed, 0 critical/high bugs open in last 30 days. |
| Pre-Mainnet Audit Contest | Before mainnet | Every critical & high finding fixed and independently re-verified. |
| Stage 4 — Guarded Mainnet | First 90 days | Low IBC rate limits (L8), no Osmosis pool until 30 days stable, founder & pool votes restricted (L1, L2); then Full Mainnet raising limits via governance. |

---

## 2. Approved Stage 2 Topology (4 Validators, >= 3 Providers)

- **Validators:** **4 validators** (equal 25% voting power each) hosted across **4 separate cloud / bare-metal providers** (minimum 3 providers required; using 4 separate providers guarantees no single provider exceeds 25% <= 33% voting power):
  - **Validator 1:** Hetzner Cloud (Dedicated vCPU, EU — Falkenstein/Helsinki)
  - **Validator 2:** OVHcloud (Dedicated vCPU / Bare Metal, EU — Gravelines/Strasbourg)
  - **Validator 3:** DigitalOcean (CPU-Optimized Dedicated Droplet, EU — Frankfurt/Amsterdam)
  - **Validator 4:** Vultr or Scaleway (Optimized Cloud Dedicated Compute, EU — Frankfurt/Paris)
- **Sentry Architecture:** 1–2 public sentry nodes per validator (4 sentries minimum; 8 optional for full redundancy).
  - Validators run with `pex = false`, `persistent_peers` set **only** to their own sentry node(s), and **RPC (26657), REST (1317), gRPC (9090), and public P2P (26656) firewalled off** from the public internet.
  - Sentries expose public P2P (26656), peer with each other, and list their validator's node ID in `private_peer_ids` so the validator IP is never gossipped.
- **Remote Signer (`cosmos-kms`):**
  - **Days 1–14 (v0.53 genesis launch):** Start on Cosmos SDK `v0.53.9` (using TMKMS only if needed during initial Days 1–14, or local encrypted key isolated behind the sentry firewall).
  - **Days 15–30 (real `v0.55` upgrade):** **Every validator cuts over to `cosmos-kms`** as part of the live `v0.55` upgrade (TMKMS is deprecated from Cosmos SDK v0.55 / CometBFT v0.40).
  - **ML-DSA-65 keys remain OFF** (`pub_key_types: ["ed25519"]`) while IBC is active.
- **Monitoring Host:** 1 dedicated monitoring server running Prometheus + Grafana + Alertmanager (`node/stage2/monitoring/`), scraping all 4 validators and sentries over private/VPN links and alerting the private verified validator channel (`docs/INCIDENT_RESPONSE.md`).

---

## 3. 60-Day Rehearsal & Measurement Schedule

### Days 1–14: Genesis Launch, Baseline Telemetry & Operational Dry-Runs
1. Launch 4-validator private testnet on the `testnet` profile (`node/profiles/testnet.json`).
2. Verify all 4 validators, 4+ sentries, UFW firewalls, and Prometheus/Grafana dashboards are green.
3. Run Treasury Option B 3-of-5 multisig `node/testnet/treasury-sweep.sh` dry-run (`MsgFundCommunityPool`).
4. Run Validator Delegation Pool `node/testnet/validator-delegate.sh` 5% cap & quarterly rebalance dry-run.
5. Verify live on-chain enforcement of L1 (vesting cliff), L2 (validator-delegation no-vote), and L6 (expedited upgrade-only proposals).

### Days 15–30: Real `v0.55` `x/upgrade` Rehearsal & `cosmos-kms` Cutover
1. Submit a real on-chain governance `MsgSoftwareUpgrade` proposal for upgrade plan `"v0.55"` (Cosmos SDK `v0.55.2`, CometBFT `v0.40.1`, `ibc-go/v11 v11.3.0` with `ratelimit` middleware, `x/params` store removal).
2. Vote and pass across all 4 validators; allow all 4 validators to halt cleanly at the upgrade height.
3. Snapshot state before swapping binaries (rollback drill verified).
4. Swap to the `v0.55` `esichaind` binary AND cut over every validator to **`cosmos-kms`** (`node/stage2/setup-cosmos-kms.sh`).
5. Resume block production and verify:
   - Account balances, 4 `PeriodicVestingAccount` locks, and `esistate.total_ever_minted` survived intact.
   - L1, L2, L6, and L17 rules remain enforced.
   - L8 IBC rate-limiting module (`ratelimit`) is active with `x/gov` as sole authority.
   - ML-DSA-65 keys remain OFF (`pub_key_types: ["ed25519"]`).

### Days 31–45: Slashing / Jailing Rehearsal & L7 Incident Drill
1. **Downtime Jail & Unjail Drill:** Take 1 validator offline past `signed_blocks_window` to confirm automatic jailing and 0.01% downtime slash, then execute `unjail` and verify recovery.
2. **Double-Sign Tombstone Drill:** Spin up a disposable 5th test validator, deliberately double-sign a block, confirm automatic 5% slash and permanent tombstoning, and verify the 4 core validators never halt.
3. **L7 P0 Incident Halt-and-Patch Drill:** Execute `docs/INCIDENT_RESPONSE.md` end-to-end: issue signed P0 advisory in the private validator channel, coordinated halt at target height, apply test patch binary, and resume cleanly within SLA.

### Days 46–60: Continuous Stability Soak & Required Measurements
Zero restarts or configuration changes during the soak window. Collect and publish the Stage 2 Measurement Report:
1. **Real average block time (L10):** 60-day multi-validator mean & p95 block time -> calibrate `blocks_per_year` in `node/profiles/mainnet.DRAFT.json`.
2. **Gas per transfer:** Measure gas used per `MsgSend`, `MsgDelegate`, and ICS-20 `MsgTransfer`.
3. **State growth:** Measure disk growth (GB/month) for pruned vs archive nodes.
4. **Missed blocks:** Per-validator missed block count across the 60 days.
5. **24-hour spam-fill cost:** Measure actual ESI cost to saturate block gas for 24 hours at `minimum-gas-prices`.
6. **Actual monthly server cost:** Verified invoices per validator, sentry, and monitoring host.

---

## 4. Stage 2 Exit Criteria (Sign-Off to Stage 3 Public Testnet)

- 60 consecutive days with **0 unplanned halts or consensus forks**.
- Published transcripts of the `v0.55` upgrade + `cosmos-kms` cutover, slashing/jailing drill, and L7 incident drill.
- Calibrated `blocks_per_year` and completed cost/gas/state-growth report.
- Founder sign-off.
