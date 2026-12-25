#!/usr/bin/env python3
"""Copy your own user-wide CLAUDE.md into environment/live/ (git-ignored) so runs see what your sessions see.

--before 2026-12-25T00:00 takes the last version a recorded Claude session was sent before that time,
which recreates the instructions an old failure happened under.
"""
import argparse
import json
import re
from pathlib import Path

LIVE = Path(__file__).resolve().parent / "environment" / "live"
HOME = Path.home()


def recorded_version(before):
    newest = ("", "")
    marker = re.compile(r"Contents of [^\n]*?/\.claude/CLAUDE\.md \(user's private global instructions[^\n]*\n+(.*?)(?=\n\nContents of |\n</system-reminder>|\Z)", re.S)
    for path in (HOME / ".claude" / "projects").glob("*/*.jsonl"):
        stamp = ""
        with open(path, errors="replace") as lines:
            for number, line in enumerate(lines):
                if number > 40:
                    break
                stamp = (re.search(r'"timestamp":"([^"]+)"', line) or [None, stamp])[1]
                if "user's private global instructions" not in line:
                    continue
                found = marker.search(json.dumps(json.loads(line), ensure_ascii=False).replace("\\n", "\n").replace('\\"', '"'))
                if found and newest[0] < stamp < before:
                    newest = (stamp, found[1].replace("\\\\", "\\"))
                break
    return newest


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--before", default="")
    options = parser.parse_args()
    LIVE.mkdir(parents=True, exist_ok=True)
    if options.before:
        stamp, text = recorded_version(options.before)
        if not text:
            raise SystemExit("no recorded session holds a user-wide CLAUDE.md before that time")
    else:
        stamp, text = "now", (HOME / ".claude" / "CLAUDE.md").read_text()
    (LIVE / "user-instructions.md").write_text(text.rstrip() + "\n")
    print(f"environment/live/user-instructions.md: {len(text)} characters, version from {stamp}")


if __name__ == "__main__":
    main()
