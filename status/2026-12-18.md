STATUS REPORT - ÊSI CHAIN
Date: 2026-12-18 (UTC+3 / MSK) — Cycle 3 (post Step 7 genesis rebuild & CI Go 1.27.5)
Brief version followed (date at top of brief): Dec 18, 2026 (Updated)

1. REPOSITORY
- GitHub repo link and branch: https://github.com/code-war1/esichain (branches: main, phase2-archive; tag: v0.1.0-testnet)
- Last commit hash and date: c758589b6646adba23b862a87d202be7d28cbf86 (2026-12-18, CI: bump Go runner to 1.27.5 and add verify-genesis.py syntax check) — this report is committed directly on top.
- Is ALL code pushed to GitHub? (yes/no, and what is not): Yes. All work through Step 7 (a856106) and CI Go 1.27.5 bump (c758589) is pushed to origin/main; phase2-archive remains intact at 87aee82.
- This report saved at (status/YYYY-MM-DD.md and STATUS.md, commit hash): status/2026-12-18.md and STATUS.md on main (Cycle 1 preserved in git history at f3e661c; Cycle 2 preserved at ab75b97).
- Is the repo public, so the independent reviewer can read it? (if private, say so): Yes, https://github.com/code-war1/esichain is public.

2. VERSIONS
- Cosmos SDK, CometBFT, IBC, Go versions:
  - Cosmos SDK: v0.53.9
  - CometBFT: v0.38.27 (upstream tag reports "0.38.26" in node_info.version)
  - IBC (ibc-go/v10): v10.7.0
  - Go: 1.26.7 directive in go.mod; CI runner bumped to stable go1.27.5; local box toolchain is go1.27.3 linux/amd64
  - Patched transitive deps: golang.org/x/net v0.64.0, golang.org/x/crypto v0.60.0, github.com/ulikunitz/xz v0.5.15

3. WHAT EXISTS
- x/auth | Phase 1 | working (EnableUnorderedTransactions: false) | standard SDK
- x/vesting | Phase 1 | working (4 PeriodicVestingAccounts wired in node/testnet/init.sh and verified live on clean local node) | verified by validate-genesis + verify-genesis.py + live query auth account
- x/bank | Phase 1 | working (verified live tx bank send on rebuilt genesis) | verified live + module perms test
- x/staking | Phase 1 | working (verified live tx staking delegate + live 3-of-5 multisig seed-stake.sh delegation) | verified live
- x/slashing | Phase 1 | working | standard SDK
- x/distribution | Phase 1 | working | standard SDK
- x/gov | Phase 1 | working (confirmed params live in rebuilt genesis: 7d voting, 10,000 ESI min deposit, 50,000 ESI expedited min deposit, 0.334/0.5/0.334) | verified live via query gov params
- x/upgrade | Phase 1 | partial (wired; upgrade rehearsal not yet run) | standard SDK
- x/mint + ESICappedMintFn (chain/app/esi_emission.go) | Phase 1 | working (1.5B ESI hard cap, 12.5%/yr remainder, cyclomatic complexity 11 <= 15) | yes (chain/app/esi_emission_test.go, 96.7% statement coverage, -race pass)
- IBC core + transfer (ibc, ibc-transfer, 07-tendermint, 06-solomachine) | Phase 1 | partial (wired; no live relayer test yet; ICA removed) | module perms test
- Core SDK modules (genutil, consensus, params, evidence, tx) | Phase 1 | working | standard SDK
- Removed extra SDK modules (nft, group, authz, feegrant, circuit, epochs, ica) | Removed from main | confirmed 0 references | verified
- node/testnet/allocation.json, init.sh, seed-stake.sh, verify-genesis.py | Phase 1 | working (rebuilt to match Dec 18 Master Brief: exact 1.2B genesis + 300M mint reserve, 4 PeriodicVestingAccounts, 3-of-5 multisig pools, 2-of-3 bounty sub-wallet, confirmed gov params, test keys only) | verified by validate-genesis + verify-genesis.py + live node run + CI syntax check
- apps/qr-payments/ and mobile/ | Phase 2 | archived intact on branch phase2-archive (87aee82) | archived
- Treasury (Step 6) | Pending Founder decision (Option A vs Option B) | NOT built yet (240M ESI held in treasury-placeholder PeriodicVestingAccount until decision) | n/a

4. WHAT RUNS
- Rebuilt genesis validation & clean isolated local node (/tmp/esi-step7-verify on ports 36657/36656/31317/39090; test keys only; stopped and deleted after test):
  - Both 3-validator and 1-validator init.sh runs passed:
    - esichaind genesis validate-genesis (exit 0)
    - node/testnet/verify-genesis.py --bin ./build/esichaind (exit 0)
- Live queries on the rebuilt-genesis local node:
  - query gov params:
    voting_period: "168h0m0s" (604800s), expedited_voting_period: "24h0m0s" (86400s), min_deposit: 10000000000uesi (10,000 ESI), expedited_min_deposit: 50000000000uesi (50,000 ESI), quorum: 0.334, threshold: 0.5, veto_threshold: 0.334.
  - query auth account <founder> (esi1mr2w539rfpmttrtxeacfceaxwcglrqk6gx4448):
    @type: "/cosmos.vesting.v1beta1.PeriodicVestingAccount", original_vesting: 120000000000000uesi (120M ESI), start_time: "1829141327" (genesis + 31,536,000s = 1-year cliff), end_time: "1923749327" (genesis + 4 years), 36 periods of length "2628000" (period 0: 3333333333333uesi, period 35: 3333333333345uesi).
- Live transactions on the rebuilt-genesis local node:
  - 1) tx bank send (faucet -> val0, 1000000uesi):
    txhash: 2778F8639844309346FD16B84E634733EF5074659E1F0D03026A869B3F6F8D39, height: "3", code: 0, gas_wanted: "94029", gas_used: "78507".
  - 2) tx staking delegate (faucet -> val0, 5000000uesi):
    txhash: 34225BFF78B9167E52A7E79B920EBEFBDD6F6639902A2681F6C80202CF70154A, height: "6", code: 0, gas_wanted: "162379", gas_used: "124140".
  - 3) Live 3-of-5 multisig seed-stake.sh delegation (validator-delegation signed by valdel-signer-1..3 -> val0, 30000000000000uesi = 30M ESI):
    txhash: 5229E857CF6ECB45A1F4BA92E61DB956D708077E511B7CA3C7D6EFA78C5CDC0F, code: 0.

5. PHASE 2 CODE FOUND
- None on main. apps/qr-payments/ and mobile/ remain safely archived on branch phase2-archive (87aee82).

6. SECURITY
- Any real keys, mnemonics or passwords anywhere? (must be none): None. All genesis signers, validators, and founder accounts created by node/testnet/init.sh use --keyring-backend test only, and temporary /tmp/esi-step7-verify was deleted after verification.
- Results of go test, govulncheck, gosec:
  - go test -race -coverprofile=coverage.out -count=1 ./...: PASS (exit 0; ESICappedMintFn 96.7% statement coverage, cyclomatic complexity 11 <= 15).
  - gosec ./chain/...: PASS (exit 0, 0 issues).
  - govulncheck ./...: CI Go runner bumped to stable go1.27.5 (commit c758589), clearing the 7 Go 1.27.3 stdlib advisories in CI; 5 upstream transitive Cosmos SDK/IBC advisories remain (0 in ESI Chain's own code).
- Anything marked SECURITY since the last report:
  - No new SECURITY code changes in Step 7; CI upgraded to stable go1.27.5 to eliminate the 7 Go stdlib advisories in GitHub Actions.

7. CHANGES SINCE LAST REPORT
- a85610639426474feffd8f77071821362a15bdda — Step 7: rebuild testnet genesis scripts for 18 Dec 2026 Master Brief (node/testnet/allocation.json, node/testnet/init.sh, node/testnet/seed-stake.sh, node/testnet/verify-genesis.py).
- c758589b6646adba23b862a87d202be7d28cbf86 — CI: bump Go runner to 1.27.5 and add verify-genesis.py syntax check (.github/workflows/ci.yml).

8. TOKENOMICS AND GENESIS IN CODE
- Max supply, denom and decimals: 1,500,000,000 ESI (1,500,000,000,000,000 uesi), 6 decimals (uesi).
- Every genesis allocation now generated by node/testnet/init.sh + node/testnet/allocation.json (test keys only, 0 unassigned):
  - ecosystem-development (20%): 300,000,000 ESI (300000000000000uesi) | 3-of-5 multisig (eco-signer-1..5) | PeriodicVestingAccount (1y cliff + 36 monthly unlocks)
  - treasury-placeholder (16%): 240,000,000 ESI (240000000000000uesi) | single test placeholder (PENDING Step 6: Option A x/treasury vs Option B PeriodicVestingAccount + Community Pool) | PeriodicVestingAccount (1y cliff + 36 monthly unlocks)
  - community (14% bucket = 210,000,000 ESI total):
    - community: 190,000,000 ESI (190000000000000uesi) | 3-of-5 multisig (comm-signer-1..5) | BaseAccount
    - bounty-pool: 10,000,000 ESI (10000000000000uesi, configurable via ESI_BOUNTY_POOL_ESI) | 2-of-3 multisig (bounty-signer-1..3) | BaseAccount
    - faucet (local testnet): 10,000,000 ESI (10000000000000uesi) | single test key | BaseAccount
  - investor-reserve (10%): 150,000,000 ESI (150000000000000uesi) | 3-of-5 multisig (inv-signer-1..5) | PeriodicVestingAccount (1y cliff + 36 monthly unlocks)
  - founder (8%): 120,000,000 ESI (120000000000000uesi) | single founder test key | PeriodicVestingAccount (1y cliff + 36 monthly unlocks)
  - validator-delegation (8% bucket = 120,000,000 ESI total):
    - validator-delegation: 116,700,000 ESI (116700000000000uesi) | 3-of-5 multisig (valdel-signer-1..5) | BaseAccount
    - val0, val1, val2 (local bootstrap): 1,100,000 ESI each = 3,300,000 ESI (1,000,000 ESI each bonded via gentx) | single test keys | BaseAccount
  - liquidity-reserve (4%): 60,000,000 ESI (60000000000000uesi) | 3-of-5 multisig (liq-signer-1..5) | BaseAccount
  - Genesis total (80%): 1,200,000,000 ESI (1200000000000000uesi) across 12 accounts (4 PeriodicVestingAccounts, 8 BaseAccounts).
  - Staking emissions (20%, not minted at genesis): 300,000,000 ESI emitted by x/mint (ESICappedMintFn) up to 1.5B hard cap.
- Vesting schedule math (verified against Cosmos SDK v0.53.9 PeriodicVestingAccount.Validate()):
  - start_time = genesis_unix + 31,536,000s (exact 365-day cliff with 0 unlocked during year 1).
  - 36 positive monthly periods of length 2,628,000s (exact 365*86400/12; 36 periods = 94,608,000s = exact 3 years; end_time = genesis + 4 years). Dust remainder goes in period #36 so sum == exact original_vesting.
- Governance params in genesis (verified live): quorum 0.334, threshold 0.5, veto_threshold 0.334, voting_period 604800s (7 days), expedited_voting_period 86400s (1 day), min_deposit 10,000 ESI, expedited_min_deposit 50,000 ESI.

9. CONFLICTS WITH THIS BRIEF
- None in core chain or genesis math. Remaining intentional placeholders awaiting Founder decisions:
  - Treasury (240M ESI) uses treasury-placeholder until Founder selects Option A (minimal custom x/treasury) vs Option B (PeriodicVestingAccount + Community Pool).
  - Bug bounty pool defaults to 10,000,000 ESI (configurable via ESI_BOUNTY_POOL_ESI) until Founder sets the final pool size.
  - All multi-sig signers and founder keys are test-only until Founder names the real key holders.

10. KEY FILES
- app.go and app wiring: chain/app/app.go, chain/app/app_config.go, chain/app/config.go, chain/app/esi_emission.go, chain/app/ibc.go, chain/app/genesis.go, chain/app/genesis_account.go
- Genesis & tokenomics files: docs/TOKEN_ALLOCATION.md, node/testnet/allocation.json, node/testnet/init.sh, node/testnet/seed-stake.sh, node/testnet/verify-genesis.py (new), node/testnet/start.sh, chain/config.yml
- Custom modules: None (no chain/x/ directory)
- Test folders/files: chain/app/esi_emission_test.go, chain/app/sim_test.go, chain/app/sim_bench_test.go, chain/testutil/sample/sample.go
- CI config: .github/workflows/ci.yml

11. PROBLEMS AND QUESTIONS
- Decisions needed from Founder before building Treasury or moving to Stage 2 (private testnet):
  1. Treasury (Step 6): Pick Option A (minimal custom x/treasury governance-controlled vesting module — recommended) or Option B (PeriodicVestingAccount + x/distribution Community Pool).
  2. Open brief questions: exact bug bounty pool size (currently 10M ESI placeholder inside Community), private bug-reporting channel, exact early release rules for Community and Validator delegation, approval of staged investor rounds (3% / 4% / 3%), and real multi-sig key holders when ready for Stage 2/mainnet.

12. PROPOSED NEXT STEPS
1. Await independent reviewer check of Steps 1-7 on https://github.com/code-war1/esichain and Founder's choice of Treasury Option A vs Option B.
2. Implement the chosen Treasury option (if Option A, build minimal x/treasury with 100% branch tests and cyclomatic complexity <= 15, and wire it into node/testnet/init.sh replacing treasury-placeholder).
3. Prepare Stage 2 private testnet (3-5 validators, 30-day stability test, x/upgrade and slashing rehearsals, and gas/state-growth/cost measurements).
