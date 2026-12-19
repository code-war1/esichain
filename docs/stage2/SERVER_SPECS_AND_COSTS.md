# Stage 2 Private Testnet — Server Specs & Monthly Cost Table

> **Status: PREPARATION ONLY — NO SERVERS PROVISIONED.**
> The Founder rents the servers directly when ready. This document prices **only providers that accept direct Russian payment (MIR / Russian bank cards / SBP / Russian bank transfer — no payment middlemen)** and operate **data centres outside Russia**.

---

## 1. Payment & Jurisdiction Reality (Founder in Russia)

Because the Founder lives in Russia:

- **Excluded from Founder rental options:**
  - **Hetzner** does not serve customers with Russian addresses.
  - **DigitalOcean, Vultr, OVHcloud, Scaleway, AWS, GCP** do not accept Russian bank cards.
  - *Note:* Volunteer operators living outside Russia may use those providers (Hetzner, OVHcloud, DigitalOcean, Vultr, etc.) for their own validators, which further improves global provider diversity.
- **Included for Founder rental (direct Russian payment, non-Russian data centres, no middlemen):**
  1. **Timeweb Cloud** (`timeweb.cloud`) — accepts Russian cards (MIR / Visa / Mastercard issued in Russia), SBP, YooMoney, and Russian bank transfer. Non-Russian data centres: **Netherlands (Amsterdam)**, **Germany (Frankfurt)**, **Kazakhstan (Almaty)**, and **Poland (Gdańsk, subject to plan availability in panel)**.
  2. **FirstVDS** (`firstvds.ru`) — accepts Russian cards (MIR / Russian Visa & Mastercard), SBP, and Russian bank transfer. Non-Russian data centres: **Netherlands (Amsterdam)** and **Kazakhstan (Almaty)**.

> **Exchange rate reference:** Approximate USD equivalents below use **83 ₽ / USD** (CBR rate as of Dec 18, 2026). All invoices are billed directly in RUB. Prices verified against published provider tariffs as of **December 15–18, 2026** (Timeweb Cloud Premium 3.3 GHz line; FirstVDS Dec 1, 2026 / Jan 1, 2027 NVMe line).

---

## 2. Stage 2 Validator Ownership Model (4 Validators Total)

Per the ÊSI Chain Master Brief:

- **Total Stage 2 active validators:** **4** across at least **3 different providers** and multiple countries.
- **Founder rents ONLY 1–2 validators** (plus 1 sentry node per Founder validator and 1 shared monitoring/explorer host).
- **Volunteer operators run the remaining 2–3 validators** on their own infrastructure (each volunteer operator covers their own server costs and brings independent hosting providers/countries).
- **Consensus safety:** No single provider or operator should hold more than **33% voting power**. With 4 equal-stake validators (25% each), 1 Founder validator = 25% voting power; 2 Founder validators split across 2 providers = 25% per provider.

---

## 3. Recommended Hardware Specs per Role (Stage 2 Testnet)

| Role | vCPU | RAM | Storage (NVMe) | Network | Notes |
| --- | --- | --- | --- | --- | --- |
| **Validator** | 4 vCPU (high-clock / 3.3 GHz preferred) | 8 GB | 80–160 GB NVMe | 100 Mbps–1 Gbps | `pex=false`; private P2P peering to its own sentry only; `cosmos-kms` enabled from Day 1 on SDK `v0.55.2` |
| **Sentry Node** | 2 vCPU | 4 GB | 50–60 GB NVMe | 100 Mbps–1 Gbps | Public P2P face; shields validator IP; exposes RPC only if needed for explorer/uptime checks |
| **Monitoring & Explorer Host** | 1–2 vCPU | 2–4 GB | 30–60 GB NVMe | 100–200 Mbps | Runs Prometheus, Grafana, Alertmanager (Telegram alerts), and mobile-friendly Ping.pub testnet explorer |

*(For **Mainnet / Stage 4**, upgrade validators to 8 dedicated vCPU, 16–32 GB RAM, 500 GB–1 TB NVMe, and hardware HSM / `cosmos-kms`.)*

---

## 4. Verified Provider Tariffs (Non-Russian DCs, Direct RUB Payment)

### A. FirstVDS (`firstvds.ru`) — Netherlands (Amsterdam) & Kazakhstan (Almaty)

*Source: Official FirstVDS Dec 1, 2026 / Jan 1, 2027 NVMe pricing schedule. Kazakhstan 100 Mbps port includes 2 TB/month free traffic. Extra NVMe storage: 12 ₽/GB/month.*

| Plan (NVMe) | vCPU | RAM | Base NVMe | Monthly Cost (RUB) | Approx. USD (@ 83 ₽/$) | Recommended Role |
| --- | --- | --- | --- | --- | --- | --- |
| **Старт** | 1 vCPU | 2 GB | 40 GB | **899 ₽** | ~$11 | Monitoring & Explorer host |
| **Разгон** | 2 vCPU | 4 GB | 60 GB | **1 489 ₽** | ~$18 | Sentry node (or beefier Monitoring host) |
| **Отрыв** | 4 vCPU | 8 GB | 80 GB | **2 489 ₽** | ~$30 | Validator (base 80 GB) |
| **Отрыв + 80 GB NVMe** | 4 vCPU | 8 GB | 160 GB | **3 449 ₽** | ~$42 | Validator (recommended 60-day disk headroom) |
| **Улёт** | 8 vCPU | 12 GB | 120 GB | **3 939 ₽** | ~$47 | High-headroom Validator |

### B. Timeweb Cloud (`timeweb.cloud`) — Netherlands (Amsterdam), Germany (Frankfurt), Kazakhstan (Almaty)

*Source: Published Timeweb Cloud Premium 3.3 GHz tariffs verified Dec 15, 2026. Public IPv4 included. Check panel for Poland (Gdańsk) plan availability.*

| Plan & Location | vCPU (3.3 GHz) | RAM | NVMe | Bandwidth | Monthly Cost (RUB) | Approx. USD (@ 83 ₽/$) | Recommended Role |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **NL-30** (Amsterdam) | 1 vCPU | 2 GB | 30 GB | 200 Mbps | **1 760 ₽** | ~$21 | Monitoring & Explorer host |
| **NL-50** (Amsterdam) | 2 vCPU | 4 GB | 50 GB | 1 Gbps | **3 840 ₽** | ~$46 | Sentry node |
| **NL-80** (Amsterdam) | 4 vCPU | 8 GB | 80 GB | 1 Gbps | **7 000 ₽** | ~$84 | Validator (1 Gbps, high-clock) |
| **DE-50** (Frankfurt) | 2 vCPU | 4 GB | 50 GB | 200 Mbps | **5 200 ₽** | ~$63 | Sentry node (Germany) |
| **DE-80** (Frankfurt) | 4 vCPU | 8 GB | 80 GB | 200 Mbps | **9 560 ₽** | ~$115 | Validator (Germany) |
| **KZ-50** (Almaty) | 2 vCPU | 4 GB | 50 GB | 100 Mbps | **5 620 ₽** | ~$68 | Sentry node (Kazakhstan) |
| **KZ-80** (Almaty) | 4 vCPU | 8 GB | 80 GB | 100 Mbps | **8 710 ₽** | ~$105 | Validator (Kazakhstan) |

---

## 5. Founder Monthly Cost Summary

### Option A — 1 Founder Validator (1 Validator + 1 Sentry + 1 Monitoring Host)
*(Remaining 3 validators run by volunteer operators on their own infrastructure.)*

| Configuration | Breakdown | Monthly Total (RUB) | Approx. USD (@ 83 ₽/$) |
| --- | --- | --- | --- |
| **A1 — Budget (FirstVDS NL or KZ)** | 1× `Отрыв` +80 GB NVMe (3 449 ₽) + 1× `Разгон` Sentry (1 489 ₽) + 1× `Старт` Monitor (899 ₽) | **5 837 ₽ / mo** | **~$70 / mo** |
| **A1-min — Base 80 GB disk (FirstVDS)** | 1× `Отрыв` 80 GB (2 489 ₽) + 1× `Разгон` Sentry (1 489 ₽) + 1× `Старт` Monitor (899 ₽) | **4 877 ₽ / mo** | **~$59 / mo** |
| **A2 — 1 Gbps High-Clock (Timeweb NL)** | 1× `NL-80` Validator (7 000 ₽) + 1× `NL-50` Sentry (3 840 ₽) + 1× `NL-30` Monitor (1 760 ₽) | **12 600 ₽ / mo** | **~$152 / mo** |

### Option B — 2 Founder Validators (2 Validators + 2 Sentries + 1 Monitoring Host)
*(Remaining 2 validators run by volunteer operators on their own infrastructure.)*

| Configuration | Breakdown | Monthly Total (RUB) | Approx. USD (@ 83 ₽/$) |
| --- | --- | --- | --- |
| **B1 — Recommended Diversified (FirstVDS KZ + Timeweb NL)** | Val 1: FirstVDS KZ `Отрыв`+80 GB (3 449 ₽) + Sentry 1: FirstVDS KZ `Разгон` (1 489 ₽) + Val 2: Timeweb `NL-80` (7 000 ₽) + Sentry 2: Timeweb `NL-50` (3 840 ₽) + Monitor: FirstVDS NL `Разгон` (1 489 ₽) | **17 267 ₽ / mo** | **~$208 / mo** |
| **B2 — Budget 2-Country (FirstVDS NL + FirstVDS KZ)** *(single provider — lower provider diversity)* | 2× `Отрыв`+80 GB (6 898 ₽) + 2× `Разгон` Sentries (2 978 ₽) + 1× `Старт` Monitor (899 ₽) | **10 775 ₽ / mo** | **~$130 / mo** |
| **B3 — All-Timeweb 2-Country (Timeweb NL + Timeweb DE)** *(single provider)* | `NL-80` (7 000 ₽) + `NL-50` (3 840 ₽) + `DE-80` (9 560 ₽) + `DE-50` (5 200 ₽) + `NL-30` (1 760 ₽) | **27 360 ₽ / mo** | **~$330 / mo** |

### 60-Day Stage 2 Budget Estimate (2 Months)

- **1 Founder Validator:** **~9 750–25 200 ₽** (**~$118–$304** total for 60 days)
- **2 Founder Validators (Recommended B1, 2 providers & 2 countries):** **~34 534 ₽** (**~$416** total for 60 days)

---

## 6. Volunteer Operator Specs (2–3 Volunteer Validators)

Each volunteer operator runs 1 validator + 1 sentry on their own hosting account (outside Russia, e.g., Hetzner, OVHcloud, DigitalOcean, Vultr, Scaleway, Netcup, or bare metal) with:

- **Validator:** 4 vCPU, 8 GB RAM, >= 80–160 GB NVMe, Ubuntu 24.04 LTS, `cosmos-kms` enabled, `pex=false`.
- **Sentry:** 2 vCPU, 4 GB RAM, >= 50 GB NVMe, Ubuntu 24.04 LTS, public P2P port `26656`.
- **Diversity check:** Before genesis, confirm all 4 validators span **at least 3 distinct hosting providers** and **at least 2–3 countries**.

---

## 7. Free / Zero-Cost Add-Ons Included in Stage 2

- **Telegram Alerting:** Alertmanager -> Telegram Bot API (free).
- **Mobile-Friendly Testnet Explorer:** Self-hosted Ping.pub container on the Monitoring host (free).
- **Outside Uptime Check:** UptimeRobot or Healthchecks.io free tier monitoring public sentry RPC/P2P endpoints from outside your providers (free).
