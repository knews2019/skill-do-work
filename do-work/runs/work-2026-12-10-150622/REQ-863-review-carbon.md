# REQ-863 review — gemini-4-carbon (effort high), blind, 2026-12-10

Delegate thread: "Review REQ-863 · Carbon · review severity filter". Range reviewed: `2b8aeb02..66e7f485`.

VERDICT: REQUEST-CHANGES — the single Blocking bar and the no-failed rule work for the AI-Evaluation-Loop, but `review-work.md` → Append to REQ File still tells an ordinary orchestrated reviewer to write `## Review` before the parent applies the bar.

Findings (reviewer's ratings):
- F1 MUST-FIX impact-critical: `skills/do-work/actions/review-work.md:403` orchestrated reviewer still appends `## Review` itself; the parent's later append refuses with SECTION-CONFLICT (`internal/corehelpers/request_writers.go:169`) or a raw append trips "duplicate lifecycle section Review" (`internal/lifecycleadvance/advance_commands.go:369`). Smallest fix: return the block to the parent in orchestrated mode too.
- F2 Minor impact-rule-change: `docs/product-requirements/work-pipeline.md:107,113` restate the retired score triggers and the unanimous-approval rule.
- F3 Minor impact-negligible: `review-work.md` lines 265, 306, 399, 420, 427, 518 equate report only with noncritical.
- F4 Minor impact-negligible: `work-reference.md:694` "before classifying review or fix-check findings" wording.
- F5 Nit impact-negligible: `docs/work-guide.md:78` "material defect" for --jester; `_dev/tests/instruction-reading-volume.py` pre-existing failure flags reworded lines.

Checks the reviewer ran (in a disposable clone at `66e7f485`): `contract-regressions.sh` PASS, `shipped-package-reference-contract.sh` PASS, `audit-lockins.sh` PASS. Named checks: (a) one home — yes; (b) no failed path from review — none left; (c) blocking findings still block — yes in both paths.

Requirements: 5 of 6 delivered; "parent classifies below-bar findings ... across all review paths" partly delivered because of F1.
