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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Finding C1, source: do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md — "replace the bare `git commit -m` with `git commit --only -m <message> -- <commitPaths>`. The empty-index refusal at `:616` is then not needed for safety. Correct the stop reason at `tools/do-work-cli/internal/cleanup/retire_apply.go:99`, which says nothing was changed when a commit landed." Severity: none given.*
