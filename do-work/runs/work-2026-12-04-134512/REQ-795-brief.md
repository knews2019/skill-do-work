# Builder brief for REQ-795 — feedback-triage remedy rule stated once

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases. This is a prose-only change to one shipped action file, Route A. Plain shell, git and a text editor are enough; no Claude-specific tool is needed.

- Operative name and branch — `worktree-agent-REQ-795-addendum-triage-remedy-rule-stated-once`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-795-addendum-triage-remedy-rule-stated-once`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including Triage and D-01–D-07, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-795-addendum-triage-remedy-rule-stated-once.md`. The verbatim source is `do-work/user-requests/UR-211/input.md`. The parent is the archived `do-work/archive/UR-201/REQ-774-triage-remedy-states-condition-and-safe-outcome.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/REQ-795-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/REQ-795-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute (`date -u +%Y-%m-%dT%H:%M:%SZ`).
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,communication-style}.md`.
2. `_dev/primes/prime-action-files.md`, Traps (`alternate-writer-contract-drift`).
3. The two `[family: condition-preserving-prose-extraction]` bullets in `_dev/primes/lessons-action-files.md` (REQ-509, REQ-653): find every copy of a rule before compressing it, and compare each shortened line with its original for a dropped condition. The whole satellite is over budget, so read only those bullets.
4. REQ-774's `## Decisions` and `## Lessons Learned` in the archived parent.
5. The whole of `skills/do-work-toolbox/actions/validate-feedback.md` (199 lines at main `7e583656`).

## The change — one commit

`tdd: false` and the change is prose, so there is no RED test commit. The RED evidence is the probe below failing on untouched main; record its output in the hand-back. Then make exactly these edits in `skills/do-work-toolbox/actions/validate-feedback.md` (line numbers at main `7e583656`). The user's rule is verbatim in the REQ: keep its wording.

| Where | At base | After |
| --- | --- | --- |
| Step 5 Accept bullet (line 91, D-01) | `... State the remedy in one line: the condition it applies to and the safe outcome when that condition holds, never the mechanism that gets there.` | `- **Accept** — valid finding worth implementing. State the remedy in one line: describe the condition it applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check and name it.` |
| Step 5 paragraph "**Accept also checks other modes and configurations.**" (line 95, D-02) | the paragraph and its fixed-membership example | deleted, together with the blank line after it |
| Step 6 Accept option (line 105, D-03) | `remedy <one line: condition, safe outcome, and each other mode or configuration that shares the condition>` | `remedy <one line, as Step 5 states it>`; the Value and Risk text after it stays unchanged |
| Output Format Remedy line (line 138, D-04) | `[one line: the condition it applies to and the safe outcome; each other mode or configuration that shares the condition]` | `- **Remedy (if Accept):** [one line: condition and safe outcome, plus any other mode or configuration found to share it]` |
| Verification Checklist (line 198, D-05) | `- [ ] Every Accept remedy is one line that states its condition and safe outcome ...` | deleted |

Leave Step 7's "plus the remedy" and the Rules section as they are: neither restates the rule. Expected result: 196 lines, about 3 fewer.

Before you commit, run `grep -rn "safe outcome\|never the mechanism\|other mode or configuration" --exclude-dir=do-work --exclude=CHANGELOG.md .` at the worktree root. Only the two new lines in `validate-feedback.md` may match. If anything else matches, report it under `## Scope changes` and do not edit it unless it restates the rule.

Do not touch the REQ-773 cleanup tests (`TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` in `internal/cleanup/cleanup_git_test.go`, `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` in `internal/cleanup/worktree_lifecycle_test.go`). The user asked to keep them.

## Verify in the worktree

1. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/REQ-795-probe.sh` with your worktree as CWD. It must print `REQ-795 probe PASS (13 required PASS checks)` in well under 30 seconds. Record the runtime and output. At base it fails with 11 FAIL lines (checked by pre-dispatch at `7e583656`, 0.07 s).
2. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh` and `git diff --check`. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
3. Confirm `git diff --stat main...HEAD` lists only `skills/do-work-toolbox/actions/validate-feedback.md` and `git status --short` is clean after the commit. Read the diff line by line against the table above.

Never run the repository gate `_dev/tests/maintainer-verify.sh`; the integrator runs it.

Write only `validate-feedback.md` and the two main-tree notes above. Commit by exact path (`git add skills/do-work-toolbox/actions/validate-feedback.md`, never `git add -A` or `git commit -a`). Begin the subject with `[REQ-795]` and end the message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` (keep it even if you are another model; the integrator may reword). Keep the branch local. Never edit `CHANGELOG.md`, `VERSION`, any other `do-work/` path, or anything under `/Users/t2/.claude/`. Record open choices as D-08 onward and continue unattended.

## Hand-back headings

- `## Commits` — hash and subject.
- `## Files` — exact path and what changed.
- `## Scope changes` — each change with its reason, or `none`.
- `## Red-green evidence` — the probe output at base (FAIL) and on your commit (PASS).
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff check.
- `## Decisions` — D-08 onward, as DECIDE & STATE or ESCALATE with Value and Risk, or `none`.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title (for example "Feedback triage states the remedy rule once") and a short "What changes for an installed copy" line: `validate-feedback` asks for the condition and the safe outcome in one place, checks other modes only when there is reason to, and no longer forbids naming the mechanism.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| None with REQ-794 (the sibling in this run). REQ-794 changes `internal/cleanup/` and other Go code, never `validate-feedback.md`. | Confirm the branch diff names only `validate-feedback.md`. The probe checks only that the two REQ-773 test functions exist, so a REQ-794 merge that edits other parts of `internal/cleanup/` does not break it. |

## Notes for the integrator

- Route A: no pre-flight and no focused Go baseline. Run the GREEN probe through `-- --probe-file do-work/runs/work-2026-12-04-134512/REQ-795-probe.sh`.
- The probe is grep-only (13 checks, under 1 s). It failed on untouched main `7e583656` with 11 FAIL lines, as expected, and passed 13/13 on a scratch copy with the table's edits applied (196 lines). It passed the quiet-grep scanner and shellcheck directly; the repository audit cannot see it until it is tracked.
- The probe hard-codes the base line count (199 at `7e583656`); if another release changes `validate-feedback.md` first, update that number.
- The integrator picks the patch version and writes the changelog, its installed mirror and version metadata.
- Pre-dispatch's first planning timing event (13:53:08Z to 13:54:53Z) landed in `.git/do-work-timing/standalone/REQ-795.jsonl` because it was recorded without `--run`; later events use `--run work-2026-12-04-134512`.

Return the branch tip, the RED and GREEN probe results, verification, and any decision the integrator needs to resolve.
