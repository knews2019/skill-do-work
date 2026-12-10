Branch: worktree-agent-REQ-863-severity-filter-for-sol-reviewer
Tip commit: da5b3eff33a0cffb1e86aeb77f05f519f44ee207

## Files
- `skills/do-work/actions/review-work.md` (modified) — return the Review block to the parent in orchestrated mode; standalone review still appends it.

## Tests
- `bash _dev/tests/contract-regressions.sh` — passed; heavy probes explicitly skipped by the script.
- `bash _dev/tests/shipped-package-reference-contract.sh` — passed.
- `git diff --check` and `git diff --check main...HEAD` — passed.
- `rg -n -i -C 2 'append|REQ file|orchestrated|standalone|write' skills/do-work/actions/review-work.md` — reviewed related instructions and found no other conflicting write instruction.
- Focused tests passed on first try: yes.

## Decisions
1. D-01 — DECIDE & STATE: Blocking findings alone decide an ordinary fix round; scores remain observations. This is the coordinator's decision, given in the request, to prevent scores from bypassing the filter.
2. D-02 — DECIDE & STATE: Put the bar in `actions/review-work.md`. Both ordinary and selected review paths load it, while the loop reference loads only for selected loops.
3. D-03 — DECIDE & STATE: Defer orchestrated review follow-up creation until the parent applies the bar. This keeps a reviewer's critical rating while enforcing report-only for findings below the bar.
4. D-04 — DECIDE & STATE: The parent appends the Review block after applying the bar in all orchestrated reviews. This avoids duplicate, conflicting Review sections.

## Discovered Tasks
None.

## Lessons read
- `_dev/primes/lessons-action-files.md`: restated-mechanism-unchecked, cross-action-exception-closure, status-as-phase-marker, read in the original build.

## Checks
- Planned the one-sentence correction and checked related instructions before writing.
- Stayed inside the fix scope.
- Ran `git diff --stat main...HEAD` and reviewed the changed instruction and the related append, REQ file, and mode references. No unfinished markers were added.
- Worktree status was empty and `git log --oneline main..HEAD` showed the fix commit.
