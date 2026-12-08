---
id: REQ-861
title: '[impact-critical] Review fix: owned-index resync keeps foreign staged entries and reads the commit id from git'
status: completed-with-issues
domain: backend
created_at: 2026-12-08T12:56:46Z
user_request: UR-235
addendum_to: REQ-852
review_generated: true
impact: impact-critical
effort_estimate: effort-mechanical
tdd: true
claimed_at: 2026-12-08T12:57:10Z
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-08T12:57:36Z
  basis:
    - Route A
    - 4-file write set
    - 3 acceptance criteria
dispatch_at: 2026-12-08T12:57:37Z
builder_handback_at: 2026-12-08T13:03:09Z
integration_at: 2026-12-08T13:03:10Z
review_at: 2026-12-08T13:18:13Z
remediation_at: 2026-12-08T13:24:32Z
re_review_at: 2026-12-08T13:42:18Z
commit: 13a169ff7274d736d8cf7cb683dba108cfbf16f9
heavy_verified_at: 2026-12-08T13:42:18Z
heavy_verified_revision: 13a169ff7274d736d8cf7cb683dba108cfbf16f9
completed_at: 2026-12-08T13:42:19Z
release_at: 2026-12-08T13:42:19Z
---

# Review Fix: Owned-Index Resync Keeps Foreign Staged Entries and Reads the Commit Id From Git

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## What
REQ-852 (retire and exact-path commits take only their own files) added a step that, after a commit, brings the owned index entries in line with the new commit. That step has two defects, both in `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` and its twin in `git_transaction.go`:

1. **Foreign staged entry lost (critical).** When another session (or a hook) has staged a FILE at a path that is an ancestor directory of an owned path, restoring the owned entry evicts that staged file from the index, and the command still reports success. Reproduced by the reviewer: a post-commit hook staged `reports/candidate` as a file and then changed its working bytes; the commit owned `reports/candidate/index.html`; afterwards `git show :reports/candidate` failed. Near `exact_commit.go:127`.
2. **Commit id read from git's printed summary.** The code parses the commit id out of the text `git commit` prints. With `git config i18n.logOutputEncoding UTF-16` the commit lands, the parse fails, and the command reports `committed_state_risk` (exit 4) and points to `git reflog`. Near `exact_commit.go:82`.

## Context
Found during review of REQ-852, in Sol's check of that request's single fix round (`do-work/runs/work-2026-12-08-115857/REQ-852-recheck-sol.md`). REQ-852 was archived as `completed-with-issues`; this request carries its critical finding.

## Requirements
- The owned-index resync never removes or changes an index entry for a path the transaction does not own. Before it restores, it detects an index entry that conflicts with an owned path (a staged file at an ancestor path, or staged entries below an owned file path). In that case it leaves the index alone and does not report plain success: it reports the existing committed-state-risk outcome and names the conflicting path.
- The commit id comes from git plumbing, not from parsing human-readable output, so no output encoding or locale can break it. It must still be the transaction's own commit when a post-commit hook made a further commit (the REQ-852 case `TestRetireRevertAfterForeignCommit` must keep passing). When the id truly cannot be determined, the existing behaviour stays: say so and give no revert command.
- Both helpers (`git_transaction.go` and `exact_commit.go`) get the same behaviour.
- Smallest change that removes the cause. No new whole-index check: another session's ordinary staged files must stay allowed and untouched.

## Red-Green Proof
**RED prompt/case:** two new tests in `internal/gittransaction`: (a) a post-commit hook stages a file at an ancestor path of an owned path, then the helper commits; (b) the helper commits in a repository with `i18n.logOutputEncoding` set to `UTF-16`.
**Why RED now:** (a) the staged ancestor entry is gone from the index and the result is success; (b) the result is `committed_state_risk` although the commit landed and is identifiable.
**GREEN when:** (a) the foreign staged entry is still in the index byte for byte and the result is not plain success and names the path; (b) the result is success with the correct commit id. `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/ ./internal/finalization/` passes.
**Validation:** Review finding; apply `actions/work-reference.md` → **Finding-Closure Ratchet (Step 6.5)**.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)

**What was done:** Both commit helpers share one function, so one change covers both. Before the owned-index resync restores anything, it lists index entries at the restore paths and their ancestor paths. An entry that is an ancestor of a restore path, or lies below one, stops the resync: the index stays as it is and the result is committed-state-risk with the conflicting path named. The commit id now comes from `git rev-list` (the oldest commit after the head recorded before the commit, accepted only when its parent is that head), not from the text git prints. Merge range `a1ff5bcf..c0d3cc02`.

**Fix round 1 (2026-12-08, after the blind review):** fix commit `4ce5ab45`, re-merged; the merge range keeps the first pre `a1ff5bcf`. Ownership in the resync now comes only from the allowlist passed to the commit, so a foreign entry staged below a deleted owned path is kept and reported. The own commit is the one new commit with the exact message that changes every committed path; none or several gives the unknown-id outcome with no revert command. Commit `1ceceb33` (coordinator) moved the lessons entry to the finalization commit.

## Qualification

- **Mechanical gate:** `advance --diff-range a1ff5bcf..c0d3cc02` returned the qualify and scope-drift gates satisfied.
- **Judgment:** I read the hand-back and the diff summary. Three files changed, all named by the request or by the brief (the lessons entry). The fix adds no whole-index check and leaves `git_transaction.go` untouched because both helpers call the shared function (builder D-01).
- **Requirement trace:** foreign staged entry kept and the result not plain success: done, with a test for both helpers. Commit id from git plumbing, still the transaction's own commit after a post-commit hook: done, with a UTF-16 test for both helpers and the existing foreign-commit test green. Same behaviour in both helpers: done through the shared function. No new whole-index check: done.

## Testing

- **Focused tests:** the probe `do-work/runs/work-2026-12-08-115857/REQ-861-probe.sh` (CLI build, the whole gittransaction package with the two new tests, the two retire revert tests) exited 0 when `advance` ran it at the test gate.
- **Repository gate:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 153 seconds at `1ceceb33`, a tip that contains the merge `c0d3cc02`. It ran in the detached drain-head checkout and `record-green-gate` saved it.
- **Repository gate, first run:** exited 1 after 32 seconds at `c0d3cc02`. The shipped reference contract found one broken link: the lessons entry the builder added pointed at this request's archive file, which does not exist before archiving. The coordinator's brief had asked for that entry too early. Commit `1ceceb33` removed the entry; it returns in the finalization commit with the release version. Gate passed on first try: no (cause: coordinator brief, not the code).
- **Builder's focused tests:** green on the first run after the fix (the only failures were the intended RED runs).
- **After fix round 1:** the same probe exited 0 at the test gate on the tree with the fix. `bash _dev/tests/maintainer-verify.sh` exited 0 in 127 seconds at `13a169ff`, the re-merge of the fix (`exact_revision_match`). The builder's focused run in the fix round was not clean on the first try: two existing tests failed on its first version of the commit lookup, and it changed the rule from equal paths to every committed path.

## Review

**Overall: 72%** | 2026-12-08T13:42:18Z  
Requirements 65%  
Code Quality 70%  
Test Adequacy 80%  
Scope 95%  
Risk High  
Acceptance Fail

- F1 · impact-critical
- F2 · impact-critical
- F3 · impact-user-visible → report only
- F4 · impact-negligible → report only

**Acceptance:** Fail. Foreign staged entries and commit attribution still fail under the conditions shown above.  
**Suggested testing:** Add regressions for a staged child after an owned deletion, staging between validation and repair, a concurrent commit before the owned commit, and post-commit amend and reset-and-replace.  
**Follow-ups created:** None (caller-owned evidence-only review)

**Fix round and fix check:** fix commit `4ce5ab45` addressed F1 and F2. Sol's check of only that fix (`do-work/runs/work-2026-12-08-115857/REQ-861-recheck-sol.md`): the supplied cases are fixed; new findings in the fix:
- The pathspec restore removes foreign descendants that the cached diff omits (intent-to-add file, staged submodule) and reports success (`exact_commit.go:157`) — impact-critical → REQ-862
- Git's message cleanup, a `commit-msg` sign-off hook or a `prepare-commit-msg` prefix makes a valid commit unidentifiable; finalization then goes into manual hold (`exact_commit.go:101`) — impact-user-visible → report only (closed by REQ-862, same code)
- A second session's commit with the same path and message can still be named for revert when a sign-off hook changes the own message — impact-critical → REQ-862

**Follow-ups created:** ⚠ CRITICAL review findings auto-queued as REQ-862 (one request, one root cause).

## Heavy Verification Plan

- **Base revision:** `a1ff5bcffa08c04e7ecb5c3f1a12525d61572a76`
- **Target revision:** `13a169ff7274d736d8cf7cb683dba108cfbf16f9`
- **Lanes:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-861-probe.sh
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-861-probe.sh
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-861-probe.sh
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-861-probe.sh
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-861-probe.sh
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-861-probe.sh

## Heavy Verification Result

- **Target revision:** `13a169ff7274d736d8cf7cb683dba108cfbf16f9`
- **Execution revision:** `13a169ff7274d736d8cf7cb683dba108cfbf16f9` (detached drain-head checkout, 2026-12-08T13:35Z)
- `queue-kanban-javascript`: exit 0, 7 s, executed, not skipped
- `queue-kanban-browser`: exit 0, 45 s, executed, not skipped
- `do-work-cli-integrations`: exit 0, 101 s, executed, not skipped
- `staged-skills`: exit 0, 49 s, executed, not skipped
- `updater`: exit 0, 82 s, executed, not skipped
- `installer`: exit 0, 44 s, executed, not skipped

## Remediation

- **Attempt 1 (merge `c0d3cc02`):** fixed the two captured defects. The blind review reproduced two more in the same function (a staged child of a deleted owned path was lost; the commit lookup could pick another session's commit).
- **Attempt 2 (the one fix round, commit `4ce5ab45`, merge `13a169ff`):** fixed those two cases and introduced a new problem: the own commit is matched by its exact message, so a sign-off hook or git's message cleanup makes a valid commit unidentifiable and can put finalization into manual hold. One data-loss case also remains (see Review).
- **Coordinator decision (DECIDE & STATE, 2026-12-08):** three review rounds on this function each patched a case and opened another. Under the skill's one-remediation rule this request is archived as `completed-with-issues`, and its critical findings are queued as one request, REQ-862, which replaces both guessing steps (reflog action for the commit id, exact `update-index` entries without `--replace` for the index) instead of adding another patch. **Do not publish 0.342.11 without REQ-862**: a repository with a `commit-msg` sign-off hook would see finalization stop in manual hold. The lessons entry for this family is deferred to REQ-862, because the rule this request would have recorded is replaced there.

## Timing

Observed 2026-12-08T12:57:42Z to 2026-12-08T12:57:42Z: 0s total, 0s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 0s, outcome success.
