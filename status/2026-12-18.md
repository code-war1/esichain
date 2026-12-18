STATUS REPORT - ÊSI CHAIN
Date: 2026-12-18 (UTC+3 / MSK) — Cycle 2 (post Steps 1-4)
Brief version followed (date at top of brief): Dec 18, 2026 (Updated)

1. REPOSITORY
- GitHub repo link and branch: https://github.com/code-war1/esichain (branches: main, phase2-archive; tag: v0.1.0-testnet)
- Last commit hash and date: efd2d419bc596dafc2f2c72c943cf94df935ae0f (2026-12-18, Docs: replace TOKEN_ALLOCATION.md with 18 Dec 2026 Master Brief tokenomics and governance params) — this report is committed directly on top.
- Is ALL code pushed to GitHub? (yes/no, and what is not): Yes. Unmodified baseline main (87aee82) + tag v0.1.0-testnet, branch phase2-archive (87aee82), Cycle 1 report (f3e661c), and all Step 3, Step 4, and Step 5 doc commits (4a709e6, cb04c3c, a99780d, efd2d41) are pushed to origin. The separate local E0 validation clone (branch e0-repository-validation at 108f4bd) remains local only and is now superseded by main's new unit tests.
- This report saved at (status/YYYY-MM-DD.md and STATUS.md, commit hash): status/2026-12-18.md and STATUS.md on main (see git log for exact commit hash of this report commit; Cycle 1 report is preserved in git history at f3e661ccf6255c05dd46c2b5e27d893044b0c3fa).
- Is the repo public, so the independent reviewer can read it? (if private, say so): Yes, https://github.com/code-war1/esichain is public.

2. VERSIONS
- Cosmos SDK, CometBFT, IBC, Go versions:
  - Cosmos SDK: v0.53.9 (upgraded from v0.53.6)
  - CometBFT: v0.38.27 (upgraded from v0.38.21; note upstream v0.38.27 tag reports "0.38.26" in node_info.version)
  - IBC (ibc-go/v10): v10.7.0 (upgraded from v10.4.0)
  - Go: 1.26.7 directive in go.mod; local build toolchain is go1.27.3 linux/amd64
  - Additional patched transitive deps bumped: golang.org/x/net v0.64.0, golang.org/x/crypto v0.60.0, github.com/ulikunitz/xz v0.5.15

3. WHAT EXISTS
- x/auth | Phase 1 | working (unordered transactions explicitly disabled: EnableUnorderedTransactions: false) | standard SDK
- x/vesting | Phase 1 | partial (module wired; genesis script rebuild with PeriodicVestingAccount awaits Step 7) | standard SDK
- x/bank | Phase 1 | working (verified live tx bank send on clean local node) | verified live + module perms test
- x/staking | Phase 1 | working (verified live tx staking delegate on clean local node) | verified live
- x/slashing | Phase 1 | working (standard SDK module; not yet stress-tested) | standard SDK
- x/distribution | Phase 1 | working (standard SDK module) | standard SDK
- x/gov | Phase 1 | partial (standard SDK module wired; 7d voting / 10,000 ESI min deposit / 50,000 ESI expedited min deposit documented in docs/TOKEN_ALLOCATION.md; genesis script update awaits Step 7) | standard SDK
- x/upgrade | Phase 1 | partial (wired; no rehearsed upgrade handler or rollback test yet) | standard SDK
- x/mint + custom ESICappedMintFn (chain/app/esi_emission.go) | Phase 1 | working (1.5B ESI hard cap, 12.5%/yr of unminted remainder, cyclomatic complexity 11 <= 15) | yes (chain/app/esi_emission_test.go, 96.7% statement coverage, -race pass)
- IBC core + transfer (ibc, ibc-transfer, 07-tendermint, 06-solomachine) | Phase 1 | partial (wired; no live relayer test yet; ICA controller/host removed) | module perms test
- Core SDK modules (genutil, consensus, params, evidence, tx) | Phase 1 | working | standard SDK
- Removed extra SDK modules (nft, group, authz, feegrant, circuit, epochs, interchain accounts/ica) | Removed from main | confirmed 0 references in app_config.go, app.go, ibc.go | verified by build + TestPhase1ModuleAccountPermissions
- node/testnet/* & node/home-node/* | Phase 1 | working (qr-rewards and ustable/tUSDC removed; full Step 7 genesis rebuild not started yet) | bash/python syntax check in CI
- apps/faucet/faucet.mjs | Phase 1 (testnet utility) | partial (Node syntax check in CI; not live-tested here) | syntax check only
- apps/qr-payments/ and mobile/ | Phase 2 | archived intact on branch phase2-archive (87aee82) and removed from main; mobile/ kept safe in phase2-archive for future phone light node | archived
- Treasury module / governance-vesting mechanism | Phase 1 (pending design pick) | not built yet (2 options proposed in Section 8 below) | n/a

4. WHAT RUNS
- Does the chain build? Does a local node start and produce blocks?
  - Build: Yes. Command: go build -o build/esichaind ./chain/cmd/esichaind (exit code 0).
  - Clean isolated local node (temporary /tmp/esi-verify-node on non-conflicting ports RPC 127.0.0.1:36657, P2P 36656, REST 31317, gRPC 39090; test keys only; stopped and deleted after test):
    - Command: build/esichaind genesis validate-genesis --home /tmp/esi-verify-node
      Output: File at /tmp/esi-verify-node/config/genesis.json is a valid genesis file
    - Command: build/esichaind status --node tcp://127.0.0.1:36657
      Output summary: network: "esi-verify-local", moniker: "verify-node", catching_up: false, voting_power: "500000", earliest_block_height: "1" (2026-12-18 17:38:23 UTC+3), latest_block_height: "3" (2026-12-18 17:38:26 UTC+3).
- Can ESI be sent and staked? Exact commands used and their output:
  - Test accounts (--keyring-backend test):
    - val0: esi17jeukt7unjd0p6gw9fy42wslqywdydtpy8p4rj (esivaloper17jeukt7unjd0p6gw9fy42wslqywdydtp72xr25)
    - recipient: esi1s08s033dnehpzhtmmz0gtk94ns8hry2pks8x3k (starting balance: 5000000000uesi)
  - 1) tx bank send (25 ESI = 25000000uesi from val0 to recipient):
    Command:
    build/esichaind tx bank send val0 esi1s08s033dnehpzhtmmz0gtk94ns8hry2pks8x3k 25000000uesi --chain-id esi-verify-local --keyring-backend test --home /tmp/esi-verify-node --node tcp://127.0.0.1:36657 --gas-prices 0.005uesi --gas auto --gas-adjustment 1.5 --broadcast-mode sync --yes -o json
    Broadcast output:
    {"height":"0","txhash":"271E3815D5DB64A30B01DABDA64D68829F180E16AAC5B86F2ECD811965DB136A","codespace":"","code":0,...}
    Command:
    build/esichaind query tx 271E3815D5DB64A30B01DABDA64D68829F180E16AAC5B86F2ECD811965DB136A --node tcp://127.0.0.1:36657 -o json
    Output summary:
    {"txhash":"271E3815D5DB64A30B01DABDA64D68829F180E16AAC5B86F2ECD811965DB136A","height":"4","code":0,"gas_wanted":"74110","gas_used":"65195"}
    Command:
    build/esichaind query bank balances esi1s08s033dnehpzhtmmz0gtk94ns8hry2pks8x3k --node tcp://127.0.0.1:36657
    Output:
    balances:
    - amount: "5025000000"
      denom: uesi
    pagination:
      total: "1"
  - 2) tx staking delegate (1,000 ESI = 1000000000uesi from recipient to val0):
    Command:
    build/esichaind tx staking delegate esivaloper17jeukt7unjd0p6gw9fy42wslqywdydtp72xr25 1000000000uesi --from recipient --chain-id esi-verify-local --keyring-backend test --home /tmp/esi-verify-node --node tcp://127.0.0.1:36657 --gas-prices 0.005uesi --gas auto --gas-adjustment 1.5 --broadcast-mode sync --yes -o json
    Broadcast output:
    {"height":"0","txhash":"7285D03527E4CD83A421A5FC902DB18AA9B2241F70885C6067509FA313D32C87","codespace":"","code":0,...}
    Command:
    build/esichaind query tx 7285D03527E4CD83A421A5FC902DB18AA9B2241F70885C6067509FA313D32C87 --node tcp://127.0.0.1:36657 -o json
    Output summary:
    {"txhash":"7285D03527E4CD83A421A5FC902DB18AA9B2241F70885C6067509FA313D32C87","height":"7","code":0,"gas_wanted":"182043","gas_used":"137084"}
    Command:
    build/esichaind query staking delegations esi1s08s033dnehpzhtmmz0gtk94ns8hry2pks8x3k --node tcp://127.0.0.1:36657
    Output:
    delegation_responses:
    - balance:
        amount: "1000000000"
        denom: uesi
      delegation:
        delegator_address: esi1s08s033dnehpzhtmmz0gtk94ns8hry2pks8x3k
        shares: "1000000000.000000000000000000"
        validator_address: esivaloper17jeukt7unjd0p6gw9fy42wslqywdydtp72xr25
    pagination:
      total: "1"

5. PHASE 2 CODE FOUND
- Status: Complete.
  - Branch phase2-archive created directly from unmodified baseline 87aee8201936bd547667150ce1917e3b934c6aed and pushed to origin, preserving apps/qr-payments/ and mobile/ untouched (mobile/ stays safe there for the future phone light node).
  - On main (commit 4a709e6): removed apps/qr-payments/ and mobile/; removed qr-rewards and test_only_extra (ustable/tUSDC) from node/testnet/allocation.json and node/testnet/init.sh; updated .github/workflows/ci.yml, README.md, NOTICE, docs/RUN_A_NODE.md, and docs/VALIDATOR_GUIDE.md; trimmed Cosmos SDK modules by removing nft, group, authz, feegrant, circuit, epochs, and interchain accounts (ica controller + host).
  - Remaining Phase 2 code on main: None.

6. SECURITY
- Any real keys, mnemonics or passwords anywhere? (must be none): None. Final secret scan passed before pushing 87aee82, and no keys, mnemonics, passwords, coverage.out, or binaries are committed on main or phase2-archive. Only test keys (--keyring-backend test) were used in the isolated /tmp/esi-verify-node test, which was stopped and deleted immediately after verification.
- Results of go test, govulncheck, gosec:
  - go test -race -coverprofile=coverage.out -count=1 ./...: PASS (exit code 0)
    - github.com/code-war1/esichain/chain/app: ok (1.274s, 19.5% package statement coverage)
    - ESICappedMintFn (chain/app/esi_emission.go:23): 96.7% statement coverage (only uncovered line is k.Minter.Set store-write error), cyclomatic complexity = 11 (<= 15 limit)
    - Repo total statement coverage: 8.4% (cmd/docs/sample packages currently 0.0%)
  - gosec ./chain/...: PASS (exit code 0, Files: 15, Lines: 1998, Nosec: 0, Issues: 0). Fixed all 6 initial findings in scaffolded chain/cmd/esichaind/cmd/testnet_multi_node.go (G404 math/rand -> crypto/rand, G301 0o755 -> 0o750, G306 0o644 -> 0o600, G304 os.OpenRoot).
  - govulncheck ./... (govulncheck@v1.11.0, DB 2026-12-16): exit code 3 — 12 remaining advisories, 0 in ESI Chain's own code:
    - 7 Go stdlib go1.27.3 advisories (fixed in go1.27.4/go1.27.5): GO-2026-7052, GO-2026-7051, GO-2026-7049, GO-2026-7039, GO-2026-7038, GO-2026-7037, GO-2026-6859.
    - 5 upstream transitive Cosmos SDK/IBC module advisories: GO-2026-5932 (golang.org/x/crypto/openpgp@v0.1.0-deprecated, Fixed in: N/A), GO-2026-5058 (github.com/hashicorp/go-getter@v1.7.8, Fixed in: v1.8.6), and GO-2026-4508 / GO-2026-4315 / GO-2026-4314 (github.com/ethereum/go-ethereum@v1.15.11 p2p DoS; ESI Chain does not run go-ethereum p2p).
- Anything marked SECURITY since the last report:
  - SECURITY (cb04c3c): Upgraded to patched Cosmos SDK v0.53.9, CometBFT v0.38.27, IBC-go v10.7.0, plus golang.org/x/net v0.64.0, golang.org/x/crypto v0.60.0, github.com/ulikunitz/xz v0.5.15.
  - SECURITY (a99780d): Deleted chain/cmd/esichaind/cmd/testnet.go and unregistered NewInPlaceTestnetCmd() so in-place-testnet is completely absent from release builds (verified: ./build/esichaind in-place-testnet -> unknown command "in-place-testnet" for "esichaind").
  - SECURITY (a99780d): Disabled unordered transactions (EnableUnorderedTransactions: false in chain/app/app_config.go).
  - SECURITY (a99780d): Added unit tests for ESICappedMintFn, 1.5B supply cap, and Phase 1 minter permissions (chain/app/esi_emission_test.go); fixed all 6 gosec findings; added go test -race with coverage, gosec, and govulncheck to .github/workflows/ci.yml.

7. CHANGES SINCE LAST REPORT
- Step 1 (GitHub push):
  - Pushed unmodified baseline 87aee8201936bd547667150ce1917e3b934c6aed + tag v0.1.0-testnet to https://github.com/code-war1/esichain.
  - f3e661ccf6255c05dd46c2b5e27d893044b0c3fa — Add 2026-12-18 status report (status/2026-12-18.md and STATUS.md).
- Step 2 (Team alignment & closures):
  - Shared updated Dec 18, 2026 Master Brief with Engineering (whole brief), ESI Project Coordinator (whole brief), and Business Development (Legal/business notes + Bug bounty programme).
  - Closed the ESI organisational readiness audit and the pending B0 addendum as superseded by the Dec 18, 2026 Master Brief.
- Step 3 (Phase 2 archive & Phase 1 cleanup):
  - Branch phase2-archive pushed at 87aee8201936bd547667150ce1917e3b934c6aed (preserving apps/qr-payments/ and mobile/).
  - 4a709e6669fd5a08ecc350132655c98f336ca302 — Phase 1 cleanup: archive Phase 2 apps/mobile, clean testnet config, trim SDK modules.
- Step 4 (Security upgrades, hardening, tests, CI):
  - cb04c3c62455b97802b24388f857db1d7a7c7650 — SECURITY: upgrade Cosmos SDK v0.53.9, CometBFT v0.38.27, IBC-go v10.7.0.
  - a99780d07b40f037729754b9ee0838242f7da613 — SECURITY: remove in-place-testnet, disable unordered txs, add ESICappedMintFn tests, fix gosec findings, add security CI.
- Step 5 (Docs):
  - efd2d419bc596dafc2f2c72c943cf94df935ae0f — Docs: replace TOKEN_ALLOCATION.md with 18 Dec 2026 Master Brief tokenomics and governance params.

8. TOKENOMICS AND GENESIS IN CODE
- Max supply, denom and decimals:
  - Max supply: 1,500,000,000 ESI (1,500,000,000,000,000 uesi enforced by ESICappedMintFn).
  - Denom: base uesi, display esi (symbol ESI), 6 decimals confirmed.
- Documentation (docs/TOKEN_ALLOCATION.md, commit efd2d41):
  - Retired old table and replaced with the brief's exact 1.5B ESI tokenomics table (Ecosystem development 20% / 300M, Staking emissions 20% / 300M, Treasury 16% / 240M, Community 14% / 210M, Investor reserve 10% / 150M, Founder grant 8% / 120M, Validator delegation 8% / 120M, Liquidity reserve 4% / 60M) and confirmed governance params (quorum 0.334, threshold 0.5, veto_threshold 0.334, voting_period 604800s / 7 days, min_deposit 10,000 ESI, expedited_min_deposit 50,000 ESI).
- Genesis script currently in code (node/testnet/allocation.json + node/testnet/init.sh):
  - Step 7 genesis rebuild has NOT started yet (per instruction to start after Steps 1-4). Only Step 3 cleanup was applied: qr-rewards (1.7M ESI) folded into community (361.7M ESI, keeping 1.2B genesis total) and fake ustable/tUSDC removed. Allocations, periodic vesting, multi-sig pools, and 7-day / 10,000 ESI gov params will be rebuilt in Step 7 using test keys only.
- Treasury design proposal (Step 6 — NOT built yet; 2 options for combining governance-only spending with 1-year cliff + 3-year monthly vesting for 240M ESI):
  - Note: In Cosmos SDK v0.53, x/gov is a ModuleAccount and cannot simultaneously be a PeriodicVestingAccount at the same address.
  - Option A (Recommended): Minimal Custom x/treasury Governance-Controlled Vesting Module
    - Design: Genesis places 240,000,000 ESI into a dedicated treasury module account (no private key exists; arbitrary sends blocked). A small custom x/treasury module (~150 LOC) stores the genesis schedule (12-month cliff + 36 monthly tranches of 6,666,666.666667 ESI with dust remainder in month 36) and total_spent. Only x/gov authority can execute MsgSpendTreasury, which enforces amount <= vested(block_time) - total_spent and transfers via bankKeeper.SendCoinsFromModuleToAccount.
    - Pros: True zero-key, consensus-enforced governance-only custody; cliff and monthly release caps cannot be bypassed by any key holder; locked Treasury tokens cannot be delegated to skew staking/governance votes; small auditable surface easily 100% branch-tested at complexity <= 15.
    - Cons: Adds one small custom Cosmos module (proto + keeper + genesis wiring) to maintain across SDK upgrades and include in the pre-mainnet audit.
    - Security risks: Bug in vesting math, timestamp handling, or authority check could freeze or over-release funds (mitigated by 100% branch tests + independent audit); >50% stake governance capture can still spend already-vested funds or pass an x/upgrade proposal (inherent to on-chain governance).
  - Option B (Zero Custom Code): Standard PeriodicVestingAccount + x/distribution Community Pool
    - Design: Genesis places 240,000,000 ESI into a standard x/auth/vesting PeriodicVestingAccount (12-month cliff + 36 equal monthly unlocks) controlled by a multi-sig address (e.g., 3-of-5). Each month after unlock, signers submit MsgFundCommunityPool to sweep unlocked funds into x/distribution's Community Pool; spending happens only via x/gov MsgCommunityPoolSpend proposals.
    - Pros: Zero custom Go/proto code to write, maintain, or audit; uses 100% standard Phase 1 SDK modules.
    - Cons: Requires ongoing manual monthly multi-sig transactions to sweep unlocked tranches; co-mingles Treasury funds with community_tax inflows in the Community Pool; governance-only custody is enforced by multi-sig policy rather than consensus.
    - Security risks: Multi-sig custody/collusion risk (once a monthly tranche unlocks, signers technically hold bank.MsgSend authority to divert it before sweeping); delegation/governance-capture risk (Cosmos PeriodicVestingAccount allows delegating locked tokens, letting signers stake 240M ESI / 16% of max supply to influence votes); operational liveness risk if signers lose keys or stall sweeps.

9. CONFLICTS WITH THIS BRIEF
- Earlier holds/audits/documents (Specification v1.1, E0 review hold ESI-HQ-007, organisational readiness audit, B0 addendum): All closed/superseded and communicated to Engineering, Project Coordinator, and Business Development.
- Remaining code-vs-brief gap (expected until Step 7 & Step 6 decision): node/testnet/allocation.json and node/testnet/init.sh still carry the pre-brief genesis buckets, plain unlocked accounts, and 300s/1,000 ESI testnet gov params until Step 7 genesis rebuild runs; Treasury mechanism awaits Founder decision on Option A vs Option B.

10. KEY FILES
- app.go and app wiring: chain/app/app.go, chain/app/app_config.go, chain/app/config.go, chain/app/esi_emission.go, chain/app/ibc.go, chain/app/genesis.go, chain/app/genesis_account.go
- Genesis & tokenomics files: docs/TOKEN_ALLOCATION.md (updated to brief), node/testnet/allocation.json, node/testnet/init.sh, node/testnet/start.sh, node/testnet/seed-stake.sh, chain/config.yml
- Custom modules: None (no chain/x/ directory; only custom chain logic is chain/app/esi_emission.go)
- Test folders/files: chain/app/esi_emission_test.go (new), chain/app/sim_test.go, chain/app/sim_bench_test.go, chain/testutil/sample/sample.go
- CLI commands: chain/cmd/esichaind/cmd/commands.go, chain/cmd/esichaind/cmd/testnet_multi_node.go (chain/cmd/esichaind/cmd/testnet.go deleted)
- CI config: .github/workflows/ci.yml

11. PROBLEMS AND QUESTIONS
- CI note (govulncheck): .github/workflows/ci.yml now runs govulncheck ./... on every push/PR, which currently exits 3 due to 7 Go 1.27.3 stdlib advisories (fixed in Go 1.27.5) and 5 upstream transitive Cosmos SDK/IBC deps (including openpgp@v0.1.0-deprecated with Fixed in: N/A). None are in ESI Chain's own code. In CI, we can bump the Go runner to 1.27.5 (eliminating the 7 stdlib hits), while the 5 upstream transitive advisories remain visible until upstream Cosmos SDK/IBC removes them.
- Minor observations: (1) Upstream CometBFT v0.38.27 reports "0.38.26" in node_info.version; (2) bytedance/sonic logs a harmless stderr fallback warning to encoding/json on Go 1.27.3; (3) clean-node CLI txs needed --gas-adjustment 1.5 (1.3 ran out of gas on first bank send).
- Decisions needed from Founder:
  1. Treasury (Step 6): Approve Option A (minimal custom x/treasury module — recommended) or Option B (PeriodicVestingAccount + Community Pool)?
  2. Step 7 go-ahead: Confirm ready to begin Step 7 genesis rebuild (allocations, 12m cliff + 36m monthly periodic vesting, 3-of-5 multi-sig pools, 2-of-3 bounty sub-wallet, 7-day voting / 10,000 ESI min deposit / 50,000 ESI expedited min deposit) using test keys only.
  3. Open brief questions still pending before mainnet genesis: bug bounty pool size (inside Community), private bug-reporting channel, exact early release rules for Community and Validator delegation, and approval of staged investor rounds (3% / 4% / 3%).

12. PROPOSED NEXT STEPS
1. Await independent reviewer check of Steps 1-4 on https://github.com/code-war1/esichain and Founder decision on Treasury Option A vs Option B.
2. Execute Step 7: rebuild genesis scripts (node/testnet/allocation.json and node/testnet/init.sh) to match the Dec 18, 2026 Master Brief (exact 1.5B ESI allocations, periodic vesting accounts, 3-of-5 multi-sig pools, 2-of-3 bounty sub-wallet, 7-day voting / 10,000 ESI min deposit / 50,000 ESI expedited min deposit) using test keys only, and verify end-to-end on a clean local node.
3. Implement the chosen Treasury option (if Option A, write minimal x/treasury with 100% branch tests and complexity <= 15).
4. Bump CI Go version to 1.27.5 to clear the 7 stdlib govulncheck advisories and track upstream Cosmos SDK/IBC fixes for the remaining 5 transitive advisories.
