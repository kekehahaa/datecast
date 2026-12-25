
"""Check that the first line of every non-Bash text file is empty."""
import argparse
import os
import re
import subprocess
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fix", action="store_true", help="insert missing blank lines")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    files = subprocess.check_output(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"],
        cwd=root,
    )
    checked = errors = fixed = 0
    for name in files.split(b"\0"):
        if not name:
            continue
        path = root / os.fsdecode(name)
        if path.is_symlink() or not path.is_file() or path.suffix in {".sh", ".bash"}:
            continue
        with path.open("rb") as stream:
            head = stream.read(8192)
        if b"\0" in head or re.match(rb"^#![^\n]*\bbash(?:\s|$)", head):
            continue
        checked += 1
        if head.startswith((b"\n", b"\r\n")):
            continue
        if args.fix:
            newline = b"\r\n" if head.partition(b"\n")[0].endswith(b"\r") else b"\n"
            path.write_bytes(newline + path.read_bytes())
            fixed += 1
        else:
            print(f"{path.relative_to(root)}:1: первая строка должна быть пустой")
            errors += 1
    print(f"Проверено файлов: {checked}, исправлено: {fixed}, ошибок: {errors}")
    return int(errors > 0)


if __name__ == "__main__":
    raise SystemExit(main())
