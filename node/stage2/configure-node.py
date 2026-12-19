#!/usr/bin/env python3
"""TOML-aware Stage 2 node configurator for validator and sentry homes (L21).

Replaces fragile inline heredoc regexes with a standalone, py_compile-checked
section-aware TOML updater that validates the written TOML via stdlib tomllib.
"""
import argparse
import re
import sys
import tomllib
from pathlib import Path


def set_toml_values(path: Path, updates: list[tuple[str | None, str, str]]) -> None:
    lines = path.read_text(encoding="utf-8").splitlines()
    for section, key, value in updates:
        cur = None
        replaced = False
        pattern = re.compile(rf'^(\s*){re.escape(key)}\s*=\s*.*$')
        for idx, line in enumerate(lines):
            stripped = line.strip()
            if stripped.startswith("[") and stripped.endswith("]") and not stripped.startswith("[["):
                cur = stripped[1:-1].strip()
                continue
            if cur == section and pattern.match(line):
                lines[idx] = f"{key} = {value}"
                replaced = True
                break
        if not replaced:
            raise RuntimeError(f"Key {key!r} in section {section!r} not found in {path}")
    rendered = "\n".join(lines) + "\n"
    # Verify the resulting file parses cleanly as valid TOML before writing
    tomllib.loads(rendered)
    path.write_text(rendered, encoding="utf-8")


def main() -> int:
    ap = argparse.ArgumentParser(description="Configure Stage 2 validator or sentry config.toml and app.toml")
    ap.add_argument("--home", required=True)
    ap.add_argument("--role", required=True, choices=["validator", "sentry"])
    ap.add_argument("--rpc-laddr", default="tcp://127.0.0.1:26657")
    ap.add_argument("--min-gas-prices", default="0.005uesi")
    ap.add_argument("--sentry-peer", default="")
    ap.add_argument("--sentry-id", default="")
    ap.add_argument("--kms-port", default="26659")
    ap.add_argument("--validator-id", default="")
    ap.add_argument("--persistent-peers", default="")
    args = ap.parse_args()

    home = Path(args.home)
    cfg_path = home / "config" / "config.toml"
    app_path = home / "config" / "app.toml"

    if args.role == "validator":
        if not args.sentry_peer or not args.sentry_id:
            print("ERROR: --sentry-peer and --sentry-id are required for validator role", file=sys.stderr)
            return 1
        set_toml_values(
            cfg_path,
            [
                (None, "priv_validator_laddr", f'"tcp://127.0.0.1:{args.kms_port}"'),
                ("rpc", "laddr", f'"{args.rpc_laddr}"'),
                ("p2p", "pex", "false"),
                ("p2p", "persistent_peers", f'"{args.sentry_peer}"'),
                ("p2p", "unconditional_peer_ids", f'"{args.sentry_id}"'),
                ("p2p", "seeds", '""'),
                ("p2p", "addr_book_strict", "false"),
                ("instrumentation", "prometheus", "true"),
            ],
        )
        set_toml_values(
            app_path,
            [
                (None, "minimum-gas-prices", f'"{args.min_gas_prices}"'),
                ("api", "enable", "false"),
            ],
        )
    else:
        set_toml_values(
            cfg_path,
            [
                (None, "priv_validator_laddr", '""'),
                ("rpc", "laddr", f'"{args.rpc_laddr}"'),
                ("p2p", "pex", "true"),
                ("p2p", "addr_book_strict", "false"),
                ("p2p", "private_peer_ids", f'"{args.validator_id}"'),
                ("p2p", "unconditional_peer_ids", f'"{args.validator_id}"'),
                ("p2p", "persistent_peers", f'"{args.persistent_peers}"'),
                ("instrumentation", "prometheus", "true"),
            ],
        )
        set_toml_values(
            app_path,
            [
                (None, "minimum-gas-prices", f'"{args.min_gas_prices}"'),
            ],
        )
    return 0


if __name__ == "__main__":
    sys.exit(main())
