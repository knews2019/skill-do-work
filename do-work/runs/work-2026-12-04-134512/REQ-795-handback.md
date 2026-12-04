# REQ-795 hand-back — feedback-triage remedy rule stated once

Branch `worktree-agent-REQ-795-addendum-triage-remedy-rule-stated-once`, tip `89b4abda`, base main `7e583656`. Not pushed.

## Commits

- `89b4abda` [REQ-795] validate-feedback: state the remedy rule once in the Step 5 Accept bullet

## Files

- `skills/do-work-toolbox/actions/validate-feedback.md` — 199 → 196 lines (3 insertions, 6 deletions):
  - Step 5 Accept bullet (line 91) now reads, in the user's words: `State the remedy in one line: describe the condition it applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check and name it.` "never the mechanism" is gone (D-01).
  - The "**Accept also checks other modes and configurations.**" paragraph, its fixed-membership example and the blank line after it are deleted (D-02).
  - Step 6 Accept option is `remedy <one line, as Step 5 states it>`; Value and Risk text unchanged (D-03).
  - Output Format Remedy line is `[one line: condition and safe outcome, plus any other mode or configuration found to share it]` (D-04).
  - Verification Checklist item "Every Accept remedy is one line ..." is deleted (D-05).

## Scope changes

none. The pre-commit grep `grep -rn "safe outcome\|never the mechanism\|other mode or configuration" --exclude-dir=do-work --exclude=CHANGELOG.md .` matched only `validate-feedback.md:91` and `validate-feedback.md:136`.

## Red-green evidence

RED, untouched worktree at `7e583656` (exit 1, 0.40 s): 11 FAIL lines, 2 PASS (the two D-07 test-function checks), then `REQ-795 probe FAIL`. The FAIL lines: D-01 bullet missing, D-01 clause missing, "never the mechanism" present (1), "each other mode" present (3), D-02 paragraph present, D-02 example present, D-05 checklist present, D-03 option missing, D-04 reminder missing, "safe outcome" on 4 lines (want 2), file has 199 lines.

GREEN, on `89b4abda` (exit 0, under 1 s): all 13 checks PASS, last line `REQ-795 probe PASS (13 required PASS checks)`.

## Verification

| Command (worktree root) | Result | Runtime |
| --- | --- | --- |
| `bash do-work/runs/work-2026-12-04-134512/REQ-795-probe.sh` (main-tree path) | PASS 13/13 | <1 s |
| `bash _dev/tests/contract-regressions.sh` run 1 | exit 1: only per-file time budget failures, `session-start-hook-behavior.sh` 33 s and `fast-stage-reuse-behavior.sh` 38 s (limit 30 s). Load average was 31.8 (sibling builder and coordinator running). No content failure. | 82 s |
| `bash _dev/tests/contract-regressions.sh` run 2 (the one allowed rerun) | exit 0, "Contract regression checks passed." | 29 s |
| `bash _dev/tests/shipped-package-reference-contract.sh` | PASS | 3 s |
| `git diff --check main...HEAD` | clean | — |
| `git status --short` after commit | clean | — |

Neither timed-out file touches `validate-feedback.md`; both are unrelated to this change.

## P-A-U

- **PLAN** — Apply the brief's five table rows (D-01..D-05) in one prose commit; nothing else.
- **APPLY** — One Python replace pass, each old string asserted to occur exactly once, then committed by exact path.
- **UNIFY** — `git diff --stat main...HEAD` → ` skills/do-work-toolbox/actions/validate-feedback.md | 9 +++------`, 1 file changed, 3 insertions(+), 6 deletions(-). Diff read line by line against the table: each of the five rows matches; Step 7 "plus the remedy" and the Rules section untouched; REQ-773 cleanup tests untouched. Condition check (REQ-509/REQ-653 lessons): the deleted paragraph's only rule ("when there is reason to think another mode shares the condition, check and name it") survives in the D-01 bullet; the dropped "when that condition holds" and "never the mechanism" are removed on purpose by the user's wording.

## Decisions

none (D-01..D-07 from pre-dispatch were applied as written; no open choice arose).

## Discovered Tasks

none

## Integration seams

- Branch diff names only `skills/do-work-toolbox/actions/validate-feedback.md`, so there is no overlap with REQ-794 (`internal/cleanup/` and other Go code).
- The probe checks only that the two REQ-773 test functions exist; both PASS on this branch.
- The probe hard-codes base line count 199; still correct as of `7e583656`.

## Proposed CHANGELOG entry

**Feedback triage states the remedy rule once.** What changes for an installed copy: `validate-feedback` asks for the condition and the safe outcome in one place (the Step 5 Accept verdict), checks other modes or configurations only when there is reason to think they share the condition, and no longer forbids naming the mechanism. Step 6 and the Output Format point back to that rule, and the duplicate paragraph and checklist item are gone.

## Proposed lesson

none

## Lessons read

- `_dev/primes/prime-action-files.md` Traps: `[family: alternate-writer-contract-drift]` bullet (line 39).
- `_dev/primes/lessons-action-files.md`: the two `[family: condition-preserving-prose-extraction]` bullets, REQ-509 and REQ-653 (lines 76–77).
- Archived REQ-774 `## Lessons Learned` (`do-work/archive/UR-201/REQ-774-triage-remedy-states-condition-and-safe-outcome.md`); its decisions as summarised in REQ-795 D-03.
