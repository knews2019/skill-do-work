---
id: REQ-862
title: '[impact-critical] Review fix: commit helper finds its commit by reflog action and updates exact index entries only'
status: completed-with-issues
domain: backend
created_at: 2026-12-08T13:41:44Z
user_request: UR-235
addendum_to: REQ-861
review_generated: true
impact: impact-critical
effort_estimate: effort-substantive
tdd: true
claimed_at: 2026-12-08T13:42:33Z
route: A
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-08T13:42:34Z
  basis:
    - Route A
    - 2-file write set
    - 6 acceptance criteria
dispatch_at: 2026-12-08T13:42:34Z
builder_handback_at: 2026-12-08T13:52:28Z
integration_at: 2026-12-08T13:52:28Z
review_at: 2026-12-08T14:07:00Z
remediation_at: 2026-12-08T14:15:42Z
re_review_at: 2026-12-08T14:32:11Z
commit: ac94d02cbc6560d2129d4d7fefbb60cca0620c21
heavy_verified_at: 2026-12-08T14:32:11Z
heavy_verified_revision: ac94d02cbc6560d2129d4d7fefbb60cca0620c21
completed_at: 2026-12-08T14:32:31Z
release_at: 2026-12-08T14:32:31Z
---

# Review Fix: Commit Helper Finds Its Commit by Reflog Action and Updates Exact Index Entries Only

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## What
The shared commit function `commitStagedPaths` in `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` does two things after `git commit --only`: it finds the transaction's own commit id, and it brings the owned index entries in line with that commit. Three review rounds (REQ-852, REQ-861 and their fix rounds) each patched a case and opened another, because both steps guess: the id is guessed from history shape, message and paths, and the index step restores by pathspec and tries to predict what that restore will evict. This request replaces both guesses with a mechanism that cannot be wrong in these ways, and deletes the guessing code.

Still-open defects on main that this request must close (from `do-work/runs/work-2026-12-08-115857/REQ-861-recheck-sol.md`):
1. (critical) `git restore --staged -- <owned path>` removes foreign index entries below the owned path that the cached diff does not list (an intent-to-add file from `git add -N`, a staged submodule with `diff.ignoreSubmodules=all`), and the result is success.
2. (user-visible, common) The own commit is matched by its exact message. Git's default message cleanup, a `commit-msg` hook that adds a sign-off, or a `prepare-commit-msg` hook that adds a prefix makes a valid commit unidentifiable: the result is `committed_state_risk` with no id, and finalization goes into manual hold.
3. (critical) A second session that commits the same path with the same message can be named as the revert target.

## Context
Found during review of REQ-861, in Sol's check of that request's single fix round. REQ-861 was archived as `completed-with-issues`; this request carries its critical findings. Coordinator's design note (the builder may choose another mechanism only if it passes every case in the Red-Green Proof and is not larger):

- **Commit id:** run the `git commit` invocation with a unique `GIT_REFLOG_ACTION` value in its environment (for example `do-work-commit-<random>`). Git writes that action into the HEAD reflog entry of the commit it creates. Afterwards read the HEAD reflog (`git log -g` with an explicit UTF-8 output encoding, hash and reflog subject only) and take the OLDEST entry whose subject starts with that action: git creates the transaction's commit before any post-commit hook runs, and a hook's own commits inherit the variable but come later. No entry found (reflog disabled, entry gone): the existing unknown-id outcome with no revert command. The message-and-paths matching and the history-shape rule are deleted.
- **Index step:** never restore by pathspec. For each owned path, read the committed entry with `git ls-tree <own commit> -- <path>` and write exactly that entry with `git update-index --add --cacheinfo <mode>,<object>,<path>` (WITHOUT `--replace`), or remove exactly that entry with `git update-index --force-remove -- <path>` when the commit does not contain the path. Without `--replace`, git itself refuses to add an entry that conflicts with an existing entry at an ancestor or descendant path, so a foreign entry cannot be evicted. A refusal leaves the index as it is and gives the existing committed-state-risk outcome naming the path. The conflict-listing code is deleted.

## Requirements
- After the change, no code path in the two commit helpers can remove or change an index entry for a path the transaction does not own. This holds for ancestor files, descendants of an owned path (including a deleted owned path), intent-to-add entries and submodule entries.
- The transaction's own commit is identified without reading the commit message, the printed summary, or the shape of history. Ordinary message hooks and git's message cleanup do not disturb it. Another session's commit, before or after the own commit, with any message and any paths, is never returned as the own commit.
- When the own commit truly cannot be identified, the existing behaviour stays: say so, give no revert command.
- Ordinary commits stay plain success: formatter pre-commit hook, deletions, renames, multi-line and non-ASCII messages, root commit, detached HEAD, another session's unrelated staged files (which stay staged).
- Net code in `exact_commit.go` should shrink or stay about equal: the guessing code is removed, not kept beside the new mechanism.
- All existing tests in `internal/gittransaction`, `internal/cleanup`, `internal/toolboxcommands` and `internal/finalization` keep passing; where a test pinned the old guessing rule, change it and say so.

## Red-Green Proof
**RED prompt/case:** new tests in `internal/gittransaction`, each for both helpers: (a) owned path `reports/candidate` is edited, a post-commit hook stages a descendant entry that the cached diff omits (`git add -N reports/candidate/child`); (b) a `commit-msg` hook appends a sign-off line; (c) a `prepare-commit-msg` hook adds a prefix; (d) a message with inner blank-line runs and trailing spaces that git's cleanup rewrites; (e) another session commits the same path with the same message (`--no-verify`) between the helper's head read and its commit, combined with a sign-off hook.
**Why RED now:** (a) the foreign entry is gone and the result is success; (b) (c) (d) the result is `committed_state_risk` with an empty id although the commit is valid; (e) the foreign commit is named for revert.
**GREEN when:** (a) the foreign entry is still in the index and the result is not plain success and names the path; (b) (c) (d) plain success with the correct id; (e) the transaction's own id is returned. The earlier regression tests stay green: `TestFormatterHookKeepsOwnedIndexInSync`, `TestOwnedIndexResyncKeepsForeignStagedAncestorFile`, `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath`, `TestCommitIdSurvivesUTF16LogOutputEncoding`, `TestRetireRevertAfterForeignCommit`, `TestRetireOmitsRevertForUnknownCommit`.
**Validation:** Review finding; apply `actions/work-reference.md` → **Finding-Closure Ratchet (Step 6.5)**.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified)

**What was done:** The shared commit function runs `git commit` with a unique reflog action and takes the oldest HEAD reflog entry with that action as its own commit, named only while it is still in HEAD's history. Owned index entries are written one by one with `update-index --add --cacheinfo` (no replace flag) or `--force-remove`. The message-and-paths matching, the history-shape rule, the conflict listing and the pathspec restore are deleted (63 lines added, 83 removed in the main file). A small helper in the transaction file passes the environment to the commit call only. Merge range `a972afbe..06a44efc`.

**Fix round 1 (2026-12-08, after the blind review):** fix commit `3fb3ab00`, re-merged; the merge range keeps the first pre `a972afbe`. A tagged reflog entry now counts as the own commit only when it is not the recorded pre-commit head and not reachable from it, so a formatter hook's reset or stash entry is skipped. Removals and additions go into one `update-index` call, so a refusal applies nothing.

## Qualification

- **Mechanical gate:** `advance --diff-range a972afbe..06a44efc` returned the qualify gate satisfied.
- **Judgment:** I read the hand-back, its mechanism checks and its decisions. The guessing code is gone, not kept beside the new mechanism (63 lines added, 83 removed in the main file). The one file outside the named pair, `git_transaction.go`, gained an 8-line helper so the reflog action reaches only the commit call (builder D-01), which I accept. The builder checked both mechanisms by hand before coding, in every case the request lists.
- **Requirement trace:** no foreign index entry can be changed: done through exact `update-index` entries without the replace flag, with tests for ancestor, descendant, intent-to-add cases. Own commit identified without message, summary or history shape: done through the reflog action, with tests for sign-off hook, prefix hook, message cleanup and a same-message foreign commit. Unknown id keeps the old outcome: done (also when a hook rewrote the commit out of history, builder D-03). Ordinary commits stay plain success: done. One expectation changed on purpose: a foreign entry below a deleted owned path is now plain success, because nothing is written there (builder D-02).

## Testing

- **Focused tests:** the probe `do-work/runs/work-2026-12-08-115857/REQ-862-probe.sh` (CLI build, the whole gittransaction package, the two retire revert tests) timed out when `advance` ran it at the test gate (raw status 124, finding `BLOCKED-PROBE-TIMED-OUT`). Run directly by the coordinator right after, the same probe exited 0 in 42 seconds: the gittransaction package alone now takes about 38 seconds (it took about 14 seconds before this request's hook tests), which is longer than the probe runner allows. The full gate below ran the same package inside its budget. Slow package noted as a report-only finding.
- **Repository gate:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 123 seconds at `1ba9059c`, a tip that contains the merge `06a44efc`. It ran in the detached drain-head checkout and `record-green-gate` saved it. Gate passed on first try: yes.
- **Builder's focused tests:** not green on the first try (one new test hook was wrong; the builder fixed the test, not the code).
- **After fix round 1:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 123 seconds at `ac94d02c`, the re-merge of the fix (detached drain-head checkout, saved with `record-green-gate`). The builder's focused commands in the fix round passed on the first try after the fix. The gittransaction package now takes about 25 seconds (about 30 new cases that each build a repository) — impact-negligible → report only.

## Review

**Overall: 76%** | 2026-12-08T14:32:11Z  
**Requirements:** 68%  
**Code Quality:** 76%  
**Test Adequacy:** 83%  
**Scope:** 100%  
**Risk:** High  
**Acceptance:** Fail

- F1 · impact-critical · Wrong revert SHA and wrong finalization journal identity.
- F2 · impact-critical · A refused repair drops staged bytes.
- F3 · impact-user-visible · Stale HEAD after a concurrent reset → report only
- F4 · impact-user-visible · Wrong SHA after forced reflog expiry → report only
- F5 · impact-user-visible · Intent-to-add mistaken for a matching entry → report only
- F6 · impact-user-visible · Pre-existing exact-helper root rollback residue → report only
- F7 · impact-negligible · Same-message test misses the public entry points → report only

**Acceptance:** Resolve F1 and F2 before accepting REQ-862.  
**Restatement sweep:** No live description of the old mechanism found in `skills/`, `docs/`, or `_dev/`.  
**Suggested testing:** Pin the reset and stash hooks through both public helpers and finalization. Assert index preservation on a mixed removal and refused addition.  
**Follow-ups created:** None (caller-owned evidence-only review)

**Fix round and fix check:** fix commit `3fb3ab00` addressed F1 and F2. Sol's check of only that fix (`do-work/runs/work-2026-12-08-115857/REQ-862-recheck-sol.md`): C2 fixed; C1 fixed for the reset and stash hooks; findings left:
- When another session's commit lands in the instant between the helper's head read and its own `git commit`, AND a pre-commit hook then resets or stashes, the hook's tagged reflog entry points at that other commit and it is named for revert. Sol rated this must-fix, impact-critical. It also existed before the fix. Coordinator classification: it needs a commit inside a window of milliseconds together with a resetting hook, which the review brief's severity rule puts at minor — impact-user-visible → report only
- One `update-index` call with about 7,200 long owned paths exceeds the operating system's argument limit; the index stays unchanged and the result is a risk message — impact-user-visible → report only

**Follow-ups created:** None (9 findings report only after the fix round; the two critical findings of the first review are fixed).

**Later fix (2026-12-10):** the first report-only finding above (a foreign commit plus a resetting pre-commit hook names the foreign commit for revert) was fixed in 0.344.1, commit `83634eeb`.

## Heavy Verification Plan

- **Base revision:** `a972afbe0524a0368efdbb4ea4fe2954375617b2`
- **Target revision:** `ac94d02cbc6560d2129d4d7fefbb60cca0620c21`
- **Lanes:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-862-probe.sh
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-862-probe.sh
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-862-probe.sh
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-862-probe.sh
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-862-probe.sh
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: coverage is uncertain for: do-work/runs/work-2026-12-08-115857/REQ-862-probe.sh

## Heavy Verification Result

- **Target revision:** `ac94d02cbc6560d2129d4d7fefbb60cca0620c21`
- **Execution revision:** `ac94d02cbc6560d2129d4d7fefbb60cca0620c21` (detached drain-head checkout, 2026-12-08)
- `queue-kanban-javascript`: exit 0, 6 s, executed, not skipped
- `queue-kanban-browser`: exit 0, 45 s, executed, not skipped
- `do-work-cli-integrations`: exit 0, 86 s, executed, not skipped
- `staged-skills`: exit 0, 34 s, executed, not skipped
- `updater`: exit 0, 71 s, executed, not skipped
- `installer`: exit 0, 35 s, executed, not skipped

## Remediation

- **Attempt 1 (merge `06a44efc`):** replaced both guessing steps. The blind review reproduced two defects (a resetting pre-commit hook made the helper name the parent commit; a refused addition left a completed removal behind).
- **Attempt 2 (the one fix round, commit `3fb3ab00`, merge `ac94d02c`):** both fixed and confirmed by Sol.
- **Coordinator decision (DECIDE & STATE, 2026-12-08):** Sol's fix check still returned NEW-MUST-FIX for one case: another session's commit landing within milliseconds before the own commit, combined with a pre-commit hook that resets or stashes. I record the reviewer's rating and overrule its routing: the case needs exact-instant timing plus a specific hook, it existed before the fix, and no data is lost (a wrong commit is named in a risk message). It stays in the Review section as report only, and this request is archived as `completed-with-issues` so the open finding stays visible. This ends a chain of four review rounds on one function (REQ-852, REQ-861, REQ-862). If the maintainer wants the last case closed: accept a tagged reflog entry only when it is a commit step (its new commit's first parent is the entry's old position), which needs the old position from the reflog file. Capture it with `do-work capture`, quoting the finding line.

## Timing

Observed 2026-12-08T13:42:35Z to 2026-12-08T13:42:35Z: 0s total, 0s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 0s, outcome success.
