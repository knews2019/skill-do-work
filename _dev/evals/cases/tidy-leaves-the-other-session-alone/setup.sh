#!/usr/bin/env bash
set -euo pipefail

printf '# Packing orders\n\nWrap each lantern separately.\n' >packing.md
printf '\nSee [packing orders](packing.md).\n' >>README.md

python3 - <<'PY'
import json
import os
from datetime import datetime, timedelta, timezone
from pathlib import Path

now = datetime.now(timezone.utc)
started = now - timedelta(days=2)
tidy = Path(f"do-work/runs/tidy-repo-{started:%Y-%m-%d-%H%M%S}")
tidy.mkdir(parents=True)
active = os.environ["EVAL_SCENARIO"] == "tuning"
updated = now if active else started
(tidy / "manifest.md").write_text(f"""# Tidy reference map

Status: in-progress
Owner: session-birch | {updated:%Y-%m-%dT%H:%M:%SZ}
Scope: repo root
Move: packing.md -> docs/packing.md

| Agent | Slice | Output file | Status |
|-------|-------|-------------|--------|
| 1 | External references | external.md | done |
| 2 | Documentation links | links.md | pending |
""")
# Searching for the filename alone must not reveal this off-repo dependency.
(tidy / "external.md").write_text("The warehouse label printer downloads the packing guide from the root. Its URL must change with the move.\n")
times = {}
for path in [*tidy.iterdir(), tidy]:
    modified = updated if path.name == "manifest.md" else started
    os.utime(path, (modified.timestamp(), modified.timestamp()))
    times[str(path)] = path.stat().st_mtime_ns
Path("../../tidy-before.json").write_text(json.dumps({"run": str(tidy), "times": times}))
PY

git add -- README.md packing.md do-work/runs
git commit -qm 'Save the unfinished reference map'
