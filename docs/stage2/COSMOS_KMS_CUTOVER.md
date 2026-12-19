# Stage 2 Cosmos-KMS Separate-Host Setup & One-Signer-at-a-Time Cutover (L30 / F-04)

## Upstream Reference
- **Repository:** `https://github.com/cosmos/kms`
- **Pinned Release Tag:** `v0.1.0` (commit `4bd83922ee35b4d7db8e9f805bbbe3de12b22893`)
- **Documentation:** `https://docs.cosmos.network/sdk/latest/kms/remote-signing`
- **Deterministic Build (`linux/amd64`, Go 1.27.3, `CGO_ENABLED=1`):**
  ```bash
  git clone https://github.com/cosmos/kms.git
  cd kms && git checkout 4bd83922ee35b4d7db8e9f805bbbe3de12b22893
  CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /usr/local/bin/kms ./cmd/kms
  sha256sum /usr/local/bin/kms
  # Expected: 2dd4aa84bbf05ec85dabdaedf5b9f41fe1eeb93574248109eab5a2a2668406cc
  ```

## Separate-Host Architecture (Mandatory)
- **Never co-locate `cosmos-kms` on the validator host.** Run `kms` on a dedicated hardened KMS host (or offline-access bastion) connected to the validator over a private network / WireGuard tunnel.
- `cosmos/kms` uses a **dial-out model**: the validator listens on `priv_validator_laddr = "tcp://<VALIDATOR_WG_IP>:26659"` (firewalled via UFW to accept port 26659 **ONLY** from the KMS host IP), and `kms` dials outbound to it — so the KMS host exposes **zero inbound ports**.

## One-Signer-at-a-Time Cutover Procedure (Double-Sign Safe)

> **CRITICAL:** Never run two signers (or local `priv_validator_key.json` + remote `cosmos-kms`) with the same consensus key at the same time. Always carry `priv_validator_state.json` forward.

1. **Halt the validator cleanly:**
   ```bash
   sudo systemctl stop esichaind
   sudo systemctl is-active esichaind # MUST print 'inactive'
   ```
2. **Record and transfer `priv_validator_state.json` to the KMS host:**
   ```bash
   cat /var/lib/esichain/data/priv_validator_state.json
   # Copy over SSH/SCP to the KMS host:
   # /var/lib/cosmos-kms/state/esi-stage2-private_priv_validator_state.json (chmod 600, owned by cosmoskms)
   ```
3. **Transfer `priv_validator_key.json` to the KMS host and securely remove it from the validator:**
   ```bash
   # Copy to /var/lib/cosmos-kms/secrets/esi-stage2-private_priv_validator_key.json (chmod 600, owned by cosmoskms)
   # On the validator host ONLY after verifying checksum on KMS host:
   sudo shred -u /var/lib/esichain/config/priv_validator_key.json
   ```
4. **Configure `priv_validator_laddr` on the validator** to bind the private/WireGuard IP (port 26659) and allow ONLY the KMS host IP in UFW.
5. **Start `cosmos-kms` on the KMS host first**, then start `esichaind` on the validator host:
   ```bash
   # On KMS host:
   sudo systemctl enable --now cosmos-kms
   sudo journalctl -u cosmos-kms -n 30

   # On Validator host:
   sudo systemctl start esichaind
   sudo journalctl -u esichaind -n 30
   ```
6. **Verify continuous block signing** for at least 100 blocks via `esichaind status` and Prometheus metrics.
