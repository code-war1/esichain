# ESI Chain — Stage 2 Server Specs & Monthly Cost Table

> **No servers have been provisioned.** The Founder rents servers directly using the specs below.
> **Rule (P4):** Validators MUST run on **Dedicated CPU** instances — never shared/burstable vCPU — to avoid steal-time missed blocks and false downtime slashing.

---

## 1. Required Server Roles & Specifications

| Role | Qty | CPU | RAM | Disk (NVMe SSD) | Network / Firewall | Notes |
|---|---:|---|---|---|---|---|
| **Validator** | 4 | **4 Dedicated vCPU** | 8 GB | 160+ GB NVMe | Private peering to own sentry ONLY (`pex=false`); public P2P/RPC/API closed | 1 per cloud provider (max 25% voting power per provider) |
| **Sentry Node** | 4 (or 8) | 2 vCPU | 4 GB | 80+ GB NVMe | Public TCP 26656 (P2P); private link to its validator | Shields validator IP via `private_peer_ids` |
| **`cosmos-kms` Signer** | 4 (co-located or dedicated) | 1–2 vCPU | 1–2 GB | 20 GB SSD | Encrypted WireGuard / mTLS link to its validator ONLY | Replaces deprecated TMKMS from v0.55 onward |
| **Monitoring Host** | 1 | 2 vCPU | 4 GB | 80 GB SSD | Private scrape of `:26660` & `:9100`; Grafana over HTTPS/VPN | Runs Prometheus + Grafana + Alertmanager |

*Note on `cosmos-kms`:* For Stage 2, `cosmos-kms` can either run on a tiny dedicated $5–$7/mo VM per validator (recommended for real isolation) or as a hardened isolated systemd service on the validator host before moving to hardware HSM + dedicated signer hosts for mainnet.

---

## 2. Provider-by-Provider Monthly Cost Table (Estimated USD / Month)

> Prices below are standard published on-demand list prices as of late 2026 (excluding VAT where applicable). Actual billed amounts may vary slightly by region and EUR/USD exchange rate.

### A. Validator Node (4 Dedicated vCPU, 8–16 GB RAM, 160+ GB NVMe)

| Provider | Recommended Plan (Dedicated CPU) | Specs | Est. Cost / Month |
|---|---|---|---:|
| **Hetzner Cloud** | CCX23 (Dedicated vCPU, EU) | 4 Dedicated vCPU, 16 GB RAM, 160 GB NVMe | **~$28–$32** |
| **OVHcloud** | B3-16 or C3-8 (Public Cloud) / Rise Bare Metal | 4 Dedicated vCPU, 8–16 GB RAM, 100–200 GB NVMe | **~$40–$55** |
| **DigitalOcean** | CPU-Optimized Basic Dedicated (`c-4`) | 4 Dedicated vCPU, 8 GB RAM, 50–100 GB NVMe (+ volume) | **~$84–$94** |
| **Vultr** | Optimized Cloud — CPU Optimized (`voc-c-4c-8gb`) | 4 Dedicated vCPU, 8 GB RAM, 150 GB NVMe | **~$60–$72** |
| **Scaleway** | PRO2-S / POP2-4C-16G (Dedicated) | 4 Dedicated vCPU, 16 GB RAM, 150 GB NVMe | **~$45–$65** |

### B. Sentry Node (2 vCPU, 4 GB RAM, 80 GB NVMe)

| Provider | Recommended Plan | Specs | Est. Cost / Month |
|---|---|---|---:|
| **Hetzner Cloud** | CX22 / CPX21 | 2–3 vCPU, 4 GB RAM, 40–80 GB NVMe | **~$6–$10** |
| **OVHcloud** | D2-4 / B3-8 | 2 vCPU, 4–8 GB RAM, 50–80 GB NVMe | **~$10–$18** |
| **DigitalOcean** | Regular Droplet (4 GB) | 2 vCPU, 4 GB RAM, 80 GB SSD | **~$24** |
| **Vultr** | Cloud Compute (4 GB) | 2 vCPU, 4 GB RAM, 80 GB NVMe | **~$20–$24** |
| **Scaleway** | DEV1-M / PLAY2-NANO | 3 vCPU, 4 GB RAM, 40–80 GB NVMe | **~$12–$18** |

### C. Monitoring Host (1x) & Optional Dedicated `cosmos-kms` Hosts (4x)

| Component | Recommended Plan | Est. Cost / Month |
|---|---|---:|
| **Monitoring Host** (1x Prometheus + Grafana + Alertmanager) | Hetzner CPX21 or OVH B3-8 (2–3 vCPU, 4 GB RAM, 80 GB NVMe) | **~$10–$15** |
| **Dedicated `cosmos-kms` Signer VMs** (4x, optional isolation) | 1 vCPU, 1–2 GB RAM, 20 GB SSD (~$5–$7 each) | **~$20–$28** |

---

## 3. Recommended Stage 2 Multi-Provider Mix (Total Monthly Budget)

Using **4 separate providers** (1 validator + 1 sentry per provider, 25% voting power each, zero provider > 33%):

| Stack | Provider | Validator | Sentry (1x) | Subtotal / mo |
|---|---|---:|---:|---:|
| Node 1 | **Hetzner Cloud** (EU) | ~$30 | ~$8 | **~$38** |
| Node 2 | **OVHcloud** (EU) | ~$48 | ~$14 | **~$62** |
| Node 3 | **Scaleway** (EU) | ~$55 | ~$15 | **~$70** |
| Node 4 | **Vultr** (EU) *(or DigitalOcean ~$108)* | ~$66 | ~$22 | **~$88** |
| Monitoring | **Hetzner / OVH** (1x host) | — | — | **~$12** |
| **TOTAL (4 Validators + 4 Sentries + Monitoring)** | **4 Providers** | **~$199** | **~$59** | **~$270 / month** |
| *Optional: add 4 dedicated `cosmos-kms` VMs* | *1 per provider* | — | — | *+$24 / month (~$294/mo)* |
| *Optional: 2nd sentry per validator (8 sentries)* | *4 providers* | — | *+$59* | *~$329–$353 / month* |

> **2-Month (60-Day) Stage 2 Total Estimate:** **~$540–$600 total** for the full 4-validator, 4-provider private testnet with sentries, `cosmos-kms`, and Prometheus/Grafana monitoring.
