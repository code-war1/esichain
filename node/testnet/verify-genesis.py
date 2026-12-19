#!/usr/bin/env python3
"""Verify an initialized ESI Chain genesis.json and test keyring against the 18 Dec 2026 Master Brief."""
import argparse
import datetime
import json
import os
import subprocess
import sys

EXPECTED_GENESIS_UESI = 1_200_000_000_000_000
EXPECTED_VESTED = {
    "ecosystem-development": 300_000_000_000_000,
    "treasury": 240_000_000_000_000,
    "investor-reserve": 150_000_000_000_000,
    "founder": 120_000_000_000_000,
}
EXPECTED_BUCKETS_ESI = {
    "ecosystem_development": 300_000_000,
    "treasury": 240_000_000,
    "community": 210_000_000,
    "investor_reserve": 150_000_000,
    "founder_grant": 120_000_000,
    "validator_delegation": 120_000_000,
    "liquidity_reserve": 60_000_000,
}
EXPECTED_MULTISIG = {
    "ecosystem-development": (3, 5),
    "treasury": (3, 5),
    "community": (3, 5),
    "bounty-pool": (2, 3),
    "investor-reserve": (3, 5),
    "validator-delegation": (3, 5),
    "liquidity-reserve": (3, 5),
}
EXPECTED_GOV = {
    "quorum": "0.334000000000000000",
    "threshold": "0.500000000000000000",
    "veto_threshold": "0.334000000000000000",
    "voting_period": "604800s",
    "expedited_voting_period": "86400s",
    "min_deposit": [{"denom": "uesi", "amount": "10000000000"}],
    "expedited_min_deposit": [{"denom": "uesi", "amount": "50000000000"}],
}
CLIFF_SECONDS = 31536000
PERIOD_SECONDS = 2628000
UNLOCK_MONTHS = 36


def fail(msg):
    print(f"FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("data_dir", help="Testnet data directory (contains genesis.json, addresses.json, keyring-home)")
    ap.add_argument("--bin", dest="binary", default="", help="Path to esichaind binary (for multisig keyring check)")
    ap.add_argument("--profile", default="testnet", help="Parameter profile name under node/profiles/ (default: testnet)")
    ap.add_argument("--expected-validators", type=int, default=0, help="If > 0, assert exact number of genesis gentxs (e.g. 4 for Stage 2)")
    args = ap.parse_args()

    gen_path = os.path.join(args.data_dir, "genesis.json")
    addr_path = os.path.join(args.data_dir, "addresses.json")
    kr_path = os.path.join(args.data_dir, "keyring-home")

    g = json.load(open(gen_path))
    book = json.load(open(addr_path))

    # 1. Check total bank supply == 1.2B ESI (1,200,000,000,000,000 uesi)
    supply = g["app_state"]["bank"]["supply"]
    if supply != [{"denom": "uesi", "amount": str(EXPECTED_GENESIS_UESI)}]:
        fail(f"bank.supply mismatch: {supply}")

    balances = {
        b["address"]: sum(int(c["amount"]) for c in b["coins"] if c["denom"] == "uesi")
        for b in g["app_state"]["bank"]["balances"]
    }
    total_bal = sum(balances.values())
    if total_bal != EXPECTED_GENESIS_UESI:
        fail(f"sum(bank.balances)={total_bal} != {EXPECTED_GENESIS_UESI}")

    # 2. Check bucket totals and every named account balance
    bucket_totals = {}
    for name, info in book.items():
        addr = info["address"]
        expected_uesi = int(info["uesi"])
        actual_uesi = balances.get(addr, 0)
        if actual_uesi != expected_uesi:
            fail(f"balance mismatch for {name} ({addr}): actual={actual_uesi}, expected={expected_uesi}")
        bucket_totals[info["bucket"]] = bucket_totals.get(info["bucket"], 0) + int(info["esi"])

    if bucket_totals != EXPECTED_BUCKETS_ESI:
        fail(f"bucket totals mismatch: actual={bucket_totals}, expected={EXPECTED_BUCKETS_ESI}")

    # 3. Check PeriodicVestingAccounts
    gen_time_str = g["genesis_time"]
    if gen_time_str.endswith("Z"):
        gen_dt = datetime.datetime.fromisoformat(gen_time_str[:-1] + "+00:00")
    else:
        gen_dt = datetime.datetime.fromisoformat(gen_time_str)
    genesis_unix = int(gen_dt.timestamp())
    expected_start = genesis_unix + CLIFF_SECONDS
    expected_end = expected_start + UNLOCK_MONTHS * PERIOD_SECONDS

    accounts_by_addr = {}
    for acc in g["app_state"]["auth"]["accounts"]:
        if acc.get("@type") == "/cosmos.vesting.v1beta1.PeriodicVestingAccount":
            a = acc["base_vesting_account"]["base_account"]["address"]
        else:
            a = acc.get("address")
        if a:
            accounts_by_addr[a] = acc

    for name, expected_uesi in EXPECTED_VESTED.items():
        addr = book[name]["address"]
        acc = accounts_by_addr.get(addr)
        if not acc:
            fail(f"missing auth account for {name} ({addr})")
        if acc.get("@type") != "/cosmos.vesting.v1beta1.PeriodicVestingAccount":
            fail(f"{name} is not PeriodicVestingAccount: {acc.get('@type')}")
        bva = acc["base_vesting_account"]
        if bva["original_vesting"] != [{"denom": "uesi", "amount": str(expected_uesi)}]:
            fail(f"{name} original_vesting mismatch: {bva['original_vesting']}")
        if int(acc["start_time"]) != expected_start:
            fail(f"{name} start_time mismatch: {acc['start_time']} != {expected_start}")
        if int(bva["end_time"]) != expected_end:
            fail(f"{name} end_time mismatch: {bva['end_time']} != {expected_end}")
        periods = acc["vesting_periods"]
        if len(periods) != UNLOCK_MONTHS:
            fail(f"{name} period count {len(periods)} != {UNLOCK_MONTHS}")
        psum = 0
        for idx, p in enumerate(periods):
            if int(p["length"]) != PERIOD_SECONDS:
                fail(f"{name} period[{idx}].length={p['length']} != {PERIOD_SECONDS}")
            if len(p["amount"]) != 1 or p["amount"][0]["denom"] != "uesi":
                fail(f"{name} period[{idx}].amount invalid: {p['amount']}")
            amt = int(p["amount"][0]["amount"])
            if amt <= 0:
                fail(f"{name} period[{idx}].amount not positive: {amt}")
            psum += amt
        if psum != expected_uesi:
            fail(f"{name} sum(periods)={psum} != {expected_uesi}")

    # 4. Check profile params (staking, slashing, mint, distribution, gov)
    prof_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "profiles", f"{args.profile}.json")
    if not os.path.isfile(prof_path):
        fail(f"profile file not found: {prof_path}")
    prof = json.load(open(prof_path))

    st_params = g["app_state"]["staking"]["params"]
    for k in ("bond_denom", "unbonding_time"):
        if st_params.get(k) != prof["staking"][k]:
            fail(f"staking.params.{k} mismatch: actual={st_params.get(k)}, expected={prof['staking'][k]}")

    sl_params = g["app_state"]["slashing"]["params"]
    for k in ("signed_blocks_window", "min_signed_per_window", "downtime_jail_duration", "slash_fraction_downtime", "slash_fraction_double_sign"):
        if str(sl_params.get(k)) != str(prof["slashing"][k]):
            fail(f"slashing.params.{k} mismatch: actual={sl_params.get(k)}, expected={prof['slashing'][k]}")

    if g["app_state"]["mint"]["params"].get("mint_denom") != prof["mint"]["mint_denom"]:
        fail(f"mint.params.mint_denom mismatch")
    if str(g["app_state"]["mint"]["params"].get("blocks_per_year")) != str(prof["mint"]["blocks_per_year"]):
        fail(f"mint.params.blocks_per_year mismatch")
    if g["app_state"]["distribution"]["params"].get("community_tax") != prof["distribution"]["community_tax"]:
        fail(f"distribution.params.community_tax mismatch")

    gov_params = g["app_state"]["gov"]["params"]
    expected_gov = {
        "quorum": prof["gov"]["quorum"],
        "threshold": prof["gov"]["threshold"],
        "veto_threshold": prof["gov"]["veto_threshold"],
        "voting_period": prof["gov"]["voting_period"],
        "expedited_voting_period": prof["gov"]["expedited_voting_period"],
        "min_deposit": [{"denom": "uesi", "amount": prof["gov"]["min_deposit_uesi"]}],
        "expedited_min_deposit": [{"denom": "uesi", "amount": prof["gov"]["expedited_min_deposit_uesi"]}],
    }
    if "expedited_threshold" in prof["gov"]:
        expected_gov["expedited_threshold"] = prof["gov"]["expedited_threshold"]
    for k, expected_v in expected_gov.items():
        if gov_params.get(k) != expected_v:
            fail(f"gov.params.{k} mismatch: actual={gov_params.get(k)}, expected={expected_v}")

    # 4a. Check consensus.params.block limits (Item 15: 4 MB max_bytes, 60M max_gas)
    block_params = g.get("consensus", {}).get("params", {}).get("block", {})
    exp_max_bytes = str(prof["consensus"]["block"]["max_bytes"])
    exp_max_gas = str(prof["consensus"]["block"]["max_gas"])
    if str(block_params.get("max_bytes")) != exp_max_bytes:
        fail(f"consensus.params.block.max_bytes mismatch: actual={block_params.get('max_bytes')}, expected={exp_max_bytes}")
    if str(block_params.get("max_gas")) != exp_max_gas:
        fail(f"consensus.params.block.max_gas mismatch: actual={block_params.get('max_gas')}, expected={exp_max_gas}")

    # 4b. Check esistate.total_ever_minted (L15)
    esistate = g["app_state"].get("esistate")
    if not isinstance(esistate, dict):
        fail("missing app_state.esistate in genesis.json")
    if str(esistate.get("total_ever_minted")) != str(EXPECTED_GENESIS_UESI):
        fail(f"esistate.total_ever_minted mismatch: actual={esistate.get('total_ever_minted')}, expected={EXPECTED_GENESIS_UESI}")
    if int(esistate.get("vesting_cliff_end_time", 0)) != expected_start:
        fail(f"esistate.vesting_cliff_end_time mismatch: actual={esistate.get('vesting_cliff_end_time')}, expected={expected_start}")
    expected_vested_addrs = sorted(book[name]["address"] for name in EXPECTED_VESTED)
    if sorted(esistate.get("vesting_restricted_addresses", [])) != expected_vested_addrs:
        fail(f"esistate.vesting_restricted_addresses mismatch: actual={esistate.get('vesting_restricted_addresses')}, expected={expected_vested_addrs}")
    if esistate.get("validator_delegation_address") != book["validator-delegation"]["address"]:
        fail(f"esistate.validator_delegation_address mismatch: actual={esistate.get('validator_delegation_address')}")
    if esistate.get("treasury_address") != book["treasury"]["address"]:
        fail(f"esistate.treasury_address mismatch: actual={esistate.get('treasury_address')}")
    if esistate.get("on_chain_five_pct_cap_enabled") is not False:
        fail(f"esistate.on_chain_five_pct_cap_enabled must be False until >=20 validators are active (got {esistate.get('on_chain_five_pct_cap_enabled')})")

    # 4c. Check IBC client allowed_clients is strictly ["07-tendermint"] (L8)
    ibc_allowed = g["app_state"].get("ibc", {}).get("client_genesis", {}).get("params", {}).get("allowed_clients")
    if ibc_allowed != ["07-tendermint"]:
        fail(f"ibc.client_genesis.params.allowed_clients must be ['07-tendermint'], got: {ibc_allowed}")

    # 5. Check multisig keyring thresholds if binary provided
    if args.binary and os.path.isdir(kr_path):
        for name, (exp_thresh, exp_n) in EXPECTED_MULTISIG.items():
            out = subprocess.check_output(
                [args.binary, "keys", "show", name, "--keyring-backend", "test", "--home", kr_path, "--output", "json"],
                stderr=subprocess.DEVNULL,
            ).decode()
            info = json.loads(out)
            if info.get("type") != "multi":
                fail(f"key {name} type is {info.get('type')}, expected multi")
            pk = json.loads(info["pubkey"]) if isinstance(info["pubkey"], str) else info["pubkey"]
            if int(pk.get("threshold", 0)) != exp_thresh or len(pk.get("public_keys", [])) != exp_n:
                fail(f"key {name} multisig mismatch: threshold={pk.get('threshold')}, keys={len(pk.get('public_keys', []))}")

    # 5b. Check exact genesis validator gentx count when requested (L22)
    gen_txs = g["app_state"].get("genutil", {}).get("gen_txs", [])
    if args.expected_validators > 0 and len(gen_txs) != args.expected_validators:
        fail(f"genutil.gen_txs count mismatch: actual={len(gen_txs)}, expected={args.expected_validators}")

    print("PASS: genesis supply = 1,200,000,000 ESI (1,200,000,000,000,000 uesi), 0 unassigned")
    if args.expected_validators > 0:
        print(f"PASS: genutil.gen_txs count = {len(gen_txs)} validators verified")
    print(f"PASS: 7 buckets exact match; {len(EXPECTED_VESTED)} PeriodicVestingAccounts verified (12m cliff + 36m monthly)")
    print(f"PASS: profile '{args.profile}' verified (unbonding={prof['staking']['unbonding_time']}, signed_blocks_window={prof['slashing']['signed_blocks_window']}, voting_period={prof['gov']['voting_period']})")
    # 6. Explicit Treasury Option B (L4) verification: 3-of-5 multisig (treasury-signer-1..5) + 240M ESI PeriodicVestingAccount
    if args.binary and os.path.isdir(kr_path):
        t_out = subprocess.check_output(
            [args.binary, "keys", "show", "treasury", "--keyring-backend", "test", "--home", kr_path, "--output", "json"],
            stderr=subprocess.DEVNULL,
        ).decode()
        t_info = json.loads(t_out)
        t_pk = json.loads(t_info["pubkey"]) if isinstance(t_info["pubkey"], str) else t_info["pubkey"]
        t_signer_pks = set()
        for idx in range(1, 6):
            s_out = subprocess.check_output(
                [args.binary, "keys", "show", f"treasury-signer-{idx}", "--keyring-backend", "test", "--home", kr_path, "--output", "json"],
                stderr=subprocess.DEVNULL,
            ).decode()
            s_info = json.loads(s_out)
            s_pk = json.loads(s_info["pubkey"]) if isinstance(s_info["pubkey"], str) else s_info["pubkey"]
            t_signer_pks.add(s_pk.get("key"))
        multisig_pks = {k.get("key") for k in t_pk.get("public_keys", [])}
        if multisig_pks != t_signer_pks:
            fail("treasury multisig pubkeys do not match treasury-signer-1..5")

    if args.binary and os.path.isdir(kr_path):
        print(f"PASS: {len(EXPECTED_MULTISIG)} multisig keys verified (six 3-of-5 pools incl. Treasury Option B + one 2-of-3 bounty sub-wallet)")


if __name__ == "__main__":
    main()
