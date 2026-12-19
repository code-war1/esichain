#!/usr/bin/env bash
# End-to-end Telegram Alertmanager delivery test (L23).
# Verifies the host bot_token_file exists outside the repo, checks alertmanager.yml
# (if amtool is available), and posts one synthetic test alert to Alertmanager /api/v2/alerts
# so the operator confirms delivery to the private Telegram channel.
set -euo pipefail

ALERTMANAGER_URL="${ALERTMANAGER_URL:-http://127.0.0.1:9093}"
TOKEN_FILE="${ESI_TELEGRAM_TOKEN_FILE:-/etc/esichain/secrets/telegram_bot_token}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

if [ ! -f "$TOKEN_FILE" ]; then
  echo "ERROR: bot_token_file not found at $TOKEN_FILE" >&2
  echo "Create it OUTSIDE the git repo first:" >&2
  echo "  sudo mkdir -p /etc/esichain/secrets && sudo chmod 700 /etc/esichain/secrets" >&2
  echo "  printf '%s' 'YOUR_BOT_TOKEN' | sudo tee /etc/esichain/secrets/telegram_bot_token >/dev/null" >&2
  echo "  sudo chmod 600 /etc/esichain/secrets/telegram_bot_token" >&2
  exit 1
fi

if [ ! -s "$TOKEN_FILE" ]; then
  echo "ERROR: $TOKEN_FILE is empty" >&2
  exit 1
fi

if grep -q 'chat_id: -1000000000000' "$SCRIPT_DIR/alertmanager.yml"; then
  echo "ERROR: alertmanager.yml still has placeholder chat_id (-1000000000000)." >&2
  echo "Set your private Telegram channel ID (negative -100... integer) before running this test." >&2
  exit 1
fi

if command -v docker >/dev/null 2>&1 && docker ps --format '{{.Names}}' | grep -qx 'esi-alertmanager'; then
  echo "=== Checking alertmanager.yml syntax inside esi-alertmanager ==="
  docker exec esi-alertmanager amtool check-config /etc/alertmanager/alertmanager.yml
fi

STARTS_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
ENDS_AT="$(date -u -d '+5 minutes' +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || python3 -c 'import datetime; print((datetime.datetime.now(datetime.timezone.utc)+datetime.timedelta(minutes=5)).strftime("%Y-%m-%dT%H:%M:%SZ"))')"

PAYLOAD=$(cat <<JSON
[
  {
    "labels": {
      "alertname": "ESIStage2TelegramTest",
      "priority": "INFO",
      "instance": "stage2-monitoring-host"
    },
    "annotations": {
      "summary": "End-to-end Telegram alert test (L23)",
      "description": "Synthetic test alert confirming Alertmanager -> private Telegram channel delivery."
    },
    "startsAt": "$STARTS_AT",
    "endsAt": "$ENDS_AT"
  }
]
JSON
)

echo "=== Posting synthetic test alert to $ALERTMANAGER_URL/api/v2/alerts ==="
HTTP_CODE="$(curl -sS -o /tmp/esi-am-test-resp.txt -w '%{http_code}' \
  -H 'Content-Type: application/json' \
  -X POST "$ALERTMANAGER_URL/api/v2/alerts" \
  -d "$PAYLOAD")"

if [ "$HTTP_CODE" != "200" ]; then
  echo "ERROR: Alertmanager returned HTTP $HTTP_CODE:" >&2
  cat /tmp/esi-am-test-resp.txt >&2 || true
  exit 1
fi

rm -f /tmp/esi-am-test-resp.txt
echo "PASS: Alertmanager accepted the test alert (HTTP 200)."
echo "Check your PRIVATE Telegram channel within ~15 seconds for '[FIRING] INFO — ESIStage2TelegramTest'."
