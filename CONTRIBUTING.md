# Contributing to ESI Chain

Thanks for your interest in ESI Chain. Contributions of all kinds are welcome: bug reports, documentation, tests, code, translations and node-operator feedback.

## Ground rules

- Be respectful. This project follows the [Code of Conduct](CODE_OF_CONDUCT.md).
- ESI Chain is a **test network**. Test coins have no monetary value, and nothing in this project is an offer to sell tokens.
- **Never commit secrets**: private keys, mnemonics, keyring folders, `node_key.json`, `priv_validator_key.json`, keystores, tokens or `.env` files. The `.gitignore` blocks the usual names, but please check your changes before opening a pull request.
- Report security problems privately, as described in [SECURITY.md](SECURITY.md). Do not open a public issue for them.

## Development setup

Requirements: Go 1.26+ (see `go.mod`), Python 3, curl, and Node.js 20+ for the apps.

```bash
go build ./...
go test ./...
```

Start a local test network as described in the [README](README.md#quick-start-build-and-run-a-local-testnet).

## Making a change

1. Fork the repository and create a branch for your change.
2. Keep changes focused and explain **what** changed and **why** in the pull request description.
3. Add or update tests and documentation where relevant.
4. Make sure `go build ./...` and `go test ./...` pass in `chain/`, and that the app tests pass if you touched `apps/`.
5. Open a pull request against `main`.

## Chain upgrades

Changes to the chain itself are released as new versions. On a live network, upgrades are proposed and voted on through on-chain governance, and validators switch to the new version at an agreed block height.

## License

By contributing, you agree that your contributions are licensed under the [Apache License 2.0](LICENSE).
