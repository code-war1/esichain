STATUS REPORT - ÊSI CHAIN
Date: 2026-12-19 (UTC+3 / MSK) — Post-PR #18 Merge (Stage 2 Code HOLD Lifted; Exact Master Brief L1-L37 Table)
Brief version followed (date at top of brief): Dec 18, 2026 (updated 19 Dec 2026 — PR #18 Merged, Stage 2 Code HOLD Lifted, Cycle 9 Review)

1. REPOSITORY
- GitHub repo link and branches: https://github.com/code-war1/esichain (branches: main, phase2-archive; tag: v0.1.0-testnet)
- Current main commit hash and date: 185f1c6fc750cdaa25ff9f1e604abd8428c7ac7c (2026-12-19, Merge pull request #18 from code-war1/stage2-blockers-combined, including commit 421f927 with G8 docs/SECURITY_ACCOUNTS.md and G6 docs/future/BITCOIN_ANCHORING.md)
- Merged Stage 2 Blockers Combined PR: https://github.com/code-war1/esichain/pull/18 (merged to main at 185f1c6 after independent reviewer verification & re-attack of head e5ad70a and 4/4 green CI on 421f927 at https://github.com/code-war1/esichain/actions/runs/50501977901). PR #1 is closed as superseded; PRs #2-#17 are merged via PR #18.
- Stage 2 code HOLD status: **LIFTED** following PR #18 merge (185f1c6) and independent reviewer re-attack. Remaining Stage 2 gates are operational (volunteer validators, rented Founder validator, remote signer on real hosts, 4-validator ceremony, live monitoring, and 60 days without a halt).
- Is ALL code pushed to GitHub? Yes. main is at 185f1c6 on origin; phase2-archive remains intact at 87aee82. This L-table alignment update is opened as a small follow-up PR from main (185f1c6).
- This report saved at: STATUS.md and status/2026-12-19.md.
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
Core modules & chain features (all merged on main at 185f1c6):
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
- Stage 2 preparation pack (NO servers rented yet): TOML-safe configure-node.py / verify-node-config.py / set-mempool-limits.py (L21, L34), 4-validator Option A remote genesis ceremony (L22 & L31), Telegram bot_token_file alerts (L23), release SHA-256 verification (L24), @sha256 pinned Docker monitoring stack (L26), dedicated CPU plan audit & 1 Founder validator 25% cap (Rule P4), and cosmos/kms v0.1.0 remote-signer setup & E2E script (L30).
- Repository security & future design docs (merged on main at 185f1c6 via 421f927): docs/SECURITY_ACCOUNTS.md (G8) and docs/future/BITCOIN_ANCHORING.md (G6, design only, no chain code).

Complete L1-L37, G8, G6 & Rule P4 Status Table (Authoritative Master Brief Numbering & Names):
- L1: locked vesting pools cannot stake or vote before the cliff — DONE on main (VestingPoolRestrictionDecorator, Bech32 byte comparison, MsgSubmitProposal proposer check, live uppercase delegate/vote/proposal refusal).
- L2: validator-delegation pool never votes, 5% per-validator cap — DONE on main for no-vote rule (ValidatorPoolNoVoteDecorator with Bech32 byte comparison & live 3-of-5 uppercase vote refusal); on-chain 5% delegation cap & pool lock deferred to before Stage 3 / mainnet (see L27, L33).
- L3: 1.5B cap on ESI ever minted — DONE on main (1.5B ESI EVER minted tracked in typed esistate store, burn tests, fail-closed monotonic counter in L25, uesi-only MintDenom in L36).
- L4: Treasury Option B: unlocks go only to the community pool — DONE on main (treasury-sweep.sh + upgraded to on-chain TreasuryOptionBDecorator in L37).
- L5: separate testnet and mainnet parameter profiles — DONE as DRAFT on main (node/profiles/testnet.json vs node/profiles/mainnet.DRAFT.json with 21d unbonding, 10,000-block window, 5% double-sign slash; final values calibrated from Stage 2).
- L6: expedited proposals upgrade-only — DONE on main (ExpeditedGovRestrictionDecorator restricting expedited proposals to MsgSoftwareUpgrade/MsgCancelUpgrade, 66.7% yes threshold in mainnet.DRAFT.json, 7-day normal voting, live JSON error-code verification).
- L7: incident response plan — DONE on main (docs/INCIDENT_RESPONSE.md halt-and-patch runbook; note 5-validator wording update deferred to pre-mainnet per brief).
- L8: IBC rate limiting on every route — DONE for Stage 2 on main (IBC v1 and v2 transferStackV2 wrapped with rate-limiting/v2 middleware, allowed_clients strictly ["07-tendermint"]; default-deny for unknown paths without a governance limit deferred to before Stage 3 per brief).
- L9: real keys on hardware, remote signer, sentries — DOCUMENTED / OPERATIONAL GATE BEFORE STAGE 2 & MAINNET (Stage 2 guides require hardware keys for real founder/validator keys, cosmos-kms remote signer on separate host, and sentries; test keys only until real Stage 2/mainnet ceremony).
- L10: measure real block time and calibrate blocks_per_year — MEASURED ON LOCAL TESTNET (2.0s with 1 validator, 2.3s with 3 validators); final blocks_per_year will be calibrated from Stage 2 and public testnet measurements.
- L11: upstream advisories tracked — DONE / ONGOING on main (go-jose/v4 bumped to v4.1.6 clearing GO-2026-6810..6813; daily govulncheck workflow; GO-2026-5932 accurately documented as reachable via keys export/keys import with enforced re-review 2027-01-18 & expiry 2027-03-19 and upstream refs; Cosmovisor DAEMON_ALLOW_DOWNLOAD_BINARIES=false & no untrusted keys import documented).
- L12: faucet hardening — DONE for Stage 1 on main, REOPENED BEFORE PUBLIC TESTNET (rightmost untrusted X-Forwarded-For, throttle/cache /status, atomic fail-closed state file, constant-time token compare, IPv6 /64 limit deferred to before Stage 3 per brief).
- L13: at least 20 validators at mainnet, no more than 10% each — BEFORE MAINNET (mainnet requires >= 20 validators, target ~30, no host/cloud/country > 1/3 stake, aim for no validator > 10%; Stage 2 starts with 4 independent validators under Option A).
- L14: code written by AI: independent review and audit — ONGOING (independent reviewer & re-attack completed on PR #18 lifting Stage 2 code HOLD; CI static analysis & security scans on every PR; planned external audit contest & bug bounty before mainnet).
- L15: minted total preserved across export/import — DONE on main (typed esistate KVStore + genesis export/import + round-trip tests + L25 fail-closed check).
- L16: CI scanners pinned — DONE on main (pinned gosec v2.30.0, govulncheck v1.11.0, time-bounded allowlist, exact JSON error-code live checks, shellcheck CI, 4/4 green).
- L17: recursive message unwrapping, fail closed — DONE on main (recursive ante_unwrap.go, 75-msg wrapper CI guard test, fail-closed decorators).
- L18: v0.55 upgrade with CI test — DONE on main (automated live v0.53 -> v0.55 x/upgrade CI test, ML-DSA off test, cosmos-kms scripts).
- L19: IBC channels need governance limits before transfers — DONE on main (Stage 2/3 launch gate check + IBC v1/v2 ErrQuotaExceeded refusal tests).
- L20: new upgrade rehearsal — DONE on main (named "v0.55.1-rehearsal" upgrade handler + automated live CI test).
- L21: setup scripts work and verify config — DONE on main (TOML parser configure-node.py, verify-node-config.py, check-embedded-python.py, test-stage2-setup-config.sh in CI).
- L22: 4-validator Stage 2 genesis — DONE on main (4-validator Stage 2 genesis init-stage2-genesis.sh preserving exact 1.2B tokenomics, verified in CI).
- L23: alerts actually delivered — DONE on main (Telegram bot_token_file outside repo, up==0 / absent / remote-signer / double-sign alerts, pinned node_exporter, E2E test script; live delivery verified on real Stage 2 hosts).
- L24: repository integrity and binary checksums — DONE on main (protected main requiring PR + 4 CI checks, build-stage2-release.sh & verify-binary-checksum.sh commit/SHA-256 verification, Cosmovisor DAEMON_ALLOW_DOWNLOAD_BINARIES=false).
- L25: missing minted counter halts, never rebuilt — DONE on main (InitGenesis-only total_ever_minted, monotonic SetTotalEverMinted, fatal nil base AnteHandler, 1.1B post-burn missing-counter halt test).
- L26: images and actions pinned — DONE on main (all Stage 2 Docker images pinned by @sha256 digest, all GitHub Actions pinned to 40-char SHAs, Grafana secret file, allowlist expiry).
- L27: on-chain 5% delegation cap (before Stage 3) — DEFERRED TO BEFORE STAGE 3 per RECORD FOR LATER (paired with L33; enforced on-chain before Stage 3 / mainnet).
- L28: faucet accounting (before public faucet) — PENDING BEFORE PUBLIC FAUCET (NOT a Stage 2 hold; atomic fail-closed persistent counters, unique claim IDs, bounded queue, reconciliation deferred to before public faucet / Stage 3).
- L29: address bytes compared, not text — DONE on main (decoded Bech32 byte comparison in L1/L2, MsgSubmitProposal proposer check, strict 4-pool PeriodicVestingAccount genesis validation, live uppercase delegate/vote/proposal refusal).
- L30: real Cosmos-KMS config on a separate host — DONE on main (real cosmos/kms v0.1.0 kms.yaml for CometBFT v0.40 on separate host, cutover guide, 100-block E2E script; operational cutover on real Stage 2 hosts).
- L31: genesis ceremony with no shared keys — DONE on main (Option A 4-validator remote genesis-ceremony.sh & GENESIS_CEREMONY.md, 1 Founder validator 25% + 3 independent volunteers, zero shared private keys).
- L32: config checked at genesis — DONE on main (strict esistate genesis validation refusing startup on missing cliff/pools/treasury).
- L33: lock the validator-delegation pool and decide its tally weight (before mainnet) — DEFERRED TO BEFORE MAINNET per RECORD FOR LATER (lock pool from MsgSend/IBC transfer with byte comparison, decide governance tally weight, enforce 5% cap on-chain with L27).
- L34: block gas limit and global minimum fee — PARTIAL on main / GLOBAL MIN FEE DEFERRED TO BEFORE MAINNET (consensus block.max_bytes 4 MB & block.max_gas 60M + Stage 2 mempool 64 MB are DONE on main; global minimum fee deferred to before mainnet per RECORD FOR LATER).
- L35: simulation runs in CI — DONE on main (ESI-aware simulation genesis + 50-block TestFullAppSimulation running in CI; 5 seeds independently verified by reviewer).
- L36: mint and bond denom locked to uesi — DONE on main (MintDenom and BondDenom permanently locked to uesi across genesis, emission, and DenomInvariantDecorator).
- L37: Treasury Option B enforced on-chain — DONE on main (TreasuryOptionBDecorator enforcing MsgFundCommunityPool-only on-chain with byte comparison & recursive unwrap, unit tests + live 3-of-5 multisig test; treasury-sweep.sh kept as convenience tool).
- G8: Repository & account security — DONE on main (docs/SECURITY_ACCOUNTS.md; follow-up PR adds OAuth/app-connection rule forbidding PAT pasting in AI chat and post-cutover Require approvals branch protection).
- G6: Bitcoin anchoring — DONE on main (docs/future/BITCOIN_ANCHORING.md; design only, off-chain service, zero chain modules or Go code).
- Rule P4: Dedicated CPU validator plan audit & 1 Founder validator 25% cap — DONE on main (docs/stage2/SERVER_SPECS_AND_COSTS.md & docs/stage2/STAGE2_PLAN.md).

4. WHAT RUNS
Verified locally, by the independent reviewer (head e5ad70a re-attack), and on GitHub Actions CI for merged PR #18 (main at 185f1c6; all 4 required checks with job names unchanged):
- Build: go build -mod=readonly -o build/esichaind ./chain/cmd/esichaind -> PASS.
- Unit & security tests: go test -mod=readonly -count=1 ./... (L1, L2, L3, L6, L8 IBC v1+v2 rate-limit, L15/L25 monotonic total_ever_minted & 1.1B burn halt, L17 recursive ante unwrap & 75-msg wrapper guard, L18 ML-DSA off, L19, L20, L29 Bech32 byte comparison & MsgSubmitProposal, L32 genesis validation, L36 uesi denom lock, L37 Treasury Option B) -> PASS.
- Simulation (L35): go test -mod=readonly -count=1 -run TestFullAppSimulation -v ./chain/app -Enabled=true -NumBlocks=50 -BlockSize=25 -Commit=true -Seed=42 -Period=5 -> PASS (50 blocks; 5 simulation seeds independently verified by reviewer).
- Stage 2 genesis & tokenomics (L22 + L8 + L34 + L37): ./node/stage2/init-stage2-genesis.sh -> PASS (1,200,000,000 ESI exact, 4 gentxs, 4 PeriodicVestingAccounts, 7 multisigs, consensus 4MB/60M gas, ibc allowed_clients == ["07-tendermint"]).
- Stage 2 config & tamper checks (L21 + L34): ./scripts/test-stage2-setup-config.sh -> PASS (validator & sentry TOML config, [mempool] max_txs_bytes = 67108864, 5 negative tamper tests rejected).
- Shell & Python syntax: bash -n on all .sh files, py_compile on all standalone Python scripts, scripts/check-embedded-python.py, and scripts/check-govulncheck.py allowlist date validation -> PASS.
- Live attack verifications (CI + independent reviewer re-attack): uppercase founder delegate/vote/proposal refused (L1/L29), validator-delegation pool uppercase vote with 3-of-5 multisig refused (L2/L29), treasury uppercase send refused & treasury fund-community-pool succeeds (L37), missing counter halts (L25).
- GitHub Actions CI (4 required checks, job names unchanged):
  1. Build, test, and security checks (includes go test -race, 50-block simulation, gosec, govulncheck, L21 config test, L22 4-validator genesis test, arm64 cross-compile)
  2. Check shell scripts (bash -n, shellcheck -S error, py_compile, check-embedded-python.py)
  3. Check the Node apps (apps/faucet unit tests)
  4. Automated live x/upgrade tests (L18 & L20 — including live L1/L2/L6/L8/L29/L37 attack refusal and strict ["07-tendermint"] check)
  Result: All 4 required checks verified GREEN on merged PR #18 (run 50501977901).

5. PHASE 2 CODE FOUND
- None on main. All Phase 2 code remains archived solely on branch phase2-archive (commit 87aee82). G6 (docs/future/BITCOIN_ANCHORING.md) is design documentation only — zero chain modules or Go code added.

6. SECURITY
- Secrets / keys scan: Verified 0 real private keys, mnemonics, .pem/.key files, or .env secrets tracked in git. All testnet keys are test-only; Stage 2 uses remote ceremony (L22/L31), cosmos-kms (L30), and hardware keys (L9).
- Repository & account security (G8): docs/SECURITY_ACCOUNTS.md (merged on main at 185f1c6) documents creating a separate GitHub bot account with Write-only access (not Admin) on code-war1/esichain, connecting Grok's GitHub integration while signed in as the bot account (never pasting a PAT into any AI chat), enabling passkey/hardware FIDO2 2FA on code-war1, and turning on Require approvals (1) + Require approval of the most recent reviewable push on main after cutover.
- go-jose v4.1.6 bump (L11): Eliminates GO-2026-6810, GO-2026-6811, GO-2026-6812, GO-2026-6813 (verified not called by ESI code; previously reachable only via x/upgrade/plan -> go-getter -> cloud.google.com/go/storage -> gRPC xDS/SPIFFE).
- govulncheck & GO-2026-5932 allowlist: 0 unexpected callable advisories. Single time-bounded allowlist entry for GO-2026-5932 (golang.org/x/crypto/openpgp) accurately states it IS reachable via esichaind keyring armor encode/decode (esichaind keys export / keys import), NOT consensus/signing; reviewed_date 2026-12-19, re_review_date 2027-01-18, expires_at 2027-03-19 (enforced by scripts/check-govulncheck.py). Upstream tracking: cosmos/cosmos-sdk#26826 (closed unmerged), cosmos/cosmos-sdk#26580 (merged SDK allowlist), golang/go#81227 (no open cosmos-sdk removal issue exists). Daily scheduled scan added in .github/workflows/daily-govulncheck.yml.
- Operational mitigations documented in Stage 2 guides: Cosmovisor must run with DAEMON_ALLOW_DOWNLOAD_BINARIES=false (operators verify and install upgrade binaries by commit + SHA-256 per L24); operators must never run esichaind keys import on any file they did not create themselves; real founder and validator keys stay on hardware (L9).
- gosec static analysis runs on ./chain/... in CI with pinned v2.30.0.

7. CHANGES SINCE LAST REPORT
- PR #18 (stage2-blockers-combined -> main) was verified by the independent reviewer's re-attack (head e5ad70a) and merged to main at commit 185f1c6 (including commit 421f927 with G8 docs/SECURITY_ACCOUNTS.md and G6 docs/future/BITCOIN_ANCHORING.md), LIFTING the Stage 2 code HOLD.
- Rewrote the L1-L37 table in STATUS.md and status/2026-12-19.md to match the authoritative Master Brief numbering and exact names verbatim (marking L28 as PENDING BEFORE PUBLIC FAUCET rather than an active Stage 2 hold).
- Opened two additional small follow-up PRs from main (185f1c6): (1) updating docs/SECURITY_ACCOUNTS.md (G8) for OAuth/app connection as the bot account (never pasting PATs in AI chat) and post-cutover Require approvals branch protection; (2) applying the 64 MB CometBFT mempool limit (max_txs_bytes = 67108864) in node/testnet/init.sh so local tests match Stage 2.

8. TOKENOMICS AND GENESIS IN CODE
- Hard supply cap: 1,500,000,000 ESI (1,500,000,000,000,000 uesi) EVER minted, enforced by ESICappedMintFn + monotonic InitGenesis-only esistate.total_ever_minted (burning never re-opens minting; L3, L15, L25). MintDenom & BondDenom permanently locked to uesi (L36).
- Genesis supply: 1,200,000,000 ESI (80%) minted at genesis with 0 unassigned tokens; 300,000,000 ESI (20%) reserved for x/mint staking emissions.
- Vesting: 4 PeriodicVestingAccounts (12-month cliff + 36-month monthly release), verified at InitGenesis (L29) and blocked from staking/gov/proposals before cliff (L1/L29).
- Multisigs: 7 multisig pools (six 3-of-5 incl. 240M ESI Treasury Option B; one 2-of-3 bounty sub-wallet). Treasury Option B enforced on-chain via TreasuryOptionBDecorator (only MsgFundCommunityPool allowed; L4/L37).
- Governance & consensus parameters: 7-day voting period; expedited proposals restricted to MsgSoftwareUpgrade / MsgCancelUpgrade (L6); consensus block.max_bytes = 4,194,304 (4MB), block.max_gas = 60,000,000 (60M); Stage 2 CometBFT [mempool] max_txs_bytes = 67,108,864 (64MB; L34).
- Stage 2 validator ceremony: 4 validators (1 Founder validator <= 25% + 3 independent volunteers) via Option A remote ceremony with zero shared private keys (L22/L31/Rule P4).

9. CONFLICTS WITH THIS BRIEF
- Specification v1.1 and earlier E0 hold are superseded by the Dec 18, 2026 Master Brief and Dec 19, 2026 updates.
- docs/INCIDENT_RESPONSE.md still references 5 validators in places — explicitly deferred to pre-mainnet per brief (L7).
- No Stage 2 servers have been rented or provisioned yet; mainnet.DRAFT.json remains marked DRAFT until Stage 2 empirical measurement (L5/L10).

10. KEY FILES
- Chain & security enforcement: chain/app/{app.go,esi_state.go,esi_emission.go,ante_unwrap.go,ante_vesting.go,ante_validator_pool.go,ante_expedited.go,ante_denom.go,ante_treasury.go,ibc.go,upgrade_v055.go,upgrade_v0551_rehearsal.go,sim_test.go}
- Stage 2 setup, ceremony & KMS: node/stage2/{configure-node.py,verify-node-config.py,set-mempool-limits.py,setup-validator.sh,setup-sentry.sh,setup-cosmos-kms.sh,genesis-ceremony.sh,init-stage2-genesis.sh,allocation-stage2.json,verify-binary-checksum.sh,install-node-exporter.sh}
- Stage 2 monitoring & docs: node/stage2/monitoring/{docker-compose.yml,alertmanager.yml,alerts.yml,test-telegram-alert.sh,explorer/Dockerfile}, docs/stage2/{STAGE2_PLAN.md,NON_EXPERT_SETUP_GUIDE.md,SERVER_SPECS_AND_COSTS.md,GENESIS_CEREMONY.md,COSMOS_KMS_CUTOVER.md,STAGE2_RELEASES.md,SHA256SUMS.txt}
- Governance, repository security & future design docs: docs/SECURITY_ACCOUNTS.md (G8), docs/future/BITCOIN_ANCHORING.md (G6, design only)
- Genesis, profiles & CI/security scripts: node/testnet/{init.sh,verify-genesis.py}, node/profiles/{testnet.json,mainnet.DRAFT.json}, scripts/{check-govulncheck.py,check-embedded-python.py,test-stage2-setup-config.sh,test-upgrade-v055.sh,test-upgrade-v0551-rehearsal.sh,test-cosmos-kms-e2e.sh,build-stage2-release.sh}, security/govulncheck-allowlist.json, .github/workflows/{ci.yml,daily-govulncheck.yml}
- Status reports: STATUS.md, status/2026-12-19.md

11. PROBLEMS AND QUESTIONS
- Stage 2 code HOLD is **LIFTED** on main (185f1c6). Remaining Stage 2 gates are operational: recruiting the 3 independent volunteer validators, renting the Founder validator + sentry + monitoring host, standing up cosmos-kms remote signers on real hosts, executing the 4-validator Option A remote genesis ceremony, verifying live monitoring/Telegram alerts, and completing 60 days without a halt.
- G8 bot account cutover: docs/SECURITY_ACCOUNTS.md is on main (185f1c6); awaiting Founder setup of the dedicated GitHub bot account (Write-only on code-war1/esichain), OAuth/app connection while signed in as the bot account, passkey/hardware 2FA on code-war1, and post-cutover Require approvals branch protection.
- Deferred pre-Stage-3 / pre-mainnet items (RECORD FOR LATER): off-chain utilities only (proof stamps via 256-char tx memo), off-chain Bitcoin anchoring implementation (G6), default-deny uesi on IBC paths without governance limits (L8), faucet hardening & accounting before public faucet (L12/L28), on-chain 5% delegation cap & validator-delegation pool lock/tally weight (L2/L27/L33), global min fee (L34), >= 20 mainnet validators (L13), hardware keys for real founder/validators (L9), replay/resource tests, external third-party security audit & bug bounty contest (L14), finalizing bug bounty pool size & private reporting channel, staged investor rounds (3%/4%/3%), naming real multisig hardware key holders, updating docs/INCIDENT_RESPONSE.md validator count (L7), and calibrating mainnet.DRAFT.json & blocks_per_year from Stage 2 metrics (L5/L10).

12. PROPOSED NEXT STEPS
1. Founder merges the three post-PR #18 small follow-up PRs (exact L1-L37 STATUS.md alignment, G8 SECURITY_ACCOUNTS.md OAuth + branch protection update, and node/testnet/init.sh 64 MB mempool limit) once all 4 required CI checks are green on each.
2. Founder completes docs/SECURITY_ACCOUNTS.md (G8): create dedicated Write-only bot account, connect Grok's GitHub integration while signed in as the bot account (never paste a PAT into AI chat), enable passkey/hardware 2FA on code-war1, and turn on Require approvals (1) + Require approval of the most recent reviewable push on main.
3. Proceed with Stage 2 operational readiness (code HOLD lifted): recruit the 3 independent volunteer validators, rent the Founder's Stage 2 Option A hosts, deploy cosmos-kms on real hosts, run the 4-validator remote genesis ceremony, confirm live monitoring alerts, and run the 60-day Stage 2 soak without a halt.
