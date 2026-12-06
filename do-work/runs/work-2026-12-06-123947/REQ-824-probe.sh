#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
python3 - <<'PY'
import re
from pathlib import Path

docs = Path("docs/product-requirements")
baseline = (docs / "kanban-board.md").read_text()
area_map = (docs / "areas.md").read_text()
pending = baseline.split("## Pending questions\n", 1)[1]
assert re.findall(r"^- \[ \] \*\*(.+?)\.\*\*", pending, re.M) == [
    "Filtered Fit all",
    "Forecast order and eligibility",
]
assert re.search(r"^\| kanban-board .*\| not covered \|$", area_map, re.M)
assert baseline.count("- **Rule:**") == 194
assert baseline.count("- **Reason:**") == 194
assert baseline.count("- **Proof:**") == 194
definitions = set()
for source in Path("skills").rglob("*_test.go"):
    definitions.update(re.findall(r"^func (Test\w+)\(", source.read_text(), re.M))
proofs = set(re.findall(r"`(Test\w+)`", baseline))
assert proofs <= definitions, sorted(proofs - definitions)
print(f"PASS: baseline shape, two pending choices, area state, and {len(proofs)} proof references")
PY
