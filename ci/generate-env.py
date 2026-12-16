"""Create a fresh, private env file without replacing existing credentials."""
import os
from pathlib import Path
import secrets
import sys

template = Path(__file__).resolve().parents[1] / "datecast" / ".env.example"
os.umask(0o077)
with open(sys.argv[1], "x", encoding="utf-8") as out:
    for line in template.read_text().splitlines():
        if line.endswith("="):
            line += secrets.token_hex(32)
        if line.startswith("ENV="):
            line = "ENV=prod"
        print(line, file=out)
