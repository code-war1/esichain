# Running an ESI Chain node

> Test network; test coins have no monetary value; nothing here is an offer to sell tokens.

A **full node** keeps a copy of the chain and helps share blocks. It cannot lose coins if it goes offline. A **validator** also signs blocks and earns staking rewards, but it must stay online almost all the time or it can be jailed or slashed. Start with a full node.

First build the binary:

```bash
go build -o build/esichaind ./chain/cmd/esichaind
```

## Home PC or laptop
```bash
node/testnet/init.sh && node/testnet/start.sh   # optional: a local test network to join
node/home-node/install.sh
```
Then open the status page at http://127.0.0.1:8800. On Windows, use WSL (see the [validator guide](VALIDATOR_GUIDE.md#windows-wsl)).

## Raspberry Pi (64-bit OS)
Build an arm64 binary, then run the same installer:
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/esichaind-linux-arm64 ./chain/cmd/esichaind
node/home-node/install.sh
```
Use a Pi with at least 2 GB RAM and a good power supply, and prefer an SSD or USB drive over an SD card for chain data.

## Android phone
The **ESI Node** app (`mobile/`) runs a pruned, state-synced full node. By default it runs only while the phone is charging on Wi-Fi. The "Keep phone awake" switch holds a wake lock so Android does not put the node to sleep; if the phone sleeps anyway, the node pauses and catches up later, and coins and stake stay safe. Validator mode is off by default because a sleeping phone could be jailed or slashed. See [mobile/README.md](../mobile/README.md).

## Free cloud server
A small virtual machine is enough (1 GB RAM minimum, 2 GB comfortable, 20 GB disk with pruning). Arm VMs such as Oracle Cloud's Always Free Ampere instances work well with the arm64 binary. Install as on a home PC, and keep RPC (26657) and the status page (8800) closed to the internet.

## Becoming a validator
Only on a machine that stays on almost all the time:
```bash
~/.esichain/bin/become-validator.sh
```
Read the [validator guide](VALIDATOR_GUIDE.md) first.
