---
id: REQ-852
title: 'Retire and exact-path commits take only their own files'
status: claimed
created_at: 2026-12-08T09:46:13Z
user_request: UR-235
domain: backend
prime_files: []
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-853, REQ-854]
batch: retire-busy-checkout
write_set: [skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go, skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go, skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go]
claimed_at: 2026-12-08T11:58:38Z
route: A
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-08T11:59:28Z
  basis:
    - Route A
    - 6-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
dispatch_at: 2026-12-08T12:01:26Z
builder_handback_at: 2026-12-08T12:13:33Z
integration_at: 2026-12-08T12:13:33Z
review_at: 2026-12-08T12:21:33Z
remediation_at: 2026-12-08T12:36:01Z
re_review_at: 2026-12-08T12:53:58Z
---
# Retire and Exact-Path Commits Take Only Their Own Files
## What
`ExecuteTransaction` and `ExecuteExactCommit` stage their own paths and then run `git commit -m` with no pathspec, so the commit takes the whole index. In a checkout shared by several sessions, a file another session stages in between lands in the retire commit. Commit only the transaction's paths, drop the index-empty checks that exist only to protect the bare commit, and fix the retire stop reason that says "nothing was changed" after a commit landed.
## Detailed Requirements
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go:688` and `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:68`: commit with `git commit --only -m <message> -- <exact paths>`. Verified during triage on git 2.50: `--only` commits a staged deletion plus a new file, and a file another writer staged stays staged and out of the commit.
- Remove the post-commit `indexIsEmpty` check in both functions (`git_transaction.go:711`, `exact_commit.go:85`): with `--only`, another session's staged file legitimately remains, and the existing committed-paths equality check (`git_transaction.go:719`, `exact_commit.go:94`) already proves the commit holds exactly the planned paths.
- Remove the pre-commit `indexIsEmpty` refusals (`git_transaction.go:614-620`, `exact_commit.go:36-42`) when they exist only to keep the bare commit clean. Other empty-index requirements exist (`git_transaction.go:187` and `:538`, `internal/finalization/finalization_apply.go:485`, `internal/finalization/finalization_prepare.go:134`, and the `FailureDirtyIndex` consumer at `internal/toolboxcommands/architecture.go:198`); the builder checks each and keeps any that guards something other than the bare commit.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go:99`: when `transaction.CommitSHA` is set, the stop reason says a commit landed and names `git revert <sha>`, instead of "retire changed nothing it could not roll back".
## Red-Green Proof
**RED prompt/case:** In a temp repo, run `ExecuteTransaction` with `Commit: true` whose mutation callback also runs `git add other.txt` on an unrelated file; separately, stage `other.txt` before `ExecuteExactCommit`.
**Why RED now:** The transaction commit contains `other.txt` and the outcome is `committed_state_risk`; the exact-path commit refuses with `dirty_index`.
**GREEN when:** Both commits contain exactly their own paths, `other.txt` is still staged afterwards, and both outcomes are success.
**Validation:** Inferred during capture (from the suggestion's staging probe and the triage's `--only` probe).
## Constraints
- Unchanged: retire eligibility, the lookup-line format, `show`, the plan-then-ask flow, link rewriting, rollback on failure, and the refusal when a rewritten document is dirty.
- No plan split for the retire recheck (UR-235 (retire commits only its own files and plans in seconds) resolved C2 as no work).
- Merge commits (`internal/cleanup/worktree_lifecycle.go:351`) cannot take a pathspec and are out of scope.
## Dependencies
None. Related to REQ-853 (retire reference scan reads each text file once) and REQ-854 (delete the uncalled highest-retired-number helpers), with no ordering.
## Builder Guidance
The fix removes checks and adds one flag. Tests that pin a `dirty_index` refusal for the removed checks (for example in `internal/gittransaction/git_transaction_test.go`, `internal/cleanup/cleanup_apply_test.go`, `internal/doctor/doctor_repair_test.go`) change to the new behavior; do not keep a removed check alive to satisfy an old test.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000; matched families `guard-on-one-entry-path`, `commit-preflight-before-side-effect` and `staged-addition-looks-deleted`; the satellite is `slugged: partial`, so only the bare form is legal and it exceeds the 2,000 budget.
## Full Context
See `do-work/user-requests/UR-235/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Finding C1, source: do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md — "replace the bare `git commit -m` with `git commit --only -m <message> -- <commitPaths>`. The empty-index refusal at `:616` is then not needed for safety. Correct the stop reason at `tools/do-work-cli/internal/cleanup/retire_apply.go:99`, which says nothing was changed when a commit landed." Severity: none given.*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_repair.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_repair_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture_test.go` (modified)

**What was done:** The transaction commit and the exact-path commit now run git commit with the only flag and their own path list, so a file another session staged stays staged and out of the commit. Both helpers check for staged changes on their own paths only, and the whole-index checks after the commit are gone; the committed-paths comparison stays. Cleanup groups, timestamp repair and the architecture report no longer ask for an empty index. The retire stop reason names the landed commit and its git revert command. Tests that pinned the old refusal in five packages now pin the new behavior. Builder commit 36ffc0c0, merged in 947af706 (range b6190773..947af706). Built by gpt-6.2-astra.

**Fix round 1 (2026-12-08, after the blind reviews):** fix commit `5cb4de27`, re-merged as `aeea6e84`. The merge range is now `b6190773..aeea6e84` (first pre kept). After a commit both helpers now check the owned index entries against the new commit and bring them in line, so a formatter hook no longer leaves a reverse change staged. The retire stop reason names the commit id that the committing git process reported; when the id is unknown it points to `git reflog` and gives no revert command. Architecture publish refuses before it creates directories when a merge is unfinished. Rule text updated in `docs/product-requirements/core-cli.md`, `cleanup.md`, the CLI prime and the CLI lessons file.

**Scope decision (DECIDE & STATE, coordinator):** the fix also touches `internal/finalization/finalization_apply.go` and `review_regressions_test.go` (an old whole-index assertion, now scoped to journal-owned paths, and the unknown-commit case) and `docs/product-requirements/core-cli.md` (the rule baseline must change with the rule). These follow from the review findings and are accepted into scope.

## Qualification

- **Mechanical gate:** `advance --diff-range b6190773..947af706` returned `qualify` satisfied with no findings.
- **Judgment:** I read every non-test hunk. Both commit helpers pass the only flag with their own paths, and their staged-change check now reads only those paths. The two whole-index checks after the commit are removed and the committed-paths comparison stays. The change is wider than the captured write set (15 files against 4): the request itself told the builder to check every other empty-index requirement and to change the tests that pinned a removed refusal, and the hand-back records each keep or remove as decisions D-02 to D-06. Finalization keeps its own index checks (D-05).
- **Requirement trace:** commit with the only flag in both helpers: done. Post-commit index checks removed in both: done. Pre-commit refusals narrowed to the helper's own paths instead of deleted, because rollback unstages those paths (D-02). Retire stop reason names the landed commit and git revert: done. The captured helper name ExecuteExactCommit is CommitExactPaths in the code (D-01).
- **Fix round 1 re-qualification:** `git diff --stat 947af706..aeea6e84` shows, for this request, only files under gittransaction, cleanup, toolboxcommands, finalization (two files, see the scope decision) and the four rule-text files. The other finalization and publication changes in that range belong to REQ-859's fix merge.

## Testing

- **Focused tests:** the probe `do-work/runs/work-2026-12-08-115857/REQ-852-probe.sh` (CLI build, the whole gittransaction package, the rewritten refusal tests in cleanup, doctor, publication and toolboxcommands) exited 0 when `advance` ran it at the test gate, on the tree that holds the fix round.
- **Repository gate:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 173 seconds at `aeea6e84`, the re-merge of the fix round. It ran in the detached drain-head checkout and `record-green-gate` saved it; `advance` matched it as `exact_revision_match`. This was the first gate run for this request, so gate passed on first try: yes.
- **Builder's focused tests:** not green on the first try in the first build and in the fix round (one compile error in a new test, then green).

## Held (2026-12-08T12:53:58Z)

**Held by the coordinator.** Held means: the request stays claimed in the working folder, its code is merged on main, and it is not finalized or released until the question below has an answer. Reason: the run rule says a new must-fix after the single fix round holds the request. The first reviews (`do-work/runs/work-2026-12-08-115857/REQ-852-review-sonnet.md` APPROVE, `do-work/runs/work-2026-12-08-115857/REQ-852-review-sol.md` REQUEST-CHANGES) led to fix commit `5cb4de27`. Sol's check of that fix (`do-work/runs/work-2026-12-08-115857/REQ-852-recheck-sol.md`) confirmed the three original defects fixed and found two new ones in the fix itself:

1. (impact-critical) The new owned-index resync can evict another session's staged entry when that entry is a file at an ancestor path of an owned path (a post-commit hook staged `reports/candidate` as a file while the commit owned `reports/candidate/index.html`). The command still reports success. `exact_commit.go:127`.
2. (impact-user-visible) With `git config i18n.logOutputEncoding UTF-16` the commit lands but the code cannot read the commit id from git's summary and reports `committed_state_risk` (exit 4). `exact_commit.go:82`.

Both need unusual setups (a hook that stages a file over a directory path; a UTF-16 log encoding). Gate and all six heavy lanes are green at `aeea6e84`, which contains this code.

## Open Questions

- [ ] **Q-01** — REQ-852 (retire and exact-path commits take only their own files) has two new must-fix findings after its single fix round, both in the fix itself. How should it close?
  Recommended: one more fix round with the same builder, then a Sol check of only that fix. Value: finding 1 can drop another session's staged work without a warning, which is exactly what this request exists to prevent; the fix is small (read the commit id with `git rev-parse` of the commit git created instead of parsing its summary, and refuse or skip the resync when an owned path collides with a staged ancestor). Risk: about 20 more minutes and a third review round.
  Also: archive as `completed-with-issues` and capture the two findings as a new critical follow-up request. Value: closes the run today, matches the skill's own rule after one failed remediation. Risk: the code on main keeps the staged-entry loss until the follow-up is built.
  Also: revert the fix commit `5cb4de27` and ship the first build. Value: removes both new defects. Risk: brings back the three defects of the first review (reverse change left staged after a formatter hook, wrong revert target, leftover report folders).
