# ESI Chain — Non-Expert Stage 2 Setup, Monitoring & Operations Guide

> **Plain-English copy-paste guide** for launching and safely running your Stage 2 Private Testnet servers (Ubuntu 24.04 LTS). **NO servers are provisioned automatically** — rent only **1–2 validators** (plus their sentries and 1 monitoring host) from Russia-payable non-Russian data centres (**FirstVDS** Netherlands/Kazakhstan and/or **Timeweb Cloud** Amsterdam/Frankfurt/Almaty — see `docs/stage2/SERVER_SPECS_AND_COSTS.md`). Volunteer operators run the other 2–3 validators.

---

## Step 1 — Before You Run Any Script (SSH Keys First!)

1. When creating each Ubuntu 24.04 LTS server in FirstVDS or Timeweb Cloud, **upload your SSH public key** (`~/.ssh/id_ed25519.pub`) during server creation.
2. Test logging in with your SSH key (`ssh root@<SERVER_IP>`) **before** running the setup scripts — our scripts automatically disable SSH password logins (`PasswordAuthentication no`), enable `fail2ban`, enable `unattended-upgrades`, enable `chrony` NTP, and lock down the UFW firewall.

---

## Step 2 — Install & Verify the `esichaind` Binary (SDK `v0.55.2`, Exact Commit + SHA-256 — L24)

Stage 2 starts **directly on Cosmos SDK `v0.55.2`** (L20) with **`cosmos-kms` enabled from Day 1** (TMKMS is deprecated and NOT used). Every operator **MUST** check out the exact pinned commit from `docs/stage2/STAGE2_RELEASES.md` and verify the binary's SHA-256 checksum before starting any node:

```bash
# 1. Check out the EXACT published Stage 2 commit (see docs/stage2/STAGE2_RELEASES.md):
git clone https://github.com/code-war1/esichain.git
cd esichain
git checkout 2c84b9a696ad2768bfc27816af2987a255f48eb8

# 2. Build deterministically for this server (amd64 for VPS, arm64 for Raspberry Pi/ARM):
./scripts/build-stage2-release.sh --arch amd64 --out-dir ./build/stage2-release --verify

# 3. Install and verify the installed binary's SHA-256 checksum (aborts on mismatch):
sudo install -m 0755 ./build/stage2-release/esichaind-linux-amd64 /usr/local/bin/esichaind
bash node/stage2/verify-binary-checksum.sh /usr/local/bin/esichaind amd64
esichaind version --long | grep cosmos_sdk_version
```

> **Do NOT start `esichaind` if `verify-binary-checksum.sh` reports a mismatch.**

---

## Step 2A — Mandatory Key & Upgrade-Binary Safety Rules (L9, L11, L24)

- **Cosmovisor MUST run with `DAEMON_ALLOW_DOWNLOAD_BINARIES=false`.** Never let a node download upgrade binaries itself. For every upgrade, verify the binary's exact commit and SHA-256 checksum against the published Stage 2 release manifest (L24), and only then install it into `cosmovisor/upgrades/<name>/bin/`. In the systemd unit: `Environment="DAEMON_ALLOW_DOWNLOAD_BINARIES=false"`.
- **NEVER run `esichaind keys import` on any file you did not create yourself.** Key import decodes OpenPGP ASCII armor through `golang.org/x/crypto/openpgp/armor`, which is affected by GO-2026-5932 (reachable via `esichaind keys export` / `keys import`). A crafted file from someone else could exploit it.
- **Real founder and validator keys stay on hardware (L9).** Validator consensus keys live only with the remote signer (`cosmos-kms`); founder and multisig signer keys stay on hardware wallets. Never export or import them as files with `esichaind keys`.

## Step 3 — Set Up Each Sentry Node First

Run on each **Sentry** server:

```bash
sudo ESI_MONIKER="esi-sentry-1" \
     ESI_MONITORING_IP="<MONITORING_SERVER_IP>" \
     bash node/stage2/setup-sentry.sh
```

Write down the printed **Sentry Node ID** (you need it for Step 4).

---

## Step 4 — Set Up Each Validator Node & `cosmos-kms`

Run on each **Validator** server (replaces `<SENTRY_NODE_ID>` and `<SENTRY_IP>` from Step 3):

```bash
sudo ESI_MONIKER="esi-val-1" \
     ESI_SENTRY_PEER="<SENTRY_NODE_ID>@<SENTRY_IP>:26656" \
     ESI_SENTRY_IP="<SENTRY_IP>" \
     ESI_MONITORING_IP="<MONITORING_SERVER_IP>" \
     bash node/stage2/setup-validator.sh
```

Then configure **`cosmos-kms`** on the validator (or dedicated KMS host) from Day 1:

```bash
sudo bash node/stage2/setup-cosmos-kms.sh
```

Finally, copy the shared Stage 2 `genesis.json` to `/var/lib/esichain/config/genesis.json`, add the printed **Validator Node ID** to `private_peer_ids` on your paired sentry, and start both nodes:

```bash
sudo systemctl enable --now esichaind
```

---

## Step 5 — Set Up Monitoring, Telegram Alerts & Phone Explorer

Run on your **Monitoring Host** (Docker + Docker Compose installed):

### 5A. Configure Private Telegram Channel Alerts (L23 — `bot_token_file` Outside Git)
1. Open Telegram, message `@BotFather`, run `/newbot`, and copy the **Bot Token**.
2. Create a **private Telegram channel** (not a public channel), add your bot as an administrator with permission to post messages, post one test message, and fetch the channel **Chat ID** (a negative `-100...` integer, e.g., `-1001234567890`).
3. Store the bot token in a root-protected file **outside the git repository** (never inside the repo or committed to git):
   ```bash
   sudo mkdir -p /etc/esichain/secrets
   sudo chmod 700 /etc/esichain/secrets
   printf '%s' 'YOUR_TELEGRAM_BOT_TOKEN' | sudo tee /etc/esichain/secrets/telegram_bot_token >/dev/null
   sudo chmod 600 /etc/esichain/secrets/telegram_bot_token
   ```
   `docker-compose.yml` mounts `/etc/esichain/secrets/telegram_bot_token` read-only (`:ro`) at `/run/secrets/telegram_bot_token`, which `alertmanager.yml` reads natively via `bot_token_file`.
4. On the Monitoring host, set your private channel's negative `chat_id` in `node/stage2/monitoring/alertmanager.yml` (replacing `-1000000000000`), and edit `node/stage2/monitoring/prometheus.yml` with the private IPs of all validators and sentries.
5. After starting Docker Compose (Step 5B), run the **end-to-end alert delivery test**:
   ```bash
   bash node/stage2/monitoring/test-telegram-alert.sh
   ```
   Confirm the script prints `PASS: Alertmanager accepted the test alert (HTTP 200)` and that `[FIRING] INFO — ESIStage2TelegramTest` arrives in your **private Telegram channel** within ~15 seconds (followed by `[RESOLVED]` after 5 minutes).

### 5A-bis. Install Pinned `node_exporter` on Every Validator & Sentry
Run on each validator and sentry so disk, RAM, CPU, and clock-drift alerts fire:
```bash
sudo bash node/stage2/install-node-exporter.sh
```
*(Installs pinned `node_exporter v1.13.1` with verified SHA-256 checksum on port 9100; UFW restricts port 9100 to `ESI_MONITORING_IP` only.)*

### 5B. Configure the Phone-Friendly Testnet Explorer (Ping.pub)
1. Edit `node/stage2/monitoring/explorer/esichain-testnet.json` and set your sentry HTTPS RPC & REST URLs.
2. Start Prometheus, Alertmanager, Grafana, and Ping.pub Explorer together:
   ```bash
   cd node/stage2/monitoring
   docker compose up -d
   ```
3. Place Caddy or Nginx with HTTPS in front of `127.0.0.1:8080` (explorer) and bookmark it on your phone to view validator uptime, missed blocks, and proposals anytime.

### 5C. Set Up an Outside Uptime Check (Independent of Your Servers)
If your entire monitoring server goes down, it cannot send alerts. Add a free external check using **UptimeRobot** or **Healthchecks.io**:
- Monitor your public sentry RPC endpoint (`https://rpc-testnet.YOUR_DOMAIN/status`) every 5 minutes.
- Point UptimeRobot / Healthchecks.io alerts to your **Telegram** or email so you are notified even if the monitoring host itself is offline.

---

## Step 6 — Daily 1-Minute Health Check (Copy-Paste Safe)

Run this one command on each Founder validator/sentry once per day:

```bash
sudo ESI_VALOPER_ADDR="esivaloper1..." bash node/stage2/daily-health-report.sh
```

- Prints plain-English `[OK]` or `[PROBLEM]` for service status, block height, sync, peers, jailed status, disk %, RAM %, CPU load, clock sync, and failed SSH count.
- **Key-safe by design:** never reads or prints private keys, mnemonics, `priv_validator_key.json`, `node_key.json`, or tokens — safe to copy-paste for review.

---

## Step 7 — Weekly 10-Minute Operator Checklist

Every Sunday, take 10 minutes to verify these 5 items:

1. **Alerts reviewed:** Check Telegram alert history and Grafana — confirm zero unresolved warnings.
2. **Disk space:** Confirm every node is well below 80% disk usage (`df -h /`) and track weekly GB growth.
3. **Software version match:** Confirm all 4 validators run the exact same `esichaind version` and commit hash.
4. **Failed-login log:** Check `sudo fail2ban-client status sshd` and `/var/log/auth.log` to verify brute-force IPs are being banned and zero unexpected logins occurred.
5. **Node config backup (NEVER keys):** Back up `config.toml`, `app.toml`, `genesis.json`, and `node/stage2/monitoring/*.yml` (without tokens) off-server. **Never copy `priv_validator_key.json` or KMS keys into cloud backups or git.**

---

## Step 8 — Planned Alert Break Tests (Before Declaring Stage 2 Ready)

Never trust an alert you have never seen fire. Run these 3 safe break tests during Days 1–14 (or Days 31–45) and confirm every Telegram alert fires AND resolves:

### Break Test 1 — Deliberately Stop a Node
```bash
sudo systemctl stop esichaind
# Wait 1-2 minutes -> confirm Telegram receives ESIChainHalt / ESIValidatorMissedBlocks (and UptimeRobot if sentry).
sudo systemctl start esichaind
# Confirm Telegram receives [RESOLVED] and daily-health-report.sh shows [OK].
```

### Break Test 2 — Safely Fill Disk Past 80% with a Dummy File
```bash
# Create a temporary dummy file pushing root disk to ~82% (adjust size to your free space; leave >= 5 GB free!):
sudo fallocate -l 30G /tmp/esi-disk-alert-test.bin
df -h /
# Wait 2-3 minutes -> confirm Telegram receives ESIDiskSpaceHigh (>80%).
sudo rm -f /tmp/esi-disk-alert-test.bin
# Confirm Telegram receives [RESOLVED].
```

### Break Test 3 — Temporarily Cut a P2P Network Link
```bash
# On a validator, temporarily deny P2P from its sentry IP:
sudo ufw insert 1 deny from <SENTRY_IP> to any port 26656 proto tcp
# Wait 1-2 minutes -> confirm Telegram receives ESILowPeerCount (<1 peer).
# Immediately remove rule #1 to restore peering:
sudo ufw delete 1
# Confirm Telegram receives [RESOLVED] and peers reconnect.
```
