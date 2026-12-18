STATUS REPORT - ÊSI CHAIN
Date: 2026-12-18 (UTC+3 / MSK)
Brief version followed (date at top of brief): Dec 18, 2026

1. REPOSITORY
- GitHub repo link and branch: https://github.com/code-war1/esichain (branch main, tag v0.1.0-testnet)
- Last commit hash and date: 87aee8201936bd547667150ce1917e3b934c6aed (2026-12-13 07:09:32 +0300, Fix QR payment fee test) — baseline pushed unmodified; this report is committed directly on top.
- Is ALL code pushed to GitHub? (yes/no, and what is not): Yes for baseline main (87aee82) and tag v0.1.0-testnet. The separate local E0 validation branch (e0-repository-validation at 108f4bd0653fd8dea6fa07d10289001b20dadfb5) remains local only.
- This report saved at (status/YYYY-MM-DD.md and STATUS.md, commit hash): status/2026-12-18.md and STATUS.md on main (see commit log for exact commit hash of this report commit).
- Is the repo public, so the independent reviewer can read it? (if private, say so): Yes, https://github.com/code-war1/esichain is public.

2. VERSIONS
- Cosmos SDK, CometBFT, IBC, Go versions:
  - Cosmos SDK: v0.53.6 (pinned in go.mod; v0.53.9 previously assessed as an upstream candidate, not installed)
  - CometBFT: v0.38.21 (pinned in go.mod; v0.38.27 previously assessed as an upstream candidate, not installed)
  - IBC (ibc-go/v10): v10.4.0
  - Go: 1.26.7 in go.mod (box toolchain is go1.27.3 linux/amd64)

3. WHAT EXISTS
- x/auth | Phase 1 | working (standard SDK module) | no custom tests
- x/bank | Phase 1 | working (standard SDK module; uesi/esi metadata set in local testnet script) | no on main (87aee82); isolated E0 tests exist on e0-repository-validation (108f4bd)
- x/staking | Phase 1 | working (standard SDK module; local 3-validator testnet delegates uesi) | no
- x/slashing | Phase 1 | working (standard SDK module; 1000-block window and 600s jail in local testnet; slashing not stress-tested) | no
- x/distribution | Phase 1 | working (standard SDK module; 2% community tax in local testnet) | no
- x/gov | Phase 1 | partial (standard SDK module wired, but local testnet uses 300s voting_period instead of 7 days) | no
- x/upgrade | Phase 1 | partial (wired in app_config.go; no rehearsed upgrade handler or rollback test) | no
- x/vesting | Phase 1 | partial (module wired, but NOT used in node/testnet/init.sh; all genesis accounts are plain unlocked accounts) | no
- x/mint + custom ESICappedMintFn (chain/app/esi_emission.go) | Phase 1 | partial (1.5B ESI hard cap, 12.5%/yr of unminted remainder; no unit tests on main 87aee82; in-place-testnet command can mint outside cap) | no on main (87aee82); yes in isolated E0 tests on e0-repository-validation (108f4bd)
- IBC (ibc, ibc-transfer, ica) | Phase 1 | partial (wired in chain/app/ibc.go and app_config.go; no live relayer or Osmosis test run) | no
- Extra Cosmos SDK modules wired in app_config.go (x/nft, x/group, x/authz, x/feegrant, x/circuit, x/epochs) | Outside Phase 1 minimal module list | wired (unused by Phase 1 core) | no
- Local 3-validator testnet & home-node scripts (node/testnet/*, node/home-node/*, node/scripts/set-config.py) | Phase 1 | working (test keys only; uses outdated allocation percentages and 300s gov voting) | syntax check only in CI
- apps/faucet/faucet.mjs | Phase 1 (testnet utility) | partial (Node syntax check only; trusts proxy IP headers and allows * CORS; not live-tested here) | no
- apps/qr-payments/ (merchant/wallet QR payment demo with payment invoices and fake tUSDC/ustable) | Out of Phase 1 scope (demo / Phase 2 app) | partial (prototype with mock exchange rates) | yes (JS tests in apps/qr-payments/test/, not run in CI)
- mobile/ (Android APK build script and phone-node simulator) | Out of Phase 1 scope | partial (prototype scripts, no Gradle build, not device-tested) | bash syntax check only
- Exchange, traceability, document/trade verification, trade passports, trade IDs, verified trade invoices, document stamping | Phase 2 | not started (no custom modules in chain/x/) | no

4. WHAT RUNS
- Does the chain build? Does a local node start and produce blocks?
  - Build: Yes. Verified previously on 87aee82 and in the scratch clone at 108f4bd with: go build -o build/esichaind ./chain/cmd/esichaind (exit code 0) and go test -count=1 -mod=readonly -timeout 30m ./... (exit code 0; the 4 simulation tests in chain/app/sim_test.go skip by default without -Enabled).
  - Local node & blocks: Yes. A pre-existing 3-validator local testnet (esi-testnet-local, plus 1 home-node proof) under /workspace/esi-chain/launch-kit/ is running on this computer. Read-only check:
    Command: curl -s --max-time 2 http://127.0.0.1:26657/status
    Output summary: chain_id: esi-testnet-local, latest_block_height: 15879, catching_up: False.
- Can ESI be sent and staked? Exact commands used and their output:
  - Untested in this cycle (no state-mutating transactions were executed under the "do not change any code yet" instruction). node/testnet/seed-stake.sh defines the delegation command (esichaind tx staking delegate <valoper> 100000000000000uesi --from community --chain-id esi-testnet-local --gas-prices 0.005uesi), but a fresh verified CLI transcript of both tx bank send and tx staking delegate on a clean local node from 87aee82 has not been captured yet.

5. PHASE 2 CODE FOUND
- List every file/module for exchange, traceability, verification, passports, trade IDs, invoices:
  - Core chain (chain/): NONE. There is no chain/x/ directory and no custom Phase 2 Cosmos modules for exchange, traceability, document verification, trade passports, trade IDs, verified trade invoices, or document stamping.
  - Non-Phase-1 prototype apps and files in the repo:
    - apps/qr-payments/ (entire folder: server/server.mjs, server/chain.mjs, merchant/app.js, wallet/app.js, shared/esi.mjs, test/e2e.mjs, test/camera.mjs, docs/stablecoin-plan.md, docs/fee-design.md, README.md) — merchant QR payment prototype with /api/invoices payment requests, mock exchange rates, and test-only ustable/tUSDC fake stablecoin.
    - mobile/ (entire folder: mobile/README.md, mobile/phone-node-sim.sh, mobile/esi-node-android/*) — Android/phone node prototype.
    - node/testnet/allocation.json and node/testnet/init.sh — contain qr-rewards account and test_only_extra (ustable/tUSDC) for the QR demo.
    - chain/app/app_config.go and chain/app/app.go — wire extra Cosmos SDK modules outside the brief's Phase 1 list (nft, group, authz, feegrant, circuit, epochs).
- Plan to move it to branch phase2-archive and what will break:
  - Create branch phase2-archive from 87aee82 preserving apps/qr-payments/ and mobile/ untouched.
  - On main, remove apps/qr-payments/ and mobile/, remove qr-rewards and ustable/tUSDC from node/testnet/allocation.json and node/testnet/init.sh, and remove unused extra SDK modules (nft, group, authz, feegrant, circuit, epochs, and interchain accounts) from chain/app/app_config.go and chain/app/app.go.
  - What will break and must be updated together: .github/workflows/ci.yml (the apps job checks apps/qr-payments/*.mjs and the scripts job checks mobile/*.sh), and chain/app/sim_test.go / init.sh must be re-run to confirm clean startup after removing extra SDK modules. Nothing in core chain consensus, bank, staking, or emission depends on apps/qr-payments/ or mobile/.

6. SECURITY
- Any real keys, mnemonics or passwords anywhere? (must be none): None in the repository. Secret scans of /workspace/esi-chain/public-release/esichain and the E0 clone found zero real private keys, mnemonics, recovery phrases, or passwords (only test-keyring generation scripts and a standard Cosmos/Ignite example --validator-privkey string in chain/cmd/esichaind/cmd/testnet.go:54). Separate test-only localnet keyrings exist outside the repo under /workspace/esi-chain/launch-kit/ and were not opened or committed.
- Results of go test, govulncheck, gosec:
  - go test -count=1 -mod=readonly -timeout 30m ./...: PASS (exit 0) at 108f4bd (18 isolated E0 tests passed; 4 simulation tests in chain/app/sim_test.go skipped by default without -Enabled). On baseline main (87aee82), there are no unit tests for emission or supply cap.
  - govulncheck: Last run during E0 on 87aee82 reported 13 vulnerabilities across 4 Go modules and the Go standard library (not re-run today).
  - gosec: NOT RUN (gosec is not installed on this computer and is not configured in .github/workflows/ci.yml).
- Anything marked SECURITY since the last report:
  - First report under the Dec 18, 2026 brief. Open SECURITY items in current code:
    - SECURITY: esichaind in-place-testnet is compiled into the binary (chain/cmd/esichaind/cmd/commands.go:37, testnet.go:46-54, 186, 191) and can mint tokens outside the 1.5B ESI hard cap.
    - SECURITY: Cosmos SDK v0.53.6 and CometBFT v0.38.21 have known upstream advisories (13 govulncheck hits in E0; v0.53.9 and v0.38.27 not yet installed).
    - SECURITY: Unordered transactions are enabled (chain/app/app_config.go:175) with no documented Phase 1 use case.
    - SECURITY: CI (.github/workflows/ci.yml) lacks govulncheck, gosec, test coverage reporting, and simulation tests.
    - SECURITY: Genesis script creates plain unlocked accounts with no vesting, no multi-sig, and no governance-only Treasury enforcement.

7. CHANGES SINCE LAST REPORT
- What was done, with commit hashes: None. First report under the Dec 18, 2026 Master Brief; no code was modified (baseline remains 87aee8201936bd547667150ce1917e3b934c6aed).

8. TOKENOMICS AND GENESIS IN CODE
- Max supply, denom and decimals currently in code:
  - Max supply: 1,500,000,000 ESI (1,500,000,000,000,000 uesi in chain/app/esi_emission.go; 1.2B at genesis + 300M staking emission reserve at 12.5%/yr of remaining unminted supply).
  - Denom: base uesi, display esi (symbol ESI).
  - Decimals: 6 (exponent 6 in node/testnet/init.sh).
- Every genesis allocation in code (node/testnet/allocation.json + node/testnet/init.sh; all plain non-vesting accounts totaling 1,200,000,000 ESI at genesis):
  - community | 360,000,000 ESI (24% of 1.5B; target allocation_pct lists 25% = 375M, with 15M split across val0-2, faucet, qr-rewards) | plain account | none
  - team | 300,000,000 ESI (20%) | plain account | none
  - treasury | 225,000,000 ESI (15%) | plain account | none
  - early-supporters | 150,000,000 ESI (10%) | plain account | none
  - liquidity | 105,000,000 ESI (7%) | plain account | none
  - advisors | 45,000,000 ESI (3%) | plain account | none
  - faucet | 10,000,000 ESI (+ 1,000,000 fake ustable/tUSDC) | plain account | none
  - qr-rewards | 1,700,000 ESI | plain account | none
  - val0, val1, val2 | 1,100,000 ESI each (3,300,000 ESI total; 1,000,000 ESI each bonded via gentx) | plain accounts | none
  - Staking emissions (not minted at genesis) | 300,000,000 ESI (20%) | x/mint protocol module | emitted block by block at 12.5%/yr of unminted remainder
  - Note: chain/config.yml (Ignite template) also contains unused dummy alice/bob accounts with token and uesi.
- Differences from the Tokenomics and Who controls the pools sections of this brief:
  - Allocation buckets and shares conflict completely: code uses team 20%, advisors 3%, community 25%, treasury 15%, early_supporters 10%, liquidity 7%, staking 20%. The brief proposes Ecosystem development 20% (300M), Staking emissions 20% (300M), Treasury 16% (240M), Community 14% (210M), Investor reserve 10% (150M), Founder grant 8% (120M), Validator delegation 8% (120M), Liquidity reserve 4% (60M).
  - Vesting missing: code creates plain unlocked accounts instead of periodic vesting accounts (12-month cliff + 36 equal monthly unlocks for Founder grant, Treasury, Investor reserve, Ecosystem development).
  - Pool controls missing: no 3-of-5 multi-signature accounts, no 2-of-3 bug bounty sub-wallet under Community, and no governance-only Treasury spending lock.
  - Test-only extras present: fake ustable/tUSDC and qr-rewards bucket.
  - Validator count: local testnet creates 3 validators; brief plans ~30 validators (minimum 20) for mainnet genesis.
- Governance params currently in genesis (verified in node/testnet/init.sh and live local node REST API):
  - quorum: 0.334 (matches brief)
  - threshold: 0.5 (matches brief)
  - veto_threshold: 0.334 (matches brief)
  - voting_period: 300s (5 minutes — conflicts with brief's proposed 7 days / 604800s; expedited_voting_period is 120s)
  - min_deposit: 1000000000 uesi (1,000 ESI; expedited_min_deposit is 5,000 ESI; max_deposit_period is 172800s)

9. CONFLICTS WITH THIS BRIEF
- Specification v1.1 (frozen 16 Dec 2026, 33 sections): Included Track A shipment passports, Track B verified invoices, and PoA/authority governance concepts, plus different tokenomics/governance rules. Overridden by this brief (Phase 1 is core chain and ESI token only; passports, invoices, traceability, and verification move to Phase 2).
- E0 Repository Validation review hold (Founder Directive ESI-HQ-007) and E0 report-only freeze (22 Open findings F01-F22 across the E0 report, ESI-HQ-008 addendum, five-finding reconciliation supplement, and append-only erratum): Blocked E1 and GitHub pushes pending E0 sign-off. Overridden by this brief's update loop.
- Earlier governance documents and directives (ESI-Chain-Consolidated-Technical-Validation-Assignment.md, ESI-Chain-durable-remediation-plan.docx, Founder Directives 005/006/007/008, and B0 commercial viability report ESI-BD-B0-RPT-001 plus pending B0 addendum): Superseded wherever they conflict with the Dec 18, 2026 Master Brief.
- Ongoing ESI organisational readiness audit: Superseded by the Dec 18, 2026 Master Brief.
- Repository tokenomics, docs/TOKEN_ALLOCATION.md, node/testnet/allocation.json, node/testnet/init.sh, and chain/app/app_config.go: Conflict with the brief's token allocations, vesting/multi-sig pool controls, 7-day voting period, and Phase 1 minimal module list.

10. KEY FILES
- app.go and app wiring: chain/app/app.go, chain/app/app_config.go, chain/app/config.go, chain/app/esi_emission.go, chain/app/ibc.go, chain/app/genesis.go, chain/app/genesis_account.go
- Genesis files/scripts: node/testnet/allocation.json, node/testnet/init.sh, node/testnet/start.sh, node/testnet/seed-stake.sh, chain/config.yml, docs/TOKEN_ALLOCATION.md
- Custom modules: None (no chain/x/ directory; only custom logic is chain/app/esi_emission.go)
- Test folders/files: chain/app/sim_test.go, chain/app/sim_bench_test.go, chain/testutil/sample/sample.go, apps/qr-payments/test/ (plus isolated E0 test files on separate branch e0-repository-validation: chain/app/e0_validation_mint_test.go, e0validation/emission_model_test.go, e0validation/fixtures_test.go)
- CI config: .github/workflows/ci.yml

11. PROBLEMS AND QUESTIONS
- Open decisions needed before Stage 1 genesis coding:
  1. Final approval of the 1.5B ESI tokenomics table.
  2. Bug bounty pool size (inside Community) and initial 2-of-3 signers (and 3-of-5 / interim 2-of-3 pool key holders).
  3. Approach for combining governance-only Treasury control with the 1-year cliff + 3-year monthly vesting schedule (2 options to be proposed in next report).

12. PROPOSED NEXT STEPS
1. Share this Master Brief with Engineering, Project Coordinator, and Business Development, and close the superseded organisational readiness audit and B0 addendum.
2. Create branch phase2-archive with apps/qr-payments/ and mobile/, then clean them, qr-rewards, and ustable/tUSDC out of main, update ci.yml, and trim modules to the Phase 1 list.
3. Upgrade to patched Cosmos SDK and CometBFT releases, remove/harden in-place-testnet, disable unordered transactions, add go test with coverage, govulncheck, and gosec to CI, and add unit tests for ESICappedMintFn and the supply cap.
4. Capture a fresh verified local-node tx bank send and tx staking delegate transcript and deliver the next STATUS REPORT.
