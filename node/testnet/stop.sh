#!/usr/bin/env bash
DIR="$(cd "$(dirname "$0")" && pwd)"; DATA="$DIR/data"
for H in "$DATA"/node*; do
  [ -f "$H/pid" ] || continue
  pid=$(cat "$H/pid"); if kill -0 "$pid" 2>/dev/null; then kill "$pid"; echo "stopped $(basename "$H") (pid $pid)"; fi
  rm -f "$H/pid"
done
