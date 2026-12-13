# ESI Chain

**Pay • Earn • Track — Worldwide**

ESI Chain is an open-source blockchain for everyday payments, staking rewards and trade tracking. It is built with the [Cosmos SDK](https://docs.cosmos.network) and [CometBFT](https://docs.cometbft.com) proof of stake.

- **Pay**: scan a merchant's QR code and pay in seconds. The merchant can cover the small network fee.
- **Earn**: stake ESI with validators and earn staking rewards from a capped emission (hard cap 1.5 billion ESI).
- **Track**: trade tracking, planned as part of the roadmap.
- **Run a node**: anyone can help run the network from a home PC, a Raspberry Pi, an Android phone or a free cloud server.

Chain facts: binary `esichaind`, coin **ESI** (base denom `uesi`, 1 ESI = 1,000,000 uesi), address prefix `esi`.

> **Status: test network.** ESI Chain currently runs as a local and prototype **test network**.
> **Disclaimer:** test network; test coins have no monetary value; nothing here is an offer to sell tokens.
> This software is experimental and has not been independently audited.

## Repository layout

| Path | What |
|---|---|
| [`chain/`](chain/) | The blockchain source (Cosmos SDK + Ignite), including the capped emission in `chain/app/esi_emission.go` |
| [`apps/qr-payments/`](apps/qr-payments/) | QR payment wallet (installable web app with an Earn/staking screen) and merchant app, served by a small Node server |
| [`apps/faucet/`](apps/faucet/) | Test-coin faucet with rate limits |
| [`node/testnet/`](node/testnet/) | Scripts for a local 3-validator test network |
| [`node/home-node/`](node/home-node/) | One-click home node installer, optional "become a validator" script, status page |
| [`node/scripts/`](node/scripts/) | Node configuration helper |
| [`mobile/`](mobile/) | **ESI Node** Android app source (runs a full node on a phone) |
| [`docs/`](docs/) | Guides (see below) |

## Quick start: build and run a local testnet

Requirements: Go 1.26+ (see `chain/go.mod`), Python 3, curl. Node.js 20+ for the apps.

```bash
git clone https://github.com/code-war1/esichain.git && cd esichain

# 1. Build the chain binary
go build -o build/esichaind ./chain/cmd/esichaind

# 2. Start a local 3-validator test network (chain ID esi-testnet-local)
node/testnet/init.sh
node/testnet/start.sh
node/testnet/status.sh

# 3. Optional: faucet, wallet and merchant apps
node apps/faucet/faucet.mjs &                 # faucet on http://127.0.0.1:8789
(cd apps/qr-payments && node server/server.mjs &)   # wallet http://127.0.0.1:8787/wallet/  merchant http://127.0.0.1:8787/merchant/

# 4. Stop
node/testnet/stop.sh
```

Run the chain tests with `go test ./...`.

The local test network creates fresh **test-only** keys in an unencrypted test keyring under `node/testnet/data/` (not committed). Never reuse them for anything real.

**Prototype limitation:** in chain mode the QR demo server holds the demo wallets' keys in a local test keyring and signs for them. That is fine for a local demo, but a real wallet must sign on the user's own device and never hand keys to a server.

## Run a node

| Where | How |
|---|---|
| **Home PC / laptop** (Linux, or Windows via WSL) | `node/home-node/install.sh` sets up a pruned full node and a status page at http://127.0.0.1:8800 |
| **Raspberry Pi** (arm64) | Same installer; build an arm64 binary with `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/esichaind-linux-arm64 ./chain/cmd/esichaind` |
| **Android phone** | The **ESI Node** app in [`mobile/`](mobile/) runs a full node while charging on Wi-Fi. Validator mode is off by default, because phones sleep |
| **Free cloud server** | A small VM is enough (about 1 GB RAM minimum, 2 GB comfortable). See the validator guide |
| **Validator** (advanced) | `~/.esichain/bin/become-validator.sh` after the node is synced. Only on a machine that stays online almost all the time |

See [docs/VALIDATOR_GUIDE.md](docs/VALIDATOR_GUIDE.md) and [docs/RUN_A_NODE.md](docs/RUN_A_NODE.md).

## Documentation

- [Validator and node guide](docs/VALIDATOR_GUIDE.md)
- [Running a node: PC, Raspberry Pi, phone, cloud](docs/RUN_A_NODE.md)
- [Token allocation](docs/TOKEN_ALLOCATION.md)
- [QR payments: wallet, merchant app and payment URI](apps/qr-payments/README.md)
- [Fee design](apps/qr-payments/docs/fee-design.md)
- [Stablecoin plan](apps/qr-payments/docs/stablecoin-plan.md)
- [Android ESI Node app](mobile/README.md)
- [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Code of Conduct](CODE_OF_CONDUCT.md)

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
