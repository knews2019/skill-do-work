Branch: worktree-agent-REQ-863-severity-filter-for-sol-reviewer
Tip commit: 676b9ed1014d6a8425aac24e81ea0b7cfaa106f9

## Files
- `skills/do-work/actions/ai-evaluation-loop-reference.md` (modified) — apply the shared bar to loop findings and verdicts.
- `skills/do-work/actions/review-work.md` (modified) — define the parent-owned blocking bar and review status rule.
- `skills/do-work/actions/work-review-reference.md` (modified) — route ordinary reviews by blocking findings.
- `skills/do-work/actions/work.md` (modified) — point review handling to the shared rule.
- `skills/do-work/actions/work-reference.md` (modified) — point failure classification to the shared rule.
- `skills/do-work/actions/kb-lessons-handoff.md` (modified) — use the shared blocking bar.
- `skills/do-work/actions/worktree-isolation-reference.md` (modified) — use blocking review terminology.
- `skills/do-work/docs/work-guide.md` (modified) — align review and loop guidance.
- `skills/do-work/docs/review-work-guide.md` (modified) — align scoring, routing, and loop guidance.

## Tests
- `bash _dev/tests/contract-regressions.sh` — passed twice; heavy probes explicitly skipped by the script.
- `bash _dev/tests/shipped-package-reference-contract.sh` — passed twice.
- `git diff --check` and `git diff --check main...HEAD` — passed.
- `git grep -n -i -e 'Acceptance = Fail OR overall < 50%' -e 'every required reviewer explicitly approve' -e 'Material means an evidence-supported' -e 'failed review sends' -e 'blocking `Important` findings' -e 'fails review' -e 'supported material unresolved' -e 'score-based decisions' -e 'an open finding on it is not' -e 'any supported material defect still prevents approval' -- 'skills/**/*.md' ':!skills/**/CHANGELOG.md'` — no matches.
- `git grep -n -i -e 'review.*score' -e 'review.*fail' -e 'material.*approval' -e 'material disagreement' -e 'critical.*auto-queue' -- skills/do-work/actions skills/do-work/docs | head -n 100` — reviewed matching context.
- Focused tests passed on first try: no. Both required tests passed on their first run. A later attempted reread command failed because `path` is special in zsh and hid commands. I used bash and a different variable, then completed the checks and commit.

## Decisions
1. D-01 — DECIDE & STATE: Blocking findings alone decide an ordinary fix round; scores remain observations. This is the coordinator's decision, given in the request, to prevent scores from bypassing the filter.
2. D-02 — DECIDE & STATE: Put the bar in `actions/review-work.md`. Both ordinary and selected review paths load it, while the loop reference loads only for selected loops.
3. D-03 — DECIDE & STATE: Defer orchestrated review follow-up creation until the parent applies the bar. This keeps a reviewer's critical rating while enforcing report-only for findings below the bar.

## Discovered Tasks
None.

## Lessons read
- `_dev/primes/lessons-action-files.md`: restated-mechanism-unchecked, cross-action-exception-closure, status-as-phase-marker.

## Checks
- Planned the shared home, pointers, and verification before writing.
- Stayed inside the request's nine-file scope.
- Ran `git diff --stat main...HEAD` and reviewed the changed diff. A full-file reread was attempted, but tool output was truncated, so I cannot confirm every unchanged line was reread.
- Reviewed the changed prose and left no unfinished markers. Worktree status was empty and `git log --oneline main..HEAD` showed the tip commit.
