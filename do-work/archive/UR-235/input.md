---
id: UR-235
title: 'Retire commits only its own files and plans in seconds'
created_at: 2026-12-08T09:46:13Z
requests: [REQ-852, REQ-853, REQ-854]
word_count: 1133
---
## Summary

The maintainer ran `do-work validate-feedback` on an upstream suggestion from a consumer repo, the file `do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md`, then asked whether it was over-engineered and for a YAGNI solution. From the four options offered, the maintainer picked: "Commit + speed (Recommended)" (commit only retire's own files, make the reference search one pass, delete the unused helpers).

Triage verdicts on the four items in the file (C1 to C4):

- C1, commit only the transaction's paths: Accept, extended to `ExecuteExactCommit` and to dropping the index-empty checks that only protect the bare commit. Captured as REQ-852 (retire and exact-path commits take only their own files).
- C2, recheck after the slow part (split the plan into a record read and a scan): Discuss, resolved as no work. Once C3 makes the plan take seconds, the existing full rebuild inside the transaction is a seconds-old recheck; the split adds code to shrink a few seconds to almost zero, with no incident yet. The HEAD-moved refusal also stays; relax it only if refusals still happen after C3.
- C3, make the reference scan cheap: Accept. Captured as REQ-853 (retire reference scan reads each text file once).
- C4, guard retired UR numbers: the capture-files UR guard was Discuss, resolved as skip (never happened; `actions/capture.md` UR allocation prose already counts `- UR-N` lines in `retired.md`). The "call HighestUserRequestNumber from both UR allocation paths" half was Push back: no code allocates UR numbers. The three uncalled `Highest*Number` helpers are deleted instead. Captured as REQ-854 (delete the uncalled highest-retired-number helpers).

## Extracted Requests

- REQ-852: C1.
- REQ-853: C3.
- REQ-854: the deletion half of C4.

## Batch Constraints

- Unchanged: retire eligibility, the lookup-line format, `show`, the plan-then-ask flow, link rewriting, rollback on failure, and the refusal when a rewritten document is dirty.
- No plan split and no new UR-number guard (maintainer chose the YAGNI set).
- Cited paths in the verbatim input omit the `skills/do-work/` prefix; line numbers match v0.337.2 through 0.342.2.

## Full Verbatim Input
> ```
> # Upstream suggestion for `knews2019/skill-do-work` — retire must commit only its own paths, recheck right before deleting, and plan in seconds
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.337.2**; all line numbers are from that tag. Still
> present in v0.338.0.
> 
> ---
> 
> ## Request
> 
> `retire --commit` is safe in a quiet checkout. In a checkout where several sessions stage and commit at the
> same time it has two unsafe windows, both made wide by a plan that takes about five minutes to build. The
> commit step can sweep another session's staged files into the retire commit. The recheck that
> `actions/retire.md:44` describes as "right before the first change" is minutes old when the first file is
> deleted. A fourth, smaller gap: a retired UR number is not protected from reuse the way a retired REQ number
> is.
> 
> Please change four things:
> 
> 1. **C1, commit only the transaction's paths** (`tools/do-work-cli/internal/gittransaction/git_transaction.go:684-688`):
>    replace the bare `git commit -m` with `git commit --only -m <message> -- <commitPaths>`. The empty-index
>    refusal at `:616` is then not needed for safety. Correct the stop reason at
>    `tools/do-work-cli/internal/cleanup/retire_apply.go:99`, which says nothing was changed when a commit
>    landed.
> 2. **C2, recheck after the slow part** (`tools/do-work-cli/internal/cleanup/retire_plan.go:81` and `:115`):
>    re-read the request records and HEAD after the reference scan and immediately before the first delete.
>    Compare the eligible ids and the file inventory; do not refuse only because HEAD moved
>    (`tools/do-work-cli/internal/cleanup/retire_apply.go:144`), and take the batch commit from the fresh HEAD.
> 3. **C3, make the reference scan cheap** (`tools/do-work-cli/internal/cleanup/retire_plan.go:532-558`): scan
>    only for candidates that have no hold, skip binary files, and read each file once, collecting
>    `do-work/archive/UR-<n>` and `REQ-<n>-` tokens into a map lookup. `--commit` should not build the full plan
>    twice.
> 4. **C4, guard retired UR numbers** (`tools/do-work-cli/internal/publication/capture_files.go:148`): refuse a
>    new UR whose number `retired.md` lists, as the line already does for a REQ, and make the UR allocation
>    start above `HighestUserRequestNumber`.
> 
> Nothing here changes eligibility, the lookup-line format, `show`, or the plan-then-ask flow.
> 
> ## What happened, in one consumer repo
> 
> A consumer repo with about ten live sessions in one checkout, 327 commits in 24 hours, 493 archived UR
> folders and 11,356 tracked non-Markdown files (1,148 MB, report screenshots included). One retire batch had
> already been applied cleanly: 43 URs, 184 files, all 133 lookup lines print byte-identical records with `show`.
> 
> A reviewer then read the retire code end to end and ran probe tests in a scratch copy of the module.
> 
> | Probe | Result |
> | --- | --- |
> | `retire --dry-run` on the real repo | 296 s wall, 172 s CPU. A process sample shows almost all time in `bytes.Index` and `IndexByteString`. |
> | `git grep -I -l -E` for the same archive-path patterns | 3 s |
> | Stage an unrelated file after the transaction's index check, before its `git add` | The file is committed in the retire commit (`M src/other-session.txt` beside the deletions). Outcome `committed_state_risk`, finding `RETIRE-TRANSACTION-FAILED` with the stop reason "retire changed nothing it could not roll back". |
> | Commit an open REQ that names an eligible UR after the fresh plan is built | `RETIRE-COMMITTED`; the UR is deleted although an open REQ now names it. |
> | `grep -rn HighestUserRequestNumber` outside `_test.go` | Only the two definitions. No caller. |
> 
> Cost so far: none in the applied batch. The risk is the next batch, in a repo where a five-minute window
> almost always contains another session's `git add`. Every plan also costs five minutes, and `--commit` pays
> it twice.
> 
> ## Where the behaviour lives today
> 
> Gap 1, the commit:
> 
> - `tools/do-work-cli/internal/gittransaction/git_transaction.go:616`: `indexIsEmpty` runs before the mutation
>   callback. The callback starts with a second full plan build
>   (`tools/do-work-cli/internal/cleanup/retire_apply.go:56`), so minutes pass.
> - `tools/do-work-cli/internal/gittransaction/git_transaction.go:684`: `git add -A -- <commitPaths>`, then
>   `:688`: `runGit(ctx, repositoryRoot, "commit", "-m", options.CommitMessage)`. A commit with no pathspec
>   takes the whole index, including what another session staged in between.
> - `tools/do-work-cli/internal/cleanup/retire_apply.go:99`: "retire changed nothing it could not roll back".
>   After a landed commit this sentence is false, and it tells the reader to plan again.
> 
> Gap 2, the recheck:
> 
> - `tools/do-work-cli/internal/cleanup/retire_plan.go:81` reads the records (`DiscoverRepository`), and `:115`
>   then runs `scanRetireReferences`. The snapshot is as old as the scan is slow.
> - `tools/do-work-cli/internal/cleanup/retire_apply.go:144`: "HEAD moved from ... to ...". Any commit between
>   the two plan builds refuses the run, so in a busy repo `--commit` refuses often, while a change after the
>   second build is not seen at all.
> 
> Gap 3, the scan:
> 
> - `tools/do-work-cli/internal/cleanup/retire_plan.go:542-556`: for every non-Markdown tracked file, one regular
>   expression per candidate and one `bytes.Contains` per member path. That is files times candidates times
>   members.
> - `tools/do-work-cli/internal/cleanup/retire_commands.go:90-101`: a candidate with a hold only reports its
>   holds. The scan result is used for `RETIRE-WARN-CODE-REFERENCE` on eligible candidates alone, 39 of 493 in
>   the measured run.
> 
> Gap 4, UR numbers:
> 
> - `tools/do-work-cli/internal/publication/capture_files.go:148`: `numberSnapshot.Retired.HasRequest(requestNumber)`
>   refuses a retired REQ number. No line does the same for a UR.
> - `tools/do-work-cli/internal/repositorymodel/retired_records.go:213` and
>   `skills/do-work-board/tools/queue-kanban/retired_records.go:80` (`HighestUserRequestNumber`): defined, never
>   called. Only the prose in `actions/capture.md` keeps a retired UR number from being issued again.
> 
> ## Proposed direction
> 
> - **C1.** In `ExecuteTransaction`, commit with `--only` and the exact `commitPaths`. Test: a file staged
>   between the index check and the commit stays staged and is absent from the transaction's commit. This is the
>   shared transaction, so every command that commits through it gains the same guarantee.
> - **C2.** Split `buildRetirePlan` into the record read and the reference scan. In the mutation callback run the
>   record read last, compare eligible ids and inventory with the approved plan, and delete at once. Test: an
>   open REQ committed after the scan yields `RETIRE-PLAN-CHANGED`; an unrelated commit does not.
> - **C3.** One pass per text file with a token map. Test: a benchmark fixture with 500 candidates and 2,000
>   files plans in under five seconds; the warnings for eligible candidates are unchanged.
> - **C4.** Mirror the REQ refusal for UR ids in `capture-files`, and call `HighestUserRequestNumber` from both
>   UR allocation paths. Test: a manifest that reuses a retired UR number stops with `CAPTURE-COLLISION`.
> 
> ## Acceptance check
> 
> - The staging probe above: the other session's file is not in the retire commit, and the outcome is
>   `RETIRE-COMMITTED`.
> - `retire --dry-run` on a repo of the measured size finishes in seconds, with the same eligible ids, holds and
>   code-reference warnings as before.
> - A capture that names a retired UR number is refused.
> - Unchanged: eligibility, the lookup lines, link rewriting, rollback on failure, and the refusal when a
>   rewritten document is dirty.
> 
> ## Out of scope
> 
> - Whether coverage should gate retirement at all: separate suggestion (`retire-by-age-not-by-coverage`).
> - Advisories for plain-text mentions of archive paths inside Markdown files.
> ```
