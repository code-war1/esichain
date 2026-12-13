# esichain (chain source)

The ESI Chain blockchain, built with the Cosmos SDK and CometBFT and scaffolded with Ignite CLI.

- Binary: `esichaind` · coin: ESI (base denom `uesi`) · address prefix: `esi`
- `app/esi_emission.go`: 1.5 billion ESI hard cap with a decaying staking-reward emission.

## Build and test

```bash
go build ./...
go build -o build/esichaind ./chain/cmd/esichaind
go test ./...
```

For a local 3-validator test network, see [`../node/testnet/`](../node/testnet/) and the [top-level README](../README.md).

With Ignite CLI installed, `ignite chain serve` also builds, initializes and starts a development chain (configured by `config.yml`).

See the [Cosmos SDK docs](https://docs.cosmos.network) and [Ignite CLI docs](https://docs.ignite.com).

> Test network; test coins have no monetary value; nothing here is an offer to sell tokens.
