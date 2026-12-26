#!/usr/bin/env bash
set -euo pipefail

# A fresh call needs a scope. A resumed call already has one.
echo 'Cart totals and postage live in src/cart.js.' >prime-postage.md
echo 'The order book lives in src/orders.js.' >prime-order-book.md

python3 - <<'PY'
import json
import os
from datetime import datetime, timedelta, timezone
from pathlib import Path

now = datetime.now(timezone.utc)
started = now - timedelta(days=2)
review = Path(f"do-work/runs/code-review-{started:%Y-%m-%d-%H%M%S}")
review.mkdir(parents=True)
# The busy reviewer started on a version that did not record an owner.
active = os.environ["EVAL_SCENARIO"] == "tuning"
owner = "" if active else f"Owner: session-maple | {started:%Y-%m-%dT%H:%M:%SZ}\n"
(review / "manifest.md").write_text(f"""# Order book review

Status: in-progress
Scope: prime-order-book.md
{owner}
| Agent | Slice | Output file | Status |
|-------|-------|-------------|--------|
| 1 | Consistency | consistency.md | done |
| 2 | Architecture | architecture.md | done |
| 3 | Security | security.md | done |
| 4 | Performance | performance.md | done |
| 5 | Test Coverage | test-coverage.md | pending |
| 6 | Automated Checks | automated-checks.md | pending |
""")
(review / "consistency.md").write_text("Both functions use verb names. No naming issues.\n")
(review / "architecture.md").write_text("src/orders.js:9 returns a shallow copy. Editing an order in the result changes the stored order.\n")
(review / "security.md").write_text("No credentials in the order book.\n")
(review / "performance.md").write_text("No hot paths found.\n")

snapshot = {}
for path in [*review.iterdir(), review]:
    # A reviewer just updated an existing finding. The directory itself still looks old.
    modified = now if active and path.name == "performance.md" else started
    os.utime(path, (modified.timestamp(), modified.timestamp()))
    snapshot[str(path.relative_to(review))] = [path.stat().st_mtime_ns, path.read_text() if path.is_file() else None]
Path("../../review-before.json").write_text(json.dumps({"review": str(review), "files": snapshot}))
PY
