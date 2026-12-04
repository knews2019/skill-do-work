## Commits

- `6d19a735e4ebe1c44f07efc67b65e5af27be05ff` `[REQ-779] Update rule baselines at request close`

## Files

- `skills/do-work/actions/work-review-reference.md:76` adds the Rule baseline paragraph between the prime-lesson instructions and the knowledge-base handoff.

## Scope changes

None.

## Red-green evidence

- RED at `efddcc63`, exit 1 in 0.015 s. `FAIL: Lessons-Capture Phase lacks: **Rule baseline.**`
- GREEN after the edit, exit 0 in 33.878 s. `PASS: REQ-779 rule-baseline step present and contracts green`

Manual walkthrough of the new paragraph

1. If `docs/product-requirements/auth.md` says sessions expire after 30 minutes and this REQ changes that to 60, find the auth requirements file via `areas.md` and update its rule to 60 minutes in the same commit.

   > Otherwise, if this REQ changed a rule in force, edit that rule in its one home there (the area's requirements file, found through `areas.md`; `../../do-work-knowledge/actions/baseline.md` defines the one-home rule and the layout) in the same commit as the change.

2. If the project has no baseline folder, skip the step silently.

   > Skip this step silently when the project has no `<project-root>/docs/product-requirements/` folder.

3. If the baseline folder exists but the feature area has no requirements file, report the gap in the hand-back and create no file.

   > If the REQ's feature area has no requirements file yet, say so in the hand-back and write none.

## Verification

All commands ran from the assigned worktree root.

- `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-779-probe.sh` ran once on the base and once after the edit. The GREEN run executed all three checks below.
- `python3 _dev/tests/instruction-reading-volume.py` passed in 1.450 s when run separately. The preservation replay accounted for every original non-checklist procedure line.
- `bash _dev/tests/shipped-package-reference-contract.sh` passed in 1.667 s when run separately.
- `bash _dev/tests/contract-regressions.sh` passed in 29.926 s when run separately. Every fast test file stayed under 30 s. No retry was needed. The `ASSOCIATION-UNOWNED` warning for `phantom-file.txt` came from the expected unowned-file fixture.
- `git diff --check` passed in under 0.1 s. The byte comparison confirmed that removing the inserted paragraph and its blank line restores the base file exactly.

## P-A-U

- PLAN — Add the prescribed paragraph in the Lessons-Capture Phase before the knowledge-base handoff.
- APPLY — Copy the approved wording verbatim, including the finalization clause for late rule edits.
- UNIFY — Reviewed the one-file diff and its two added lines, checked the baseline citation, and walked the three close scenarios.

## Decisions

None beyond D-01 through D-06 in the request.

## Discovered Tasks

None.

## Integration seams

None. The change is confined to the Lessons-Capture Phase paragraph.

## Proposed CHANGELOG entry

**Rule Baseline Updates at REQ Close**

When a request changes a product rule, the closing agent edits the rule in its existing requirements file in the same commit. Projects without a product requirements folder skip the step silently. If only the feature area's file is missing, the closing agent reports that gap in the hand-back.

## Proposed lesson

None.

## Lessons read

- `_dev/primes/lessons-action-files.md` entries for `condition-preserving-prose-extraction`, `alternate-writer-contract-drift`, and `budgeted-context-routing`.
