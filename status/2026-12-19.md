STATUS REPORT - ÊSI CHAIN
Date: 2026-12-19 (UTC+3 / MSK) — Cycle 6 (L17, L18 SDK v0.55.2/CometBFT v0.40.1, L8 IBC rate-limiting, Stage 2 prep & GREEN CI)
Brief version followed (date at top of brief): Dec 18, 2026 (Updated — 33-page brief with L1-L18 & Stage 2 cosmos-kms)

1. REPOSITORY
- GitHub repo link and branch: https://github.com/code-war1/esichain (branches: main, phase2-archive; tag: v0.1.0-testnet)
- Last code commit hash and date: 2f6c8a3e791687211527fce3b7a9124f8725c2cc (2026-12-19, Stage 2 prep: 4-validator plan, cost table, non-expert guides, cosmos-kms scripts, monitoring stack)
- Is ALL code pushed to GitHub? Yes. All Cycle 6 commits (de02fdb, 4a9b84a, 0063ba5, 2f6c8a3) are pushed to origin/main; phase2-archive remains intact at 87aee82.
- This report saved at: status/2026-12-19.md and STATUS.md on main (Cycles 1-5 preserved in git history at f3e661c, ab75b97, a0f7a8b, d2f3967, 6960bce).
- Is the repo public, so the independent reviewer can read it? Yes.

2. VERSIONS
- Cosmos SDK: v0.55.2
- CometBFT: v0.40.1
- IBC (ibc-go/v11): v11.3.0 (includes ibc-go/v11/modules/apps/rate-limiting)
- Go: 1.26.12 directive in go.mod; CI runner on stable go1.27.5
- Pinned CI security scanners (L16): gosec v2.30.0, govulncheck v1.11.0 (0 @latest references)
- Post-quantum ML-DSA keys: explicitly switched OFF while IBC is used (verified by unit test)

3. WHAT EXISTS
- Core Cosmos SDK v0.55.2 modules: x/auth (EnableUnorderedTransactions: false), x/vesting (4 PeriodicVestingAccounts incl. 3-of-5 Treasury Option B), x/bank, x/staking, x/slashing, x/distribution, x/gov (7d voting; mainnet.DRAFT expedited_threshold 0.667), x/upgrade (real v0.55 upgrade handler deleting x/params store), x/mint + ESICappedMintFn + typed esistate collections store (L3 + L15).
- Removed modules: x/params (removed in v0.55 upgrade handler), nft, group, authz, feegrant, circuit, epochs, ica — confirmed 0 references.
- IBC v11.3.0 + Rate-Limiting Middleware (L8): ibc, ibc-transfer, 07-tendermint, 06-solomachine wrapped with ibc-go/v11/modules/apps/rate-limiting with x/gov as sole authority (no admin keys); inflow/outflow cap & genesis persistence tests passing.
- AnteDecorators & L17 Guards (chain/app/):
  - Registered message wrapper CI guard (chain/app/msg_wrapper_guard_test.go): audits all 75 registered sdk.Msg types and fails CI if any new wrapper message type is added (gov proposals excepted, covered by L6).
  - VestingPoolRestrictionDecorator (L1), ValidatorPoolNoVoteDecorator (L2), ExpeditedGovRestrictionDecorator (L6): all recursively unwrap nested messages (ante_unwrap.go) AND fail closed (reject) if ESIStateKeeper or required settings are missing; 100% branch tests.
- Stage 2 Preparation Pack (NO servers provisioned):
  - Docs: docs/stage2/STAGE2_PLAN.md (4 validators across >= 3 providers, 60-day gate, Days 15-30 real v0.55 upgrade + cosmos-kms cutover), docs/stage2/SERVER_SPECS_AND_COSTS.md (dedicated-CPU specs & provider cost table), docs/stage2/NON_EXPERT_SETUP_GUIDE.md (step-by-step copy-paste setup).
  - Scripts & Monitoring: node/stage2/setup-validator.sh, node/stage2/setup-sentry.sh, node/stage2/setup-cosmos-kms.sh (replacing deprecated TMKMS), node/stage2/monitoring/{docker-compose.yml,prometheus.yml,alerts.yml}.
- Operational scripts & docs: node/testnet/{init.sh,verify-genesis.py,treasury-sweep.sh,validator-delegate.sh,seed-stake.sh}, docs/{TOKEN_ALLOCATION.md,TREASURY_SWEEP_PROCEDURE.md,INCIDENT_RESPONSE.md}, node/profiles/{testnet.json,mainnet.DRAFT.json}, apps/faucet/{faucet.mjs,faucet.test.mjs}.
- Phase 2 (apps/qr-payments/, mobile/): archived intact on branch phase2-archive (87aee82).

4. WHAT RUNS
- Latest GitHub Actions Run on main (ALL 4 JOBS GREEN):
  - URL: https://github.com/code-war1/esichain/actions/runs/50459715900
  - Commit: 2f6c8a3e791687211527fce3b7a9124f8725c2cc
  - Overall result: PASS (completed / success)
  - Per-job breakdown:
    - Build, test, and security checks: PASS (go mod verify, go build, go vet, go test -race -coverprofile, L17 75-msg wrapper guard, L8 rate-limit tests, pinned gosec v2.30.0 = 0 issues, pinned govulncheck v1.11.0 = 0 unallowlisted advisories, arm64 cross-compile)
    - Automated v0.53 -> v0.55 live x/upgrade test (L18): PASS (starts live chain on v0.53, runs txs & burn, passes MsgSoftwareUpgrade for "v0.55", swaps to v0.55 binary, deletes x/params store, confirms balances, vesting locks, total_ever_minted, and L1/L2/L6 rules all survive)
    - Check shell scripts: PASS (bash -n on all node/testnet/*.sh, node/stage2/*.sh, scripts/*.sh; py_compile on verify-genesis.py & scripts/check-govulncheck.py)
    - Check the Node apps: PASS (node --check + 6/6 faucet unit tests)
  - L8 commit run also GREEN: https://github.com/code-war1/esichain/actions/runs/50459390432

5. PHASE 2 CODE FOUND
- None on main. apps/qr-payments/ and mobile/ remain archived on branch phase2-archive (87aee82).

6. SECURITY
- Any real keys, mnemonics or passwords anywhere? None (test keys only; Stage 2 scripts generate templates with no embedded secrets; zero servers provisioned).
- Pinned CI scanners & allowlist (L16 + L18 improvement):
  - gosec v2.30.0: PASS (0 issues).
  - govulncheck v1.11.0 + security/govulncheck-allowlist.json: upgrading to Cosmos SDK v0.55.2 + ibc-go v11.3.0 eliminated 4 of the 5 previous upstream transitive advisories (all go-ethereum & go-getter advisories gone). Only 1 reviewed unreachable upstream advisory remains (GO-2026-5932 in golang.org/x/crypto/openpgp); CI fails immediately on any new advisory.
- Security changes since last report: L17 (75-msg wrapper CI guard, recursive unwrapping, fail-closed L1/L2/L6 decorators), L18 (SDK v0.55.2 / CometBFT v0.40.1 / ibc-go v11.3.0 upgrade handler deleting x/params + automated CI live upgrade test + ML-DSA OFF), L8 (IBC rate-limiting middleware with x/gov authority), cosmos-kms migration replacing deprecated TMKMS.

7. CHANGES SINCE LAST REPORT
- de02fdb899bd3f8fe5a3b8236b32a0e6b329d257 — L17: add registered msg wrapper CI guard, recursive unwrapping, and fail-closed L1/L2/L6 decorators
- 4a9b84a1251b1a0e0be082d59bc30252f62785a7 — L18: upgrade to Cosmos SDK v0.55.2 / CometBFT v0.40.1 / ibc-go v11.3.0 with x/upgrade handler and CI upgrade test
- 0063ba5fd1ea0b824ab5c74b293ce2a64232e175 — L8: wire ibc-go/v11 rate-limiting middleware around ICS-20 transfer with x/gov authority and tests
- 2f6c8a3e791687211527fce3b7a9124f8725c2cc — Stage 2 prep: add 4-validator multi-provider plan, cost table, non-expert guides, cosmos-kms scripts, and monitoring stack

8. TOKENOMICS AND GENESIS IN CODE
- Unchanged from Cycle 5: 1,500,000,000 ESI EVER minted (6 decimals uesi), persisted in typed esistate collections store across genesis export/import (L3 + L15) AND verified to survive live v0.53 -> v0.55 x/upgrade (L18).
- Genesis allocations (1.2B genesis + 300M emission reserve): ecosystem-development 300M (3-of-5, 1y cliff + 36m), treasury 240M (3-of-5 Option B -> MsgFundCommunityPool), community 210M (190M 3-of-5 + 10M 2-of-3 bounty + 10M local faucet), investor-reserve 150M (3-of-5, 1y cliff + 36m), founder 120M (1y cliff + 36m), validator-delegation 120M (116.7M 3-of-5 + local vals), liquidity-reserve 60M (3-of-5).
- Profiles: testnet.json vs mainnet.DRAFT.json (21d unbonding, 10k-block window, 5% min signed, 10m jail, 0.01% downtime slash, 5% double-sign slash + tombstone, expedited_threshold 0.667, min_validators_hard_floor 20, target 30).

9. CONFLICTS WITH THIS BRIEF & LOOPHOLES L1-L18 STATUS
- Conflicts: None.
- Complete status of every loophole (L1-L18):
  - L1 (Locked vesting tokens can stake/vote): DONE (25a53bf, hardened fail-closed & recursive in de02fdb, verified across v0.55 upgrade in 4a9b84a)
  - L2 (Validator delegation pool concentration & voting): DONE (1dd679e, hardened fail-closed & recursive in de02fdb, verified across v0.55 upgrade in 4a9b84a)
  - L3 (Supply cap counted current supply): DONE (2956cef, upgraded by L15 in 149a71c)
  - L4 (Treasury Option B sweep risk): DONE (682cd4f)
  - L5 (Testnet short unbonding/slashing windows): DONE as DRAFT (f27d418, updated 82565a1)
  - L6 (Expedited 1-day proposals): DONE (82565a1, hardened fail-closed & recursive in de02fdb, verified across v0.55 upgrade in 4a9b84a)
  - L7 (No emergency brake): DONE (9d14813 — docs/INCIDENT_RESPONSE.md; rehearsal in Stage 2 & Stage 3)
  - L8 (IBC transfers have no limits): DONE (0063ba5 — ibc-go/v11/modules/apps/rate-limiting wired around ICS-20 transfer with x/gov authority + tests)
  - L9 (Single test keys for founder & validators): PENDING (Before mainnet — cosmos-kms scripts & sentry setup ready in node/stage2/)
  - L10 (Emission assumes 2s blocks): MEASURED ON LOCAL TESTNET (2.00s 1-val, 2.29s 3-val; final blocks_per_year calibrated from 60-day Stage 2 & 90-day Stage 3)
  - L11 (Upstream Cosmos SDK/IBC advisories): ONGOING — reduced from 5 down to 1 (GO-2026-5932 openpgp) after SDK v0.55.2 / ibc-go v11.3.0 upgrade
  - L12 (Faucet XFF spoofing, wildcard CORS, per-address limit): DONE (6bd8ef5)
  - L13 (Few validators at launch): PENDING (Before mainnet — floor 20, target 30 encoded in mainnet.DRAFT.json)
  - L14 (Code written by AI): ONGOING (independent review each cycle, green CI, pre-mainnet audit contest + bug bounty)
  - L15 (Minted total lost on genesis export/import): DONE (149a71c, verified across v0.55 upgrade in 4a9b84a)
  - L16 (CI red & scanners unpinned): DONE (14ff319, CI GREEN at run 50459715900)
  - L17 (Top-level-only msg checks & fail-open risk): DONE (de02fdb — 75-msg wrapper CI guard, recursive unwrapping, fail-closed L1/L2/L6 decorators, 100% branch tests)
  - L18 (Untested upgrades & TMKMS deprecation): DONE (4a9b84a — real v0.55 x/upgrade handler deleting x/params, ML-DSA OFF, automated live v0.53 -> v0.55 upgrade test passing in CI; cosmos-kms scripts ready in 2f6c8a3)

10. KEY FILES
- Chain app, upgrade, ante & IBC: chain/app/{app.go,app_config.go,esi_emission.go,esi_state.go,ante_unwrap.go,ante_vesting.go,ante_validator_pool.go,ante_expedited.go,upgrade_v055.go,ibc.go}
- Tests: chain/app/{esi_emission_test.go,esi_state_test.go,ante_unwrap_test.go,ante_vesting_test.go,ante_validator_pool_test.go,ante_expedited_test.go,msg_wrapper_guard_test.go,upgrade_v055_test.go,ibc_ratelimit_test.go}, scripts/test-upgrade-v055.sh, apps/faucet/faucet.test.mjs
- Security & CI: .github/workflows/ci.yml, security/govulncheck-allowlist.json, scripts/check-govulncheck.py
- Stage 2 Prep: docs/stage2/{STAGE2_PLAN.md,SERVER_SPECS_AND_COSTS.md,NON_EXPERT_SETUP_GUIDE.md}, node/stage2/{setup-validator.sh,setup-sentry.sh,setup-cosmos-kms.sh}, node/stage2/monitoring/{docker-compose.yml,prometheus.yml,alerts.yml}

11. PROBLEMS AND QUESTIONS
- No technical blockers; CI is green across all 4 jobs.
- Waiting on Founder when ready:
  1. Rent the Stage 2 servers per docs/stage2/SERVER_SPECS_AND_COSTS.md (4 dedicated-CPU validators across >= 3 providers + sentries + monitoring) and let us know when they are ready.
  2. Open brief items before Stage 3/mainnet: final bug bounty pool size (10M ESI placeholder), private bug-reporting channel, staged investor rounds (3%/4%/3%), and real multi-sig key holders.

12. PROPOSED NEXT STEPS
1. Await independent reviewer check of Cycle 6 (L17, L18, L8, and Stage 2 prep) against commit 2f6c8a3 and this report.
2. Once the Founder rents the Stage 2 servers and gives the go-ahead, launch the 60-day Stage 2 Private Testnet using docs/stage2/NON_EXPERT_SETUP_GUIDE.md and node/stage2/ scripts:
   - Days 1-14: Launch 4 validators across >= 3 providers with sentries & Prometheus/Grafana monitoring; run Treasury sweep & 5% delegation dry-runs.
   - Days 15-30: Execute the real v0.53 -> v0.55 x/upgrade governance proposal and cut every validator over to cosmos-kms.
   - Days 31-45: Rehearse downtime jailing, double-sign tombstoning (on disposable 5th validator), and the L7 P0 incident halt-and-patch drill.
   - Days 46-60: Continuous stability soak and report gas/transfer, state growth, missed blocks, server cost/validator, 24h spam-fill cost, and calibrated blocks_per_year for mainnet.DRAFT.json.
