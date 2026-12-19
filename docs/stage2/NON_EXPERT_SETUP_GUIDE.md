# ESI Chain — Stage 2 Non-Expert Step-by-Step Setup Guide

This guide walks through setting up a **4-validator Stage 2 Private Testnet** with **sentry nodes**, **`cosmos-kms`** remote signing, and **Prometheus + Grafana** monitoring once the Founder has rented the servers. Every command can be copy-pasted.

---

## Before You Start (Checklist)

1. Rent **4 validator servers** (Dedicated CPU, Ubuntu 24.04 LTS) across **4 providers** (see `SERVER_SPECS_AND_COSTS.md`).
2. Rent **4 sentry servers** (1 paired with each validator) and **1 monitoring server**.
3. Write down each server's IP address in a private table:
   - `VAL1_IP`, `SENTRY1_IP` (Provider 1 — e.g. Hetzner)
   - `VAL2_IP`, `SENTRY2_IP` (Provider 2 — e.g. OVH)
   - `VAL3_IP`, `SENTRY3_IP` (Provider 3 — e.g. Scaleway)
   - `VAL4_IP`, `SENTRY4_IP` (Provider 4 — e.g. Vultr)
   - `MON_IP` (Monitoring host)
4. Use SSH keys (disable password login) on every server.

---

## Step 1: Install `esichaind` Binary on Every Validator & Sentry

SSH into each server and build (or download & verify SHA-256 of) `esichaind`:

```bash
# Option A: Build from the verified git commit on the server (requires Go 1.26.12+)
git clone https://github.com/code-war1/esichain.git
cd esichain
go build -o /usr/local/bin/esichaind ./chain/cmd/esichaind
esichaind version --long | grep -E 'cosmos_sdk_version|cometbft'
```

*(If downloading a pre-built release binary, always verify `sha256sum esichaind` against the published checksum before copying it to `/usr/local/bin/esichaind`.)*

---

## Step 2: Set Up Each Sentry Node First (Repeat on Sentries 1–4)

On **Sentry 1** (and repeat for Sentries 2, 3, 4):

```bash
cd esichain
sudo ESI_MONIKER="esi-sentry-1" \
     ESI_CHAIN_ID="esi-stage2-private" \
     ESI_VALIDATOR_IP="<VAL1_PRIVATE_OR_VPN_IP>" \
     ESI_MONITORING_IP="<MON_IP>" \
     ./node/stage2/setup-sentry.sh
```

The script prints the **Sentry Node ID** (for example `a1b2c3...@<SENTRY1_IP>:26656`). Save all 4 Sentry Node IDs!

---

## Step 3: Set Up Each Validator Node (Repeat on Validators 1–4)

On **Validator 1** (and repeat for Validators 2, 3, 4):

```bash
cd esichain
sudo ESI_MONIKER="esi-val-1" \
     ESI_CHAIN_ID="esi-stage2-private" \
     ESI_SENTRY_PEER="<SENTRY1_NODE_ID>@<SENTRY1_IP>:26656" \
     ESI_SENTRY_IP="<SENTRY1_IP>" \
     ESI_KMS_IP="<KMS1_IP_OR_127.0.0.1>" \
     ESI_MONITORING_IP="<MON_IP>" \
     ./node/stage2/setup-validator.sh
```

What this script automatically configures:
- Creates a dedicated `esichain` Linux user.
- Configures UFW firewall: **closes public P2P, RPC, REST, and gRPC**; allows P2P **only** from its paired Sentry IP, metrics `:26660` only from `MON_IP`, and KMS port `:26659` only from `KMS_IP`.
- Sets `pex = false` and `persistent_peers = "<SENTRY_PEER>"` in `config.toml`.
- Installs the `esichaind.service` systemd unit (disabled until genesis is copied).

Record the **Validator Node ID** printed at the end, then add it to `private_peer_ids` on its paired Sentry node.

---

## Step 4: Set Up `cosmos-kms` Remote Signer (Required for v0.55+)

> **Note:** TMKMS is deprecated from Cosmos SDK v0.55 onward. All ESI Chain validators use **`cosmos-kms`**.

On each validator's KMS host (or isolated local `cosmos-kms` user during Stage 2):

```bash
cd esichain
sudo ESI_CHAIN_ID="esi-stage2-private" \
     ESI_VALIDATOR_ADDR="tcp://<VAL1_PRIVATE_IP>:26659" \
     ./node/stage2/setup-cosmos-kms.sh
```

Follow the printed instructions to import/generate the validator consensus key inside `cosmos-kms` (never commit real keys to git or store them unencrypted on shared disks), set `priv_validator_laddr = "tcp://0.0.0.0:26659"` (bound to the private/VPN interface) in the validator's `config.toml`, and remove `priv_validator_key.json` from the validator host once `cosmos-kms` is verified signing.

---

## Step 5: Distribute Genesis & Start the Network

1. Copy the verified Stage 2 `genesis.json` (validated with `esichaind genesis validate-genesis` and `node/testnet/verify-genesis.py`) to `/var/lib/esichain/config/genesis.json` on all 4 validators and all 4 sentries.
2. Verify `sha256sum /var/lib/esichain/config/genesis.json` matches identically on all 8 nodes.
3. On each Sentry, add the other 3 Sentries to `persistent_peers` in `/var/lib/esichain/config/config.toml`.
4. Start Sentries first, then `cosmos-kms`, then Validators:
   ```bash
   sudo systemctl enable --now esichaind
   sudo journalctl -u esichaind -f
   ```

---

## Step 6: Start the Monitoring Stack (On `MON_IP`)

On the **Monitoring Host**:

```bash
cd esichain/node/stage2/monitoring
# Edit prometheus.yml to replace VAL1_IP..VAL4_IP and SENTRY1_IP..SENTRY4_IP with real IPs
docker compose up -d
```

Open Grafana at `http://<MON_IP>:3000` (put behind HTTPS / VPN before exposing) and verify all 4 validators and 4 sentries report `UP`, block height is advancing, missed blocks = 0, and Alertmanager routes test alerts to the private validator alert channel (`docs/INCIDENT_RESPONSE.md`).

---

## Step 7: Days 15–30 Real `v0.55` Upgrade & `cosmos-kms` Cutover Checklist

1. Pass governance `MsgSoftwareUpgrade` proposal for plan `"v0.55"` at target height `H`.
2. Wait for all 4 validators to halt cleanly at height `H` (`UPGRADE "v0.55" NEEDED`).
3. Back up `/var/lib/esichain/data` on every validator (rollback safety).
4. Replace `/usr/local/bin/esichaind` with the verified `v0.55.2` binary on all 4 validators and 4 sentries.
5. Verify `cosmos-kms` is active on all 4 validators (TMKMS retired).
6. Start all nodes: `sudo systemctl start esichaind`.
7. Confirm blocks resume past `H + 1`, `x/params` is removed, `ratelimit` module is active, and ML-DSA-65 remains OFF (`pub_key_types == ["ed25519"]`).
