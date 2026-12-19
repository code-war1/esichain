#!/usr/bin/env bash
# ESI Chain Stage 2 — One-Command Plain-English Daily Health Report.
# Prints OK or PROBLEM for every node check so the output can be copy-pasted directly for review.
# SECURITY GUARANTEE: This script NEVER reads or prints private keys, mnemonics,
# priv_validator_key.json, node_key.json, keyring files, or API/Telegram tokens.
set -euo pipefail

RPC_URL="${ESI_RPC_URL:-http://127.0.0.1:26657}"
SERVICE_NAME="${ESI_SERVICE_NAME:-esichaind}"
KMS_SERVICE_NAME="${ESI_KMS_SERVICE_NAME:-cosmos-kms}"
DISK_WARN_PCT="${ESI_DISK_WARN_PCT:-80}"
RAM_WARN_PCT="${ESI_RAM_WARN_PCT:-85}"
MIN_PEERS="${ESI_MIN_PEERS:-1}"
VALOPER_ADDR="${ESI_VALOPER_ADDR:-}"
ESI_BIN="${ESI_BIN:-esichaind}"

PROBLEMS=0
report_ok()   { printf "[OK]      %-24s %s\n" "$1" "$2"; }
report_prob() { printf "[PROBLEM] %-24s %s\n" "$1" "$2"; PROBLEMS=$((PROBLEMS + 1)); }
report_info() { printf "[INFO]    %-24s %s\n" "$1" "$2"; }

echo "================================================================"
echo "ESI CHAIN DAILY HEALTH REPORT"
echo "Host: $(hostname -s 2>/dev/null || echo unknown) | UTC: $(date -u '+%Y-%m-%d %H:%M:%S UTC')"
echo "================================================================"

# 1. Systemd service status
if command -v systemctl >/dev/null 2>&1; then
  if systemctl is-active --quiet "$SERVICE_NAME" 2>/dev/null; then
    report_ok "Service ($SERVICE_NAME)" "active (running)"
  else
    report_prob "Service ($SERVICE_NAME)" "not active (check: sudo journalctl -u $SERVICE_NAME -n 50)"
  fi
  if systemctl list-unit-files "${KMS_SERVICE_NAME}.service" 2>/dev/null | grep -q "$KMS_SERVICE_NAME"; then
    if systemctl is-active --quiet "$KMS_SERVICE_NAME" 2>/dev/null; then
      report_ok "Remote Signer ($KMS_SERVICE_NAME)" "active (running)"
    else
      report_prob "Remote Signer ($KMS_SERVICE_NAME)" "not active"
    fi
  fi
else
  report_info "Service ($SERVICE_NAME)" "systemctl not available on this host"
fi

# 2. Node RPC status: sync, height, catching_up
STATUS_JSON=$(curl -sf --max-time 5 "$RPC_URL/status" 2>/dev/null || true)
if [ -n "$STATUS_JSON" ]; then
  read -r HEIGHT CATCHING_UP LATEST_TIME < <(python3 -c '
import json, sys
d = json.load(sys.stdin)["result"]["sync_info"]
print(d.get("latest_block_height", "0"), str(d.get("catching_up", True)).lower(), d.get("latest_block_time", "unknown"))
' <<< "$STATUS_JSON" 2>/dev/null || echo "0 true unknown")
  if [ "$CATCHING_UP" = "false" ] && [ "$HEIGHT" -gt 0 ]; then
    report_ok "Node Sync" "height=$HEIGHT catching_up=false latest=$LATEST_TIME"
  else
    report_prob "Node Sync" "height=$HEIGHT catching_up=$CATCHING_UP latest=$LATEST_TIME"
  fi
else
  report_prob "Node Sync" "RPC unreachable at $RPC_URL/status"
fi

# 3. Peer count
NET_JSON=$(curl -sf --max-time 5 "$RPC_URL/net_info" 2>/dev/null || true)
if [ -n "$NET_JSON" ]; then
  PEERS=$(python3 -c 'import json, sys; print(int(json.load(sys.stdin)["result"].get("n_peers", 0)))' <<< "$NET_JSON" 2>/dev/null || echo 0)
  if [ "$PEERS" -ge "$MIN_PEERS" ]; then
    report_ok "Peer Count" "$PEERS connected peers (min $MIN_PEERS)"
  else
    report_prob "Peer Count" "$PEERS connected peers (below min $MIN_PEERS)"
  fi
else
  report_prob "Peer Count" "RPC unreachable at $RPC_URL/net_info"
fi

# 4. Validator jailed / missed blocks status (optional: set ESI_VALOPER_ADDR)
if [ -n "$VALOPER_ADDR" ] && command -v "$ESI_BIN" >/dev/null 2>&1; then
  VAL_JSON=$("$ESI_BIN" query staking validator "$VALOPER_ADDR" --node "$RPC_URL" --output json 2>/dev/null || true)
  if [ -n "$VAL_JSON" ]; then
    JAILED=$(python3 -c 'import json, sys; d=json.load(sys.stdin); v=d.get("validator",d); print(str(v.get("jailed", False)).lower())' <<< "$VAL_JSON" 2>/dev/null || echo "unknown")
    if [ "$JAILED" = "false" ]; then
      report_ok "Validator Status" "not jailed"
    else
      report_prob "Validator Status" "jailed=$JAILED (check slashing signing-info immediately)"
    fi
  else
    report_prob "Validator Status" "could not query validator $VALOPER_ADDR"
  fi
else
  report_info "Validator Status" "skipped (set ESI_VALOPER_ADDR=esivaloper1... to check jailed status)"
fi

# 5. Disk usage (%)
DISK_PCT=$(df -P / | awk 'NR==2 {gsub("%",""); print $5}')
if [ "$DISK_PCT" -lt "$DISK_WARN_PCT" ]; then
  report_ok "Disk Usage (/)" "${DISK_PCT}% used (threshold < ${DISK_WARN_PCT}%)"
else
  report_prob "Disk Usage (/)" "${DISK_PCT}% used (exceeds ${DISK_WARN_PCT}% threshold)"
fi

# 6. RAM usage (%)
RAM_PCT=$(free | awk '/Mem:/ {printf "%d", ($2 - $7) * 100 / $2}')
if [ "$RAM_PCT" -lt "$RAM_WARN_PCT" ]; then
  report_ok "Memory Usage" "${RAM_PCT}% used (threshold < ${RAM_WARN_PCT}%)"
else
  report_prob "Memory Usage" "${RAM_PCT}% used (exceeds ${RAM_WARN_PCT}% threshold)"
fi

# 7. CPU load average
CORES=$(nproc 2>/dev/null || echo 1)
LOAD5=$(awk '{print $2}' /proc/loadavg 2>/dev/null || echo "0.00")
LOAD_OK=$(python3 -c "print('yes' if float('$LOAD5') < float('$CORES') * 1.5 else 'no')" 2>/dev/null || echo "yes")
if [ "$LOAD_OK" = "yes" ]; then
  report_ok "CPU Load (5m)" "load=$LOAD5 across $CORES vCPU(s)"
else
  report_prob "CPU Load (5m)" "load=$LOAD5 high for $CORES vCPU(s)"
fi

# 8. Clock sync / drift (chrony or timedatectl)
if command -v chronyc >/dev/null 2>&1 && chronyc tracking >/dev/null 2>&1; then
  OFFSET=$(chronyc tracking | awk -F: '/System time/ {gsub(/^[ 	]+/,"",$2); print $2}')
  report_ok "Clock Sync (chrony)" "$OFFSET"
elif command -v timedatectl >/dev/null 2>&1; then
  NTP_SYNC=$(timedatectl show -p NTPSynchronized --value 2>/dev/null || echo "unknown")
  if [ "$NTP_SYNC" = "yes" ]; then
    report_ok "Clock Sync (NTP)" "synchronized"
  else
    report_prob "Clock Sync (NTP)" "NTPSynchronized=$NTP_SYNC (install/enable chrony)"
  fi
else
  report_info "Clock Sync" "chronyc/timedatectl not installed"
fi

# 9. Failed SSH login count (summary count only — never prints keys or credentials)
if [ -r /var/log/auth.log ]; then
  FAILED_SSH=$(grep -c "Failed password\|Invalid user" /var/log/auth.log 2>/dev/null || true)
  report_info "Auth Log Summary" "$FAILED_SSH failed SSH attempts recorded in /var/log/auth.log"
fi

echo "================================================================"
if [ "$PROBLEMS" -eq 0 ]; then
  echo "OVERALL STATUS: OK (0 problems found)"
else
  echo "OVERALL STATUS: PROBLEM ($PROBLEMS issue(s) need attention)"
fi
echo "================================================================"
