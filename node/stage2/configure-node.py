#!/usr/bin/env python3
"""TOML-parser-based Stage 2 node configurator for validator and sentry homes (L21 / F-03).

Uses tomlkit (comment-preserving TOML parser/writer) and verifies the output with
Python stdlib tomllib. No regexes are used to edit TOML files.
"""
import argparse
import sys
import tomllib
from pathlib import Path

import tomlkit


def update_toml(path: Path, updates: dict) -> None:
    doc = tomlkit.parse(path.read_text(encoding="utf-8"))
    for key, val in updates.items():
        if isinstance(val, dict):
            if key not in doc:
                raise RuntimeError(f"Section [{key}] not found in {path}")
            section = doc[key]
            for subkey, subval in val.items():
                if subkey not in section:
                    raise RuntimeError(f"Key {subkey!r} not found in [{key}] of {path}")
                section[subkey] = subval
        else:
            if key not in doc:
                raise RuntimeError(f"Top-level key {key!r} not found in {path}")
            doc[key] = val
    rendered = tomlkit.dumps(doc)
    # Double-check rendered TOML parses cleanly via stdlib tomllib before writing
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
        update_toml(
            cfg_path,
            {
                "priv_validator_laddr": f"tcp://127.0.0.1:{args.kms_port}",
                "rpc": {"laddr": args.rpc_laddr},
                "p2p": {
                    "pex": False,
                    "persistent_peers": args.sentry_peer,
                    "unconditional_peer_ids": args.sentry_id,
                    "seeds": "",
                    "addr_book_strict": False,
                },
                "instrumentation": {"prometheus": True},
            },
        )
        update_toml(
            app_path,
            {
                "minimum-gas-prices": args.min_gas_prices,
                "api": {"enable": False},
            },
        )
    else:
        update_toml(
            cfg_path,
            {
                "priv_validator_laddr": "",
                "rpc": {"laddr": args.rpc_laddr},
                "p2p": {
                    "pex": True,
                    "addr_book_strict": False,
                    "private_peer_ids": args.validator_id,
                    "unconditional_peer_ids": args.validator_id,
                    "persistent_peers": args.persistent_peers,
                },
                "instrumentation": {"prometheus": True},
            },
        )
        update_toml(
            app_path,
            {
                "minimum-gas-prices": args.min_gas_prices,
            },
        )
    return 0


if __name__ == "__main__":
    sys.exit(main())
