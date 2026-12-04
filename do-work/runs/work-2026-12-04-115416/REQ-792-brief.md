# Builder brief for REQ-792 — retire refreshes the lessons-index tokens of satellites it rewrites

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases. Everything here uses plain shell, Git and file edits; no tool specific to one agent is needed.

- Operative name and branch — `worktree-agent-REQ-792-retire-refreshes-lessons-index-tokens`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-792-retire-refreshes-lessons-index-tokens`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01–D-07, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-792-retire-refreshes-lessons-index-tokens.md`. The verbatim source is `do-work/user-requests/UR-209/input.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-792-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-792-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.

All Go paths below are under `skills/do-work/tools/do-work-cli/` in the worktree. Run Go commands from that folder.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. The REQ's Exploration and Scope. Then read `internal/markdownlinks/move_rewrites.go` in full (148 lines), `internal/cleanup/retire_plan.go:76-137` and `:594-646`, `internal/cleanup/retire_apply.go:37-160`, `internal/cleanup/retire_commands.go:80-130`, and `internal/requeststate/state_link_rewrite_test.go:1-90` for the lessons-index fixture shape.
3. Lessons: the Lessons Learned sections of archived REQ-785 (`do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md`) and REQ-788 (`do-work/archive/UR-207/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md`). In `lessons-do-work-cli.md`, read the bullets on lines 9 and 11 (`guard-on-one-entry-path`: call the other path's helper, do not re-derive its answer) and line 121 (`alternate-writer-contract-drift`). The whole satellite is over budget; do not read it all.

## Commit 1 — RED, tests only

Add one top-level test with exactly these names (D-07) to `internal/cleanup/retire_test.go`. Give it a leading comment naming the failure it catches: retire rewrites a lesson satellite and leaves its `Tokens` cell stale, so capture's lesson budget reads a wrong cost.

`TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite`, with `t.Run` subtests:

| Subtest | Fixture (on top of `retireBaseFixture`, committed with `commitCleanupFixture`) | Assertions |
| --- | --- | --- |
| `refreshes-row-in-retire-commit` | A tracked satellite, for example `skills/x/lessons-x.md`, that links to `../../do-work/archive/UR-001/REQ-001-x.md#lessons-learned`. A `do-work/lessons-index.md` in the shape of `lessonsIndexFixture` (`internal/requeststate/state_link_rewrite_test.go:40`) whose row for that satellite holds its correct `ceil(bytes / 4)` before retire. | First run `retire --dry-run`: its `Changes` hold `do-work/lessons-index.md` with `Kind` `refresh-lessons-tokens` (D-06). Then `retire --commit`: exactly one new commit; the satellite link now points at `retired.md#req-001`; the row's `Tokens` cell equals `(len(satellite bytes on disk) + 3) / 4`; that value differs from the value before retire (so the fixture really changes the count); the rest of the index is byte-identical; `git show --no-renames --pretty=format: --name-only HEAD` lists `do-work/lessons-index.md` and the satellite; the index is empty (`requireEmptyIndex`). |
| `no-index-changes-nothing-else` | Same satellite, no index file. | `retire --commit` succeeds; no `do-work/lessons-index.md` appears; the committed paths are the deletions, `do-work/archive/retired.md` and the satellite only. |
| `no-tokens-header-leaves-index` | Index whose table has no `Tokens` column but lists the satellite. | Retire commits; index bytes unchanged; index not in the commit. |
| `no-row-leaves-index` | Index with the `Tokens` header and a row for another path only. | Retire commits; index bytes unchanged; index not in the commit. |
| `mismatched-row-refuses` | Index row for the satellite with one cell fewer than the header. | `retire --dry-run` and `retire --commit` each return exactly one `RETIRE-LESSONS-INDEX-BLOCKED` finding (D-04) whose `AffectedPaths` holds `do-work/lessons-index.md`, and a non-zero exit. After `--commit`: HEAD did not move, `requireSameTree` against the tree before, empty index. |
| `dirty-index-refuses` | Correct index committed, then an uncommitted edit to the index (for example one appended line) before retire. | `retire --commit` returns `RETIRE-TRANSACTION-FAILED` whose `AffectedPaths` or evidence names `do-work/lessons-index.md` (D-05); HEAD did not move; the index still holds the dirty bytes; the satellite is unchanged. |

Use the existing helpers (`runRetireCLI`, `retireFindingsFor`, `retireCodes`, `retireTreeBytes`, `requireSameTree`, `requireEmptyIndex`, `runCleanupGit`, `writeCleanupFile`, `commitCleanupFixture`). Add one small helper for the index text if it saves repetition; keep it in `retire_test.go`.

Run the GREEN probe below on the RED commit. It must fail on the new assertions (stale `Tokens`, missing `RETIRE-LESSONS-INDEX-BLOCKED`, missing `refresh-lessons-tokens` kind, and the helper checks), not on a compile error or fixture setup. Expected on RED: `refreshes-row-in-retire-commit`, `mismatched-row-refuses` and `dirty-index-refuses` fail (at base the index is no retire target, so a dirty index does not stop the commit). `no-index-changes-nothing-else`, `no-tokens-header-leaves-index` and `no-row-leaves-index` pass at base because base never touches the index; they pin that GREEN keeps it that way. Record what you observe per subtest. Save the failure output for the hand-back.

## Commit 2 — GREEN

1. `internal/markdownlinks/move_rewrites.go` (D-03): rename `lessonsIndexRefresh` to the exported `RefreshLessonsIndexTokens`, keep its signature, body and refusal strings byte-identical, update its doc comment to say every command that rewrites a lesson satellite calls it (`PlanMoveRewrites` and retire), and change the one call at line 85. Do not touch the dirty refusal string at line 97: REQ-793 rewrites it next.
2. `internal/cleanup/retire_plan.go`: after `planChanges` succeeds in `buildRetirePlan` (line 124), when `plan.documentPaths` is not empty, build `[]markdownlinks.DocumentRewrite{Path: p, Bytes: plan.documentRewrites[p]}` from the planned documents and call `markdownlinks.RefreshLessonsIndexTokens(plan.repositoryRoot, rewrites)`.
   - On a refusal, return `retireRefusal("RETIRE-LESSONS-INDEX-BLOCKED", nil, refusal.Reason)` with `AffectedPaths` set to `refusal.Paths`.
   - On a non-nil rewrite, set `plan.documentRewrites[markdownlinks.LessonsIndexPath] = rewrite.Bytes`, append the path to `plan.documentPaths` and sort it again.
   - That is the whole change. The apply loop, the transaction targets, the plan-equality check (`differenceFrom`) and the rollback already cover every entry in `documentPaths`, so the index lands in the retire commit and a dirty index is refused by `gittransaction` (D-05). Do not add a second dirt check or a retire-only token writer.
3. `internal/cleanup/retire_commands.go:121-123` (D-06): label the entry whose path is `markdownlinks.LessonsIndexPath` with `Kind: "refresh-lessons-tokens"`; every other document keeps `"rewrite-links"`.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/markdownlinks/... ./internal/cleanup/... ./internal/requeststate/... ./internal/publication/...` and `go vet` on the same packages. Run `gofmt -l` on the four Scope files. Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-792-probe.sh` with your worktree as CWD. It must print `REQ-792 probe PASS (1 test, 6 subtests, shared helper checks)` within 30 seconds. Record the runtime and output. The probe also checks that retire calls `markdownlinks.RefreshLessonsIndexTokens(`, that `PlanMoveRewrites` calls `RefreshLessonsIndexTokens(repositoryRoot, rewrites)`, and that the `+ 3) / 4` rule appears in no non-test Go file except `move_rewrites.go`.
3. Run the pre-flight baseline to prove the lifecycle and publication paths are unchanged: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-792-preflight-probe.sh` from the worktree. It must print `REQ-792 preflight PASS (9 named tests)`.
4. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, and `git diff --check`. Read the branch diff and confirm `git diff --stat main...HEAD` lists exactly the four Scope files and `git status --short` is clean after both commits.

Write only the four Scope files and the two main-tree notes above. Commit by exact path (never `git add -A` or `git commit -a`). Begin both subjects with `[REQ-792]` and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Start with the failing tests-only commit, then the GREEN commit. Keep the branch local. Two builders share this wave (REQ-791 and this one). The repository gate `_dev/tests/maintainer-verify.sh`, merge, `CHANGELOG.md`, `VERSION` and every other `do-work/` path belong to the integrator; never run or edit them. Nothing under `/Users/t2/.claude/` is ever edited. Record open choices as D-08 onward and continue unattended; never stop to ask.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change or write `none`.
- `## Red-green evidence` — RED failures per subtest (and any subtest that passed on RED, with the reason); GREEN probe output.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff checks.
- `## Decisions` — D-08 onward, using DECIDE & STATE or ESCALATE with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a short "What changes for an installed copy" paragraph: `do-work retire` now refreshes the lessons-index `Tokens` cell of any lesson satellite whose links it rewrites, in the same commit, and refuses with `RETIRE-LESSONS-INDEX-BLOCKED` when that row does not match the table header.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-793 (the link refusal names each caller's retry) edits `internal/markdownlinks/move_rewrites.go` after this REQ is released, at the dirty refusal string (line 97 at base) and its callers. | List every line you changed in `move_rewrites.go` (expected: the call at line 85 and the helper's name and doc comment at lines 102-106) and confirm the line-97 string is byte-identical. |
| REQ-791 (stale-run sweep) builds in parallel in `internal/cleanup/` but edits `cleanup_apply.go`, `cleanup_stale_runs.go` and `cleanup_stale_runs_test.go`. No file is shared. | Confirm your diff touches no REQ-791 file. Report the full `./internal/cleanup/...` result so the integrator can compare it after both merges. |
| `requeststate` and `publication` call `PlanMoveRewrites`; `state_plan.go:465` compares with `markdownlinks.LessonsIndexPath`. | Confirm the pre-flight baseline (9 named tests) and the full `requeststate` and `publication` package runs pass unchanged. |

## Notes for the integrator

- The focused pre-flight baseline passed 9 named tests on main `81116ef7` in about 3 seconds. The coordinator records it with the repository gate via `advance`.
- The GREEN probe failed on untouched main in about 1 second with `Missing PASS for TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite`, as expected. Run it via `-- --probe-file` after the builder lands. Both probes passed the quiet-grep scanner directly (the repository audit scans tracked files only) and ShellCheck.
- The integrator picks the patch version and writes the root changelog, its installed mirror and version metadata.

Return the branch tip, RED and GREEN results, verification, and any decision the integrator needs to resolve.
