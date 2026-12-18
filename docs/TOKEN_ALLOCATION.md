# Êsi Chain (ESI) Tokenomics and Pool Control

> **Source of truth:** Updated Êsi Chain Master Brief (18 Dec 2026). This document retires the earlier placeholder allocation table (which had 25% Community, 20% Team, 15% Treasury, 10% Early supporters, 7% Liquidity, 3% Advisors). Testnet coins have no monetary value; nothing here is an offer to sell tokens.

## Denomination and Supply

- **Native coin:** ESI
- **Base denomination:** `uesi`
- **Decimals:** **6** (confirmed; `1 ESI = 1,000,000 uesi`)
- **Maximum supply (hard cap — L3 Founder decision):** **1,500,000,000 ESI EVER minted** (`1,500,000,000,000,000 uesi`). `ESICappedMintFn` (`chain/app/esi_emission.go`) persists cumulative `total_ever_minted` (1.2B genesis + all block emissions) in the `x/mint` KVStore; burned ESI is permanently removed from supply and can never be re-minted.
- **Genesis vs. emissions:** 1,200,000,000 ESI (80%) allocated at genesis; 300,000,000 ESI (20%) reserved for staking emissions via `x/mint` (`ESICappedMintFn`, releasing 12.5% of the remaining unminted reserve per year — ~37.5M ESI in year one).

## Tokenomics Allocation Table (1,500,000,000 ESI)

Every token has an assigned allocation (the earlier 120M ESI unassigned placeholder was moved to Community on 18 December 2026).

| Allocation | ESI tokens | Base units (`uesi`) | Share |
|---|---:|---:|---:|
| Ecosystem development | 300,000,000 | 300,000,000,000,000 | 20% |
| Staking emissions | 300,000,000 | 300,000,000,000,000 | 20% |
| Treasury | 240,000,000 | 240,000,000,000,000 | 16% |
| Community | 210,000,000 | 210,000,000,000,000 | 14% |
| Investor reserve | 150,000,000 | 150,000,000,000,000 | 10% |
| Founder grant | 120,000,000 | 120,000,000,000,000 | 8% |
| Validator delegation | 120,000,000 | 120,000,000,000,000 | 8% |
| Liquidity reserve | 60,000,000 | 60,000,000,000,000 | 4% |
| **Total** | **1,500,000,000** | **1,500,000,000,000,000** | **100%** |

## Vesting and Pool Control

The founder personally holds only the 8% Founder grant. Every other pool is controlled by on-chain governance or by a public multi-signature account where the founder is at most one of five signers. All pool addresses are published and verifiable on chain.

| Pool | Share | Controlled by | Vesting / Release Rule |
|---|---:|---|---|
| Founder grant | 8% | Founder's own periodic vesting account | 12-month cliff (nothing unlocked in year 1), then 36 equal monthly unlocks (1/36 per month) |
| Staking emissions | 20% | Protocol (`x/mint` module) | Emitted automatically to stakers; nobody can spend it directly |
| Treasury | 16% | 3-of-5 multi-signature (`treasury-signer-1..5`) → On-chain governance (`x/gov`) Community Pool (Option B / L4) | 12-month cliff + 36 equal monthly unlocks (`PeriodicVestingAccount`); each monthly unlock is swept into the `x/distribution` Community Pool via `node/testnet/treasury-sweep.sh` (`MsgFundCommunityPool` only) and can then be spent only by governance vote |
| Ecosystem development | 20% | 3-of-5 multi-signature grants committee | 12-month cliff + 36 equal monthly unlocks; grants published on chain with public reports |
| Community | 14% | 3-of-5 multi-signature (bug bounty sub-wallet: 2-of-3 multi-signature) | No cliff (funds early users, testnet contributors, and bug bounties in year 1); bounty payouts vest 25% immediately + 75% monthly over 6 months |
| Validator delegation | 8% | 3-of-5 multi-signature | No cliff; only delegated to validators, never sold; delegation rules published |
| Investor reserve | 10% | 3-of-5 multi-signature | 12-month cliff + 36 equal monthly unlocks; stays locked, no token sale until legal clearance (proposed 3% seed, 4% later round, 3% strategic partners) |
| Liquidity reserve | 4% | 3-of-5 multi-signature | Locked until governance approves an Osmosis pool |

## Confirmed Governance Parameters

| Parameter | Confirmed Value |
|---|---|
| `voting_period` | **7 days** (`604800s`) |
| `min_deposit` | **10,000 ESI** (`10000000000uesi`) |
| `expedited_min_deposit` | **50,000 ESI** (`50000000000uesi`) |
| `quorum` | `0.334` |
| `threshold` | `0.5` |
| `veto_threshold` | `0.334` |

> **Note:** Implemented in `node/testnet/allocation.json`, `node/testnet/init.sh`, `node/testnet/verify-genesis.py`, and `chain/app/esi_emission.go` using test-only keys until mainnet key holders are named.
