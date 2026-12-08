VERDICT: REQUEST-CHANGES

Both helpers can point `git revert` at the previous commit, and a refused index repair can discard staged bytes.

### Findings

**MUST-FIX**

- **F1 · impact-critical. A pre-commit hook can make the helper name the parent as its own commit.** A formatter that runs `git reset -q HEAD` before re-staging writes an `updating HEAD` reflog entry with the inherited action. The oldest-match scan selects that entry, and the ancestry check accepts the parent. Both helpers returned `git revert <parent>` on `06a44efc`. Both returned the formatter’s commit on `a972afbe`. I also reproduced this with `git stash push --keep-index` after clearing the inherited `GIT_LITERAL_PATHSPECS`. Finalization completed on the baseline. On the new commit it stopped, stored the unrelated parent as `PrimaryCommit`, and offered to revert it. [exact_commit.go:94](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:94), [finalization_apply.go:149](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:149)
- **F2 · impact-critical. A refused addition can discard an already staged snapshot.** In both helpers, a post-commit hook staged a generated snapshot for the deleted owned path `deleted` and a foreign `owned/child` beneath the other owned path. On the baseline a refusal preserved both index entries. On `06a44efc`, the first `update-index` removed `:deleted`, the second refused to add `owned`, and the risk message omitted the completed removal. The generated snapshot existed only in the index. I confirmed that one `update-index` invocation containing both operations preserved it on refusal. [exact_commit.go:181](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:181)

**Minor**

- **F3 · impact-user-visible.** A second session’s soft reset between the HEAD read and the reflog read made both helpers report success for a commit already outside HEAD’s history. The ancestry check uses the earlier HEAD, and the no-write path returns before a fresh check. The reproduction pins that timing. [exact_commit.go:114](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:114)
- **F4 · impact-user-visible.** A post-commit hook that amends, adds a further same-path commit, and explicitly expires all unreachable reflog entries makes both helpers report success with the hook’s later SHA. The remaining tagged entry passes the oldest-match rule. This requires explicit immediate expiry. [exact_commit.go:89](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:89)
- **F5 · impact-user-visible.** A hook that removes an empty owned file from the index and re-adds it with `git add -N` leaves the same mode and empty-blob OID. Both helpers reported success while `git diff --cached` showed a deletion. The baseline repaired it. This requires an uncommon index rewrite. [exact_commit.go:196](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:196)
- **F6 · impact-user-visible.** Pre-existing. `CommitExactPaths` reported rollback on an unborn branch and left the new file staged on both revisions. `ExecuteTransaction` made the root commit successfully. [exact_commit.go:63](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:63)

**Nit**

- **F7 · impact-negligible.** The checked-in same-path, same-message race test calls the shared function directly. The request asks for proof through both public helpers. My scratch reproduction exercised both. [exact_commit_test.go:405](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go:405)

### Requirements checklist

- **Partly · Foreign index entries.** Exact post-commit writes preserved the tested ancestor, descendants, intent-to-add, and gitlink entries. Reads use scoped listings and exact keys. Writes use literal names without `--replace`. The pre-existing pathspec rollback remains. F2 violates the separate guarantee that refusal leaves the index intact. [exact_commit.go:155](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:155), [exact_commit.go:207](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:207)
- **Partly · Commit identity.** Message matching, summary parsing, and candidate selection from history are absent. Sign-off, prefix, cleanup, and the same-path/message second-session case passed. The per-call random action prevents stale matches and is passed only to `git commit` and its descendants. F1, F3, and F4 still break attribution. [exact_commit.go:111](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:111), [git_transaction.go:1432](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go:1432)
- **Partly · Unknown ID.** Both helpers omitted the revert command with no reflog, after an amend, and after a soft reset in the post-commit hook. F4 incorrectly accepts the surviving entry when the own entry expires. [exact_commit.go:121](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:121)
- **Partly · Ordinary commits.** Formatting, deletion, rename, multiline non-ASCII messages, detached HEAD, and unrelated staging passed. Executable, symlink, and gitlink modes survived index repair without worktree writes. The formatter in F1 and the pre-existing exact-helper root case in F6 failed. [exact_commit.go:164](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:164)
- **Delivered · Remove the old machinery.** `exact_commit.go` shrank by 20 lines. The message/path guess and conflict-listing/pathspec resync were deleted. [exact_commit.go:87](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:87)
- **Delivered · Existing suites.** All four passed. The deleted-path test now expects success with its foreign child still staged, and the identity test was renamed to drop the message-matching premise. [exact_commit_test.go:179](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go:179)

### Checks I ran

- `git diff a972afbe..06a44efc`, `git diff --check a972afbe..06a44efc`, and pinned `git show` and `git grep` reads. The two direct entries are `CommitExactPaths` and `ExecuteTransaction`. The callers reaching the shared helper are finalization’s primary and metadata commits, cleanup, retire, doctor repair, interview export/ingest/reset, curated memory, publication, request state and provenance, and toolbox mutations. Checkpoint and the other memory call omit commit mode.
- In the clean `06a44efc` export, `go build ./...`, `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/`, and `go test -p 1 ./internal/finalization/` all exited 0.
- In both exports, `go test -p 1 -count=1 -v -run '^TestBlindREQ862' ./internal/gittransaction/ ./internal/finalization/`, plus the same command with `-run '^TestBlindREQ862(FinalizeStash)?$/^precommit-stash$'`. The probes captured the five requested red/green cases through both helpers, UTF-16 output, disabled reflogs, and post-hook commit/amend/reset. A later hook commit preserved the correct earlier SHA with a risk result. The ordinary amend and reset gave no SHA. The probes also reproduced F1–F6.
- `git log -g --encoding=UTF-8 '--format=%H %gs' HEAD --` found the marker in a 100,002-entry reflog. The command emitted 5.4 MB, which the helper buffers and splits. Temporary exports were removed.

## Review

**Overall: 76%** | <timestamp>  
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
