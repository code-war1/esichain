#!/usr/bin/env python3
"""Strict post-edit verification for Stage 2 validator and sentry config.toml / app.toml (L21).

Parses config.toml and app.toml with Python's stdlib tomllib and exits non-zero
if any security-critical setting does not match the intended role configuration.
"""
import argparse
import re
import sys
import tomllib
from pathlib import Path


def parse_args() -> argparse.Namespace:
    ap = argparse.ArgumentParser(description="Verify Stage 2 node config.toml and app.toml")
    ap.add_argument("--home", required=True, help="Node home directory containing config/config.toml and config/app.toml")
    ap.add_argument("--role", required=True, choices=["validator", "sentry"], help="Node role")
    ap.add_argument("--rpc-laddr", default="tcp://127.0.0.1:26657", help="Expected [rpc].laddr")
    ap.add_argument("--persistent-peers", default="", help="Expected [p2p].persistent_peers")
    ap.add_argument("--private-peer-ids", default="", help="Expected [p2p].private_peer_ids")
    ap.add_argument("--unconditional-peer-ids", default="", help="Expected [p2p].unconditional_peer_ids")
    ap.add_argument("--priv-validator-laddr", default="", help="Expected top-level priv_validator_laddr")
    ap.add_argument("--min-gas-prices", default="0.005uesi", help="Expected app.toml minimum-gas-prices")
    return ap.parse_args()


def main() -> int:
    args = parse_args()
    home = Path(args.home)
    cfg_path = home / "config" / "config.toml"
    app_path = home / "config" / "app.toml"

    errors: list[str] = []

    if not cfg_path.is_file():
        print(f"FAIL: missing {cfg_path}", file=sys.stderr)
        return 1
    if not app_path.is_file():
        print(f"FAIL: missing {app_path}", file=sys.stderr)
        return 1

    with cfg_path.open("rb") as fh:
        cfg = tomllib.load(fh)
    with app_path.open("rb") as fh:
        app = tomllib.load(fh)

    def expect(label: str, actual, expected) -> None:
        if actual != expected:
            errors.append(f"{label}: expected {expected!r}, got {actual!r}")

    p2p = cfg.get("p2p", {})
    rpc = cfg.get("rpc", {})
    inst = cfg.get("instrumentation", {})
    api = app.get("api", {})

    # Common checks
    expect("config.toml [instrumentation].prometheus", inst.get("prometheus"), True)
    expect("config.toml [p2p].addr_book_strict", p2p.get("addr_book_strict"), False)
    expect("config.toml [rpc].laddr", rpc.get("laddr"), args.rpc_laddr)

    min_gas = app.get("minimum-gas-prices")
    if not isinstance(min_gas, str) or not re.fullmatch(r"[0-9]+(\.[0-9]+)?uesi", min_gas):
        errors.append(f"app.toml minimum-gas-prices must be a non-empty numeric uesi value, got {min_gas!r}")
    expect("app.toml minimum-gas-prices", min_gas, args.min_gas_prices)

    if args.role == "validator":
        expect("config.toml [p2p].pex", p2p.get("pex"), False)
        expect("config.toml [p2p].seeds", p2p.get("seeds"), "")
        if "0.0.0.0" in str(rpc.get("laddr", "")):
            errors.append(f"config.toml [rpc].laddr must never bind 0.0.0.0 on a validator: got {rpc.get('laddr')!r}")
        if not args.persistent_peers:
            errors.append("--persistent-peers is required for validator verification")
        else:
            expect("config.toml [p2p].persistent_peers", p2p.get("persistent_peers"), args.persistent_peers)
        expect("config.toml [p2p].unconditional_peer_ids", p2p.get("unconditional_peer_ids"), args.unconditional_peer_ids)
        if not args.priv_validator_laddr:
            errors.append("--priv-validator-laddr is required for validator verification (cosmos-kms)")
        else:
            expect("config.toml priv_validator_laddr", cfg.get("priv_validator_laddr"), args.priv_validator_laddr)
        expect("app.toml [api].enable", api.get("enable"), False)
    else:
        expect("config.toml [p2p].pex", p2p.get("pex"), True)
        expect("config.toml priv_validator_laddr", cfg.get("priv_validator_laddr"), "")
        expect("config.toml [p2p].private_peer_ids", p2p.get("private_peer_ids"), args.private_peer_ids)
        expect("config.toml [p2p].unconditional_peer_ids", p2p.get("unconditional_peer_ids"), args.unconditional_peer_ids)
        expect("config.toml [p2p].persistent_peers", p2p.get("persistent_peers"), args.persistent_peers)

    if errors:
        print(f"FAIL: Stage 2 {args.role} config verification failed ({len(errors)} error(s)):", file=sys.stderr)
        for err in errors:
            print(f"  - {err}", file=sys.stderr)
        return 1

    print(
        f"PASS: Stage 2 {args.role} config verified "
        f"(pex={p2p.get('pex')}, rpc={rpc.get('laddr')}, prometheus={inst.get('prometheus')}, "
        f"priv_validator_laddr={cfg.get('priv_validator_laddr')!r}, min_gas={min_gas!r})"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
