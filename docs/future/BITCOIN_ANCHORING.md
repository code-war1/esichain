# Bitcoin Anchoring Design for Êsi Chain (G6)

> **STATUS: DESIGN ONLY — OFF-CHAIN SERVICE (NO ON-CHAIN MODULE, NO CHAIN CODE)**  
> Per the **19 Dec 2026 Founder Decision**, utilities stay **off-chain** and no custom feature modules are added to the Êsi Chain core binary (`esichaind`). Proof stamps are written by a separate off-chain application into Êsi Chain's standard 256-character transaction `memo` field. This document specifies a future **off-chain anchoring service** that periodically anchors Êsi Chain's finalized state into Bitcoin so proofs remain independently verifiable even if Êsi Chain ever halts or disappears.

---

## 1. Problem Statement & Goal

- **Risk (G6):** Proof-of-existence records written to Êsi Chain depend on Êsi Chain remaining online and historically verifiable. If Êsi Chain ever stopped operating, suffered a long-range validator key compromise, or became inaccessible years later, counterparties could dispute whether a document existed at a given date.
- **Goal:** Periodically commit a compact cryptographic digest of Êsi Chain's finalized state into a Bitcoin transaction (`OP_RETURN`). Because Bitcoin's proof-of-work ledger is the most durable, globally replicated timestamping anchor available, anyone can later verify—using only a standard Bitcoin node/explorer and an archived Êsi proof bundle—that a specific document hash existed on Êsi Chain **no later than** the Bitcoin block's timestamp.
- **Non-Goal:** Do **not** add any Cosmos SDK module, keeper, ante decorator, or consensus dependency to `esichaind`. Êsi Chain stays completely unaware of Bitcoin.

---

## 2. Architecture (Strictly Off-Chain)

```
[Document] --SHA-256--> [Proof-Stamp App (off-chain)]
                              |
                              | standard MsgSend / MsgExec with 256-char memo
                              v
                  [Êsi Chain Finalized Block H]
                     (block header + app_hash + CometBFT commit)
                              |
                              | read via standard RPC (abci_info / block / commit)
                              v
              [Off-Chain Anchor Daemon (stateless/permissionless)]
                              |
                              | broadcasts 1 Bitcoin tx (<= 80-byte OP_RETURN)
                              v
                       [Bitcoin Mainnet]
                 (>= 6 confirmations = durable timestamp)
```

### What Gets Anchored (Two Compatible Options)

1. **Primary Option — Êsi Block `app_hash` (or Block Hash):**
   - The anchor daemon reads a finalized Êsi Chain block at height `H` (verified with >= 2/3+ CometBFT validator precommits) and anchors the 32-byte `block_hash` (which commits to `app_hash`, `data_hash` of all transactions including memos, `validators_hash`, and `time`) or `app_hash` directly.
   - **Advantage:** One anchor covers **every** transaction and state root in Êsi Chain up to height `H`—no custom off-chain indexer needed to build the anchor.
2. **Optional Batch Option — SHA-256 Merkle Root of Proof-Stamp Memos:**
   - For lightweight document-only verification without storing full Êsi block headers, the off-chain proof-stamp service can also compute a sorted SHA-256 Merkle root over all proof-stamp transaction memos in block range `[H_start, H_end]` and anchor that 32-byte root.
   - **Advantage:** Counterparties only need a small Merkle inclusion proof (a few hundred bytes) plus the Bitcoin transaction—even without an Êsi full node.

### Compact `OP_RETURN` Payload Format (Strictly <= 80 Bytes)

Bitcoin Core standardness relays `OP_RETURN` outputs up to **80 bytes** of data. Êsi uses a fixed **46-byte** payload (well under the 80-byte limit):

| Field | Offset | Length | Encoding | Description |
| --- | --- | --- | --- | --- |
| Magic | 0 | 4 bytes | ASCII `"ESI1"` | Protocol identifier (`0x45 0x53 0x49 0x31`) |
| Anchor Type | 4 | 1 byte | `uint8` | `0x01` = Êsi finalized `block_hash`; `0x02` = Êsi `app_hash`; `0x03` = Proof-stamp memo Merkle root |
| Chain ID Tag | 5 | 1 byte | `uint8` | `0x01` = Êsi mainnet; `0x02` = Stage 2 testnet |
| Êsi Height | 6 | 8 bytes | `uint64` big-endian | Finalized Êsi block height `H` (or `H_end` for Merkle batch) |
| Digest | 14 | 32 bytes | Raw SHA-256 | 32-byte `block_hash`, `app_hash`, or Merkle root |
| **Total** | — | **46 bytes** | — | Strictly <= 80 bytes standard `OP_RETURN` limit |

### Ultra-Low-Cost Alternative: OpenTimestamps (OTS) Aggregation

Instead of paying for a standalone Bitcoin transaction on every interval, the off-chain anchor daemon can also submit the 32-byte digest to public **OpenTimestamps** calendar servers (or run its own OTS calendar). OpenTimestamps aggregates thousands of digests into a single Bitcoin Merkle root, producing a portable `.ots` proof file at **near-$0 marginal fee** (while keeping the option to broadcast direct `OP_RETURN` anchors on a slower cadence, e.g., daily, for zero third-party dependency).

---

## 3. Independent Public Verification Flow

Any third party (exporter, importer, auditor, or court expert) can verify a document proof **without trusting Êsi Group or any centralized server**, using only:
- The original document (plus optional salt, if salted for privacy),
- A portable proof bundle (JSON / `.ots` file archived by the document owner), and
- Any independent Bitcoin full node or public Bitcoin block explorer.

### Step-by-Step Verification

1. **Verify the Document Hash:**
   - Compute `D = SHA-256(document_bytes)` (or `SHA-256(salt || document_bytes)` if salted).
   - Confirm `D` matches the hash recorded in the Êsi transaction's 256-character `memo` field.
2. **Verify Inclusion in Êsi Block `H` (or Merkle Batch):**
   - **Block-anchor mode (`0x01`):** Verify the transaction's Merkle inclusion proof against `data_hash` in Êsi block header `H`, verify the CometBFT validator commit signatures (>= 2/3 voting power) for header `H`, and compute `block_hash(H)`.
   - **Memo Merkle-root mode (`0x03`):** Recompute the SHA-256 Merkle root from `D` (or the Êsi tx hash) and the sibling path in the proof bundle.
3. **Verify the Bitcoin Anchor Transaction:**
   - Look up the Bitcoin `txid` on any independent Bitcoin full node (`bitcoin-cli getrawtransaction`) or multiple independent block explorers.
   - Decode the `OP_RETURN` output and confirm:
     - Magic == `"ESI1"`, expected `chain_id_tag` and `height == H`, and
     - The 32-byte `digest` in `OP_RETURN` equals `block_hash(H)` (or the recomputed Merkle root).
4. **Verify Bitcoin Finality & Timestamp:**
   - Confirm the Bitcoin transaction is included in a Bitcoin block with **at least 6 confirmations** (and check its Merkle branch against the Bitcoin block header if verifying offline via SPV).
   - The Bitcoin block's median-time-past (MTP) proves cryptographically that the document hash existed on Êsi Chain **at or before** that Bitcoin block timestamp.

---

## 4. Annual Cost Estimate (Transparent Math)

### Transaction Size Assumptions
A standard SegWit anchor transaction with **1 input + 1 change output + 1 `OP_RETURN` (46-byte payload)** is:
- **P2WPKH (1-in, 1-change, 1-OP_RETURN):** ~10.5 vB overhead + 68 vB input + 31 vB change + 57 vB `OP_RETURN` output ≈ **166.5 vB** (or **~136 vB** if sweeping without change; **~150 vB** average across P2TR/P2WPKH with compact payloads).
- The table below uses **150 vB per transaction** as a clean baseline (multiply by `1.11` for 166.5 vB P2WPKH with change).

> **Important Note on USD Figures:** USD columns below use **clearly labeled illustrative BTC prices ($50,000/BTC and $100,000/BTC)** for budgeting only. They are **not** a live BTC market quote; recalculate using the live BTC/USD rate before budgeting.

| Cadence | Tx / Year | Fee Rate | Sats / Tx (150 vB) | BTC / Year | Illustrative USD @ $50k/BTC | Illustrative USD @ $100k/BTC |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| **Daily** | 365 | 2 sat/vB | 300 | 0.001095 BTC | ~$55 | ~$110 |
| **Daily** | 365 | 10 sat/vB | 1,500 | 0.005475 BTC | ~$274 | ~$548 |
| **Daily** | 365 | 50 sat/vB | 7,500 | 0.027375 BTC | ~$1,369 | ~$2,738 |
| **Every 6 hours** | 1,460 | 2 sat/vB | 300 | 0.004380 BTC | ~$219 | ~$438 |
| **Every 6 hours** | 1,460 | 10 sat/vB | 1,500 | 0.021900 BTC | ~$1,095 | ~$2,190 |
| **Every 6 hours** | 1,460 | 50 sat/vB | 7,500 | 0.109500 BTC | ~$5,475 | ~$10,950 |
| **Hourly** | 8,760 | 2 sat/vB | 300 | 0.026280 BTC | ~$1,314 | ~$2,628 |
| **Hourly** | 8,760 | 10 sat/vB | 1,500 | 0.131400 BTC | ~$6,570 | ~$13,140 |
| **Hourly** | 8,760 | 50 sat/vB | 7,500 | 0.657000 BTC | ~$32,850 | ~$65,700 |
| **OpenTimestamps (OTS)** | Any | Aggregated | ~0 (shared calendar) | ~0.000000 BTC | ~$0 marginal | ~$0 marginal |

**Recommended Initial Cadence (when built post-mainnet):**
- **Daily direct `OP_RETURN`** (~0.0011–0.0055 BTC/year at 2–10 sat/vB) for zero-dependency sovereignty, optionally paired with **hourly OpenTimestamps** aggregation at ~$0 marginal cost.
- Infrastructure cost: negligible (runs as a tiny cron/systemd job on an existing non-validator utility host; never on a validator or KMS host).

---

## 5. Risks & Mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| **Bitcoin fee spikes / mempool congestion** | Anchors delayed or overpay fees during high-demand periods (e.g., >100 sat/vB). | Cap max fee rate (`max_sat_per_vb`), use RBF (Replace-By-Fee), automatically back off from hourly/6-hourly to daily during spikes, and keep OpenTimestamps as a zero-fee fallback. |
| **Anchor wallet key compromise** | Attacker steals BTC in the hot anchor wallet or broadcasts fake `OP_RETURN` payloads. | Keep only a **minimal fee float** (e.g., 1–2 weeks of tx fees) in the hot wallet, funded manually from cold storage. **Fake anchors cannot fool verifiers:** verification checks the actual Êsi block header / CometBFT validator commit and document Merkle path, NOT who signed the Bitcoin transaction. |
| **Anchor service downtime** | Missed anchoring intervals while the daemon is offline. | Anchoring is **100% permissionless**: any independent operator, exporter, or backup daemon can anchor the latest Êsi `block_hash` at any time. Alertmanager notifies operators if no anchor confirms within `2x` the target cadence. |
| **Bitcoin chain reorganizations (reorgs)** | A 1–2 block Bitcoin reorg could briefly displace an unconfirmed or 1-conf anchor. | Verifiers and the proof-bundle exporter must wait for **at least 6 Bitcoin confirmations** (~60 minutes) before marking an anchor final. |
| **Privacy / PII leakage** | Putting raw document text, names, or invoice details into memos or `OP_RETURN` exposes them permanently on public blockchains. | **Hashes only — never PII or document contents.** For low-entropy or sensitive trade documents, hash with a random per-document 256-bit salt (`SHA-256(salt || document)`) stored alongside the document by the owner so brute-force dictionary attacks cannot match the hash. |
| **Scope boundary / legal over-claiming** | Users mistakenly treat a Bitcoin anchor as proof that a document's business claims are true or legally binding. | Clearly state in all UI/docs: Bitcoin anchoring proves **existence and non-tampering at or before time T (anti-backdating)** only—it does **not** verify the truthfulness, identity of signatories, or legal validity of the underlying trade document. |
| **Êsi chain archival dependency** | Even with Bitcoin anchors, verifying a block-hash anchor years later requires the corresponding Êsi block header & proof bundle. | Export self-contained offline proof bundles (document hash + tx memo + Merkle proof + Êsi block header + CometBFT commit + Bitcoin txid) at stamp time so verifiers never depend on a live Êsi RPC endpoint. |

---

## 6. Implementation Gate (Deferred)

- **Do NOT implement before Stage 3 / Mainnet.**
- When approved in the future, implement as a **standalone off-chain repository/service** (zero changes to `chain/` or `esichaind`).
