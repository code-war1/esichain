#!/usr/bin/env python3
"""Extract and syntax-check every embedded Python heredoc across all shell scripts (L21 / F-03)."""
import glob
import re
import sys
from pathlib import Path

HEREDOC_START = re.compile(r"python3\b.*<<\s*['\"]?([A-Za-z0-9_]+)['\"]?\s*$")


def main() -> int:
    patterns = ["node/**/*.sh", "scripts/*.sh"]
    files = sorted({p for pat in patterns for p in glob.glob(pat, recursive=True)})
    checked = 0
    errors = 0

    for fpath in files:
        lines = Path(fpath).read_text(encoding="utf-8").splitlines()
        i = 0
        while i < len(lines):
            m = HEREDOC_START.search(lines[i])
            if m:
                delim = m.group(1)
                start_line = i + 2
                body = []
                i += 1
                while i < len(lines) and lines[i].strip() != delim:
                    body.append(lines[i])
                    i += 1
                code = "\n".join(body) + "\n"
                label = f"{fpath}:heredoc@{start_line}"
                try:
                    compile(code, label, "exec")
                    checked += 1
                except SyntaxError as exc:
                    print(f"SYNTAX ERROR in {label}: {exc}", file=sys.stderr)
                    errors += 1
            i += 1

    if errors:
        print(f"FAIL: {errors} embedded Python heredoc(s) failed syntax check", file=sys.stderr)
        return 1
    print(f"PASS: {checked} embedded Python heredoc(s) across {len(files)} shell scripts compiled cleanly")
    return 0


if __name__ == "__main__":
    sys.exit(main())
