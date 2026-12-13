#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"; source "$DIR/find-bin.sh"; DATA="$DIR/data"
[ -d "$DATA/node0" ] || { echo "Run init.sh first"; exit 1; }
for H in "$DATA"/node*; do
  n=$(basename "$H")
  if [ -f "$H/pid" ] && kill -0 "$(cat "$H/pid")" 2>/dev/null; then echo "$n already running"; continue; fi
  nohup "$BIN" start --home "$H" > "$H/node.log" 2>&1 &
  echo $! > "$H/pid"; echo "started $n (pid $!)"
done
for t in $(seq 1 60); do
  h=$(curl -s http://127.0.0.1:26657/status | python3 -c 'import sys,json;print(json.load(sys.stdin)["result"]["sync_info"]["latest_block_height"])' 2>/dev/null || echo 0)
  [ "$h" -ge 2 ] 2>/dev/null && { echo "chain is producing blocks (height $h)"; "$DIR/seed-stake.sh"; exit 0; }
  sleep 1
done
echo "WARNING: no blocks after 60 s; see $DATA/node0/node.log"; exit 1
