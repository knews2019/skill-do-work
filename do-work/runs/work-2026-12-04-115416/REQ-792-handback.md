# REQ-792 hand-back — retire refreshes the lessons-index tokens of satellites it rewrites

Branch `worktree-agent-REQ-792-retire-refreshes-lessons-index-tokens`, tip `357c8ddb`, base `81116ef7`. Not pushed.

## Commits

- `ae738af9` [REQ-792] RED: retire leaves lessons-index Tokens stale for satellites it rewrites
- `357c8ddb` [REQ-792] GREEN: retire refreshes lessons-index Tokens through the shared helper

## Files

All under `skills/do-work/tools/do-work-cli/internal/`.

- `markdownlinks/move_rewrites.go` — `lessonsIndexRefresh` renamed to the exported `RefreshLessonsIndexTokens`. Signature, body and refusal strings unchanged. The doc comment now says every command that rewrites a lesson satellite calls it (`PlanMoveRewrites` and retire) and that only `Path` and `Bytes` are read. The one call in `PlanMoveRewrites` uses the new name.
- `cleanup/retire_plan.go` — `buildRetirePlan` calls a new method `planLessonsIndexRefresh` right after `planChanges`. The method builds `[]markdownlinks.DocumentRewrite{Path, Bytes}` from the planned documents and calls `markdownlinks.RefreshLessonsIndexTokens`. A refusal becomes `RETIRE-LESSONS-INDEX-BLOCKED` (built with `retireRefusal`, evidence = helper `Reason`, `AffectedPaths` = helper `Paths`). A non-nil rewrite is added to `documentRewrites` and `documentPaths` (sorted again).
- `cleanup/retire_commands.go` — the dry-run change list labels the `markdownlinks.LessonsIndexPath` entry `refresh-lessons-tokens`; every other document keeps `rewrite-links`. Added the `markdownlinks` import.
- `cleanup/retire_test.go` — new test `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite` with the six D-07 subtests, two small helpers (`retireLessonsIndex`, `retireIndexRow`) and three constants for the satellite and index paths. Imports `slices` and `strconv`.

## Scope changes

none. The four files are exactly the Scope list. The only shape change from the brief is D-08 (the refresh sits in a small method instead of inline).

## Red-green evidence

RED on `ae738af9` (base code + new test), `go test -count=1 -v -run '^TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite$' ./internal/cleanup/`:

- `refreshes-row-in-retire-commit` — FAIL. Dry-run change kinds had no `do-work/lessons-index.md` entry (`want ... refresh-lessons-tokens`). After commit the row still said `25`, want `ceil(81/4) = 21`. Committed paths lacked the index.
- `no-index-changes-nothing-else` — PASS on RED, expected: base never touches the index. Pins that GREEN keeps it so.
- `no-tokens-header-leaves-index` — PASS on RED, same reason.
- `no-row-leaves-index` — PASS on RED, same reason.
- `mismatched-row-refuses` — FAIL. `--dry-run` and `--commit` both returned no `RETIRE-LESSONS-INDEX-BLOCKED` and exit 0; `--commit` moved HEAD, changed the satellite, deleted the UR files and created `retired.md`.
- `dirty-index-refuses` — FAIL. No `RETIRE-TRANSACTION-FAILED`, exit 0, HEAD moved, satellite rewritten (the index is no transaction target at base).

All failures are assertion failures; no compile or fixture error. Full RED output: `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/31b3af1f-ca9d-4785-a93a-b4d24cdc0d2e/scratchpad/build-REQ-792/red.txt`.

GREEN on `357c8ddb`: all six subtests PASS (parent 2.33s). Probe output:

```
REQ-792 probe PASS (1 test, 6 subtests, shared helper checks)
```

## Verification

All from the worktree, on `357c8ddb`.

| Command | Result | Time |
| --- | --- | --- |
| `go test -count=1 ./internal/markdownlinks/... ./internal/cleanup/... ./internal/requeststate/... ./internal/publication/...` | ok, all 4 packages | markdownlinks 0.62s, cleanup 33.42s, requeststate 8.95s, publication 22.62s (wall 33.9s) |
| `go test -count=1 ./internal/cleanup/...` alone (timing check, load average 5.4) | ok | 28.30s |
| `go vet` on the same 4 package trees | ok | — |
| `gofmt -l` on the 4 Scope files | no output | — |
| `bash .../REQ-792-probe.sh` | `REQ-792 probe PASS (1 test, 6 subtests, shared helper checks)` | 2.6s |
| `bash .../REQ-792-preflight-probe.sh` | `REQ-792 preflight PASS (9 named tests)` | 2.2s |
| `bash _dev/tests/contract-regressions.sh` | `Contract regression checks passed.` | 22.8s |
| `bash _dev/tests/shipped-package-reference-contract.sh` | `shipped package reference contract: PASS` | 1.2s |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | passed (151 tracked shell files) | 0.4s |
| `git diff --check` (tree and `main...HEAD`) | clean | — |

No retries were needed. The `cleanup` package takes about 28–33s on this loaded machine (a parallel REQ-791 builder was running). The new test adds about 2.3s of it. If the gate holds a per-package Go budget near 30s, `cleanup` is close to it regardless of this REQ.

## P-A-U

- **PLAN:** Rename and export the helper inside `markdownlinks`; feed retire's planned document rewrites to it after `planChanges`; put the index rewrite into `documentRewrites`/`documentPaths` so apply, transaction targets, `differenceFrom` and rollback cover it with no new code; map a helper refusal to `RETIRE-LESSONS-INDEX-BLOCKED`; label the dry-run entry by path. Tests first.
- **APPLY:** Done as planned in two commits (RED tests only, then GREEN source). No second dirt check, no retire-only token writer.
- **UNIFY:** `git diff --stat main...HEAD` lists exactly the 4 Scope files (206 insertions, 7 deletions). `git status --short` is empty after both commits. Read every hunk of the branch diff; no debug output, no stray files. The `+ 3) / 4` rule appears in no non-test Go file except `move_rewrites.go` (probe check). `go vet` and `gofmt -l` clean.

## Decisions

- **D-08 (DECIDE & STATE)** — The retire refresh lives in a small method `(*retirePlan).planLessonsIndexRefresh()` in `retire_plan.go`, called from `buildRetirePlan` after `planChanges`, instead of inline in `buildRetirePlan`. Value: `buildRetirePlan` stays a flat list of steps, and the method's doc comment says why the index joins the planned documents. Risk: none; same file, same behavior, and the probe's `markdownlinks.RefreshLessonsIndexTokens(` check passes.
- **D-09 (DECIDE & STATE)** — The test passes only `Path` and `Bytes` to the helper (no `ExpectedBytes`), because retire's plan keeps rewritten bytes only and the helper reads nothing else. The helper's doc comment now states that only `Path` and `Bytes` are read, so a future change that starts reading `ExpectedBytes` sees the retire caller. Value: no new field on `retirePlan`. Risk: low; a future edit must honor the comment.
- **D-10 (DECIDE & STATE)** — `mismatched-row-refuses` asserts `AffectedPaths` equals exactly `[do-work/lessons-index.md]` and a non-zero exit, and checks HEAD, tree and index once after both runs (the dry-run cannot move them). Value: one tree check covers both modes. Risk: none.

## Discovered Tasks

none.

## Integration seams

- **REQ-793 (link refusal names each caller's retry):** lines changed in `move_rewrites.go` are line 85 (the call, now `RefreshLessonsIndexTokens(repositoryRoot, rewrites)`) and the doc comment plus signature, old lines 102-106, now lines 102-108 (the doc comment grew by two lines). The dirty refusal string at line 97 is byte-identical; no hunk touches lines 86-100. REQ-793 should expect the helper below line 100 to be two lines longer.
- **REQ-791 (stale-run sweep):** my diff touches none of `cleanup_apply.go`, `cleanup_stale_runs.go`, `cleanup_stale_runs_test.go`. Full `./internal/cleanup/...` on `357c8ddb`: `ok` in 33.42s (run with 3 other packages) and 28.30s (alone).
- **requeststate and publication (`PlanMoveRewrites` callers):** the pre-flight baseline passed 9 named tests unchanged; full `./internal/requeststate/...` ok 8.95s, `./internal/publication/...` ok 22.62s.

## Proposed CHANGELOG entry

**Retire refreshes the lessons-index token count of satellites it rewrites**

What changes for an installed copy: `do-work retire` now refreshes the lessons-index `Tokens` cell of any lesson satellite whose links it rewrites, in the same commit, so capture's lesson budget reads the real size. It uses the same helper as lifecycle moves. It refuses with `RETIRE-LESSONS-INDEX-BLOCKED` when that row does not match the table header, and a dirty `do-work/lessons-index.md` stops the commit like any other dirty rewritten document. The dry-run change list labels the index entry `refresh-lessons-tokens`.

## Proposed lesson

- When a second command writes a stored format another path already maintains, feed the second command's output into the first path's helper and add the result to its existing planned-write list: the plan check, transaction, rollback and dirt refusal then come free, and no rule is copied. (`guard-on-one-entry-path`, `alternate-writer-contract-drift`; REQ-792.)

## Lessons read

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` lines 9 and 11 (`guard-on-one-entry-path`, REQ-772: call the other path's helper; REQ-788: key the rule on the chokepoint every plan passes) and line 121 (`alternate-writer-contract-drift`, REQ-489: sweep every alternate writer of a stored format). The satellite was not read whole (over budget).
- `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md` § Lessons Learned (declaring rewritten documents as transaction targets carried them into the commit with no extra code).
- `do-work/archive/UR-207/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md` § Lessons Learned (lift the body unchanged behind the caller, keep refusal strings byte-identical).
