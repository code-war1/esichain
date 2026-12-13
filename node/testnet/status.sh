#!/usr/bin/env bash
DIR="$(cd "$(dirname "$0")" && pwd)"; DATA="$DIR/data"
for H in "$DATA"/node*; do
  i=$(basename "$H" | tr -dc 0-9); port=$((26657+100*i))
  curl -s "http://127.0.0.1:$port/status" | python3 -c "import sys,json;r=json.load(sys.stdin)['result'];s=r['sync_info'];print('node$i height',s['latest_block_height'],'catching_up',s['catching_up'],'voting_power',r['validator_info']['voting_power'])" 2>/dev/null || echo "node$i not running"
done
