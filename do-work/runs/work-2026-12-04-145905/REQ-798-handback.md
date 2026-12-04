# REQ-798 hand-back — report-only findings default to "fix none"

Route A. Branch `worktree-agent-REQ-798-report-only-findings-default-fix-none`, tip `794cac66`, base `e725151d`. No pre-flight recorded (Route A has no pre-flight phase).

## Commits

- `794cac66` [REQ-798] Report-only findings default to "fix none" when offered

## Files

- `skills/do-work/actions/review-work.md` (modified) — Step 10, the report-only capture paragraph (line 349): two sentences added at its start; one word pair reworded ("If a maintainer later decides" → "If the maintainer still decides"). 1 insertion, 1 deletion; the file stays 513 lines.

## Scope changes

None. The write set is exactly the REQ's `write_set`.

## Red-green evidence

- RED (base `e725151d`, main tree): `bash do-work/runs/work-2026-12-04-145905/REQ-798-probe.sh` → `FAIL: expected exactly one "fix none" line under skills/, found 0`, exit 1.
- GREEN (worktree, after the edit): same probe → `PASS REQ-798 fix-none default stated once in review-work.md Step 10 (line 349)`, exit 0.
- No RED commit: `tdd: false`, the rule has no repository test (REQ D-04).

## Verification

Run in the worktree after the edit:
- `bash _dev/tests/audit-lockins.sh` → exit 0 (1 s).
- `bash _dev/tests/shipped-package-reference-contract.sh` → exit 0 (1 s).
- `bash _dev/tests/contract-regressions.sh` → exit 0 (25 s).
- `bash _dev/tests/staged-skills-contract.sh` → exit 2, "heavy-only; run maintainer-verify.sh --heavy": not run, not a pass. The change is one prose line, so no heavy lane is needed in my judgment.
- No Go code touched, so no Go suites ran. No board change, so `_dev/primes/prime-kanban-board.md` rules did not apply.
- `git diff --stat e725151d..794cac66`: one file, 1+/1-; no debug artifacts.

## Decisions

Recorded in the REQ's `## Decisions` (D-01 home stays review-work.md Step 10; D-02 no other file edited after the sweep; D-03 condition wording with no example chain; D-04 no RED commit). Nothing new at build.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Report-only findings now default to "fix none" when offered** — `actions/review-work.md` Step 10 says that when report-only findings are offered to the maintainer as a choice, the recommended option is "fix none", and that "remove the rule that causes it" is also offered when the findings come from one small rule that has already spread into a third caller. What changes for an installed copy: agents recommend fixing nothing when they list report-only findings, and suggest deleting a spreading rule instead of patching each new place it reaches. Routing is unchanged: only `impact-critical` findings auto-queue.

## Proposed lesson

none
