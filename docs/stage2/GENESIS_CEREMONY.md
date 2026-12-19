# Stage 2 Remote 4-Validator Genesis Ceremony (L22 & L31 / F-10)

Local testing uses `node/testnet/init.sh` (which generates all keys inside a single `--keyring-backend test` directory). **That single-keyring flow MUST NEVER be used for the real Stage 2 network.**

For Stage 2 (4 validators: **1 Founder validator = 25% voting power** + **3 independent volunteer validators = 25% each**), every participant generates keys locally on their own machine and exchanges **public artifacts only**:

## Phase 1 — Public Key Collection (No Private Keys Shared)

1. **Multisig Signers (3-of-5 for Ecosystem, Treasury Option B, Community, Investor, Validator Delegation, Liquidity; 2-of-3 for Bug Bounty):**
   - Each signer generates a key on their own hardware wallet / offline host (`esichaind keys add <name>`).
   - Each signer exports **ONLY their public key JSON**:
     ```bash
     esichaind keys show <name> --pubkey > <prefix>-signer-<idx>.json
     ```
   - Submit `<prefix>-signer-<idx>.json` to `ceremony-inputs/pubkeys/`.
2. **4 Remote Validator Operators (1 Founder + 3 Volunteers):**
   - Each operator generates their operator key on their own server/hardware wallet and submits their canonical lowercase `esi1...` address in `ceremony-inputs/val{0..3}.addr`.
   - Each operator configures `cosmos-kms` on a separate host (L30) so validator consensus keys never touch the coordinator.

## Phase 2 — Pre-Gentx Genesis Assembly & Remote `gentx` Signing

1. The coordinator runs `node/stage2/genesis-ceremony.sh` using `node/stage2/allocation-stage2.json` (exact 1,200,000,000 ESI supply, 0 unassigned; 120M Validator Delegation = 115.6M multisig pool + 4 × 1.1M `val0..val3`) and publishes the pre-gentx `genesis.json` + SHA-256 hash.
2. Each of the 4 remote validators verifies the pre-gentx `genesis.json` hash, signs their own `1,000,000 ESI` (`1000000000000uesi`) self-delegation `gentx` locally, and submits `ceremony-inputs/gentxs/val{0..3}.json`.

## Phase 3 — Final Genesis Collection, Validation & SHA-256 Publication

1. Coordinator runs `esichaind genesis collect-gentxs` and `esichaind genesis validate-genesis`.
2. Coordinator verifies exact tokenomics and 4 gentxs with `node/testnet/verify-genesis.py --expected-validators 4`.
3. Coordinator publishes final `genesis.json` and `genesis.sha256` (`sha256sum genesis.json`).
4. Every operator verifies `sha256sum -c genesis.sha256` before starting `esichaind`.
