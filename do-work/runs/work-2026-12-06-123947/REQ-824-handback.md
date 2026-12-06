# REQ-824 hand-back

Route A. Branch `t3/req-824-baseline-corrections`, base `ad125348`, tip `652cc85a0a3cf6b046c5d39f7961e3fa662a1dc0`. Shared pre-flight recorded: no.

## Commits

- `652cc85a` [REQ-824] Correct the Kanban board requirements baseline

## Files

- `docs/product-requirements/kanban-board.md` — corrections, one page-controls rule and two pending questions.
- `docs/product-requirements/areas.md` — Kanban board coverage is now `not covered`.
- Scratch under `/tmp/work-2026-12-06-123947/824/` — install the staged `REQ-824-fresh-reviewer-checks-kanban-board-baseline.md` with its P-A-U updates and embedded report. `report.md` is the same report separately, including evidence and one accounting entry for each of the 49 mapped records. The two `REQ-824-*-probe.sh` / `REQ-824-probe.sh` scripts, plan and logs are there too.

## Scope changes

None. Requirements prose only. Board versioning, parser lock-step and build output rules were consulted. No shipped implementation changed.

## Red-green evidence

Prose-only REQ with `tdd: false`. Before the edit, the area was covered, the baseline had 193 rules, and the two owner choices were absent. The focused Go baseline passed in 2.918s. The post-edit probe passed against 194 rules, the two open questions and 440 named proofs.

## Verification

Focused Go verification passed in 3.065s. Both probe scripts passed Bash syntax checks, and git diff --check was clean. Browser assertions were reviewed as evidence. Browser lane execution and a fresh canonical gate were outside the builder's checks. The supplied canonical gate at ca6f548c exited 0 in 140s and the intervening non-queue diff was release metadata.

## Decisions

Filtered Fit all extent and forecast ordering/eligibility go to the owner with both readings. The area-map definition requires `not covered` until resolved.

## Discovered Tasks

The two owner choices are tracked in the baseline.

## Proposed CHANGELOG entry

No installed-copy change. The maintainer baseline records the verified behavior and two unresolved choices.

## Proposed lesson

None.
