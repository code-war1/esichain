# Stage 2 Binary Release Manifest & SHA-256 Checksums (L24)

Every Stage 2 validator, sentry, and full-node operator MUST build or install `esichaind` from the **exact pinned git commit** listed below and verify its **SHA-256 checksum** before starting the node. Never run an unverified binary or `git pull main` blindly.

## Current Published Stage 2 Baseline

| Field | Value |
| --- | --- |
| **Git Commit SHA** | `2c84b9a696ad2768bfc27816af2987a255f48eb8` |
| **Cosmos SDK / CometBFT / IBC** | `v0.55.2` / `v0.40.1` / `v11.3.0` |
| **Go Toolchain** | `go1.27.3` (`linux/amd64` host) |
| **Deterministic Build Flags** | `CGO_ENABLED=0 GOOS=linux GOARCH=<arch> go build -trimpath -buildvcs=false -ldflags="-s -w" ./chain/cmd/esichaind` |

### Published SHA-256 Checksums (`docs/stage2/SHA256SUMS.txt`)

| Binary | Target | SHA-256 Checksum |
| --- | --- | --- |
| `esichaind-linux-amd64` | Ubuntu 24.04 LTS x86_64 (VPS validators/sentries) | `b82f69ac425df394af4c929cfc826427d0d670ba18c26ffc7ccba2001800ced6` |
| `esichaind-linux-arm64` | Linux ARM64 (Raspberry Pi / ARM nodes) | `98e42527cba0ecedbd2ababf5f550f2bc836e613ed6583a0a32a84e4ce51247b` |

## Operator Verification Procedure (Mandatory Before Node Start)

```bash
git clone https://github.com/code-war1/esichain.git
cd esichain
git checkout 2c84b9a696ad2768bfc27816af2987a255f48eb8

# 1. Build deterministic binary for this host architecture:
./scripts/build-stage2-release.sh --arch amd64 --out-dir ./build/stage2-release

# 2. Verify exact SHA-256 checksum against docs/stage2/SHA256SUMS.txt (aborts on mismatch):
(cd ./build/stage2-release && sha256sum -c ../../docs/stage2/SHA256SUMS.txt --ignore-missing)

# 3. Install and verify the installed binary before starting esichaind:
sudo install -m 0755 ./build/stage2-release/esichaind-linux-amd64 /usr/local/bin/esichaind
bash node/stage2/verify-binary-checksum.sh /usr/local/bin/esichaind amd64
```

## Publishing a New Stage 2 Release Tag

Whenever a new Stage 2 commit (such as after merging Cycle 8 PRs or preparing the `v0.55.1-rehearsal` governance upgrade) is tagged for deployment:

1. Check out the exact release commit/tag.
2. Run `./scripts/build-stage2-release.sh --write-manifest` with the pinned Go toolchain.
3. Update the table above and `docs/stage2/SHA256SUMS.txt` with the exact commit SHA, Go version, and both `linux/amd64` and `linux/arm64` SHA-256 checksums via pull request.
4. Distribute the exact commit SHA and `SHA256SUMS.txt` to all volunteer validator operators before any node starts or upgrades.
