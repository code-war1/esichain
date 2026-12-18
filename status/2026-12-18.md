STATUS REPORT - ÊSI CHAIN
Date: 2026-12-18 (UTC+3 / MSK) — Cycle 4 (L3, L4, L5 DRAFT, L10, L12 + Stage 2 & L1/L2/L6/L7/L8 Proposals)
Brief version followed (date at top of brief): Dec 18, 2026 (Updated — with Loopholes L1-L14 & Launch Gates)

1. REPOSITORY
- GitHub repo link and branch: https://github.com/code-war1/esichain (branches: main, phase2-archive; tag: v0.1.0-testnet)
- Last commit hash and date: 6bd8ef5eb453eaa9900569d3dfb29c3b3790541f (2026-12-18, L12: harden faucet + unit tests in CI) — this report is committed directly on top.
- Is ALL code pushed to GitHub? (yes/no, and what is not): Yes. All Cycle 4 code commits (682cd4f, 2956cef, f27d418, 6bd8ef5) are pushed to origin/main; phase2-archive remains intact at 87aee82.
- This report saved at (status/YYYY-MM-DD.md and STATUS.md, commit hash): status/2026-12-18.md and STATUS.md on main (Cycles 1-3 preserved in git history at f3e661c, ab75b97, a0f7a8b).
- Is the repo public, so the independent reviewer can read it? (if private, say so): Yes, https://github.com/code-war1/esichain is public.

2. VERSIONS
- Cosmos SDK, CometBFT, IBC, Go versions:
  - Cosmos SDK: v0.53.9
  - CometBFT: v0.38.27 (upstream tag reports "0.38.26" in node_info.version)
  - IBC (ibc-go/v10): v10.7.0
  - Go: 1.26.7 directive in go.mod; CI runner on stable go1.27.5; local box toolchain is go1.27.3 linux/amd64
  - Patched transitive deps: golang.org/x/net v0.64.0, golang.org/x/crypto v0.60.0, github.com/ulikunitz/xz v0.5.15

3. WHAT EXISTS
- x/auth | Phase 1 | working (EnableUnorderedTransactions: false) | standard SDK
- x/vesting | Phase 1 | working (4 PeriodicVestingAccounts incl. 3-of-5 multisig Treasury Option B) | verified by validate-genesis + verify-genesis.py + live node
- x/bank | Phase 1 | working | verified live + module perms test
- x/staking | Phase 1 | working | verified live + 3-of-5 multisig seed-stake.sh
- x/slashing | Phase 1 | working (split into testnet vs mainnet.DRAFT profiles) | verified in genesis profiles
- x/distribution | Phase 1 | working (community pool target for Treasury Option B MsgFundCommunityPool sweep) | verified by treasury-sweep.sh generate + verify
- x/gov | Phase 1 | working (7d voting, 10,000 ESI min deposit, 50,000 ESI expedited min deposit, 0.334/0.5/0.334) | verified live
- x/upgrade | Phase 1 | partial (wired; upgrade rehearsal planned in Stage 2) | standard SDK
- x/mint + ESICappedMintFn (chain/app/esi_emission.go) | Phase 1 | working (L3: 1.5B ESI EVER minted cap persisted in x/mint KVStore prefix 0xE5; burned ESI is never re-minted; 12.5%/yr remainder; cyclomatic complexity 13 <= 15) | yes (chain/app/esi_emission_test.go: ESICappedMintFn 97.4%, helpers 100%, burn & persistence tests pass with -race)
- IBC core + transfer (ibc, ibc-transfer, 07-tendermint, 06-solomachine) | Phase 1 | partial (wired; ICA removed; L8 rate-limit middleware proposed) | module perms test
- Core SDK modules (genutil, consensus, params, evidence, tx) | Phase 1 | working | standard SDK
- Removed extra SDK modules (nft, group, authz, feegrant, circuit, epochs, ica) | Removed from main | confirmed 0 references | verified
- Treasury Option B (L4): 240M ESI PeriodicVestingAccount controlled by 3-of-5 multisig (treasury-signer-1..5, test keys) + node/testnet/treasury-sweep.sh (strictly MsgFundCommunityPool only) + docs/TREASURY_SWEEP_PROCEDURE.md + verify-genesis.py check | Phase 1 | working (no custom x/treasury built) | verified
- Parameter profiles (L5): node/profiles/testnet.json and node/profiles/mainnet.DRAFT.json (marked DRAFT) wired into init.sh (ESI_PROFILE) and verify-genesis.py (--profile) | Phase 1 | working | verified for both profiles
- Hardened faucet (L12): apps/faucet/faucet.mjs (ignores x-forwarded-for unless TRUSTED_PROXY_IPS matches remoteAddress; strict FAUCET_ALLOWED_ORIGINS CORS allowlist; rolling per-address daily limit; removed stale ustable) + apps/faucet/faucet.test.mjs | Phase 1 | working | yes (6/6 node:test passing locally & in CI)
- apps/qr-payments/ and mobile/ | Phase 2 | archived intact on branch phase2-archive (87aee82) | archived

4. WHAT RUNS
- Local verification (all passing on 6bd8ef5):
  - go build -o build/esichaind ./chain/cmd/esichaind: PASS
  - go test -race -coverprofile=coverage.out -count=1 ./...: PASS (chain/app 1.336s; ESICappedMintFn 97.4%, GetTotalEverMinted/SetTotalEverMinted/loadOrInitTotalEverMinted 100.0%, cyclomatic complexity 13 <= 15)
  - gosec ./chain/...: PASS (15 files, 2058 lines, 0 issues)
  - node --check apps/faucet/faucet.mjs && node --test apps/faucet/faucet.test.mjs: PASS (6/6 tests)
  - ESI_PROFILE=testnet init.sh + validate-genesis + verify-genesis.py: PASS (unbonding=600s, signed_blocks_window=1000, voting_period=604800s, 7 multisigs incl. Treasury 3-of-5, 4 PeriodicVestingAccounts, 1.2B ESI exact)
  - ESI_PROFILE=mainnet.DRAFT init.sh + validate-genesis + verify-genesis.py: PASS (unbonding=1814400s, signed_blocks_window=10000, voting_period=604800s, DRAFT banner shown)
  - treasury-sweep.sh generate --amount 1000000: PASS (generated and self-verified MsgFundCommunityPool unsigned tx from 3-of-5 treasury multisig)
- Live Block-Time Measurement (L10) & L3 Live Transactions:
  - Isolated 1-validator node running new L3 binary (timeout_commit=2s; /tmp/esi-cycle4-verify cleaned up after run):
    - height 2 (18:30:35.336 MSK) -> height 22 (18:31:15.421 MSK): 40.0852s over 20 blocks = average 2.0043 s/block (implied blocks_per_year = 15,734,475 vs configured 15,768,000, -0.21%).
    - Live tx bank send (faucet -> val0, 1,000,000 uesi): txhash=67807E7E7C21E0C2D9CC245E65FA7E6B65C986B7E0AB7A9D104B099312772705, height=23, code=0.
    - Live tx staking delegate (val0 -> val0 oper, 500,000 uesi): txhash=F57C055EFA06F952CEE2A7B950DD054A827AEEEB51F6D0E65FCCDD89A5FCC4EE, height=25, code=0.
    - Post-tx live supply: 1,200,000,061,834,080 uesi (~61.834080 ESI minted across ~26 blocks), live inflation 0.031249992258353638 (~3.125%).
  - Existing local 3-validator testnet (127.0.0.1:26657, read-only):
    - Continuous 20 blocks (h=18145..18165, 18:30:53.951 MSK -> 18:31:39.805 MSK): 45.8547s = average 2.2927 s/block (implied blocks_per_year = 13,754,747, -12.8% vs configured 15,768,000).
    - Takeaway: Multi-validator consensus adds ~0.29s/block even on localhost; across 20-30 geo-distributed validators, expect ~2.5-3.5s/block. Keep 15768000 for local testnet and recalibrate blocks_per_year in mainnet.DRAFT.json using the 60-day Stage 2 private testnet and 90-day public testnet averages.
- Latest GitHub Actions Run on main (Item 6):
  - URL: https://github.com/code-war1/esichain/actions/runs/50325885936
  - Commit: 6bd8ef5eb453eaa9900569d3dfb29c3b3790541f
  - Overall result: FAIL (completed / failure)
  - Per-job breakdown:
    - Check the Node apps: PASS (node --check + 6/6 faucet unit tests)
    - Check shell scripts: PASS (bash -n incl. treasury-sweep.sh + py_compile incl. verify-genesis.py)
    - Build, test, and security checks: FAIL solely on Step #10 Vulnerability scan (govulncheck, exit 3) due to 5 upstream transitive advisories in 3 Cosmos SDK/IBC modules (Go 1.27.5 cleared all 7 previous stdlib advisories; go mod verify, go build, go vet, go test -race -coverprofile, and gosec all PASSED; Step #11 arm64 cross-compile was skipped because Step #10 failed).

5. PHASE 2 CODE FOUND
- None on main. apps/qr-payments/ and mobile/ remain safely archived on branch phase2-archive (87aee82).

6. SECURITY
- Any real keys, mnemonics or passwords anywhere? (must be none): None. All genesis signers, treasury signers (treasury-signer-1..5), validators, and founder accounts use --keyring-backend test only, and temporary /tmp/esi-cycle4-verify was deleted after verification.
- Results of go test, govulncheck, gosec, faucet tests:
  - go test -race -coverprofile=coverage.out -count=1 ./...: PASS (ESICappedMintFn 97.4%, helpers 100%, complexity 13 <= 15).
  - gosec ./chain/...: PASS (0 issues).
  - node --test apps/faucet/faucet.test.mjs: PASS (6/6).
  - govulncheck ./... (CI run 50325885936 on Go 1.27.5): 0 Go stdlib advisories, 0 ESI Chain code advisories; 5 upstream transitive Cosmos SDK/IBC advisories remain (tracked under L11).
- Anything marked SECURITY since the last report:
  - L3: total_ever_minted persisted in x/mint KVStore (prefix 0xE5) so burned ESI can never be re-minted above 1.5B ESI.
  - L4: Treasury Option B locked behind 3-of-5 multisig PeriodicVestingAccount + treasury-sweep.sh rejecting any message other than MsgFundCommunityPool.
  - L5: Production unbonding/slashing/jailing values isolated in mainnet.DRAFT.json.
  - L12: Faucet X-Forwarded-For spoofing, wildcard CORS, and unlimited per-address drain closed and unit-tested in CI.

7. CHANGES SINCE LAST REPORT
- 682cd4fdc06cde2c8b6cb671ed3652d9f4bd5bfd — L4: Treasury Option B 3-of-5 multisig, sweep script, procedure, and genesis verification
- 2956cefe329309cc526523ad48311d9ac1ba4ee9 — L3: track total_ever_minted in x/mint KVStore so burned ESI is never re-minted
- f27d418de7f882584cadd593fb1e47fa957a3c44 — L5: split testnet and mainnet.DRAFT parameter profiles and wire into init.sh/verify-genesis.py
- 6bd8ef5eb453eaa9900569d3dfb29c3b3790541f — L12: harden faucet (trusted proxy XFF, strict CORS allowlist, per-address daily limit) + unit tests in CI

8. TOKENOMICS AND GENESIS IN CODE
- Max supply, denom and decimals: 1,500,000,000 ESI EVER minted (1,500,000,000,000,000 uesi), 6 decimals (uesi). Burned ESI is never re-minted (enforced on-chain in ESICappedMintFn via x/mint KVStore key 0xE5).
- Genesis allocations (1,200,000,000 ESI = 80% at genesis; 300,000,000 ESI = 20% staking emission reserve):
  - ecosystem-development (20%): 300,000,000 ESI | 3-of-5 multisig (eco-signer-1..5) | PeriodicVestingAccount (1y cliff + 36 monthly unlocks)
  - treasury (16%): 240,000,000 ESI | 3-of-5 multisig (treasury-signer-1..5, test keys) | PeriodicVestingAccount (1y cliff + 36 monthly unlocks) -> monthly unlocked funds swept to Community Pool via MsgFundCommunityPool (Option B)
  - community (14% = 210,000,000 ESI): community 190M (3-of-5 multisig), bounty-pool 10M (2-of-3 multisig, configurable), faucet 10M (local testnet)
  - investor-reserve (10%): 150,000,000 ESI | 3-of-5 multisig | PeriodicVestingAccount (1y cliff + 36 monthly unlocks)
  - founder (8%): 120,000,000 ESI | single test key | PeriodicVestingAccount (1y cliff + 36 monthly unlocks)
  - validator-delegation (8% = 120,000,000 ESI): validator-delegation 116.7M (3-of-5 multisig) + 3 local validators 1.1M each
  - liquidity-reserve (4%): 60,000,000 ESI | 3-of-5 multisig | BaseAccount
- Parameter profiles:
  - node/profiles/testnet.json: unbonding 600s, signed_blocks_window 1000, min_signed_per_window 0.05, downtime_jail 60s, slash_downtime 0.0001, slash_double_sign 0.05, voting_period 604800s.
  - node/profiles/mainnet.DRAFT.json (DRAFT): unbonding 1814400s (21d), signed_blocks_window 10000, min_signed_per_window 0.05, downtime_jail 600s (10m), slash_downtime 0.0001 (0.01%), slash_double_sign 0.05 (5% + tombstone), voting_period 604800s (7d), min_validators_hard_floor 20, target 30.

9. CONFLICTS WITH THIS BRIEF & LOOPHOLES L1-L14 STATUS
- Conflicts: None in core chain or genesis math.
- Status of every loophole (L1-L14):
  - L1 (Locked vesting tokens can stake/vote): PROPOSED for Founder approval (design below; not built)
  - L2 (Validator delegation pool concentration & vote inheritance): PROPOSED for Founder approval (design below; not built)
  - L3 (Supply cap counted current supply): DONE (2956cef — tracks total_ever_minted in x/mint KVStore; burn tests pass; documented in docs/TOKEN_ALLOCATION.md)
  - L4 (Treasury Option B sweep risk): DONE (682cd4f — 3-of-5 multisig treasury, treasury-sweep.sh restricted to MsgFundCommunityPool, docs/TREASURY_SWEEP_PROCEDURE.md, verify-genesis.py check)
  - L5 (Testnet short unbonding/slashing windows): DONE as DRAFT (f27d418 — testnet.json + mainnet.DRAFT.json wired into init.sh and verify-genesis.py)
  - L6 (Expedited 1-day proposals): PROPOSED for Founder approval (design below; not built)
  - L7 (No emergency brake after x/circuit removal): PROPOSED for Founder approval (design below; not built)
  - L8 (IBC transfers have no limits): PROPOSED for Founder approval (design below; not built)
  - L9 (Single test keys for founder & validators): PENDING (Before mainnet — hardware wallets + TMKMS/Horcrux + sentry nodes in Stage 2 proposal)
  - L10 (Emission assumes 2s blocks): MEASURED ON LOCAL TESTNET (2.0043s 1-val, 2.2927s 3-val -> implied 13,754,747 blocks/yr; final calibration after 60-day Stage 2 & 90-day public testnet)
  - L11 (5 upstream Cosmos SDK/IBC advisories): ONGOING (0 stdlib advisories on Go 1.27.5; 5 upstream transitive advisories tracked in CI run 50325885936)
  - L12 (Faucet XFF spoofing, wildcard CORS, no daily per-address limit): DONE (6bd8ef5 — hardened + 6 unit tests passing in CI)
  - L13 (Few validators at launch): PENDING (Before mainnet — targets encoded in mainnet.DRAFT.json: hard floor 20, target 30, <=10%/validator, <=33.3%/host-cloud-country)
  - L14 (Code written by AI): ONGOING (independent reviewer each cycle, CI tests/gosec/govulncheck, pre-mainnet audit contest + bug bounty required by Launch Gates)

10. KEY FILES
- app.go and app wiring: chain/app/app.go, chain/app/app_config.go, chain/app/config.go, chain/app/esi_emission.go, chain/app/ibc.go, chain/app/genesis.go, chain/app/genesis_account.go
- Genesis, profiles & treasury files: docs/TOKEN_ALLOCATION.md, docs/TREASURY_SWEEP_PROCEDURE.md, node/profiles/testnet.json, node/profiles/mainnet.DRAFT.json, node/testnet/allocation.json, node/testnet/init.sh, node/testnet/seed-stake.sh, node/testnet/treasury-sweep.sh, node/testnet/verify-genesis.py, node/testnet/start.sh, chain/config.yml
- Faucet files: apps/faucet/faucet.mjs, apps/faucet/faucet.test.mjs
- Custom modules: None (no chain/x/ directory)
- Test folders/files: chain/app/esi_emission_test.go, chain/app/sim_test.go, chain/app/sim_bench_test.go, chain/testutil/sample/sample.go, apps/faucet/faucet.test.mjs
- CI config: .github/workflows/ci.yml

11. PROBLEMS AND QUESTIONS (DESIGN PROPOSALS FOR FOUNDER APPROVAL — NOT BUILT)
- A. Design proposals awaiting Founder approval before coding (L1, L2, L6, L7, L8):
  1. L1 (Block cliff staking & voting from the 4 vested pools — Founder, Investor, Ecosystem, Treasury):
     - Design: Lightweight sdk.AnteDecorator (VestingPoolRestrictionDecorator, ~50 LOC) checking a genesis-configured set of the 4 addresses + cliff end timestamp (genesis_time + 31,536,000s). While ctx.BlockTime() < cliffEnd, reject MsgDelegate, MsgBeginRedelegate, MsgVote, and MsgVoteWeighted signed by any of the 4 addresses (paired with Founder's public Year-1 no-vote pledge).
     - Pros: Protocol-enforced rather than honor-system; tiny footprint (complexity <= 8, 100% unit-testable); does not alter SDK x/vesting.
     - Cons: Requires storing the 4 addresses and cliff timestamp in chain config/state; tiny per-tx AnteHandler map lookup.
     - Security risks: Nested-message bypasses (x/authz is already removed, closing MsgExec); must use deterministic ctx.BlockTime() across all validators to prevent consensus splits.
  2. L2 (Validator delegation pool concentration <= 5% per validator, quarterly rebalance, no voting):
     - Design: Two-layer: (a) Operational script validator-delegate.sh that queries total bonded stake, blocks any delegation pushing a validator > 5% of total stake from the pool, runs quarterly rebalancing, and never signs MsgVote; (b) Optional AnteDecorator permanently blocking MsgVote/MsgVoteWeighted from validator-delegation (and optionally enforcing the 5% cap on-chain once >= 20 validators are active).
     - Pros: Prevents kingmaking and indirect governance capture; fully auditable on-chain; keeps stake evenly distributed.
     - Cons: Strict on-chain 5% cap cannot deploy 100% of the pool when < 20 validators exist (must activate at >= 20 validators or apply strictly as "% of total network stake").
     - Security risks: Slashing exposure if a delegated validator double-signs (5% slash); rebalancing via unbonding takes 21 days on mainnet (use MsgBeginRedelegate for single-hop moves).
  3. L6 (Restrict expedited 1-day governance proposals to emergency upgrades with 66.7% yes threshold):
     - Design: Set native x/gov expedited_threshold = "0.667000000000000000" in mainnet.DRAFT.json AND add a ~25-LOC AnteDecorator checking MsgSubmitProposal with Expedited == true so ONLY /cosmos.upgrade.v1beta1.MsgSoftwareUpgrade (and optionally MsgCancelUpgrade) messages are permitted; all other proposals require 7-day voting.
     - Pros: Native threshold needs zero custom gov code; tiny AnteDecorator closes the 24-hour parameter/treasury sneak-attack vector.
     - Cons: Non-upgrade emergencies must use 7-day governance or validator-coordinated halt-and-patch (L7).
     - Security risks: Must inspect EVERY message inside a multi-message MsgSubmitProposal (reject if any single message is non-upgrade).
  4. L7 (Written emergency incident response plan replacing removed x/circuit):
     - Design: Publish docs/INCIDENT_RESPONSE.md covering: (1) private verified validator alert channel (Signal/Matrix/PagerDuty with out-of-band key verification); (2) severity triage (P0 chain halt/theft/consensus bug -> < 15 min alert); (3) coordinated halt-and-patch runbook (--halt-height / graceful stop, >= 2/3 validator verification, restart or x/upgrade); (4) mandatory rehearsal on Stage 2 private testnet and public testnet; (5) public post-mortem within 72h.
     - Pros: Zero on-chain admin attack surface (no key can censor or halt unilaterally); standard Cosmos practice.
     - Cons: Slower than an on-chain circuit breaker (minutes to hours across timezones).
     - Security risks: Spoofed halt alerts in validator channels — mitigated by requiring PGP/Ed25519-signed advisories from multiple core maintainers and independent verification before halting.
  5. L8 (IBC transfer rate-limiting middleware before Osmosis / Guarded Mainnet):
     - Design: Wrap ibc-transfer in chain/app/ibc.go with audited ICS-20 rate-limiting middleware (Stride-Labs/ibc-rate-limiting / Osmosis x/ratelimit), enforcing governance-controlled per-channel 24h inflow/outflow caps (e.g. 1%-2% of circulating supply per 24h during the 90-day Guarded Mainnet phase, raised step by step by governance vote afterward).
     - Pros: Caps blast radius of bridge/counterparty exploits; battle-tested Cosmos pattern; directly satisfies the 90-day Guarded Mainnet gate.
     - Cons: Adds an external Go dependency (must verify SDK v0.53 + ibc-go/v10 compatibility and govulncheck status); tight caps can temporarily queue legitimate large transfers.
     - Security risks: Misconfigured channel ID or quota could fail open or freeze transfers; requires live Hermes relayer tests on the 90-day public testnet before mainnet.
- B. Open brief questions still pending Founder decision:
  - Final bug bounty pool size (currently 10M ESI placeholder inside Community), private bug-reporting channel, exact early-release rules for Community and Validator delegation, approval of staged investor rounds (3% / 4% / 3%), and real multi-sig key holders before Stage 2/mainnet.

12. PROPOSED NEXT STEPS — STAGE 2 PRIVATE TESTNET PROPOSAL (NOT STARTED; ALIGNED TO LAUNCH GATES)
- Launch Gate Schedule (no fixed dates; time under real conditions is the gate):
  1. Stage 2 — Private Testnet: >= 60 continuous days running, zero unplanned halts/forks, 1 rehearsed x/upgrade, 1 rehearsed slashing event, real block time/gas/costs measured.
  2. Stage 3 — Public Testnet: >= 90 continuous days running, outside validators & users, bug bounty live, incident plan rehearsed, 0 critical/high bugs open in the last 30 days.
  3. Audit Gate: Pre-mainnet audit contest finished, every critical & high finding fixed and re-checked.
  4. Stage 4 — Guarded Mainnet (first 90 days): low IBC rate limits (L8), no Osmosis pool until 30 days stable, founder & pool votes restricted (L1, L2).
  5. Full Mainnet: limits raised step by step by governance vote after guarded phase.
- Stage 2 Private Testnet Plan (for Founder approval before starting):
  - Topology: 5 validators across 3-5 separate cloud/bare-metal providers & regions (e.g. Hetzner, DigitalOcean/Vultr, OVH/Scaleway, AWS/GCP; no provider > 33% voting power).
  - Security & Signing: 1-2 public sentry nodes per validator (pex=false on validators, private peering only, RPC/API closed on validators); TMKMS (or Horcrux) remote signer on every validator (L9 path to hardware HSM).
  - Monitoring: Prometheus + Grafana + Alertmanager (block height, missed blocks, peer count, block-time histogram, disk/RAM/CPU) wired to the private validator alert channel (L7).
  - 60-Day Rehearsal Plan:
    - Days 1-14: Genesis launch on testnet profile, 3-of-5 Treasury Option B treasury-sweep.sh dry-run, baseline telemetry.
    - Days 15-30: Rehearsed x/upgrade via 7-day governance proposal across all 5 validators (with rollback drill).
    - Days 31-45: Rehearsed slashing & jailing (controlled downtime jail + unjail on 1 validator; double-sign tombstone test on disposable 6th validator) + L7 incident halt-and-patch drill.
    - Days 46-60: Continuous soak, 60-day multi-validator block-time average to calibrate mainnet.DRAFT.json blocks_per_year (L10), gas/fee & state-growth (GB/month) benchmarks, and actual monthly infra cost report (est. ~$200-$400/mo for 5 validators + sentries + monitoring).
- Immediate Action Pending Founder Decision:
  1. Confirm which of L1, L2, L6, L7, L8 designs are approved to build next (and whether to keep govulncheck failing CI on the 5 upstream transitive advisories or log them as known upstream warnings until Cosmos SDK/IBC patches release).
  2. Approve the Stage 2 Private Testnet plan and hosting budget before provisioning any servers.
