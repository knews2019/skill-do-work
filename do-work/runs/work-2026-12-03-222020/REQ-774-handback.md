# Hand-back for REQ-774 (triage remedies state the condition they apply to and the safe outcome)

## Commits

- `0e2a3b55e2b780b7d6d3a096ccbc0d9d196c3824` — `[REQ-774] validate-feedback: remedy states its condition and safe outcome`

## Files

- `skills/do-work-toolbox/actions/validate-feedback.md` (+6/-3 lines):
  - Step 5 Accept bullet (line 91): sharpened one-line remedy instruction to require the condition it applies to and the safe outcome when that condition holds, never the mechanism.
  - Step 5 sibling-mode paragraph (line 95): added short paragraph instructing Accept to check other modes or configurations sharing the remedy's condition and name them on the Remedy line, with one example marked `Illustrative:`.
  - Step 6 Accept option (line 105): updated `remedy <one line>` to `remedy <one line: condition and safe outcome>`.
  - Output Format (line 138): replaced `[one-line fix]` with `[one line: the condition it applies to and the safe outcome; each other mode or configuration that shares the condition]`.
  - Verification Checklist (line 198): added check that every Accept remedy is one line stating its condition and safe outcome and naming each other mode or configuration sharing the condition.

## Scope changes

none

## Red-green evidence

- **RED (base, before edit):**
  - Command: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-774-probe.sh` (from worktree root)
  - Result: exit 1, 8 FAIL / 0 PASS:
    - `FAIL: Step 5 Accept asks for condition and safe outcome`
    - `FAIL: Step 5 asks for the sibling-mode check`
    - `FAIL: Step 5 marks its example illustrative`
    - `FAIL: Output Format remedy line`
    - `FAIL: Step 6 Accept option`
    - `FAIL: Verification Checklist item`
    - `FAIL: old Output Format wording [one-line fix] still present`
    - `FAIL: "safe outcome" appears on 0 lines, want at least 4`
- **GREEN (after edit):**
  - Command: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-774-probe.sh` (from worktree root)
  - Result: exit 0 (<1s), 8 PASS / 0 FAIL (`"safe outcome"` appears on 4 lines).

## Verification

- `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-774-probe.sh` — exit 0, 8 PASS / 0 FAIL (<1s, 0 retries).
- `grep -n "safe outcome" skills/do-work-toolbox/actions/validate-feedback.md` — exit 0, 4 matches at lines 91, 105, 138, 198 (<1s, 0 retries).
- `git diff --check` — exit 0, clean (<1s, 0 retries).
- `bash _dev/tests/contract-regressions.sh` — exit 0, all contract checks passed (`Contract regression checks passed.`), elapsed 33s, every per-file duration under the 30s limit (0 retries).
- Full reread of `skills/do-work-toolbox/actions/validate-feedback.md` (199 lines) — verified all five restatement places (Step 5 Accept + sibling-mode check, Step 6 Accept option, Step 7 carrying remedy unchanged, Output Format Remedy line, Verification Checklist item) and consistent vocabulary (`condition`, `safe outcome`, `remedy`; no drift to `fix`, `result`, or `precondition`).

## P-A-U

- **PLAN:** Read `CLAUDE.md`, `skills/do-work/crew-members/{general,coding-guardrails,communication-style}.md`, `_dev/primes/prime-action-files.md`, `do-work/user-requests/UR-201/input.md`, `REQ-774` contract, and `skills/do-work-toolbox/actions/validate-feedback.md`. Planned 5 targeted edits in `validate-feedback.md` only, preserving one-line remedy length and D-01 through D-03 boundaries. Ran RED probe at base (8 FAIL).
- **APPLY:** Applied the 5 prose edits to `skills/do-work-toolbox/actions/validate-feedback.md` in the assigned worktree, removing `[one-line fix]` rather than appending beside it.
- **UNIFY:** Checked `git diff --stat` (`1 file changed, 6 insertions(+), 3 deletions(-)`), `git diff`, `git diff --check`, GREEN probe (8 PASS), `grep -n "safe outcome"` (4 matches), full reread of `validate-feedback.md`, and `_dev/tests/contract-regressions.sh` (exit 0). No unintended files or debug artifacts. Committed by exact path as `0e2a3b55`.

## Decisions

none (D-01 through D-04 were set pre-dispatch in the REQ; next free id is D-05).

## Discovered Tasks

none

## Integration seams

none

## Proposed CHANGELOG entry

- **Title:** Feedback triage remedies state their condition and safe outcome
- **What changes for an installed copy:** After the next update, `validate-feedback` writes each accepted remedy as the condition it applies to plus the safe outcome, and names other modes or configurations that share that condition.

## Proposed lesson

none

## Lessons read

- `CLAUDE.md`
- `skills/do-work/crew-members/general.md`
- `skills/do-work/crew-members/coding-guardrails.md`
- `skills/do-work/crew-members/communication-style.md`
- `_dev/primes/prime-action-files.md`
- `do-work/user-requests/UR-201/input.md` (verbatim source intent)
- Note: `_dev/primes/lessons-action-files.md` was dropped for budget in REQ-774 and not required by any trap triggered by this single-file prose edit.
