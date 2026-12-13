# ESI token allocation

> Test network; test coins have no monetary value; nothing here is an offer to sell tokens.

ESI has a hard cap of **1,500,000,000 ESI**. 80% (1.2 billion) exists at genesis. The staking 20% (300 million) is emitted block by block as staking rewards, at 12.5% of the unminted remainder per year (see `chain/app/esi_emission.go`).

| Bucket | Share |
|---|---|
| Staking rewards | 20% |
| Community | 25% |
| Early supporters | 10% |
| Treasury | 15% |
| Team | 20% |
| Liquidity | 7% |
| Advisors | 3% |

The owners and addresses of each bucket will be decided before any public network. The machine-readable version is [`node/testnet/allocation.json`](../node/testnet/allocation.json).
