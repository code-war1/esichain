# ESI Node: Android app (source, test network)

> **Test network; test coins have no monetary value; nothing here is an offer to sell tokens.**

This folder contains the **source only** of the ESI Node Android app. No APK is distributed here. Target: minSdk 26 (Android 8), targetSdk 34, **arm64 phones only**.

## Build

Requirements: Go 1.26+, a JDK, and the Android SDK (build-tools 35.0.0 and platform android-34). Set `ANDROID_SDK` (or `ANDROID_HOME`) to the SDK folder.

```bash
node/testnet/init.sh                       # creates the local test network's genesis and peers
mobile/esi-node-android/build-apk.sh       # output: mobile/esi-node-debug.apk (debug-signed, for local testing)
```

The build uses plain SDK tools (aapt2, javac, d8, apksigner) and no Gradle. It cross-compiles `esichaind` for linux/arm64 (or uses `bin/esichaind-linux-arm64` / `ESI_ARM64_BINARY` if present), and copies the genesis and peer list from the local test network (`ESI_GENESIS` and `ESI_PEERS_FILE` to use others). A debug keystore is generated locally on first build and is not committed.

## What it does
- **One button: Start / Stop.** It runs a real `esichaind` (Go, linux/arm64, static; packaged as `lib/arm64-v8a/libesichaind.so` so Android allows running it) as a **foreground service** with a **persistent notification** ("Synced · 4 peers · block …").
- It's a **pruned, state-synced full node**: it downloads a recent snapshot (verified against a trusted block hash) instead of all history. It keeps 100 recent states and 1,000 blocks, has no transaction index, and connects to at most 5 outgoing and 10 incoming peers.
- **Runs only on Wi-Fi + charging by default** (both toggles). Otherwise it pauses and resumes by itself. It also **pauses if the battery reaches 45 °C**.
- **Status:** running/paused, synced yes/no, peers, block, **data used**, storage used.
- **Keep phone awake** toggle (on by default): holds a **partial wake lock** in the foreground service. An **"Allow running in the background"** row explains why, then opens Android's own **battery-optimisation exemption** prompt.
- **Keep screen on while the app is open**: optional.
- **Warnings:** low battery (≤20% and not charging), hot phone (≥40 °C, pauses at 45 °C), not on Wi-Fi, and background running not allowed.
- **"Why awake?" explainer** in plain language: why the phone must stay awake, what happens when it sleeps (it pauses, catches up, and coins and stake are safe), what validator mode risks, and tips.
- **Earn tab**: opens the ESI wallet's Earn (staking) screen in the same WebView. The wallet address is a setting (the test default is `http://10.0.2.2:8787/wallet/`, the host computer as seen from an emulator).
- **Validator mode**: **off by default**, under "Advanced". Turning it on shows a clear jail/slash warning. In this build the toggle only records the choice; creating a validator key on a phone is deliberately left for later, because a phone that sleeps can be slashed. Use `become-validator.sh` on an always-on computer instead.

## Testing status
| Check | Result |
|---|---|
| APK builds, is signed and verifies | done |
| arm64 `esichaind` run under qemu-aarch64 with the app's settings (`phone-node-sim.sh`): state sync, then following the chain | caught up in under a minute |
| App UI (`assets/ui/index.html`) rendered in mobile Chrome | done |
| **App running on an Android emulator or real phone** | **not yet tested**: service lifecycle, wake lock, battery-exemption prompt, Wi-Fi/charging detection, notification, and Android 14 foreground-service limits still need a first run on a real arm64 phone |

Note: targetSdk 34 uses the `dataSync` foreground-service type. On targetSdk 35+ (Android 15), that type is limited to about 6 hours a day, so the app will need another type (e.g. `specialUse`).
