# ESI Chain: volunteer validator guide (plain English)

> **Status: test network.** Public download links, the public genesis file and peer addresses will be added when a public testnet launches.
> Test network; test coins have no monetary value; nothing here is an offer to sell tokens.

There are two ways to help:

| | **Full node** (easy, safe) | **Validator** (advanced) |
|---|---|---|
| What it does | Keeps a copy of the chain, checks blocks, shares them | Also *signs* blocks and earns staking rewards |
| Risk | None to your coins | If it's offline too long, it's **jailed** and a small part of its stake is **slashed** |
| Uptime needed | Whenever you like | Almost 24/7 |
| Good for | Home PC, laptop, Raspberry Pi, Android phone (ESI Node app) | Free cloud VM, always-on PC |

---

## 1. Easy path: the one-click home node

Works on **Linux** (Ubuntu/Debian), **Raspberry Pi OS (64-bit)** and **Windows through WSL** (see below).

```bash
# build the binary first (or download a release binary when one is published)
go build -o build/esichaind ./chain/cmd/esichaind

node/home-node/install.sh
```

It does six things by itself:
1. Checks your computer (CPU type, RAM, free disk).
2. Gets `esichaind` (amd64 or arm64) and checks its SHA-256 if you set `ESI_BINARY_SHA256`.
3. Sets up a **pruned** node in `~/.esichain` (keeps only recent history, so it stays small).
4. Starts it as a **background service** (systemd user service; if that isn't available, a simple background process).
5. Waits until it answers.
6. Opens a **status page** at **http://127.0.0.1:8800**. It shows: node running, **synced yes/no**, **peers**, block height, and **rewards waiting** if you're a validator.

Settings you can pass: `ESI_GENESIS` or `ESI_GENESIS_URL`, `ESI_PEERS`, `ESI_BINARY` or `ESI_BINARY_URL`, `ESI_MONIKER` (your node's name), `ESI_PORT_OFFSET` (to run two nodes on one computer).

By default the installer joins the **local** test network created by `node/testnet/init.sh` on the same computer. To join another network, point `ESI_GENESIS`/`ESI_GENESIS_URL` and `ESI_PEERS` at that network.

The installer was tested against a local 3-validator test network: it set up a node that synced within seconds and found 3 peers, and `become-validator.sh` then turned it into an active validator with rewards accruing.

### Optional: become a validator with one command
Only do this if the computer stays on almost all the time.
```bash
~/.esichain/bin/become-validator.sh
```
It waits until your node is synced. Then it creates a **password-protected key** and shows **24 secret words** (write them on paper, keep them offline, and never type them into a website). It gets test coins from the faucet if `ESI_FAUCET_URL` is set, and stakes 1 ESI (change this with `ESI_STAKE_UESI`) to create your validator.

### Windows (WSL)
1. Open PowerShell as administrator and run `wsl --install -d Ubuntu`, then restart.
2. Open "Ubuntu", run `sudo apt update && sudo apt install -y curl python3`, then run the installer above.
3. WSL stops when Windows sleeps. That's fine for a full node, but **not** for a validator. To keep WSL running, enable systemd in WSL (`/etc/wsl.conf` → `[boot] systemd=true`) and turn off Windows sleep, or use a cloud VM for validating.
4. To let other nodes connect in, forward port 26656 from Windows to WSL (`netsh interface portproxy …`). This is optional, because outgoing connections are enough to sync.

### Phones
Use the **ESI Node** Android app (`mobile/`). It runs a full node only on Wi-Fi + charging by default. Validator mode is off by default, because phones sleep.

---

## 2. Requirements

Measured on an 8-core / 16 GB Linux machine running several validators plus a home node and a phone-node simulation. Block time was about 2 s and the chain was only a few hundred blocks old, so treat the disk numbers as a **starting point**:

| What | Measured | Plan for (public testnet) |
|---|---|---|
| RAM per node | **≈220–240 MB** resident (validator or full node) | 1 GB minimum, 2 GB comfortable |
| CPU | **≈3% of one core** on average | 1 vCPU (2 for a validator) |
| Disk | binary ≈155 MB (amd64) / ≈102 MB (arm64). Chain data ≈10 MB after ~500 blocks | 20 GB+ with pruning, and grows with use |
| Network | small. One open TCP port (26656) helps others connect | any stable home broadband |
| arm64 phone binary | synced the testnet by **state sync** in under a minute (under emulation) | 2 GB+ RAM phone |

**Do the free cloud VMs fit?**
- **Oracle Cloud Always Free, Ampere A1 (arm64)**: yes, easily. The free allowance (up to 4 Arm cores / 24 GB RAM total) is far above what a node needs. Use the arm64 binary. This is the **best free option for a validator**.
- **Google Cloud free tier, e2-micro (1 GB RAM, shared CPU, 30 GB disk)**: it fits for a **test network full node or small validator**, but with little headroom. Add 1–2 GB of swap and keep pruning on. Expect to outgrow it if the chain gets busy.
- Both need a sign-up with a card for identity checks. Each volunteer does that themselves.

---

## 3. Manual install (for experienced operators)
```bash
esichaind init <your-name> --chain-id <chain-id> --default-denom uesi
curl -L <GENESIS_URL> -o ~/.esichain/config/genesis.json   # check its sha256 against the announced one
# set persistent_peers in ~/.esichain/config/config.toml, minimum-gas-prices = "0.005uesi" in app.toml
esichaind start
```

### Joining at genesis (gentx), before the chain starts
```bash
esichaind keys add validator                       # write down the 24 words
# the coordinator adds your address to the draft genesis, then:
esichaind genesis gentx validator 1000000uesi --chain-id <chain-id> --moniker <name> \
  --commission-rate 0.05 --commission-max-rate 0.20 --commission-max-change-rate 0.01
# send the file in ~/.esichain/config/gentx/ to the coordinator (pull request to the genesis repo)
```

### Joining after launch
Run `become-validator.sh`, or `esichaind tx staking create-validator validator.json --from validator --gas auto --gas-prices 0.005uesi`.

---

## 4. Staking and rewards (how you earn)
- ESI has a **hard cap of 1.5 billion**. 1.2 billion exist at genesis. The other **300 million (the "staking" 20%) are created block by block as rewards**, like Bitcoin's mining reward but for staking instead of mining.
- Each year the chain releases **12.5% of what's still unreleased**, so rewards **shrink over time**: about 37.5M ESI in year 1, and half of the remaining pool every ~5.2 years. The total can never pass 1.5B (code: `chain/app/esi_emission.go`).
- Rewards go to validators **and** to anyone who stakes with them (delegators), in proportion to stake. The validator keeps its **commission** (default 5%), and 2% goes to the community pool.
- **Yearly reward rate**: if about 25% of coins are staked, it's roughly **11–12%** (that's what the local test network shows). It goes **down** as more people stake. It's an estimate, not a promise.
- Claim rewards with the wallet's **Earn → Claim** button, or `esichaind tx distribution withdraw-rewards <valoper> --from <key> --commission`.
- Unstaking takes **21 days** on the planned public network (10 minutes on the local test network).

## 5. Safety basics
1. **Never share your 24 words**, and never type them into a website, chat or "support" form. Nobody from ESI will ever ask for them.
2. Keep a **backup of `~/.esichain/config/priv_validator_key.json`** offline. **Never run two copies of the same validator** at the same time: double-signing gets the validator **slashed 5% and banned permanently** (tombstoned).
3. **Downtime**: missing too many blocks gets a validator **jailed** (test network: 10 minutes) with a small slash. Unjail with `esichaind tx slashing unjail --from validator`.
4. Only download `esichaind` and the genesis file from the official links, and **check the SHA-256**.
5. Keep the machine updated, use a firewall (only 26656 open to the internet; keep RPC 26657 and the status page on localhost), and use SSH keys, not passwords.
6. Test coins have no monetary value, and nobody is promised any amount of coins or money.
