# REQ-786 hand-back — a test pins that a second retire run appends to retired.md

Branch `worktree-agent-REQ-786-retire-second-run-append-test`, tip `47ef7cb7`, based on main `f692b31f`. Not pushed.

## Commits

- `47ef7cb7` [REQ-786] pin that a second retire --commit appends to retired.md and rolls back to it

## Files

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` — appended at the end of the file (100 lines): the helper `retireSecondRunFixture` and the tests `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` and `TestRetireSecondCommitRollbackKeepsExistingRetiredList`, each with a leading comment naming the failure it catches. Code is the brief's pre-dispatch version unchanged. No imports added.

## Scope changes

none

## Red-green evidence

Each mutation was applied alone, run with `go test -count=1 -v -run 'Retire' ./internal/cleanup/` (13 tests), then reverted with `git checkout -- <file>`; `git status --short` showed only `retire_test.go` after each revert. Full outputs are in `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/31b3af1f-ca9d-4785-a93a-b4d24cdc0d2e/scratchpad/build-REQ-786/mutation{1,2,3}.txt`.

1. Prepend, `internal/cleanup/retire_plan.go:644` (`after = append([]byte(newBatch), after...)`):
   - FAIL `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` — `retire_test.go:663: earlier bytes are not a prefix:` (the second file starts with the new batch, and the first-run file now has the batch above the `# Retired requests` header).
   - The 8 existing retire tests and the 3 retired-id cleanup tests all PASS under this mutation, including `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks`. That is the proof the prefix assertion is not decorative: nothing else notices a reordered list.
2. Drop the earlier bytes, `internal/cleanup/retire_plan.go:640` (`after := []byte(retiredListHeader)`):
   - FAIL `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` — `retire_test.go:647: second retire --commit did not commit; codes [RETIRE-ELIGIBLE(UR-002,REQ-002) RETIRE-TRANSACTION-FAILED(UR-002)]` (`verifyRetiredList` rolls back, as the Exploration predicted).
   - Also FAIL `TestRetireSecondCommitRollbackKeepsExistingRetiredList` — `retire_test.go:705: delete hook calls = 2, appended before the failure = false; want 2 and true`. The brief expected only the append test to fail. The D-05 hook check (the list on disk is longer than the first list when the delete fails) also catches a writer that shrinks the list. This is an extra catch, not a defect.
   - All existing tests PASS.
3. Skip the tracked restore, `internal/gittransaction/git_transaction.go:1221` (`restoreTrackedFromHead` returns early for a path ending in `retired.md`):
   - FAIL only `TestRetireSecondCommitRollbackKeepsExistingRetiredList` — `retire_test.go:709: retired.md after rollback differs (err <nil>):` and `retire_test.go:711: rollback: do-work/archive/retired.md changed`.
   - `TestRetireCommitRollsBackWhenAnyDeleteFails` still PASSES (its list is created, not tracked, so it never reaches this restore).

Clean run with no mutation: `go test -count=1 -v -run '^TestRetireSecondCommit' ./internal/cleanup/` — both PASS (0.70 s and 0.67 s).

## Verification

All from the worktree at `47ef7cb7`'s content (run just before the commit; the commit staged exactly that file).

| Command | Result | Time |
| --- | --- | --- |
| `go test -count=1 ./internal/cleanup/...` (from `skills/do-work/tools/do-work-cli`) | `ok`, exit 0 | 31.0 s package, 31.5 s wall, first run, no retry needed |
| `go vet ./internal/cleanup/` | clean | — |
| `gofmt -l internal/cleanup/retire_test.go` | no output | — |
| `bash .../REQ-786-probe.sh` (from worktree root) | `REQ-786 probe PASS (2 named tests)` | 1.84 s |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | `quiet-grep pipeline audit passed (132 tracked shell files, 19 must-flag and 7 must-not-flag shapes).` | — |
| `git diff --check` | exit 0 | — |
| `git diff --stat main...HEAD` | only `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`, 100 insertions | — |
| `git status --short` after commit | clean | — |

The repository gate `_dev/tests/maintainer-verify.sh` was not run, as the brief says.

## P-A-U

- **PLAN:** Use the brief's pre-dispatch test code as-is (D-02 names), append it at the end of `retire_test.go`, add a leading failure-naming comment to each test, then prove each assertion live with the three D-03 mutations before committing.
- **APPLY:** Appended the helper and two tests. No imports needed. No production file changed.
- **UNIFY:** `git diff --stat main...HEAD` lists only `retire_test.go`. Read the diff: no debug output, no leftover mutation markers (every mutation was reverted with `git checkout --` and `git status --short` checked each time). `gofmt`, `go vet`, `git diff --check` and the quiet-grep audit are clean.

## Decisions

- D-07 — Keep the D-05 hook length check as written even though it makes mutation 2 fail both tests, not only the append test. Value: the rollback test also catches a writer that loses earlier bytes before the failure point. Risk: none for correctness; the brief's "expected" table for mutation 2 is off by one extra failing test, recorded here so the integrator is not surprised.

## Discovered Tasks

none

## Integration seams

- REQ-785 (one shared link rewriter): the new tests write no document links and call no rewriter, and the fixture has no `docs/` file linking into the archive. They pass whichever package holds `rewriteMarkdownTargets`. Both tests and the helper are appended at the end of `retire_test.go`; if REQ-785 also edits this file, a conflict is only positional (both appending at the end) and resolves by keeping both blocks.
- REQ-784 (release guard reads every merge of a REQ): no shared file. REQ-786 changes one test file and ships no production path, so the guard has nothing to judge.

## Proposed CHANGELOG entry

Title: Tests pin that a second `retire --commit` appends to `retired.md` and rolls back to it.
What changes for an installed copy: nothing changes for an installed copy (test only), so this is a no-release member (D-04).

## Proposed lesson

- [family: assertion-passes-when-feature-is-dead] A list writer verified by "the parsed ids match" accepts any reordering of the file; only a byte-prefix assertion on a second run catches a prepend, and every first-run-only test passed with the list's header moved below the batch.

## Lessons read

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` bullets tagged `[family: assertion-passes-when-feature-is-dead]` (REQ-770 at line 173, REQ-776 at line 174) and `[family: smoke-vs-characterization]` (REQ-583 at line 169).
- `do-work/archive/UR-202/REQ-776-retire-command-removes-old-covered-archived-urs.md` § Lessons Learned.
