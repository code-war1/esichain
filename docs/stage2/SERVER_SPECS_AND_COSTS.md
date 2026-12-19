# Stage 2 Private Testnet — Server Specs, Rule P4 Dedicated-CPU Audit & Monthly Cost Table

> **Status: PREPARATION ONLY — NO SERVERS PROVISIONED.**
> Do not rent servers until ESI Sentinel lifts its HOLD. This document prices **only providers that accept direct Russian payment (MIR / Russian bank cards / SBP / Russian bank transfer — no payment middlemen)** and operate **data centres outside Russia**, and enforces **Rule P4 (dedicated physical CPU cores ONLY for validators)** and the **1-Founder-validator (25% voting power)** decentralization rule.

---

## 1. Stage 2 Validator Ownership & Decentralization Rule (1 Founder Validator ONLY)

- **Total Stage 2 active validators:** **4** (equal 25% voting power each) across **at least 3 independent hosting providers** and multiple countries.
- **Founder runs ONE validator ONLY (25% of voting power) — NOT two.**
  - Running 2 of 4 validators would give one operator **50% voting power**, enough to halt consensus alone (violating the ≤33% single-operator and single-provider safety cap).
  - **Option A (1 Founder Validator + 1 Sentry + 1 Monitoring/Explorer Host) IS THE PLAN.**
- **Volunteer operators run the other 3 validators** on their own independent keys, infrastructure, and hosting providers (non-RU volunteers may use Hetzner, OVHcloud, DigitalOcean, Vultr, Netcup, bare metal, etc.).

---

## 2. Payment & Jurisdiction Reality (Founder in Russia)

- **Excluded from Founder rental options:**
  - **Hetzner** does not serve customers with Russian addresses.
  - **DigitalOcean, Vultr, OVHcloud, Scaleway, AWS, GCP** do not accept Russian bank cards.
- **Included for Founder rental (direct RUB payment via MIR / Russian cards / SBP / bank transfer, non-Russian data centres, no middlemen):**
  1. **Timeweb Cloud** (`timeweb.cloud`) — non-Russian **Bare Metal Dedicated Servers** in **Germany (Frankfurt)** and **Finland (Helsinki)** (and cloud VDS in Netherlands/Germany/Kazakhstan for sentry/monitoring).
  2. **FirstVDS** (`firstvds.ru`) — non-Russian KVM VDS in **Netherlands (Amsterdam)** and **Kazakhstan (Almaty)** (for **Sentry** and **Monitoring/Explorer** ONLY; see Rule P4 audit below).
  3. **Aéza** (`aeza.net`) — optional high-headroom physical **Dedicated Servers** in **Netherlands (Amsterdam)** and **Germany (Frankfurt)**.

> **Exchange rate reference:** Approximate USD equivalents use **83 ₽ / USD** (CBR rate as of Dec 18, 2026). All Timeweb Cloud and FirstVDS invoices are billed directly in RUB.

---

## 3. Rule P4 Audit — Dedicated vs. Shared CPU Verification (Live Provider Wording & URLs)

**Rule P4 mandates DEDICATED CPU cores for every validator** (shared/oversubscribed vCPUs risk CPU steal and missed CometBFT consensus prevotes/precommits). Shared vCPUs remain acceptable for **Sentry** and **Monitoring/Explorer** hosts only.

| Provider & Plan | CPU Type (Verified) | Rule P4 Validator Verdict | Exact Provider Wording & Source URL |
| --- | --- | --- | --- |
| **FirstVDS `Отрыв`** (4 vCPU, 8 GB, 80 GB NVMe, 2 489 ₽/mo) & **`Улёт`** (8 vCPU, 12 GB, 3 939 ₽/mo) | **SHARED vCPU** (KVM hypervisor oversubscription possible; no physical core pinning) | **DISQUALIFIED for Validators** *(fine for Sentry/Monitoring only)* | `https://firstvds.ru/technology/tipy-virtualizacii-ovz-i-kvm` (updated Dec 8, 2026): *"Каждому такому серверу выделяется своя область в оперативной памяти и пространство на жестком диске"* (isolates RAM & disk, not dedicated physical CPU cores). `https://firstvds.ru/technology/nagruzka-na-server-opredelenie-prichin`: *"Параметр st интересен для виртуальных машин. Можно сказать, что он отображает оверселлинг CPU на родительской ноде. Он будет отличаться от 0 в случае, если VDS требуется процессор, но гипервизор не может выделить CPU, так как он используется в данный момент другими VDS."* FirstVDS offers no dedicated-CPU VDS or bare metal in Amsterdam/Almaty (`https://firstvds.ru/blog/vds-v-amsterdame`). |
| **Timeweb Cloud `NL-80`** (Amsterdam, 7 000 ₽/mo), **`DE-80`** (Frankfurt, 9 560 ₽/mo), **`KZ-80`** (Almaty, 8 710 ₽/mo) | **SHARED / DYNAMIC vCPU** | **DISQUALIFIED for Validators** *(fine for Sentry/Monitoring only)* | `https://timeweb.cloud/blog/novaya-linejka-tarifov-dedicated-cpu` (updated Dec 17, 2026): *"Обычные тарифы используют динамическое распределение свободных ядер, что может приводить к задержкам при переключении."* ("Standard tariffs use dynamic allocation of free cores, which can cause switching delays.") Timeweb's `Dedicated CPU` cloud VDS line is Russia-only (*"Доступно для облачных серверов в Москве и Санкт-Петербурге"*). |
| **Timeweb Cloud Bare Metal — Frankfurt (DE): `AMD EPYC 3151`** (4 physical cores / 8 threads, 32 GB RAM, 1 TB NVMe — **6 180 ₽/mo**) | **100% DEDICATED PHYSICAL CPU** (bare metal) | **QUALIFIED (Primary Recommended)** | `https://timeweb.cloud/services/dedicated-server`: *"Bare metal: аренда отдельного физического сервера в дата-центре уровня Tier III — в России или Европе."* `https://timeweb.cloud/blog/novye-lokacii-vydelennyh-serverov` (updated Dec 16, 2026): *"Во Франкфурте — AMD EPYC 3151, 32 ГБ RAM, 1 Тб NVMe за 6 180 руб./мес."* |
| **Timeweb Cloud Bare Metal — Helsinki (FI): `Intel Xeon E3-12xx`** (4 physical cores, 32 GB RAM, 960 GB SSD — **6 430 ₽/mo**) | **100% DEDICATED PHYSICAL CPU** (bare metal) | **QUALIFIED (Recommended Alternative)** | `https://timeweb.cloud/blog/novye-lokacii-vydelennyh-serverov` (updated Dec 16, 2026): *"Минимальная в Хельсинки — Intel E3-12xx, 32 ГБ RAM, 960 ГБ SSD за 6 430 руб./мес."* |
| **Aéza Physical Dedicated Servers** (Amsterdam / Frankfurt — e.g. `AMD Ryzen 7 7700`, 8 physical cores, 96 GB RAM, 2 TB NVMe — **€171.18/mo** + €10 setup) | **100% DEDICATED PHYSICAL CPU** (bare metal) | **QUALIFIED (High-Headroom Alternative)** | `https://wiki.aeza.net/ru/servers/dedicated/dedicated-info/`: *"Вид серверов, предоставляющих клиентам в личную единоличную аренду целую сборку сервера (физический компьютер)... Главным преимуществом Выделенных серверов является их полная автономность от других пользователей."* Pricing: `https://aeza.net/ru/dedicated-servers`. *(Note: Aéza virtual "Dedicated" VPS plans at `https://aeza.net/virtual-servers` describe only "Increased priority for CPU time" rather than strict 1:1 physical core pinning, so only Aéza physical Dedicated Servers qualify strictly under Rule P4.)* |

> **Key takeaway:** Timeweb Cloud's European **Bare Metal Dedicated Server** in Frankfurt (**6 180 ₽/mo**) is **cheaper** than Timeweb's shared-vCPU `NL-80` (7 000 ₽/mo) and `DE-80` (9 560 ₽/mo) while delivering **4× the RAM (32 GB)**, **12× the NVMe storage (1 TB)**, and **100% dedicated physical CPU cores** with zero CPU steal!

---

## 4. Recommended Hardware Specs per Role (Stage 2 Testnet)

| Role | CPU | RAM | Storage (NVMe/SSD) | Network | Notes |
| --- | --- | --- | --- | --- | --- |
| **Validator (Rule P4)** | **≥4 DEDICATED physical cores** | ≥8 GB (32 GB on bare metal) | ≥160 GB NVMe (1 TB on bare metal) | 100 Mbps–1 Gbps | `pex=false`; private P2P peering to its own sentry only; `cosmos-kms` enabled from Day 1 on SDK `v0.55.2`; **shared vCPU forbidden** |
| **Sentry Node** | 2 vCPU (shared OK) | 4 GB | 50–60 GB NVMe | 100 Mbps–1 Gbps | Public P2P face; shields validator IP; `private_peer_ids` set to validator Node ID |
| **Monitoring & Explorer Host** | 1–2 vCPU (shared OK) | 2–4 GB | 30–60 GB NVMe | 100–200 Mbps | Runs Prometheus, Grafana, Alertmanager (private Telegram channel via `bot_token_file`), and mobile-friendly Ping.pub testnet explorer |

---

## 5. Verified Provider Tariffs (Non-Russian DCs, Direct RUB Payment)

### A. Rule P4 Validator Options (Dedicated Physical CPU, Non-RU)

| Provider & Location | Plan / Hardware | Dedicated CPU | RAM | Storage | Monthly Cost | Approx. USD (@ 83 ₽/$) |
| --- | --- | --- | --- | --- | --- | --- |
| **Timeweb Cloud** (Frankfurt, DE) | Bare Metal `AMD EPYC 3151` | 4 physical cores (8 threads) | 32 GB | 1 TB NVMe | **6 180 ₽** | ~$74 |
| **Timeweb Cloud** (Helsinki, FI) | Bare Metal `Intel Xeon E3-12xx` | 4 physical cores | 32 GB | 960 GB SSD | **6 430 ₽** | ~$77 |
| **Aéza** (Amsterdam / Frankfurt) | Bare Metal `AMD Ryzen 7 7700` | 8 physical cores | 96 GB | 2 TB NVMe | **€171.18** (~15 500 ₽) | ~$186 |

### B. Sentry & Monitoring/Explorer Options (Shared vCPU OK, Non-RU)

| Provider & Location | Plan | vCPU (Shared) | RAM | NVMe | Monthly Cost (RUB) | Approx. USD (@ 83 ₽/$) | Role |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **FirstVDS** (Amsterdam, NL / Almaty, KZ) | **`Старт`** | 1 vCPU | 2 GB | 40 GB | **899 ₽** | ~$11 | Monitoring & Explorer host |
| **FirstVDS** (Amsterdam, NL / Almaty, KZ) | **`Разгон`** | 2 vCPU | 4 GB | 60 GB | **1 489 ₽** | ~$18 | Sentry node |
| **Timeweb Cloud** (Amsterdam, NL) | **`NL-30`** | 1 vCPU | 2 GB | 30 GB | **1 760 ₽** | ~$21 | Monitoring & Explorer host |
| **Timeweb Cloud** (Amsterdam, NL) | **`NL-50`** | 2 vCPU | 4 GB | 50 GB | **3 840 ₽** | ~$46 | Sentry node (1 Gbps) |
| **Timeweb Cloud** (Frankfurt, DE) | **`DE-50`** | 2 vCPU | 4 GB | 50 GB | **5 200 ₽** | ~$63 | Sentry node (Germany) |
| **Timeweb Cloud** (Almaty, KZ) | **`KZ-50`** | 2 vCPU | 4 GB | 50 GB | **5 620 ₽** | ~$68 | Sentry node (Kazakhstan) |

---

## 6. Founder Monthly Cost Summary — Option A (1 Founder Validator = 25% Voting Power)

*(The Founder runs **1 validator ONLY** + 1 sentry + 1 monitoring/explorer host. The other **3 validators** are run by 3 independent volunteer operators on their own infrastructure and providers.)*

| Configuration | Breakdown | Monthly Total (RUB) | Approx. USD (@ 83 ₽/$) |
| --- | --- | --- | --- |
| **A1 — Recommended Split-Provider (Timeweb DE Bare Metal + FirstVDS NL)** | 1× Timeweb Bare Metal Frankfurt `AMD EPYC 3151` Validator (6 180 ₽) + 1× FirstVDS NL `Разгон` Sentry (1 489 ₽) + 1× FirstVDS NL `Старт` Monitor (899 ₽) | **8 568 ₽ / mo** | **~$103 / mo** |
| **A1-FI — Alternative Split-Provider (Timeweb FI Bare Metal + FirstVDS NL)** | 1× Timeweb Bare Metal Helsinki `Intel E3-12xx` Validator (6 430 ₽) + 1× FirstVDS NL `Разгон` Sentry (1 489 ₽) + 1× FirstVDS NL `Старт` Monitor (899 ₽) | **8 818 ₽ / mo** | **~$106 / mo** |
| **A2 — Single-Vendor Timeweb (DE Bare Metal + NL Cloud)** | 1× Timeweb Bare Metal Frankfurt Validator (6 180 ₽) + 1× Timeweb `NL-50` Sentry (3 840 ₽) + 1× Timeweb `NL-30` Monitor (1 760 ₽) | **11 780 ₽ / mo** | **~$142 / mo** |

*(A 2-validator Founder configuration is intentionally **NOT** offered for a 4-validator testnet because 2 of 4 validators = 50% voting power under one operator, which would allow a single person to halt consensus alone.)*

---

## 7. Notes & Cost Controls

- **60-Day Stage 2 Budget (A1 Recommended):** ~**17 136 ₽ (~$206 total for 2 months)** billed directly in RUB via MIR / Russian bank card / SBP.
- **Outside Uptime Check:** Free tier on UptimeRobot or Healthchecks.io (**0 ₽/mo**).
- **Telegram Alerts & Ping.pub Explorer:** Open-source, self-hosted on the Monitoring host (**0 ₽/mo**).
- **Do not provision servers until ESI Sentinel lifts its HOLD.**
