#!/usr/bin/env python3
"""Run govulncheck -json ./... and fail CI on any callable advisory not in security/govulncheck-allowlist.json (L16)."""
import json
import os
import subprocess
import sys
from datetime import date

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ALLOWLIST_PATH = os.path.join(REPO_ROOT, "security", "govulncheck-allowlist.json")


def load_allowlist(path, today=None):
    today = today or date.today()
    with open(path, "r", encoding="utf-8") as f:
        data = json.load(f)
    entries = {}
    for item in data.get("allowlist", []):
        for field in ("id", "module", "reason", "reviewed_date", "re_review_date", "expires_at"):
            if not isinstance(item.get(field), str) or not item[field].strip():
                raise SystemExit(f"ERROR: invalid allowlist entry (missing {field}): {item}")
        try:
            reviewed = date.fromisoformat(item["reviewed_date"])
            re_review = date.fromisoformat(item["re_review_date"])
            expires = date.fromisoformat(item["expires_at"])
        except ValueError as exc:
            raise SystemExit(f"ERROR: bad date in allowlist entry {item['id']}: {exc}")
        if not reviewed <= re_review <= expires:
            raise SystemExit(f"ERROR: {item['id']}: need reviewed_date <= re_review_date <= expires_at")
        if (expires - reviewed).days > 90:
            raise SystemExit(f"ERROR: {item['id']}: expires_at more than 90 days after reviewed_date")
        if today > expires:
            raise SystemExit(f"ERROR: allowlist entry {item['id']} EXPIRED on {item['expires_at']}; re-review required")
        if today > re_review:
            print(f"WARNING: allowlist entry {item['id']} re-review was due {item['re_review_date']}", file=sys.stderr)
        entries[item["id"]] = item
    return entries


def parse_govulncheck_json(raw):
    dec = json.JSONDecoder()
    pos = 0
    n = len(raw)
    osvs = {}
    callable_vulns = {}
    while pos < n:
        while pos < n and raw[pos].isspace():
            pos += 1
        if pos >= n:
            break
        obj, pos = dec.raw_decode(raw, pos)
        if "osv" in obj:
            osv = obj["osv"]
            osvs[osv["id"]] = osv
        if "finding" in obj:
            finding = obj["finding"]
            trace = finding.get("trace", [])
            if any(frame.get("function") for frame in trace):
                oid = finding["osv"]
                if oid not in callable_vulns:
                    mod = trace[0].get("module", "") if trace else ""
                    callable_vulns[oid] = {
                        "id": oid,
                        "module": mod,
                        "summary": osvs.get(oid, {}).get("summary", ""),
                    }
    return callable_vulns


def main():
    allowlist = load_allowlist(ALLOWLIST_PATH)
    proc = subprocess.run(
        ["govulncheck", "-json", "./..."],
        cwd=REPO_ROOT,
        capture_output=True,
        text=True,
    )
    if proc.returncode not in (0, 3):
        sys.stderr.write(proc.stderr)
        raise SystemExit(f"ERROR: govulncheck failed with exit code {proc.returncode}")

    found = parse_govulncheck_json(proc.stdout)
    unexpected = []
    allowlisted_seen = []

    for oid in sorted(found):
        info = found[oid]
        if oid in allowlist:
            allowlisted_seen.append(oid)
            entry = allowlist[oid]
            print(f"ALLOWLISTED: {oid} ({entry['module']}) — {entry['reason']} [reviewed {entry['reviewed_date']}, re-review {entry['re_review_date']}, expires {entry['expires_at']}]")
        else:
            unexpected.append(info)
            print(f"UNEXPECTED:  {oid} ({info['module']}) — {info['summary']}", file=sys.stderr)

    if unexpected:
        print(
            f"FAIL: {len(unexpected)} unallowlisted govulncheck advisory(ies) found: "
            + ", ".join(u["id"] for u in unexpected),
            file=sys.stderr,
        )
        sys.exit(1)

    print(
        f"PASS: govulncheck clean — {len(allowlisted_seen)} allowlisted upstream advisory(ies), 0 unexpected"
    )


if __name__ == "__main__":
    main()
