---
id: REQ-861
title: '[impact-critical] Review fix: owned-index resync keeps foreign staged entries and reads the commit id from git'
status: claimed
domain: backend
created_at: 2026-12-08T12:56:46Z
user_request: UR-235
addendum_to: REQ-852
review_generated: true
impact: impact-critical
effort_estimate: effort-mechanical
tdd: true
claimed_at: 2026-12-08T12:57:10Z
---

# Review Fix: Owned-Index Resync Keeps Foreign Staged Entries and Reads the Commit Id From Git

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
