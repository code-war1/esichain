STATUS REPORT - ÊSI CHAIN
Date: 2026-12-19 (UTC+3 / MSK) — Cycle 8 (Stage 2 Blockers Combined PR #2-#17, Items 1-16 & L1-L37)
Brief version followed (date at top of brief): Dec 18, 2026 (updated 19 Dec 2026 — Items 1-16 & Combined PR)

1. REPOSITORY
- GitHub repo link and branches: https://github.com/code-war1/esichain (branches: main, stage2-blockers-combined, phase2-archive; tag: v0.1.0-testnet)
- Current main commit hash and date: 2c84b9a696ad2768bfc27816af2987a255f48eb8 (2026-12-19, Cycle 7 Stage 2 safety & monitoring)
- Combined PR: https://github.com/code-war1/esichain/pull/18 (branch stage2-blockers-combined from origin/main 2c84b9a; merges PRs #2-#17 in order with conflict resolutions, strict IBC allowed_clients=["07-tendermint"] in genesis + v0.55.1-rehearsal upgrade handler, and test/simulation alignment; code commit 168863a1053f8ee3a3009b0a05dc2065299094b1 verified 4/4 CI green at https://github.com/code-war1/esichain/actions/runs/50498629639)
- Is ALL code pushed to GitHub? Yes. stage2-blockers-combined is pushed to origin and opened as a single combined PR against main (unmerged; awaiting Founder merge after 4/4 green CI). PR #1 is closed as superseded; PRs #2-#17 remain open so GitHub marks them merged automatically when the combined PR merges. phase2-archive remains intact at 87aee82.
- This report saved at: status/2026-12-19.md and STATUS.md on stage2-blockers-combined (will land on main when the combined PR is merged).
- Is the repo public, so the independent reviewer can read it? Yes.

2. VERSIONS
- Cosmos SDK: v0.55.2 (Stage 2 genesis and mainnet both launch directly on v0.55)
- CometBFT: v0.40.1
- IBC (ibc-go/v11): v11.3.0 (includes ibc-go/v11/modules/apps/rate-limiting/v2 wired on both IBC v1 and IBC v2 transfer stacks)
- Go: go 1.26.12 directive in go.mod; local verification on go1.27.3; CI runner on stable Go
- Transitive security bump: github.com/go-jose/go-jose/v4 v4.1.6 (clears GO-2026-6810, GO-2026-6811, GO-2026-6812, GO-2026-6813)
- Pinned CI security scanners (L16): gosec v2.30.0, govulncheck v1.11.0 (0 @latest references)
- Pinned CI GitHub Actions & Stage 2 Docker images (L26): all GitHub Actions pinned to 40-char commit SHAs; all Stage 2 Docker images pinned to @sha256 digests
- Post-quantum ML-DSA keys: explicitly switched OFF while IBC is used (verified by unit test)

3. WHAT EXISTS
Core modules & chain features:
- Core Cosmos SDK v0.55.2 modules: x/auth (EnableUnorderedTransactions: false), x/vesting (4 PeriodicVestingAccounts incl. 3-of-5 Treasury Option B), x/bank, x/staking (BondDenom locked to uesi), x/slashing, x/distribution, x/gov (7d voting; mainnet.DRAFT expedited_threshold 0.667), x/upgrade (v0.55 + v0.55.1-rehearsal named handlers), x/mint + ESICappedMintFn (MintDenom locked to uesi) + typed esistate collections store.
- Removed modules: x/params, nft, group, authz, feegrant, circuit, epochs, ica — confirmed 0 references.
- Custom AnteDecorators (chain/app/app.go, fail-closed, nil base AnteHandler panics at startup):
  1. VestingPoolRestrictionDecorator (L1 + L29 Bech32 byte comparison + MsgSubmitProposal)
  2. ExpeditedGovRestrictionDecorator (L6)
  3. ValidatorPoolNoVoteDecorator (L2 + L29 Bech32 byte comparison)
  4. DenomInvariantDecorator (L36 uesi-only MintDenom/BondDenom)
  5. TreasuryOptionBDecorator (L37 on-chain Treasury Option B — only MsgFundCommunityPool allowed)
- IBC v11.3.0 + Rate-Limiting Middleware (L8 & L19): both IBC v1 transferStack and IBC v2 transferStackV2 wrapped with rate-limiting middleware; genesis & live checks enforce allowed_clients == ["07-tendermint"] only.
- Stage 2 preparation pack (NO servers rented yet): TOML-safe configure-node.py / verify-node-config.py / set-mempool-limits.py (L21 & Item 15), 4-validator Option A remote genesis ceremony (L22 & L31), Telegram bot_token_file alerts (L23), release SHA-256 verification (L24), @sha256 pinned Docker monitoring stack (L26), dedicated CPU plan audit & 1 Founder validator 25% cap (Rule P4), real cosmos/kms v0.1.0 setup & cutover guide (L30), Cosmovisor DAEMON_ALLOW_DOWNLOAD_BINARIES=false & hardware key guidance (L9 & L11).

Complete L1-L37 Status Table:
- L1 (1-year cliff vesting restriction on staking/gov): DONE on main + hardened in combined PR (#10 L29 Bech32 byte comparison & MsgSubmitProposal; #12 live JSON error-code verification).
- L2 (Validator-delegation pool no-vote restriction): DONE on main + hardened in combined PR (#10 L29 Bech32 byte comparison & live uppercase vote refusal; #12 live verification).
- L3 (1.5B ESI hard supply cap in x/mint): DONE on main + hardened in combined PR (#5 L25 fail-closed monotonic total_ever_minted; #14 L36 uesi-only MintDenom).
- L4 (Treasury Option B 3-of-5 multisig sweep to community pool): DONE on main + upgraded to on-chain AnteDecorator enforcement in combined PR (#15 L37).
- L5 (Split testnet vs mainnet.DRAFT parameter profiles): DONE as DRAFT on main + consensus block limits (4MB / 60M gas) added in combined PR (#16 Item 15). Final mainnet values remain DRAFT until Stage 2 measurement.
- L6 (Expedited gov proposals restricted to MsgSoftwareUpgrade / MsgCancelUpgrade): DONE on main + live JSON error-code verification in combined PR (#12).
- L7 (Incident response & P0 halt-and-patch runbook): DONE on main (docs/INCIDENT_RESPONSE.md; note 5-validator wording deferred to pre-mainnet per brief).
- L8 (IBC rate-limiting middleware & allowed_clients): REOPENED & FIXED in combined PR (#4 wraps IBC v2 transferStackV2 with rate-limiting/v2 + enforcement test; combined PR strictly enforces allowed_clients == ["07-tendermint"] in genesis, verify-genesis.py, and live rehearsal test, dropping PR #12's temporary ["*"] fallback).
- L9 (Hardware keys for founder & validators): DOCUMENTED / PROCEDURAL — reinforced in combined PR (#17 Stage 2 guides require real founder & validator keys stay on hardware and forbid untrusted keys import); physical execution occurs at Stage 2/mainnet.
- L10 (x/auth EnableUnorderedTransactions=false & removed modules): DONE on main.
- L11 (Vulnerability scanning & go-jose/openpgp advisories): REOPENED & FIXED in combined PR (#17 bumps github.com/go-jose/go-jose/v4 to v4.1.6 clearing GO-2026-6810..6813, adds daily-govulncheck.yml schedule, corrects GO-2026-5932 allowlist reachability to esichaind keys export/import, enforces re_review_date 2027-01-18 & expires_at 2027-03-19, links cosmos/cosmos-sdk#26826, #26580 & golang/go#81227).
- L12 (Faucet CORS allowlist & rate limiting): DONE on main (apps/faucet/faucet.mjs + faucet.test.mjs).
- L13 (Post-quantum ML-DSA keys switched OFF while IBC is active): DONE on main (verified by unit test).
- L14 (75-msg wrapper CI guard & recursive ante unwrapping): DONE on main (chain/app/ante_unwrap.go, msg_wrapper_guard_test.go).
- L15 (Typed esistate KVStore persistence of total_ever_minted across burn/export/import): DONE on main + hardened in combined PR (#5 L25 fail-closed monotonic counter; #13 L32 genesis validation).
- L16 (Pinned security scanners, govulncheck allowlist & live test rigor): DONE on main + hardened in combined PR (#8 & #17 allowlist date enforcement; #12 exact JSON error codes for L1/L2/L6, L8 state checks, shellcheck CI).
- L17 (Fail-closed AnteDecorators with 100% branch tests): DONE on main + extended in combined PR (#5 nil base AnteHandler panic; #10 L29; #14 L36; #15 L37).
- L18 (Automated live v0.53 -> v0.55 x/upgrade CI test): DONE on main + shellcheck/rigor updates in combined PR (#2, #12).
- L19 (IBC rate-limit quota refusal test & Stage 2/3 launch gate): DONE on main + extended to IBC v2 in combined PR (#4).
- L20 (Named "v0.55.1-rehearsal" upgrade handler & live CI test): DONE on main + hardened in combined PR (#5 fail-closed missing counter check; #10 L29 live uppercase attack refusal; #12 exact JSON error codes; #15 L37 live Treasury Option B refusal; strict ["07-tendermint"] check).
- L21 (Stage 2 validator/sentry TOML config parser & strict post-edit CI verification): IN COMBINED PR (#2 configure-node.py, verify-node-config.py, check-embedded-python.py, test-stage2-setup-config.sh; combined cleanly with #16 set-mempool-limits.py).
- L22 (4-validator Stage 2 genesis workflow preserving exact 1.2B tokenomics): IN COMBINED PR (#3 node/stage2/allocation-stage2.json, genesis-ceremony.sh, init-stage2-genesis.sh, docs/stage2/GENESIS_CEREMONY.md, CI step).
- L23 (Telegram Alertmanager bot_token_file outside repo & E2E test): IN COMBINED PR (#6 alertmanager.yml, alerts.yml, docker-compose.yml, install-node-exporter.sh, test-telegram-alert.sh).
- L24 (Stage 2 binary commit & SHA-256 checksums + pre-start verification + Cosmovisor DAEMON_ALLOW_DOWNLOAD_BINARIES=false): IN COMBINED PR (#7 build-stage2-release.sh, verify-binary-checksum.sh, STAGE2_RELEASES.md, SHA256SUMS.txt; #17 Cosmovisor no-auto-download requirement).
- L25 (Fail closed when esistate total_ever_minted is missing; InitGenesis-only monotonic counter; fatal nil base AnteHandler; 1.1B burn halt test): IN COMBINED PR (#5).
- L26 (Pin all Stage 2 Docker images to @sha256 digests, CI GitHub Actions to 40-char SHAs, Grafana secret file, time-bounded govulncheck allowlist): IN COMBINED PR (#8; combined with #17).
- L27 (Dedicated vs. shared CPU validator specs & 1 Founder validator 25% decentralization — Rule P4): IN COMBINED PR (#9 docs/stage2/SERVER_SPECS_AND_COSTS.md & docs/stage2/STAGE2_PLAN.md).
- L28 (Independent reviewer audit / Stage 2 HOLD gate): ACTIVE HOLD — Stage 2 remains under ESI Sentinel HOLD/NO-GO until this combined PR is merged to main and re-audited by the independent reviewer / ESI Sentinel.
- L29 (Bech32 byte-level address comparison in L1/L2 ante guards, MsgSubmitProposal proposer blocking, strict 4-pool PeriodicVestingAccount genesis validation, live uppercase delegate/vote refusal): IN COMBINED PR (#10).
- L30 (Real cosmos/kms v0.1.0 setup with kms.yaml for CometBFT v0.40, separate host & cutover guide + E2E script): IN COMBINED PR (#11).
- L31 (Remote 4-validator Option A genesis ceremony with zero shared private keys): IN COMBINED PR (#3 genesis-ceremony.sh & GENESIS_CEREMONY.md).
- L32 (Strict esistate genesis validation — refuse startup on missing cliff, restricted vesting pools, validator delegation pool, or treasury address): IN COMBINED PR (#13; combined with #10 L29 & #15 L37).
- L33 (Consensus block limits 4MB / 60M gas & Stage 2 mempool max_txs_bytes 64MB — Item 15): IN COMBINED PR (#16 testnet.json, mainnet.DRAFT.json, set-mempool-limits.py, setup-validator.sh, setup-sentry.sh, verify-genesis.py).
- L34 (Pre-Stage-3 / Pre-mainnet items — external audit, 20-validator 5% on-chain cap activation, final bug bounty size, staged investor rounds, real multisig key holders, mainnet.DRAFT calibration): DEFERRED to Stage 3 / pre-mainnet per RECORD FOR LATER.
- L35 (ESI-aware simulation genesis & 50-block CI TestFullAppSimulation): IN COMBINED PR (#13; aligned in combined PR with L29 PeriodicVestingAccounts, L36 uesi denoms, and L37 TreasuryAddress).
- L36 (Lock x/mint MintDenom and x/staking BondDenom to uesi across emission, ante & genesis): IN COMBINED PR (#14).
- L37 (On-chain Treasury Option B AnteDecorator & live rehearsal refusal test): IN COMBINED PR (#15).

4. WHAT RUNS
Verified locally and on GitHub Actions CI for PR #18 (code commit 168863a, CI run https://github.com/code-war1/esichain/actions/runs/50498629639):
- Build: go build -mod=readonly -o build/esichaind ./chain/cmd/esichaind -> PASS.
- Unit & security tests: go test -mod=readonly -count=1 ./... (L1, L2, L3, L6, L8 IBC v1+v2 rate-limit, L13 ML-DSA off, L14 75-msg wrapper guard, L15/L25 monotonic total_ever_minted & 1.1B burn halt, L17, L19, L20, L29 Bech32 byte comparison & MsgSubmitProposal, L32 genesis validation, L36 uesi denom lock, L37 Treasury Option B) -> PASS (0.415s).
- Simulation (L35): go test -mod=readonly -count=1 -run TestFullAppSimulation -v ./chain/app -Enabled=true -NumBlocks=50 -BlockSize=25 -Commit=true -Seed=42 -Period=5 -> PASS (50 blocks, 1,475 ops, 1.40s).
- Stage 2 genesis & tokenomics (L22 + L8 + L33 + L37): ./node/stage2/init-stage2-genesis.sh -> PASS (1,200,000,000 ESI exact, 4 gentxs, 4 PeriodicVestingAccounts, 7 multisigs, consensus 4MB/60M gas, ibc allowed_clients == ["07-tendermint"]).
- Stage 2 config & tamper checks (L21 + Item 15): ./scripts/test-stage2-setup-config.sh -> PASS (validator & sentry TOML config, [mempool] max_txs_bytes = 67108864, 5 negative tamper tests rejected).
- Shell & Python syntax: bash -n on all .sh files, py_compile on all standalone Python scripts, scripts/check-embedded-python.py (22 embedded heredocs across 24 shell scripts), and scripts/check-govulncheck.py allowlist date validation -> PASS.
- GitHub Actions CI (4 required checks, job names unchanged):
  1. Build, test, and security checks (includes go test -race, 50-block simulation, gosec, govulncheck, L21 config test, L22 4-validator genesis test, arm64 cross-compile)
  2. Check shell scripts (bash -n, shellcheck -S error, py_compile, check-embedded-python.py)
  3. Check the Node apps (apps/faucet unit tests)
  4. Automated live x/upgrade tests (L18 & L20 — including live L1/L2/L6/L8/L29/L37 attack refusal and strict ["07-tendermint"] check)
  Result on PR #18 (commit 168863a, run 50498629639): ALL 4 REQUIRED CHECKS PASSED GREEN (Build, test, and security checks: 3m35s; Check shell scripts: 7s; Check the Node apps: 8s; Automated live x/upgrade tests L18 & L20: 4m41s).

5. PHASE 2 CODE FOUND
- None on main or stage2-blockers-combined. All Phase 2 code remains archived solely on branch phase2-archive (commit 87aee82).

6. SECURITY
- Secrets / keys scan: Verified 0 real private keys, mnemonics, .pem/.key files, or .env secrets tracked in git. All testnet keys are test-only; Stage 2 uses remote ceremony (L22/L31), cosmos-kms (L30), and hardware keys (L9).
- go-jose v4.1.6 bump (L11): Eliminates GO-2026-6810, GO-2026-6811, GO-2026-6812, GO-2026-6813 (verified not called by ESI code; previously reachable only via x/upgrade/plan -> go-getter -> cloud.google.com/go/storage -> gRPC xDS/SPIFFE).
- govulncheck & GO-2026-5932 allowlist: 0 unexpected callable advisories. Single time-bounded allowlist entry for GO-2026-5932 (golang.org/x/crypto/openpgp) accurately states it IS reachable via esichaind keyring armor encode/decode (esichaind keys export / keys import), NOT consensus/signing; reviewed_date 2026-12-19, re_review_date 2027-01-18, expires_at 2027-03-19 (enforced by scripts/check-govulncheck.py). Upstream tracking: cosmos/cosmos-sdk#26826 (closed unmerged), cosmos/cosmos-sdk#26580 (merged SDK allowlist), golang/go#81227 (no open cosmos-sdk removal issue exists). Daily scheduled scan added in .github/workflows/daily-govulncheck.yml.
- Operational mitigations documented in Stage 2 guides: Cosmovisor must run with DAEMON_ALLOW_DOWNLOAD_BINARIES=false (operators verify and install upgrade binaries by commit + SHA-256 per L24); operators must never run esichaind keys import on any file they did not create themselves; real founder and validator keys stay on hardware (L9).
- gosec static analysis runs on ./chain/... in CI with pinned v2.30.0.

7. CHANGES SINCE LAST REPORT
- Created single combined branch stage2-blockers-combined from origin/main (2c84b9a) and merged all 16 Stage 2 blocker PRs (#2 through #17) in order using --no-ff:
  - PR #2 (L21): TOML config parser/verifier & embedded Python CI checks
  - PR #3 (L22/L31): 4-validator remote genesis ceremony (Option A) & CI genesis verification
  - PR #4 (L8): IBC v2 transferStackV2 rate-limiting middleware & enforcement test
  - PR #5 (L25): Fail-closed InitGenesis-only monotonic total_ever_minted, fatal nil base AnteHandler, 1.1B burn halt test
  - PR #6 (L23): Telegram Alertmanager bot_token_file outside repo & E2E alert test
  - PR #7 (L24): Stage 2 binary commit & SHA-256 checksums + pre-start verification
  - PR #8 (L26): @sha256 Docker image digests, 40-char Action SHAs, Grafana secret file, allowlist expiry
  - PR #9 (Rule P4 / L27): Dedicated vs. shared CPU plan audit & 1 Founder validator (25%)
  - PR #10 (L29): Bech32 byte-level comparison in L1/L2 ante guards, MsgSubmitProposal proposer check, 4-pool PeriodicVestingAccount genesis check, live uppercase attack refusal
  - PR #11 (L30): Real cosmos/kms v0.1.0 setup (kms.yaml, CometBFT v0.40), separate host & cutover guide
  - PR #12 (L16): Live upgrade test rigor (exact JSON error codes for L1/L2/L6, L8 state checks, shellcheck CI)
  - PR #13 (L32/L35): ESI-aware simulation genesis, 50-block CI simulation, strict esistate genesis validation
  - PR #14 (L36): Lock x/mint MintDenom and x/staking BondDenom to uesi
  - PR #15 (L37): On-chain Treasury Option B AnteDecorator & live rehearsal refusal test
  - PR #16 (Item 15 / L33): Consensus block limits (4MB / 60M gas) & Stage 2 mempool max_txs_bytes (64MB)
  - PR #17 (L11): Bump go-jose/v4 to v4.1.6, daily govulncheck schedule, accurate GO-2026-5932 reachability/dates/upstream refs, Cosmovisor & hardware key guide updates
- Resolved all merge conflicts carefully preserving every fix from both sides (.github/workflows/ci.yml, chain/app/app.go, chain/app/esi_state.go, chain/app/esi_state_test.go, chain/app/ante_vesting_test.go, chain/app/ante_expedited_test.go, node/stage2/setup-sentry.sh, node/stage2/setup-validator.sh, scripts/check-govulncheck.py, security/govulncheck-allowlist.json).
- Enforced IBC allowed_clients == ["07-tendermint"] strictly across genesis, verify-genesis.py, and scripts/test-upgrade-v0551-rehearsal.sh (dropped PR #12's temporary ["*"] fallback).
- Aligned unit tests and TestFullAppSimulation genesis builder in chain/app/sim_test.go with combined L29+L32+L36+L37 invariants.
- Closed PR #1 as superseded; kept PRs #2-#17 open so they auto-mark merged upon merging the combined PR.

8. TOKENOMICS AND GENESIS IN CODE
- Hard supply cap: 1,500,000,000 ESI (1,500,000,000,000,000 uesi) EVER minted, enforced by ESICappedMintFn + monotonic InitGenesis-only esistate.total_ever_minted (burning never re-opens minting; L3, L15, L25). MintDenom & BondDenom permanently locked to uesi (L36).
- Genesis supply: 1,200,000,000 ESI (80%) minted at genesis with 0 unassigned tokens; 300,000,000 ESI (20%) reserved for x/mint staking emissions.
- Vesting: 4 PeriodicVestingAccounts (12-month cliff + 36-month monthly release), verified at InitGenesis (L29) and blocked from staking/gov/proposals before cliff (L1/L29).
- Multisigs: 7 multisig pools (six 3-of-5 incl. 240M ESI Treasury Option B; one 2-of-3 bounty sub-wallet). Treasury Option B enforced on-chain via TreasuryOptionBDecorator (only MsgFundCommunityPool allowed; L37).
- Governance & consensus parameters: 7-day voting period; expedited proposals restricted to MsgSoftwareUpgrade / MsgCancelUpgrade (L6); consensus block.max_bytes = 4,194,304 (4MB), block.max_gas = 60,000,000 (60M); Stage 2 CometBFT [mempool] max_txs_bytes = 67,108,864 (64MB; Item 15).
- Stage 2 validator ceremony: 4 validators (1 Founder validator <= 25% + 3 independent volunteers) via Option A remote ceremony with zero shared private keys (L22/L31/Rule P4).

9. CONFLICTS WITH THIS BRIEF
- Specification v1.1 and earlier E0 hold are superseded by the Dec 18, 2026 Master Brief and Dec 19, 2026 Cycles 7-8 updates.
- docs/INCIDENT_RESPONSE.md still references 5 validators in places — explicitly deferred to pre-mainnet per brief.
- No Stage 2 servers have been rented or provisioned; mainnet.DRAFT.json remains marked DRAFT until Stage 2 empirical measurement.

10. KEY FILES
- Chain & security enforcement: chain/app/{app.go,esi_state.go,esi_emission.go,ante_unwrap.go,ante_vesting.go,ante_validator_pool.go,ante_expedited.go,ante_denom.go,ante_treasury.go,ibc.go,upgrade_v055.go,upgrade_v0551_rehearsal.go,sim_test.go}
- Stage 2 setup, ceremony & KMS: node/stage2/{configure-node.py,verify-node-config.py,set-mempool-limits.py,setup-validator.sh,setup-sentry.sh,setup-cosmos-kms.sh,genesis-ceremony.sh,init-stage2-genesis.sh,allocation-stage2.json,verify-binary-checksum.sh,install-node-exporter.sh}
- Stage 2 monitoring & docs: node/stage2/monitoring/{docker-compose.yml,alertmanager.yml,alerts.yml,test-telegram-alert.sh,explorer/Dockerfile}, docs/stage2/{STAGE2_PLAN.md,NON_EXPERT_SETUP_GUIDE.md,SERVER_SPECS_AND_COSTS.md,GENESIS_CEREMONY.md,COSMOS_KMS_CUTOVER.md,STAGE2_RELEASES.md,SHA256SUMS.txt}
- Genesis, profiles & CI/security scripts: node/testnet/{init.sh,verify-genesis.py}, node/profiles/{testnet.json,mainnet.DRAFT.json}, scripts/{check-govulncheck.py,check-embedded-python.py,test-stage2-setup-config.sh,test-upgrade-v055.sh,test-upgrade-v0551-rehearsal.sh,test-cosmos-kms-e2e.sh,build-stage2-release.sh}, security/govulncheck-allowlist.json, .github/workflows/{ci.yml,daily-govulncheck.yml}
- Status reports: STATUS.md, status/2026-12-19.md

11. PROBLEMS AND QUESTIONS
- Stage 2 remains under ESI Sentinel HOLD / NO-GO until the combined PR is merged to main and re-audited by the independent reviewer / ESI Sentinel. Do NOT rent Stage 2 servers yet.
- Deferred pre-Stage-3 / pre-mainnet items (RECORD FOR LATER): external third-party security audit, activating on_chain_five_pct_cap_enabled once >= 20 validators are active, finalizing bug bounty pool size (10M ESI placeholder) & private reporting channel, staged investor rounds (3%/4%/3%), naming real multisig hardware key holders, updating docs/INCIDENT_RESPONSE.md validator count, and calibrating mainnet.DRAFT.json from Stage 2 metrics.

12. PROPOSED NEXT STEPS
1. Founder merges the single combined PR (stage2-blockers-combined -> main) once all 4 required CI checks are green (PRs #2-#17 will automatically show as merged).
2. Independent reviewer / ESI Sentinel re-audits main (post-merge) to verify all L1-L37 fixes together and lift the Stage 2 HOLD.
3. Only after ESI Sentinel lifts HOLD: rent the Stage 2 Option A servers (1 Founder validator + sentry + monitoring host), coordinate the 3 independent volunteer validators, and run the 4-validator Stage 2 remote genesis ceremony.
