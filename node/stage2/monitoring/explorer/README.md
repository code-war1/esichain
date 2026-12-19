# Phone-Friendly Stage 2 Testnet Explorer (Ping.pub)

This folder configures a lightweight, mobile-friendly **Ping.pub** block explorer for ESI Chain Stage 2 so the Founder and volunteer operators can check **validator status, uptime, block height, governance proposals, and missed blocks** directly from a phone browser.

## Setup (3 Steps)

1. Edit `esichain-testnet.json` and replace `rest-testnet.YOUR_DOMAIN_HERE` and `rpc-testnet.YOUR_DOMAIN_HERE` with your public sentry HTTPS reverse-proxy URLs (never expose a validator's private IP).
2. Start the monitoring + explorer stack on the Monitoring host:
   ```bash
   cd node/stage2/monitoring
   docker compose up -d
   ```
3. Put Caddy or Nginx with Let's Encrypt HTTPS in front of `127.0.0.1:8080` (optionally with HTTP Basic Auth during private Stage 2) and bookmark it on your phone.
