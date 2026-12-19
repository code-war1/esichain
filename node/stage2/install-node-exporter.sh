#!/usr/bin/env bash
# Installs Prometheus node_exporter (pinned version + verified SHA-256) on Stage 2 nodes (L23 / F-08).
# Source checksums: https://github.com/prometheus/node_exporter/releases/download/v1.13.1/sha256sums.txt
set -euo pipefail

NE_VERSION="1.13.1"
SHA256_AMD64="5c00c5234f1ee45900b25539a5a0ab82146a098c15c16a4ec3bc855b597a6477"
SHA256_ARM64="96d82b3b261803f89815b325601cbbc58f49cd8265617bfde1527211934bdd48"

if [ "$(id -u)" -ne 0 ]; then
  echo "ERROR: run as root (sudo)" >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64"; EXPECTED_SHA="$SHA256_AMD64" ;;
  aarch64|arm64) ARCH="arm64"; EXPECTED_SHA="$SHA256_ARM64" ;;
  *) echo "ERROR: unsupported arch $(uname -m)" >&2; exit 1 ;;
esac

TARBALL="node_exporter-${NE_VERSION}.linux-${ARCH}.tar.gz"
URL="https://github.com/prometheus/node_exporter/releases/download/v${NE_VERSION}/${TARBALL}"
TMPD="$(mktemp -d)"
trap 'rm -rf "$TMPD"' EXIT

echo "Downloading $URL ..."
curl -fsSL "$URL" -o "$TMPD/$TARBALL"

ACTUAL_SHA="$(sha256sum "$TMPD/$TARBALL" | awk '{print $1}')"
if [ "$ACTUAL_SHA" != "$EXPECTED_SHA" ]; then
  echo "FAIL: SHA-256 mismatch for $TARBALL (expected $EXPECTED_SHA, got $ACTUAL_SHA)" >&2
  exit 1
fi
echo "PASS: verified $TARBALL SHA-256 ($ACTUAL_SHA)"

tar -xzf "$TMPD/$TARBALL" -C "$TMPD"
install -m 0755 "$TMPD/node_exporter-${NE_VERSION}.linux-${ARCH}/node_exporter" /usr/local/bin/node_exporter

id -u node_exporter >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin node_exporter

cat > /etc/systemd/system/node_exporter.service <<'UNIT'
[Unit]
Description=Prometheus Node Exporter (ESI Stage 2)
After=network-online.target
Wants=network-online.target

[Service]
User=node_exporter
Group=node_exporter
ExecStart=/usr/local/bin/node_exporter --web.listen-address=:9100
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
systemctl enable --now node_exporter
echo "node_exporter v${NE_VERSION} installed and running on :9100 (restrict port 9100 to ESI_MONITORING_IP via UFW)."
