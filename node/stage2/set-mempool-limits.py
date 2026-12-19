#!/usr/bin/env python3
"""Set and verify CometBFT [mempool] max_txs_bytes in config.toml (Item 15)."""
import re
import sys
import tomllib
from pathlib import Path


def set_mempool_max_txs_bytes(cfg_path: Path, max_txs_bytes: int) -> None:
    if max_txs_bytes <= 0:
        raise SystemExit(f"ERROR: max_txs_bytes must be positive, got {max_txs_bytes}")
    text = cfg_path.read_text(encoding="utf-8")
    lines = text.splitlines(keepends=True)
    in_mempool = False
    replaced = False
    out = []
    for line in lines:
        stripped = line.strip()
        if stripped.startswith("[") and stripped.endswith("]"):
            in_mempool = stripped == "[mempool]"
        if in_mempool and re.match(r"^max_txs_bytes\s*=", stripped):
            out.append(f"max_txs_bytes = {max_txs_bytes}\n")
            replaced = True
        else:
            out.append(line)
    if not replaced:
        raise SystemExit(f"ERROR: [mempool] max_txs_bytes not found in {cfg_path}")
    cfg_path.write_text("".join(out), encoding="utf-8")

    # Post-edit TOML verification (fail loudly if parsed value does not match exactly)
    parsed = tomllib.loads(cfg_path.read_text(encoding="utf-8"))
    actual = parsed.get("mempool", {}).get("max_txs_bytes")
    if actual != max_txs_bytes:
        raise SystemExit(
            f"ERROR: post-edit verification failed for {cfg_path}: "
            f"expected mempool.max_txs_bytes={max_txs_bytes}, got {actual!r}"
        )


def main() -> None:
    if len(sys.argv) < 2 or len(sys.argv) > 3:
        raise SystemExit(f"Usage: {sys.argv[0]} <config.toml> [max_txs_bytes]")
    cfg_path = Path(sys.argv[1])
    max_txs_bytes = int(sys.argv[2]) if len(sys.argv) == 3 else 67108864
    set_mempool_max_txs_bytes(cfg_path, max_txs_bytes)
    print(f"Verified [mempool] max_txs_bytes = {max_txs_bytes} in {cfg_path}")


if __name__ == "__main__":
    main()
