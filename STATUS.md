STATUS REPORT - ÊSI CHAIN
Date: 2026-12-19 (UTC+3 / MSK) — Cycle 5 (L15, L16, L1, L6, L2, L7, L8 research & GREEN CI)
Brief version followed (date at top of brief): Dec 18, 2026 (Updated — 28-page brief with L1-L16 & Launch Gates)

1. REPOSITORY
- GitHub repo link and branch: https://github.com/code-war1/esichain (branches: main, phase2-archive; tag: v0.1.0-testnet)
- Last code commit hash and date: 9d148134121ded78ae42392fb6b5d74c31e06de1 (2026-12-19, L7: add docs/INCIDENT_RESPONSE.md)
- Is ALL code pushed to GitHub? Yes. All Cycle 5 commits (149a71c, 14ff319, 25a53bf, 82565a1, 1dd679e, 9d14813) are pushed to origin/main; phase2-archive remains intact at 87aee82.
- This report saved at: status/2026-12-19.md and STATUS.md on main (Cycles 1-4 preserved in git history at f3e661c, ab75b97, a0f7a8b, d2f3967).
- Is the repo public, so the independent reviewer can read it? Yes.

2. VERSIONS
- Cosmos SDK: v0.53.9
- CometBFT: v0.38.27 (upstream tag reports "0.38.26" in node_info.version)
- IBC (ibc-go/v10): v10.7.0
- Go: 1.26.7 directive in go.mod; CI runner on stable go1.27.5; local box toolchain go1.27.3 linux/amd64
- Pinned CI security scanners (L16): gosec v2.30.0, govulncheck v1.11.0 (0 @latest references)

3. WHAT EXISTS
- x/auth | Phase 1 | working (EnableUnorderedTransactions: false) | standard SDK
- x/vesting | Phase 1 | working (4 PeriodicVestingAccounts incl. 3-of-5 multisig Treasury Option B) | verified by validate-genesis + verify-genesis.py
- x/bank, x/staking, x/slashing, x/distribution, x/gov, x/upgrade | Phase 1 | working (upgrade rehearsal planned in Stage 2; mainnet.DRAFT sets expedited_threshold 0.667) | verified
- x/mint + ESICappedMintFn + esistate store (chain/app/esi_emission.go, chain/app/esi_state.go) | Phase 1 | working (L3 + L15: total_ever_minted stored in dedicated typed cosmossdk.io/collections.Item[math.Int], included in genesis export/import with bounds validation current_supply <= total_ever_minted <= 1.5B ESI) | yes (burn + export + re-import tests pass with -race)
- AnteDecorators (chain/app/):
  - VestingPoolRestrictionDecorator (L1): blocks MsgDelegate, MsgBeginRedelegate, MsgCreateValidator, MsgVote, MsgVoteWeighted, MsgDeposit (v1 & v1beta1) from the 4 vested pool addresses until cliff_end_time (genesis + 31,536,000s); checks every message in multi-message txs | Phase 1 | working | 100% branch tests
  - ExpeditedGovRestrictionDecorator (L6): allows expedited MsgSubmitProposal ONLY when non-empty and EVERY message is MsgSoftwareUpgrade or MsgCancelUpgrade | Phase 1 | working | 100% branch tests
  - ValidatorPoolNoVoteDecorator (L2): permanently blocks MsgVote & MsgVoteWeighted (v1 & v1beta1) from validator-delegation; on_chain_five_pct_cap_enabled=false until >= 20 validators | Phase 1 | working | 100% branch tests
- IBC core + transfer (ibc, ibc-transfer, 07-tendermint, 06-solomachine) | Phase 1 | partial (ICA removed; L8 middleware confirmed, not wired yet) | module perms test
- Removed extra SDK modules (nft, group, authz, feegrant, circuit, epochs, ica) | Removed from main | confirmed 0 references | verified
- Operational scripts & docs:
  - Treasury Option B (L4): node/testnet/treasury-sweep.sh (MsgFundCommunityPool only) + docs/TREASURY_SWEEP_PROCEDURE.md
  - Validator Delegation Pool (L2): node/testnet/validator-delegate.sh (5% per-validator cap + quarterly rebalance --dry-run/tx generation, never generates votes)
  - Incident Response (L7): docs/INCIDENT_RESPONSE.md (private verified validator alert channel, P0/P1/P2 SLAs, signed halt-and-patch runbook, Stage 2/3 rehearsal protocol, 72h post-mortem SLA)
  - Profiles (L5): node/profiles/testnet.json and node/profiles/mainnet.DRAFT.json (marked DRAFT; expedited_threshold 0.667 added)
  - Faucet (L12): apps/faucet/faucet.mjs + apps/faucet/faucet.test.mjs (6/6 passing in CI)
- apps/qr-payments/ and mobile/ | Phase 2 | archived intact on branch phase2-archive (87aee82) | archived

4. WHAT RUNS
- Latest GitHub Actions Run on main (CI IS GREEN):
  - URL: https://github.com/code-war1/esichain/actions/runs/50452832283
  - Commit: 9d148134121ded78ae42392fb6b5d74c31e06de1
  - Overall result: PASS (completed / success)
  - Per-job breakdown:
    - Check shell scripts: PASS (bash -n incl. treasury-sweep.sh & validator-delegate.sh; py_compile incl. verify-genesis.py & scripts/check-govulncheck.py)
    - Build, test, and security checks: PASS (go mod verify, go build, go vet, go test -race -coverprofile, pinned gosec v2.30.0 = 0 issues, pinned govulncheck v1.11.0 via scripts/check-govulncheck.py = 0 unallowlisted advisories, arm64 cross-compile)
    - Check the Node apps: PASS (node --check + 6/6 faucet unit tests)
- Local verification (all passing on 9d14813):
  - go build, go test -race ./..., gosec ./chain/..., python3 scripts/check-govulncheck.py, node --test apps/faucet/faucet.test.mjs, ESI_PROFILE=testnet & ESI_PROFILE=mainnet.DRAFT init.sh + validate-genesis + verify-genesis.py: ALL PASS.
- L8 Middleware Compatibility Research (NOT wired into code):
  - Confirmed: github.com/cosmos/ibc-apps/modules/rate-limiting/v10 at tag v10.7.0 builds cleanly with cosmos-sdk v0.53.9 + ibc-go/v10 v10.7.0 + cometbft v0.38.27 and introduces 0 new govulncheck advisories. Ready for Founder go-ahead before Osmosis integration.

5. PHASE 2 CODE FOUND
- None on main. apps/qr-payments/ and mobile/ remain archived on branch phase2-archive (87aee82).

6. SECURITY
- Any real keys, mnemonics or passwords anywhere? None (all genesis signers, validators, and founder accounts use --keyring-backend test only).
- Pinned CI scanners & allowlist (L16):
  - gosec v2.30.0: PASS (0 issues).
  - govulncheck v1.11.0 + security/govulncheck-allowlist.json (5 reviewed upstream transitive advisories — GO-2026-4314, GO-2026-4315, GO-2026-4508 in go-ethereum P2P DoS; GO-2026-5058 in go-getter; GO-2026-5932 in openpgp — each documented with its non-reachability reason): 0 unallowlisted advisories; CI fails immediately on any new advisory.
- Security changes since last report: L15 (typed collections store + genesis export/import validation for total_ever_minted), L16 (pinned scanners + reviewed allowlist + green CI), L1 (cliff staking/voting/validator/deposit block for 4 vested pools), L6 (expedited gov upgrade-only enforcement + 0.667 threshold in mainnet.DRAFT), L2 (permanent no-vote for validator-delegation + 5% cap script), L7 (incident response runbook).

7. CHANGES SINCE LAST REPORT
- 149a71cb582e898318af51a01f1341746c79eef0 — L15: move total_ever_minted to typed esistate collections store with genesis export/import
- 14ff319b43634fad3fa0f1a1782c31ae0602c01a — L16: pin gosec v2.30.0 & govulncheck v1.11.0 in CI with reviewed 5-advisory allowlist
- 25a53bf5fcce8c60b472178db4bf85a5e0b04fde — L1: add VestingPoolRestrictionDecorator blocking staking/gov msgs from vested pools until cliff end
- 82565a1f18dec22d442388dfde3e01aac4241b19 — L6: restrict expedited gov proposals to upgrade msgs only and set expedited_threshold 0.667 in mainnet.DRAFT
- 1dd679ef1b8ebe753db75ce9fe156efd2d757fbf — L2: add 5% cap validator-delegate.sh script and permanent ValidatorPoolNoVoteDecorator
- 9d148134121ded78ae42392fb6b5d74c31e06de1 — L7: add docs/INCIDENT_RESPONSE.md validator alert, P0 halt-and-patch, rehearsal, and post-mortem runbook

8. TOKENOMICS AND GENESIS IN CODE
- Max supply, denom and decimals: 1,500,000,000 ESI EVER minted (1,500,000,000,000,000 uesi), 6 decimals (uesi), persisted in typed esistate collections store and preserved across genesis export/import (L3 + L15).
- Genesis allocations (1.2B ESI genesis + 300M emission reserve): unchanged from Cycle 4 — ecosystem-development 300M (3-of-5, 1y cliff + 36m), treasury 240M (3-of-5 Option B, 1y cliff + 36m -> MsgFundCommunityPool), community 210M (190M 3-of-5 + 10M 2-of-3 bounty + 10M local faucet), investor-reserve 150M (3-of-5, 1y cliff + 36m), founder 120M (1y cliff + 36m), validator-delegation 120M (116.7M 3-of-5 + 3x1.1M local vals), liquidity-reserve 60M (3-of-5).
- Genesis esistate section now records: total_ever_minted, cliff_end_time, restricted_vesting_pools (4 addresses), validator_delegation_pool (permanent no-vote), on_chain_five_pct_cap_enabled: false.
- Profiles: testnet.json (600s unbonding, 1000-block window) vs mainnet.DRAFT.json (21d unbonding, 10,000-block window, 5% min signed, 10m jail, 0.01% downtime slash, 5% double-sign slash + tombstone, expedited_threshold 0.667, min_validators_hard_floor 20, target 30).

9. CONFLICTS WITH THIS BRIEF & LOOPHOLES L1-L16 STATUS
- Conflicts: None in core chain or genesis math.
- Complete status of every loophole (L1-L16):
  - L1 (Locked vesting tokens can stake/vote): DONE (25a53bf — VestingPoolRestrictionDecorator blocks MsgDelegate, MsgBeginRedelegate, MsgCreateValidator, MsgVote, MsgVoteWeighted, MsgDeposit until cliff end; 100% branch tests incl. multi-msg txs)
  - L2 (Validator delegation pool concentration & voting): DONE (1dd679e — validator-delegate.sh 5% cap & quarterly rebalance + permanent ValidatorPoolNoVoteDecorator; on-chain 5% cap off until >= 20 validators)
  - L3 (Supply cap counted current supply): DONE (2956cef, upgraded by L15 in 149a71c)
  - L4 (Treasury Option B sweep risk): DONE (682cd4f — 3-of-5 multisig + treasury-sweep.sh MsgFundCommunityPool only)
  - L5 (Testnet short unbonding/slashing windows): DONE as DRAFT (f27d418, updated with expedited_threshold 0.667 in 82565a1)
  - L6 (Expedited 1-day proposals): DONE (82565a1 — expedited_threshold 0.667 in mainnet.DRAFT + ExpeditedGovRestrictionDecorator allowing only MsgSoftwareUpgrade/MsgCancelUpgrade; multi-msg tests pass)
  - L7 (No emergency brake after x/circuit removal): DONE (9d14813 — docs/INCIDENT_RESPONSE.md written; rehearsal scheduled on Stage 2 & Stage 3 testnets)
  - L8 (IBC transfers have no limits): COMPATIBILITY CONFIRMED, NOT WIRED YET (github.com/cosmos/ibc-apps/modules/rate-limiting/v10@v10.7.0 builds cleanly on SDK v0.53.9 + ibc-go v10.7.0 with 0 new govulncheck advisories; wire in before Osmosis)
  - L9 (Single test keys for founder & validators): PENDING (Before mainnet — hardware wallets + TMKMS/Horcrux + sentry nodes in Stage 2 plan)
  - L10 (Emission assumes 2s blocks): MEASURED ON LOCAL TESTNET (2.00s 1-val, 2.29s 3-val; final blocks_per_year calibrated from Stage 2 & Stage 3 testnets)
  - L11 (5 upstream Cosmos SDK/IBC advisories): ONGOING (tracked in security/govulncheck-allowlist.json; upgrade when upstream patches release)
  - L12 (Faucet XFF spoofing, wildcard CORS, per-address limit): DONE (6bd8ef5 — hardened + 6 unit tests passing in CI)
  - L13 (Few validators at launch): PENDING (Before mainnet — encoded in mainnet.DRAFT.json: floor 20, target 30, <=10%/validator, <=33.3%/host-cloud-country)
  - L14 (Code written by AI): ONGOING (independent review every cycle, green CI scans, pre-mainnet audit contest + bug bounty)
  - L15 (Minted total lost on genesis export/import): DONE (149a71c — typed esistate collections store + genesis export/import + bounds validation + export/re-import tests)
  - L16 (CI red & scanners unpinned): DONE (14ff319 — gosec v2.30.0 & govulncheck v1.11.0 pinned, 5-advisory allowlist + check-govulncheck.py, CI GREEN on main at run 50452832283)

10. KEY FILES
- Chain app & state: chain/app/app.go, chain/app/app_config.go, chain/app/esi_emission.go, chain/app/esi_state.go, chain/app/esi_ante.go, chain/app/ibc.go
- Tests: chain/app/esi_emission_test.go, chain/app/esi_state_test.go, chain/app/esi_ante_test.go, apps/faucet/faucet.test.mjs
- Security & CI: .github/workflows/ci.yml, security/govulncheck-allowlist.json, scripts/check-govulncheck.py
- Docs & profiles: docs/TOKEN_ALLOCATION.md, docs/TREASURY_SWEEP_PROCEDURE.md, docs/INCIDENT_RESPONSE.md, node/profiles/testnet.json, node/profiles/mainnet.DRAFT.json
- Scripts: node/testnet/init.sh, node/testnet/verify-genesis.py, node/testnet/treasury-sweep.sh, node/testnet/validator-delegate.sh, node/testnet/seed-stake.sh

11. PROBLEMS AND QUESTIONS
- Decisions needed from Founder before provisioning Stage 2 or wiring L8:
  1. Stage 2 Private Testnet approval: confirm the 60-day Stage 2 plan below and hosting budget (~$200-$400/month) before provisioning any servers.
  2. L8 timing: confirm whether to wire github.com/cosmos/ibc-apps/modules/rate-limiting/v10@v10.7.0 now or during Stage 3 (before Osmosis).
  3. Open brief items: final bug bounty pool size (currently 10M ESI placeholder), private bug-reporting channel, staged investor rounds (3%/4%/3%), and real multi-sig key holders before mainnet.

12. PROPOSED NEXT STEPS — FULL STAGE 2 PRIVATE TESTNET PLAN (PROPOSAL ONLY; NOT STARTED)
- Launch Gate Schedule (time-tested, no fixed dates):
  - Stage 2 Private Testnet: >= 60 continuous days running, zero unplanned halts/forks, 1 rehearsed x/upgrade, 1 rehearsed slashing event, real block time/gas/costs measured.
  - Stage 3 Public Testnet: >= 90 continuous days running, outside validators & users, bug bounty live, incident plan rehearsed, 0 critical/high bugs open in last 30 days.
  - Audit Gate: Pre-mainnet audit contest completed, all critical & high findings fixed and re-checked.
  - Stage 4 Guarded Mainnet (first 90 days): low IBC rate limits (L8), no Osmosis pool until 30 days stable, founder & pool votes restricted (L1, L2); then Full Mainnet raising limits step by step via governance.
- Stage 2 Topology & Security (3-5 Validators):
  - 5 validators distributed across 3-5 separate cloud/bare-metal providers and regions (e.g., Hetzner DE/FI, DigitalOcean/Vultr EU, OVH/Scaleway, AWS/GCP) so no single provider exceeds 33% voting power.
  - Sentry architecture: 1-2 public sentry nodes per validator; validators run with pex=false, private P2P peering only to their own sentries, and RPC/API ports closed.
  - Remote signing (L9): every validator uses TMKMS (or Horcrux) over an encrypted link with isolated signing keys (stepping stone to hardware HSM for mainnet).
  - Monitoring & alerting: Prometheus + Grafana + Alertmanager tracking block height, missed blocks, peer count, block-time histogram, disk/RAM/CPU, wired to the private verified validator alert channel (docs/INCIDENT_RESPONSE.md).
- 60-Day Rehearsal & Measurement Plan:
  - Days 1-14: Launch genesis with testnet profile, verify all 5 validators + sentries + TMKMS + monitoring, run 3-of-5 Treasury Option B treasury-sweep.sh dry-run and validator-delegate.sh 5% cap dry-run.
  - Days 15-30: Rehearse a full x/upgrade via 7-day governance proposal (MsgSoftwareUpgrade) across all 5 validators, plus rollback drill.
  - Days 31-45: Rehearse slashing & jailing (controlled downtime jail + unjail on 1 validator; double-sign tombstone on a disposable 6th validator) AND rehearse the L7 P0 halt-and-patch incident runbook.
  - Days 46-60: Continuous stability soak; measure 60-day multi-validator average block time to calibrate mainnet.DRAFT.json blocks_per_year (L10); measure gas/fee usage, state growth (GB/month), and actual monthly infrastructure cost (est. ~$200-$400/month total for 5 validators + sentries + monitoring).
- Exit Criteria to Advance to Stage 3 (90-Day Public Testnet):
  - 60 consecutive days with zero unplanned halts or forks, published transcripts of the upgrade/slashing/incident drills, calibrated blocks_per_year and cost/gas report, and Founder sign-off.
