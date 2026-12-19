STATUS REPORT - ÊSI CHAIN
Date: 2026-12-19 (UTC+3 / MSK) — Cycle 7 (Russia-payable Stage 2 costs, L19, L20 v0.55.1-rehearsal upgrade, Stage 2 monitoring/hardening/break tests & GREEN CI)
Brief version followed (date at top of brief): Dec 18, 2026 (Updated — 36-page brief with L1-L20, Russia-payable Stage 2 hosting & monitoring/hardening)

1. REPOSITORY
- GitHub repo link and branch: https://github.com/code-war1/esichain (branches: main, phase2-archive; tag: v0.1.0-testnet)
- Last code commit hash and date: 2c84b9a696ad2768bfc27816af2987a255f48eb8 (2026-12-19, Stage 2 safety & monitoring: Telegram alerts, Ping.pub mobile explorer, daily health script, OS hardening, and break tests)
- Is ALL code pushed to GitHub? Yes. All Cycle 7 commits (23675d6, 2420b38, 06b7ebc, 2c84b9a) are pushed to origin/main; phase2-archive remains intact at 87aee82.
- This report saved at: status/2026-12-19.md and STATUS.md on main (Cycles 1-6 preserved in git history at f3e661c, ab75b97, a0f7a8b, d2f3967, 6960bce, bcb341b).
- Is the repo public, so the independent reviewer can read it? Yes.

2. VERSIONS
- Cosmos SDK: v0.55.2 (Stage 2 genesis and mainnet both launch directly on v0.55)
- CometBFT: v0.40.1
- IBC (ibc-go/v11): v11.3.0 (includes ibc-go/v11/modules/apps/rate-limiting)
- Go: 1.26.12 directive in go.mod; CI runner on stable go1.27.5
- Pinned CI security scanners (L16): gosec v2.30.0, govulncheck v1.11.0 (0 @latest references)
- Post-quantum ML-DSA keys: explicitly switched OFF while IBC is used (verified by unit test)

3. WHAT EXISTS
- Core Cosmos SDK v0.55.2 modules: x/auth (EnableUnorderedTransactions: false), x/vesting (4 PeriodicVestingAccounts incl. 3-of-5 Treasury Option B), x/bank, x/staking, x/slashing, x/distribution, x/gov (7d voting; mainnet.DRAFT expedited_threshold 0.667), x/upgrade (v0.55 handler + new L20 "v0.55.1-rehearsal" named upgrade handler), x/mint + ESICappedMintFn + typed esistate collections store (L3 + L15).
- Removed modules: x/params, nft, group, authz, feegrant, circuit, epochs, ica — confirmed 0 references.
- IBC v11.3.0 + Rate-Limiting Middleware (L8 & L19): ibc-go/v11/modules/apps/rate-limiting wired with x/gov authority (no admin keys); Stage 2/3 launch gate in docs/stage2/STAGE2_PLAN.md §5 forbids IBC transfers on any channel until a governance proposal sets low daily inflow/outflow limits for uesi; unit test TestL19_IBCRateLimitRefusesTransferAboveConfiguredLimit verifies both outflow and inflow transfers above cap are refused with ratelimittypes.ErrQuotaExceeded.
- Upgrade Rehearsal Handler & CI Live Test (L20): chain/app/upgrade_v0551_rehearsal.go registers named handler "v0.55.1-rehearsal" (runs ModuleManager.RunMigrations and verifies esistate total_ever_minted invariants); unit test TestL20_UpgradeV0551RehearsalHandler and automated live governance-voted upgrade test scripts/test-upgrade-v0551-rehearsal.sh both run in CI.
- AnteDecorators & L17 Guards (chain/app/): 75-msg wrapper CI guard (msg_wrapper_guard_test.go), recursive unwrapping (ante_unwrap.go), and fail-closed L1/L2/L6 decorators (100% branch tests).
- Stage 2 Preparation Pack (NO servers provisioned; Russia-payable non-RU hosting & full monitoring/hardening):
  - docs/stage2/SERVER_SPECS_AND_COSTS.md: redone for direct Russian payment (MIR / Russian cards / SBP / Russian bank transfer; no payment middlemen; Hetzner/DO/Vultr/OVH/Scaleway/AWS/GCP removed from Founder options and listed for non-RU volunteers only). Prices FirstVDS (Netherlands, Kazakhstan) and Timeweb Cloud (Netherlands, Germany, Kazakhstan) for 1 Founder validator (5,837 RUB/mo / ~$70 budget on FirstVDS, or 12,600 RUB/mo / ~$152 on Timeweb NL) and 2 Founder validators (10,775 RUB/mo / ~$130 FirstVDS NL+KZ; 17,267 RUB/mo / ~$208 recommended FirstVDS KZ + Timeweb NL; 27,360 RUB/mo / ~$330 Timeweb NL+DE), with remaining 2-3 validators run by volunteers.
  - Monitoring & Explorer: node/stage2/monitoring/{alertmanager.yml,alerts.yml,docker-compose.yml,prometheus.yml} with Telegram bot alerts (placeholder token/chat ID only) for missed blocks, low peers, validator jailed, disk >80%, high RAM/CPU, clock drift >250ms, and node falling behind/halted; mobile-friendly Ping.pub testnet explorer config in node/stage2/monitoring/explorer/{esichain-testnet.json,README.md}.
  - Daily Health Report & Hardening: node/stage2/daily-health-report.sh (one-command plain-English OK/PROBLEM summary for Claude review; never reads or prints keys/secrets); node/stage2/{setup-validator.sh,setup-sentry.sh,setup-cosmos-kms.sh} hardened by default (SSH keys only, UFW firewall with validator P2P restricted to sentry IP, fail2ban, unattended-upgrades, chrony NTP, cosmos-kms from Day 1).
  - Guides & Drills: docs/stage2/NON_EXPERT_SETUP_GUIDE.md & docs/stage2/STAGE2_PLAN.md cover Telegram alerts, Ping.pub mobile explorer, outside uptime check (UptimeRobot/Healthchecks.io), daily report, weekly 10-minute checklist, and 3 planned break tests (stop node, fill disk >80% with safe dummy file, cut network link via UFW).
- Phase 2 (apps/qr-payments/, mobile/): archived intact on branch phase2-archive (87aee82).

4. WHAT RUNS
- Latest GitHub Actions Run on main (ALL 4 JOBS GREEN):
  - URL: https://github.com/code-war1/esichain/actions/runs/50462281628
  - Commit: 2c84b9a696ad2768bfc27816af2987a255f48eb8
  - Overall result: PASS (completed / success)
  - Per-job breakdown:
    - Build, test, and security checks: PASS (go mod verify, go build, go vet, go test -race -coverprofile incl. L17 75-msg wrapper guard, L19 IBC rate-limit refusal test, L20 v0.55.1-rehearsal unit test, pinned gosec v2.30.0 = 0 issues across 22 files, pinned govulncheck v1.11.0 = 0 unallowlisted advisories, arm64 cross-compile)
    - Automated live x/upgrade tests (L18 & L20): PASS (runs BOTH scripts/test-upgrade-v055.sh AND scripts/test-upgrade-v0551-rehearsal.sh; verifies live governance-voted halt, binary swap, migration log, query upgrade applied v0.55.1-rehearsal, and survival of balances, 4 PeriodicVestingAccounts, total_ever_minted, L1/L2/L6/L8, and ML-DSA OFF)
    - Check shell scripts: PASS (bash -n on all scripts incl. node/stage2/daily-health-report.sh and scripts/test-upgrade-v0551-rehearsal.sh; py_compile on verify-genesis.py & scripts/check-govulncheck.py)
    - Check the Node apps: PASS (node --check + 6/6 faucet unit tests)
  - Earlier Cycle 7 runs also GREEN: 23675d6 (50461494781), 2420b38 (50461553756), 06b7ebc (50462102942).

5. PHASE 2 CODE FOUND
- None on main. apps/qr-payments/ and mobile/ remain archived on branch phase2-archive (87aee82).

6. SECURITY
- Any real keys, mnemonics or passwords anywhere? None (test keys and placeholder env vars only; daily-health-report.sh explicitly never reads or prints keys/secrets; zero servers provisioned).
- Pinned CI scanners & allowlist (L16):
  - gosec v2.30.0: PASS (0 issues across 22 files).
  - govulncheck v1.11.0 + security/govulncheck-allowlist.json: PASS (only 1 reviewed unreachable upstream advisory remains: GO-2026-5932 in golang.org/x/crypto/openpgp; CI fails immediately on any new advisory).
- Security changes since last report: L19 IBC channel rate-limit launch gate + inflow/outflow refusal test; L20 live v0.55 -> v0.55.1-rehearsal upgrade handler & CI test; default OS hardening in Stage 2 scripts (SSH keys only, UFW sentry-only validator P2P, fail2ban, unattended-upgrades, chrony); Telegram alerts, outside uptime check, key-safe daily health script, weekly 10-minute checklist, and 3 planned break tests.

7. CHANGES SINCE LAST REPORT
- 23675d6 — Stage 2 costs: price Russia-payable non-RU providers (Timeweb Cloud, FirstVDS) for 1-2 Founder validators
- 2420b38 — L19: enforce IBC channel rate-limit launch gate in Stage 2/3 docs and add transfer refusal test
- 06b7ebc — L20: start Stage 2 on SDK v0.55 and add v0.55.1-rehearsal x/upgrade handler, unit test, and CI live test
- 2c84b9a — Stage 2 safety & monitoring: Telegram alerts, Ping.pub mobile explorer, daily health script, OS hardening, and break tests

8. TOKENOMICS AND GENESIS IN CODE
- Unchanged: 1,500,000,000 ESI EVER minted (6 decimals uesi), persisted in typed esistate collections store across genesis export/import (L3 + L15) and verified to survive both live v0.53 -> v0.55 (L18) and v0.55 -> v0.55.1-rehearsal (L20) x/upgrades.
- Genesis allocations (1.2B genesis + 300M emission reserve): ecosystem-development 300M (3-of-5, 1y cliff + 36m), treasury 240M (3-of-5 Option B -> MsgFundCommunityPool), community 210M (190M 3-of-5 + 10M 2-of-3 bounty + 10M local faucet), investor-reserve 150M (3-of-5, 1y cliff + 36m), founder 120M (1y cliff + 36m), validator-delegation 120M (116.7M 3-of-5 + local vals), liquidity-reserve 60M (3-of-5).
- Profiles: testnet.json vs mainnet.DRAFT.json (21d unbonding, 10k-block window, 5% min signed, 10m jail, 0.01% downtime slash, 5% double-sign slash + tombstone, expedited_threshold 0.667, min_validators_hard_floor 20, target 30).

9. CONFLICTS WITH THIS BRIEF & LOOPHOLES L1-L20 STATUS
- Conflicts: None.
- Complete status of every loophole (L1-L20):
  - L1 (Locked vesting tokens can stake/vote): DONE (25a53bf, hardened de02fdb, verified across L18 & L20 upgrades)
  - L2 (Validator delegation pool concentration & voting): DONE (1dd679e, hardened de02fdb, verified across L18 & L20 upgrades)
  - L3 (Supply cap counted current supply): DONE (2956cef, upgraded by L15 in 149a71c)
  - L4 (Treasury Option B sweep risk): DONE (682cd4f)
  - L5 (Testnet short unbonding/slashing windows): DONE as DRAFT (f27d418, updated 82565a1)
  - L6 (Expedited 1-day proposals): DONE (82565a1, hardened de02fdb, verified across L18 & L20 upgrades)
  - L7 (No emergency brake): DONE (9d14813 — docs/INCIDENT_RESPONSE.md; rehearsal in Stage 2 & Stage 3)
  - L8 (IBC transfers have no limits): DONE (0063ba5 — ibc-go/v11 rate-limiting middleware wired with x/gov authority)
  - L9 (Single test keys for founder & validators): PENDING (Before mainnet — cosmos-kms scripts & sentry setup ready for Stage 2 Day 1)
  - L10 (Emission assumes 2s blocks): MEASURED ON LOCAL TESTNET (2.00s 1-val, 2.29s 3-val; final blocks_per_year calibrated from 60-day Stage 2 & 90-day Stage 3)
  - L11 (Upstream Cosmos SDK/IBC advisories): ONGOING — 1 reviewed unreachable advisory remains (GO-2026-5932 openpgp)
  - L12 (Faucet XFF spoofing, wildcard CORS, per-address limit): DONE (6bd8ef5)
  - L13 (Few validators at launch): PENDING (Before mainnet — floor 20, target 30 encoded in mainnet.DRAFT.json)
  - L14 (Code written by AI): ONGOING (independent review each cycle, green CI, pre-mainnet audit contest + bug bounty)
  - L15 (Minted total lost on genesis export/import): DONE (149a71c, verified across L18 & L20 upgrades)
  - L16 (CI red & scanners unpinned): DONE (14ff319, CI GREEN at run 50462281628)
  - L17 (Top-level-only msg checks & fail-open risk): DONE (de02fdb — 75-msg wrapper CI guard, recursive unwrapping, fail-closed L1/L2/L6 decorators)
  - L18 (Untested upgrades & TMKMS deprecation): DONE (4a9b84a — SDK v0.55.2 / CometBFT v0.40.1 / ibc-go v11.3.0, ML-DSA OFF, cosmos-kms scripts)
  - L19 (IBC channels open without rate limits set): DONE (2420b38 — mandatory governance rate-limit gate in Stage 2/3 launch procedure + TestL19_IBCRateLimitRefusesTransferAboveConfiguredLimit proving transfers above daily uesi limit are refused)
  - L20 (Production v0.55 genesis needs real upgrade rehearsal): DONE (06b7ebc — Stage 2 genesis starts directly on SDK v0.55.2; new "v0.55.1-rehearsal" named x/upgrade handler, unit test, and automated live CI upgrade test passing)

10. KEY FILES
- Chain app, upgrade, ante & IBC: chain/app/{app.go,app_config.go,esi_emission.go,esi_state.go,ante_unwrap.go,ante_vesting.go,ante_validator_pool.go,ante_expedited.go,upgrade_v055.go,upgrade_v0551_rehearsal.go,ibc.go}
- Tests: chain/app/{esi_emission_test.go,esi_state_test.go,ante_unwrap_test.go,ante_vesting_test.go,ante_validator_pool_test.go,ante_expedited_test.go,msg_wrapper_guard_test.go,upgrade_v055_test.go,upgrade_v0551_rehearsal_test.go,ibc_ratelimit_test.go}, scripts/{test-upgrade-v055.sh,test-upgrade-v0551-rehearsal.sh}, apps/faucet/faucet.test.mjs
- Security & CI: .github/workflows/ci.yml, security/govulncheck-allowlist.json, scripts/check-govulncheck.py
- Stage 2 Pack: docs/stage2/{STAGE2_PLAN.md,SERVER_SPECS_AND_COSTS.md,NON_EXPERT_SETUP_GUIDE.md}, node/stage2/{setup-validator.sh,setup-sentry.sh,setup-cosmos-kms.sh,daily-health-report.sh}, node/stage2/monitoring/{docker-compose.yml,prometheus.yml,alerts.yml,alertmanager.yml}, node/stage2/monitoring/explorer/{esichain-testnet.json,README.md}

11. PROBLEMS AND QUESTIONS
- No technical blockers; CI is green across all 4 jobs (including both live x/upgrade tests).
- Waiting on Founder when ready:
  1. Choose Option A (1 Founder validator: 5,837–12,600 RUB/mo) or Option B (2 Founder validators: 10,775–27,360 RUB/mo) from docs/stage2/SERVER_SPECS_AND_COSTS.md, rent the servers on FirstVDS / Timeweb Cloud (outside Russia), and coordinate the 2–3 volunteer validators.
  2. Open brief items before Stage 3/mainnet: final bug bounty pool size (10M ESI placeholder), private bug-reporting channel, staged investor rounds (3%/4%/3%), and real multi-sig key holders.

12. PROPOSED NEXT STEPS
1. Await ESI Sentinel and independent reviewer sign-off on Cycle 7 (commits 23675d6, 2420b38, 06b7ebc, 2c84b9a) and this report.
2. Once the Founder rents 1-2 Stage 2 validators (+ sentries + monitoring host) and volunteer operators are ready, launch the 60-day Stage 2 Private Testnet directly on SDK v0.55.2 + cosmos-kms:
   - Days 1-14: Bring up 4 validators (1-2 Founder + 2-3 volunteers), sentries, hardened OS, Telegram alerts, Ping.pub mobile explorer, outside uptime check, and daily-health-report.sh; run the 3 planned break tests (stop node, fill disk >80%, cut network link) plus Treasury sweep and 5% delegation dry-runs.
   - Days 15-30: Execute the real "v0.55.1-rehearsal" upgrade through a 7-day governance vote across all validators.
   - Days 31-45: Rehearse downtime jailing, double-sign tombstoning (on disposable 5th validator), and the L7 P0 incident halt-and-patch drill.
   - Days 46-60: Continuous stability soak and report measured gas/transfer, state growth, missed blocks, server cost/validator, 24h spam-fill cost, and calibrated blocks_per_year for mainnet.DRAFT.json.
