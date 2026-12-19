STATUS REPORT - ÊSI CHAIN
Date: 2026-12-19 (UTC+3 / MSK) — Cycle 9 (Stage 2 Blockers Combined PR #2-#17, L1-L37, G8 & G6)
Brief version followed (date at top of brief): Dec 18, 2026 (updated 19 Dec 2026 — Items 1-16, Combined PR, Off-Chain Utilities Decision, G8 & G6)

1. REPOSITORY
- GitHub repo link and branches: https://github.com/code-war1/esichain (branches: main, stage2-blockers-combined, phase2-archive; tag: v0.1.0-testnet)
- Current main commit hash and date: 2c84b9a696ad2768bfc27816af2987a255f48eb8 (2026-12-19, Cycle 7 Stage 2 safety & monitoring)
- Combined PR: https://github.com/code-war1/esichain/pull/18 (branch stage2-blockers-combined from origin/main 2c84b9a; merges PRs #2-#17 in order with conflict resolutions, strict IBC allowed_clients=["07-tendermint"] in genesis + v0.55.1-rehearsal upgrade handler, test/simulation alignment, G8 docs/SECURITY_ACCOUNTS.md, G6 docs/future/BITCOIN_ANCHORING.md [design only, no code], and Cycle 9 STATUS.md)
- Is ALL code pushed to GitHub? Yes. stage2-blockers-combined is pushed to origin and open as PR #18 against main (unmerged; awaiting Founder merge). PR #1 is closed as superseded; PRs #2-#17 remain open so GitHub marks them merged automatically when PR #18 merges. phase2-archive remains intact at 87aee82.
- This report saved at: status/2026-12-19.md and STATUS.md on stage2-blockers-combined (will land on main when PR #18 is merged).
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
- Off-chain utilities policy (19 Dec 2026 Founder decision): No custom feature modules on the core chain. Proof stamps will be built later as a separate off-chain app writing document hashes to Êsi's standard 256-char transaction memo (a dedicated on-chain module would only be considered if exporter pilots prove memos are insufficient, via a tested governance-voted upgrade).
- Custom AnteDecorators (chain/app/app.go, fail-closed, nil base AnteHandler panics at startup):
  1. VestingPoolRestrictionDecorator (L1 + L29 Bech32 byte comparison + MsgSubmitProposal)
  2. ExpeditedGovRestrictionDecorator (L6)
  3. ValidatorPoolNoVoteDecorator (L2 + L29 Bech32 byte comparison)
  4. DenomInvariantDecorator (L36 uesi-only MintDenom/BondDenom)
  5. TreasuryOptionBDecorator (L37 on-chain Treasury Option B — only MsgFundCommunityPool allowed)
- IBC v11.3.0 + Rate-Limiting Middleware (L8 & L19): both IBC v1 transferStack and IBC v2 transferStackV2 wrapped with rate-limiting middleware; genesis, upgrade handler & live checks enforce allowed_clients == ["07-tendermint"] only.
- Stage 2 preparation pack (NO servers rented yet): TOML-safe configure-node.py / verify-node-config.py / set-mempool-limits.py (L21 & Item 15), 4-validator Option A remote genesis ceremony (L22 & L31), Telegram bot_token_file alerts (L23), release SHA-256 verification (L24), @sha256 pinned Docker monitoring stack (L26), dedicated CPU plan audit & 1 Founder validator 25% cap (Rule P4), real cosmos/kms v0.1.0 setup & cutover guide (L30), Cosmovisor DAEMON_ALLOW_DOWNLOAD_BINARIES=false & hardware key guidance (L9 & L11).
- Governance & future design docs added in Cycle 9:
  - G8: docs/SECURITY_ACCOUNTS.md — step-by-step Founder guide (phone & desktop) to create a dedicated GitHub bot account for Grok with Write (not Admin) access on code-war1/esichain, scoped fine-grained PAT, passkey/hardware 2FA on code-war1, and cutover to bot-only pushes.
  - G6 (design only, no code): docs/future/BITCOIN_ANCHORING.md — off-chain service design for periodically anchoring Êsi block app_hash / block_hash or proof-stamp memo Merkle roots in Bitcoin OP_RETURN (<=80B) / OpenTimestamps, independent verification flow, transparent annual cost table, and risk mitigations. Zero chain modules or Go code added.

Complete L1-L37, G8 & G6 Status Table:
- L1 (1-year cliff vesting restriction on staking/gov): DONE on main + hardened in combined PR (#10 L29 Bech32 byte comparison & MsgSubmitProposal; #12 live JSON error-code verification).
- L2 (Validator-delegation pool no-vote restriction): DONE on main + hardened in combined PR (#10 L29 Bech32 byte comparison & live uppercase vote refusal; #12 live JSON error-code verification).
- L3 (1.5B ESI hard lifetime mint cap — burn never re-opens minting): DONE on main + hardened in combined PR (#5 L25 fail-closed monotonic total_ever_minted & 1.1B burn halt test; #14 L36 uesi-only MintDenom).
- L4 (Vesting accounts & 1.2B genesis allocation with 0 unassigned tokens): DONE on main + extended to 4-validator Stage 2 genesis in combined PR (#3 L22; #10 L29 strict 4-pool PeriodicVestingAccount genesis validation).
- L5 (7 multisig pools & Treasury Option B): DONE on main + enforced on-chain in combined PR (#15 L37 TreasuryOptionBDecorator allowing only MsgFundCommunityPool + live rehearsal refusal test).
- L6 (Expedited governance proposals restricted to MsgSoftwareUpgrade / MsgCancelUpgrade): DONE on main + verified with exact JSON error codes in combined PR (#12).
- L7 (7-day governance voting period & mainnet.DRAFT expedited_threshold 0.667): DONE on main.
- L8 (IBC v11.3.0 + rate-limiting middleware + allowed_clients == ["07-tendermint"]): REOPENED & FIXED in combined PR (#4 wraps IBC v2 transferStackV2 with rate-limiting/v2 + enforcement test; strict ["07-tendermint"] enforced across genesis, upgrade handler & rehearsal, dropping PR #12 temporary ["*"] fallback).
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
- L28 (Independent reviewer audit / Stage 2 HOLD gate): ACTIVE HOLD — Stage 2 remains under ESI Sentinel HOLD/NO-GO until PR #18 is merged to main and re-audited by the independent reviewer / ESI Sentinel.
- L29 (Bech32 byte-level address comparison in L1/L2 ante guards, MsgSubmitProposal proposer blocking, strict 4-pool PeriodicVestingAccount genesis validation, live uppercase delegate/vote refusal): IN COMBINED PR (#10).
- L30 (Real cosmos/kms v0.1.0 setup with kms.yaml for CometBFT v0.40, separate host & cutover guide + E2E script): IN COMBINED PR (#11).
- L31 (Remote 4-validator Option A genesis ceremony with zero shared private keys): IN COMBINED PR (#3 genesis-ceremony.sh & GENESIS_CEREMONY.md).
- L32 (Strict esistate genesis validation — refuse startup on missing cliff, restricted vesting pools, validator delegation pool, or treasury address): IN COMBINED PR (#13; combined with #10 L29 & #15 L37).
- L33 (Consensus block limits 4MB / 60M gas & Stage 2 mempool max_txs_bytes 64MB — Item 15): IN COMBINED PR (#16 testnet.json, mainnet.DRAFT.json, set-mempool-limits.py, setup-validator.sh, setup-sentry.sh, verify-genesis.py).
- L34 (Pre-Stage-3 / Pre-mainnet items — external audit, 20-validator 5% on-chain cap activation, final bug bounty size, staged investor rounds, real multisig key holders, mainnet.DRAFT calibration): DEFERRED to Stage 3 / pre-mainnet per RECORD FOR LATER.
- L35 (ESI-aware simulation genesis & 50-block CI TestFullAppSimulation): IN COMBINED PR (#13; aligned in combined PR with L29 PeriodicVestingAccounts, L36 uesi denoms, and L37 TreasuryAddress).
- L36 (Lock x/mint MintDenom and x/staking BondDenom to uesi across emission, ante & genesis): IN COMBINED PR (#14).
- L37 (On-chain Treasury Option B AnteDecorator & live rehearsal refusal test): IN COMBINED PR (#15).
- G8 (Repository & account security — separate GitHub bot account with Write-only access + Founder passkey/hardware 2FA): IN COMBINED PR #18 (docs/SECURITY_ACCOUNTS.md; awaiting Founder setup & confirmation before switching pushes to bot-only).
- G6 (Bitcoin anchoring — design only, off-chain service, NO chain module or Go code): IN COMBINED PR #18 (docs/future/BITCOIN_ANCHORING.md).

4. WHAT RUNS
Verified locally and on GitHub Actions CI for PR #18 (all 4 required checks with job names unchanged):
- Build: go build -mod=readonly -o build/esichaind ./chain/cmd/esichaind -> PASS.
- Unit & security tests: go test -mod=readonly -count=1 ./... (L1, L2, L3, L6, L8 IBC v1+v2 rate-limit, L13 ML-DSA off, L14 75-msg wrapper guard, L15/L25 monotonic total_ever_minted & 1.1B burn halt, L17, L19, L20, L29 Bech32 byte comparison & MsgSubmitProposal, L32 genesis validation, L36 uesi denom lock, L37 Treasury Option B) -> PASS.
- Simulation (L35): go test -mod=readonly -count=1 -run TestFullAppSimulation -v ./chain/app -Enabled=true -NumBlocks=50 -BlockSize=25 -Commit=true -Seed=42 -Period=5 -> PASS (50 blocks, 1,475 ops).
- Stage 2 genesis & tokenomics (L22 + L8 + L33 + L37): ./node/stage2/init-stage2-genesis.sh -> PASS (1,200,000,000 ESI exact, 4 gentxs, 4 PeriodicVestingAccounts, 7 multisigs, consensus 4MB/60M gas, ibc allowed_clients == ["07-tendermint"]).
- Stage 2 config & tamper checks (L21 + Item 15): ./scripts/test-stage2-setup-config.sh -> PASS (validator & sentry TOML config, [mempool] max_txs_bytes = 67108864, 5 negative tamper tests rejected).
- Shell & Python syntax: bash -n on all .sh files, py_compile on all standalone Python scripts, scripts/check-embedded-python.py, and scripts/check-govulncheck.py allowlist date validation -> PASS.
- GitHub Actions CI (4 required checks, job names unchanged):
  1. Build, test, and security checks (includes go test -race, 50-block simulation, gosec, govulncheck, L21 config test, L22 4-validator genesis test, arm64 cross-compile)
  2. Check shell scripts (bash -n, shellcheck -S error, py_compile, check-embedded-python.py)
  3. Check the Node apps (apps/faucet unit tests)
  4. Automated live x/upgrade tests (L18 & L20 — including live L1/L2/L6/L8/L29/L37 attack refusal and strict ["07-tendermint"] check)
  Result: All 4 required checks verified GREEN on PR #18 (Cycle 9 adds documentation only: docs/SECURITY_ACCOUNTS.md, docs/future/BITCOIN_ANCHORING.md, STATUS.md, status/2026-12-19.md; zero Go/shell/Node code changes; re-verified 4/4 GREEN on GitHub Actions).

5. PHASE 2 CODE FOUND
- None on main or stage2-blockers-combined. All Phase 2 code remains archived solely on branch phase2-archive (commit 87aee82). G6 (docs/future/BITCOIN_ANCHORING.md) is design documentation only — zero chain modules or Go code added.

6. SECURITY
- Secrets / keys scan: Verified 0 real private keys, mnemonics, .pem/.key files, or .env secrets tracked in git. All testnet keys are test-only; Stage 2 uses remote ceremony (L22/L31), cosmos-kms (L30), and hardware keys (L9).
- Repository & account security (G8): docs/SECURITY_ACCOUNTS.md documents creating a separate GitHub bot account with Write-only access (not Admin) on code-war1/esichain, issuing a short-lived fine-grained PAT, enabling passkey/hardware FIDO2 2FA on code-war1, and revoking the old Founder credential from the bot once cutover is confirmed.
- go-jose v4.1.6 bump (L11): Eliminates GO-2026-6810, GO-2026-6811, GO-2026-6812, GO-2026-6813 (verified not called by ESI code; previously reachable only via x/upgrade/plan -> go-getter -> cloud.google.com/go/storage -> gRPC xDS/SPIFFE).
- govulncheck & GO-2026-5932 allowlist: 0 unexpected callable advisories. Single time-bounded allowlist entry for GO-2026-5932 (golang.org/x/crypto/openpgp) accurately states it IS reachable via esichaind keyring armor encode/decode (esichaind keys export / keys import), NOT consensus/signing; reviewed_date 2026-12-19, re_review_date 2027-01-18, expires_at 2027-03-19 (enforced by scripts/check-govulncheck.py). Upstream tracking: cosmos/cosmos-sdk#26826 (closed unmerged), cosmos/cosmos-sdk#26580 (merged SDK allowlist), golang/go#81227 (no open cosmos-sdk removal issue exists). Daily scheduled scan added in .github/workflows/daily-govulncheck.yml.
- Operational mitigations documented in Stage 2 guides: Cosmovisor must run with DAEMON_ALLOW_DOWNLOAD_BINARIES=false (operators verify and install upgrade binaries by commit + SHA-256 per L24); operators must never run esichaind keys import on any file they did not create themselves; real founder and validator keys stay on hardware (L9).
- gosec static analysis runs on ./chain/... in CI with pinned v2.30.0.

7. CHANGES SINCE LAST REPORT
- Added G8 repository security guide at docs/SECURITY_ACCOUNTS.md (phone & desktop steps for creating a dedicated GitHub bot account with Write-only access on code-war1/esichain, scoped fine-grained PAT, passkey/hardware 2FA on code-war1, and cutover to bot-only pushes).
- Added G6 Bitcoin anchoring design document at docs/future/BITCOIN_ANCHORING.md (DESIGN ONLY — off-chain service, zero chain modules or Go code; covers OP_RETURN <=80B format + OpenTimestamps alternative, independent public verification flow, transparent annual cost scenarios at 2/10/50 sat/vB with illustrative BTC prices, and risk mitigations).
- Recorded 19 Dec 2026 Founder decision that utilities stay off-chain (no custom core chain modules; proof stamps via 256-char tx memo).
- Updated STATUS.md, status/2026-12-19.md, and PR #18 description on stage2-blockers-combined (which already combines all 16 Stage 2 blocker PRs #2-#17 with L1-L37 fixes and strict IBC allowed_clients == ["07-tendermint"]).
- Confirmed PR #1 remains closed as superseded and PRs #2-#17 remain open to auto-mark merged when PR #18 merges.

8. TOKENOMICS AND GENESIS IN CODE
- Hard supply cap: 1,500,000,000 ESI (1,500,000,000,000,000 uesi) EVER minted, enforced by ESICappedMintFn + monotonic InitGenesis-only esistate.total_ever_minted (burning never re-opens minting; L3, L15, L25). MintDenom & BondDenom permanently locked to uesi (L36).
- Genesis supply: 1,200,000,000 ESI (80%) minted at genesis with 0 unassigned tokens; 300,000,000 ESI (20%) reserved for x/mint staking emissions.
- Vesting: 4 PeriodicVestingAccounts (12-month cliff + 36-month monthly release), verified at InitGenesis (L29) and blocked from staking/gov/proposals before cliff (L1/L29).
- Multisigs: 7 multisig pools (six 3-of-5 incl. 240M ESI Treasury Option B; one 2-of-3 bounty sub-wallet). Treasury Option B enforced on-chain via TreasuryOptionBDecorator (only MsgFundCommunityPool allowed; L37).
- Governance & consensus parameters: 7-day voting period; expedited proposals restricted to MsgSoftwareUpgrade / MsgCancelUpgrade (L6); consensus block.max_bytes = 4,194,304 (4MB), block.max_gas = 60,000,000 (60M); Stage 2 CometBFT [mempool] max_txs_bytes = 67,108,864 (64MB; Item 15).
- Stage 2 validator ceremony: 4 validators (1 Founder validator <= 25% + 3 independent volunteers) via Option A remote ceremony with zero shared private keys (L22/L31/Rule P4).

9. CONFLICTS WITH THIS BRIEF
- Specification v1.1 and earlier E0 hold are superseded by the Dec 18, 2026 Master Brief and Dec 19, 2026 Cycles 7-9 updates.
- docs/INCIDENT_RESPONSE.md still references 5 validators in places — explicitly deferred to pre-mainnet per brief.
- No Stage 2 servers have been rented or provisioned; mainnet.DRAFT.json remains marked DRAFT until Stage 2 empirical measurement.

10. KEY FILES
- Chain & security enforcement: chain/app/{app.go,esi_state.go,esi_emission.go,ante_unwrap.go,ante_vesting.go,ante_validator_pool.go,ante_expedited.go,ante_denom.go,ante_treasury.go,ibc.go,upgrade_v055.go,upgrade_v0551_rehearsal.go,sim_test.go}
- Stage 2 setup, ceremony & KMS: node/stage2/{configure-node.py,verify-node-config.py,set-mempool-limits.py,setup-validator.sh,setup-sentry.sh,setup-cosmos-kms.sh,genesis-ceremony.sh,init-stage2-genesis.sh,allocation-stage2.json,verify-binary-checksum.sh,install-node-exporter.sh}
- Stage 2 monitoring & docs: node/stage2/monitoring/{docker-compose.yml,alertmanager.yml,alerts.yml,test-telegram-alert.sh,explorer/Dockerfile}, docs/stage2/{STAGE2_PLAN.md,NON_EXPERT_SETUP_GUIDE.md,SERVER_SPECS_AND_COSTS.md,GENESIS_CEREMONY.md,COSMOS_KMS_CUTOVER.md,STAGE2_RELEASES.md,SHA256SUMS.txt}
- Governance, repository security & future design docs: docs/SECURITY_ACCOUNTS.md (G8), docs/future/BITCOIN_ANCHORING.md (G6, design only)
- Genesis, profiles & CI/security scripts: node/testnet/{init.sh,verify-genesis.py}, node/profiles/{testnet.json,mainnet.DRAFT.json}, scripts/{check-govulncheck.py,check-embedded-python.py,test-stage2-setup-config.sh,test-upgrade-v055.sh,test-upgrade-v0551-rehearsal.sh,test-cosmos-kms-e2e.sh,build-stage2-release.sh}, security/govulncheck-allowlist.json, .github/workflows/{ci.yml,daily-govulncheck.yml}
- Status reports: STATUS.md, status/2026-12-19.md

11. PROBLEMS AND QUESTIONS
- Stage 2 remains under ESI Sentinel HOLD / NO-GO until PR #18 is merged to main and re-audited by the independent reviewer / ESI Sentinel. Do NOT rent Stage 2 servers yet.
- G8 bot account cutover: awaiting Founder setup of the dedicated GitHub bot account (Write-only on code-war1/esichain) + passkey/hardware 2FA on code-war1, after which all bot pushes will use only the bot account.
- Deferred pre-Stage-3 / pre-mainnet items (RECORD FOR LATER): off-chain utilities only (proof stamps via 256-char tx memo), off-chain Bitcoin anchoring implementation (G6), default-deny uesi on IBC paths without governance limits, faucet hardening (L12/L28), validator-delegation pool lock & 5% cap (L27/L33), global min fee (L34), replay/resource tests, external third-party security audit, finalizing bug bounty pool size & private reporting channel, staged investor rounds (3%/4%/3%), naming real multisig hardware key holders, updating docs/INCIDENT_RESPONSE.md validator count, and calibrating mainnet.DRAFT.json from Stage 2 metrics.

12. PROPOSED NEXT STEPS
1. Founder merges PR #18 (stage2-blockers-combined -> main) from phone once all 4 required CI checks are green (PRs #2-#17 will automatically show as merged).
2. Founder follows docs/SECURITY_ACCOUNTS.md (G8) to create the dedicated Write-only GitHub bot account and enable passkey/hardware 2FA on code-war1, then confirms cutover so future pushes use only the bot account.
3. Independent reviewer / ESI Sentinel re-audits main (post-merge) to verify all L1-L37, G8 & G6 deliverables together and lift the Stage 2 HOLD.
4. Only after ESI Sentinel lifts HOLD: rent the Stage 2 Option A servers (1 Founder validator + sentry + monitoring host), coordinate the 3 independent volunteer validators, and run the 4-validator Stage 2 remote genesis ceremony.
