# Sourced by the testnet scripts: locate esichaind ($ESICHAIND, ../../bin, ../../build, or PATH).
_D="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ -z "${ESICHAIND:-}" ]; then
  if [ -x "$_D/../../bin/esichaind" ]; then ESICHAIND="$_D/../../bin/esichaind"
  elif [ -x "$_D/../../build/esichaind" ]; then ESICHAIND="$_D/../../build/esichaind"
  else ESICHAIND="$(command -v esichaind || true)"; fi
fi
BIN="$ESICHAIND"
[ -n "$BIN" ] && [ -x "$BIN" ] || { echo "esichaind not found. Build it: go build -o build/esichaind ./chain/cmd/esichaind, or set ESICHAIND=/path/to/esichaind"; exit 1; }
