# ESI Chain — Incident Response Plan (L7)

**Status:** Active runbook (rehearsed during Stage 2 Private Testnet and Stage 3 Public Testnet before mainnet)  
**Scope:** Consensus halts, chain splits, critical security vulnerabilities, fund-at-risk exploits, and coordinated emergency upgrades on ESI Chain (`esichaind`).  
**Design Principle:** No single party — including core maintainers or the Founder — has an on-chain kill switch or admin pause key. Emergency stops and patches are coordinated socially and cryptographically across independent validators representing **>= 2/3 of voting power**.

---

## 1. Private Verified Validator Alert Channel

Before any multi-validator testnet or mainnet launch, the core team maintains a private validator coordination channel with strict identity verification:

1. **Primary & Redundant Channels:**
   - **Real-time coordination:** Private end-to-end encrypted **Signal** group and/or self-hosted **Matrix** room (federation disabled or allowlisted) for active validators.
   - **Paging / 24x7 Escalation:** Dedicated **PagerDuty** (or Opsgenie) high-urgency alert routing for P0 incidents so on-call validator operators across timezones are woken immediately.
   - **Private Bug Reporting:** Security reports arrive through the private security disclosure contact in `SECURITY.md` (never in public GitHub issues or public chat).
2. **Out-of-Band Key Verification (Anti-Spoofing):**
   - Every core maintainer and every active validator operator publishes a **PGP** or **Ed25519** signing public key fingerprint in the repository's validator directory and verifies it out-of-band during onboarding.
   - **Rule:** Operators MUST **never** act on an unsigned halt or patch message in chat. Every P0 advisory must be detached-signed by **at least 2 core maintainers** using their verified keys.
   - Operators independently verify the advisory signature, git commit hash, and binary SHA-256 checksum before stopping or upgrading a node.

---

## 2. Severity Triage & SLAs

| Severity | Definition / Examples | Initial Alert SLA | Target Containment | Communication |
| :--- | :--- | :--- | :--- | :--- |
| **P0 — Critical** | Active fund theft or mint-cap breach, consensus split / AppHash mismatch, chain halt, critical remotely exploitable DoS or zero-day in `esichaind` / CometBFT / Cosmos SDK / IBC. | **< 15 minutes** (PagerDuty + Signal/Matrix) | Coordinated halt at agreed `--halt-height` or immediate stop if funds are actively draining; patch & restart via >= 2/3 voting power. | Private validator channel first; public status notice once chain is halted or patched; full post-mortem within **72 hours**. |
| **P1 — High** | Non-consensus vulnerability with high impact (e.g., RPC/API crash, faucet abuse, relayer stall, single-validator outage risk, non-exploited bug requiring expedited `x/upgrade`). | **< 1 hour** | Fix PR + deterministic release binary; expedited governance `MsgSoftwareUpgrade` proposal (L6) if state-breaking. | Private validator channel -> public release notes & advisory once mitigated. |
| **P2 — Medium / Low** | Minor operational bug, non-critical telemetry gap, documentation error, or low-severity dependency advisory. | **< 24 hours** | Scheduled in next planned release window. | Standard GitHub issue / release changelog. |

---

## 3. Coordinated Halt-and-Patch Runbook (P0)

### Phase A — Triage & Verification (0–15 min)
1. Confirm the report with reproducible evidence (logs, AppHash, block height, transaction hash, or PoC) on an isolated node.
2. Assign an **Incident Commander (IC)** and **Release Lead** from core maintainers.
3. Determine whether the issue requires:
   - **Immediate graceful stop** (active fund drain or chain already halted), or
   - **Coordinated halt height** (`--halt-height <H>`, e.g., current height + 30–100 blocks) so all validators stop deterministically at the same state root.

### Phase B — Signed Advisory & Coordinated Halt
1. Maintainers publish a **PGP/Ed25519-signed P0 Advisory** (signed by >= 2 maintainers) in the private validator channel containing:
   - Incident ID, severity, affected binary version(s), and brief impact summary (without leaking exploit payloads publicly while unpatched).
   - Recommended action: exact `--halt-height <H>` (or immediate `systemctl stop esichaind`).
   - Reminder to disable automatic restart loops (`Restart=no` or `systemctl stop`) until patched.
2. Each validator operator independently verifies the signatures and applies the halt:
   ```bash
   # Coordinated halt at agreed height H (set in app.toml or CLI flag):
   esichaind start --halt-height <H>
   # Or immediate graceful stop when active exploit requires instant containment:
   sudo systemctl stop esichaind
   ```
3. Operators confirm in the private channel once stopped, reporting their final committed height and AppHash. Consensus halts safely once **> 1/3** voting power stops (and cannot resume until **> 2/3** agree on the patched binary).

### Phase C — Patch, Independent Verification, & Restart
1. Core maintainers prepare the minimal fix on a private security branch, run full CI (`go test -race ./...`, `gosec ./chain/...`, `govulncheck` allowlist check), and tag a deterministic release binary with published **SHA-256 checksums** and **signed git tag**.
2. Validators representing **>= 2/3 voting power** independently:
   - Inspect the source diff (or verify reproducible build hash),
   - Verify maintainer signatures on the release tag and checksums,
   - Back up `~/.esichain/data` and `priv_validator_state.json` before restarting,
   - Upgrade `esichaind` (via direct binary replacement at the halted height if non-state-migrating, or via a coordinated state-migration / expedited `x/upgrade` if state must be migrated).
3. Remove `--halt-height` (reset to `0`), restart `esichaind`, and verify:
   - Block production resumes cleanly at `H + 1`,
   - AppHash matches across all validators,
   - Monitoring (Prometheus/Grafana) shows 0 missed blocks and healthy peer counts.

---

## 4. Rehearsal Protocol (Launch Gates)

An untested incident plan is not a plan. Rehearsals are mandatory launch gates:

1. **Stage 2 — Private Testnet (60-Day Gate):**
   - Conduct **at least 1 full P0 halt-and-patch drill** during Days 31–45 across all 5 validators:
     - Issue a signed mock P0 advisory with a target `--halt-height`.
     - Verify every validator stops at the exact target height with identical AppHash.
     - Distribute a signed patched binary (version bump), verify checksums, and restart cleanly without state corruption or double-signing.
   - Conduct **1 rehearsed `x/upgrade`** (Days 15–30) and **1 rehearsed slashing/jailing event** (Days 31–45).
   - Record actual time-to-alert, time-to-halt, and time-to-recovery; fix any gaps before Stage 3.
2. **Stage 3 — Public Testnet (90-Day Gate):**
   - Rehearse the alert channel and signed-advisory workflow with external public testnet validators.
   - Verify bug-bounty intake, triage SLAs, and at least one expedited `MsgSoftwareUpgrade` governance proposal (L6) end-to-end.
   - Gate exit requires **0 open critical/high bugs for the final 30 continuous days**.

---

## 5. Post-Incident Public Post-Mortem (72-Hour SLA)

Within **72 hours** of resolving any P0 or P1 incident (once the network is safe and >= 2/3 of validators have patched), the core team publishes a public post-mortem in the repository (`docs/postmortems/YYYY-MM-DD-<incident-id>.md`) covering:

1. **Summary & Impact:** Exact start/end timestamps (UTC), affected block heights, and whether any funds or liveness were impacted.
2. **Root Cause Analysis:** Technical explanation of the bug or operational failure.
3. **Timeline:** Minute-by-minute log from detection -> alert -> halt -> patch -> recovery.
4. **Corrective Actions:** Concrete code fixes, regression tests, monitoring alerts, and process changes with owners and tracking commits.
