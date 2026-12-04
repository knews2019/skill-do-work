# Builder brief for REQ-776 (retire command removes old covered archived URs)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases. You need only plain shell, git and file edits.

This is the run's only command that deletes tracked work items. Treat every design choice below as a safety rule: when the code cannot prove a UR is safe to remove, it holds the UR and says why.

- Operative name and branch: `worktree-agent-REQ-776-retire-command-removes-old-covered-archived-urs`.
- Worktree (the ONLY tree you write, with the two exceptions below): `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-776-retire-command-removes-old-covered-archived-urs`. The coordinator creates it from main HEAD right before dispatch, with the branch checked out. Do not create it yourself.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-776-retire-command-removes-old-covered-archived-urs.md`. Its Detailed Requirements, Red-Green Proof, `## Plan`, `## Exploration` (facts E1-E12 with pointers), `## Scope` and Decisions D-01 to D-18 are the contract. The verbatim source is `do-work/user-requests/UR-202/input.md` (section C2).
- Main-tree files you may write, by absolute path, never staged and never committed by you:
  1. Hand-back: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-776-handback.md`
  2. Progress log: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-776-progress.log`. Before and after any command you expect to take over a minute, append one line `<UTC> <phase> <command>`.
- Up to two other builders run in parallel in this run. Siblings that touch your area are in **Integration seams** below; keep your hunks small and local.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`, `testing.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and `_dev/primes/prime-action-files.md` (then `_dev/primes/lessons-action-files.md#template` for the action template).
3. Lessons, by fixed-string grep (both satellites were dropped for budget): `[family: destructive-next-argv]`, `[family: commit-preflight-before-side-effect]`, `[family: guard-on-one-entry-path]`, `[family: alternate-writer-contract-drift]` and `[family: paired-predicate-drift]` in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`; `[family: example-path-read-as-citation]` in `_dev/primes/lessons-action-files.md`.
4. The records you build on: `do-work/archive/REQ-775-baseline-action-writes-one-area-product-rules.md` (D-04, D-08, D-10, D-13), `do-work/archive/REQ-777-id-allocators-never-reuse-retired-ids.md` (D-01 grammar, D-02 anchors, D-03 fixture blocks, D-05), `do-work/archive/REQ-778-archive-readers-treat-retired-id-as-resolved.md` (D-01, D-03, D-04, D-07, D-08, D-16 and Lessons Learned), and the area-map contract at `skills/do-work-knowledge/actions/baseline.md:23-52`.
5. The code, at the pointers in the REQ's `## Exploration` table. Start with `internal/repositorymodel/retired_records.go`, `internal/cleanup/cleanup_git.go:19-95`, `internal/cleanup/cleanup_apply.go:27-120` and `:254-301`, `internal/gittransaction/git_transaction.go:448` onward, `internal/cleanup/worktree_lifecycle.go:529-575`, `internal/cleanup/cleanup_plan.go:64-98`, `internal/cleanup/cleanup_commands.go`, and the fixture helpers at `internal/cleanup/cleanup_plan_test.go:220-268`. Paths are under `skills/do-work/tools/do-work-cli/`.

## What to build (TDD: tests first)

The decisions in the REQ are exact; this list is the order and the names.

**1. Area map parser, `internal/repositorymodel/area_map.go` (D-02).** `type AreaMap`, `func ParseAreaMap(text string) (AreaMap, error)`, `func (areaMap AreaMap) AreasForRequest(requestID string, primeFiles []string) (areaNames []string, mapped bool)`, `func (areaMap AreaMap) AreaState(areaName string) string`. Implement `baseline.md`'s Parse contract and Mapping rule word for word, and the refusal list in D-02. An empty `prime_files` list is unmapped unless the request table assigns the REQ. Doc comment: this is the one Go reader of the area map; the format is owned by the baseline action.

**2. Retired records writer and lookup, `internal/repositorymodel/retired_records.go` (D-07, D-08).** Keep `ParseRetiredRecords`'s id behavior exactly. Add the path and batch-commit capture, `type RetiredLookup struct{ ID, Path, Commit string }`, `func (records RetiredRecords) Lookup(id string) (RetiredLookup, bool)` (the `HasID` token rule), and the three writers `FormatRetiredBatchHeading`, `FormatRetiredRequestLine`, `FormatRetiredUserRequestLine` with the D-07 sanitizing of the title. Do NOT edit the `retired-grammar-fixture` or `retired-id-fixture` blocks (the probe compares them with the board's copies). The board module is not touched.

**3. Retire planner, `internal/cleanup/retire_plan.go` (D-03, D-04, D-06, D-09, D-13).** From one snapshot, one area map and fresh Git reads, build a plan: candidate URs, members, every `RETIRE-HELD-*` reason of D-03 (a UR can carry several; each finding names its REQ ids or paths), the whole-command refusals of D-03 and D-18, the batch commit (`HEAD`), the record lines, the file inventory per UR (`git ls-files -z` of the folder plus loose members), and the link-rewrite and hold results of the reference scan (D-09). The closure predicate is `schemanormalization.IsTerminalResolved`. The dirt check calls `worktreeDirtyPaths` on the checkout root and keeps the entries under the UR's paths, plus a walk of the folder for files `git ls-files` does not list (ignored files). Read-only: the planner never writes.

**4. Retire apply, `internal/cleanup/retire_apply.go` (D-10, D-11).** One `gittransaction.ExecuteTransaction` with `Commit: true` (never `ApplyPlan`). Inside the callback: recheck on a fresh read (`RETIRE-PLAN-CHANGED` unless HEAD, eligible set, inventories and rewrite targets match), write `retired.md`, delete each file after `RecordTouched` (call `beforeRetireDelete(path)` first when it is non-nil; production leaves it nil), rewrite each doc, then parse the new `retired.md` back and require exactly the old ids plus the retired ids, and `Lookup` of each retired id equal to its planned path and the batch commit. Any error returns from the callback, so the transaction rolls everything back. After a successful commit remove the directories left empty. Package-level test seams: `retireNow = time.Now`, `beforeRetireDelete func(path string) error`, and one hook between plan and transaction for the plan-changed test (name it `afterRetirePlan func()`).

**5. Commands, `internal/cleanup/retire_commands.go` and `cleanup_commands.go` (D-05, D-08, D-12).** Add `"retire"` and `"show"` to the map in `Handlers()`. `retire` options: `--dry-run`, `--commit`, `--older-than <N>d`; bare equals `--dry-run`; `--dry-run --commit` and any other flag or a bad age is `RETIRE-USAGE`. `show <REQ-N|UR-N>` follows D-08: disk record first, then the retired lookup through `snapshot.IsRetiredID` and `Lookup`, printed with `git cat-file blob <commit>:<path>`; `ExactTextOutput` carries the bytes. No finding's `next_argv` may contain `--commit` (D-12); the deleting call appears only in the `RETIRE-PLAN` stop reason.

**6. Link rewriter, `internal/cleanup/cleanup_git.go` (D-09).** One extension in `rewriteMarkdownTargets`: when the destination contains `#`, its fragment replaces the link's own fragment. Cleanup's destinations never contain `#`; the two existing link tests must stay green unchanged.

**7. Action and routing (D-15).** `skills/do-work/actions/retire.md` in the house template, about 60-80 lines, with the sections and steps D-15 lists (dry run first; report eligible and held with reasons; ask with the ask-user tool after loading `crew-members/clear-questions.md` before `--commit`, report-only when unattended; commit from the integration branch; `--format text show REQ-NNN` and `git grep <text> <commit> -- do-work/archive`; one sentence for D-17 that absolute URL links are not rewritten). Write consumer paths as `<project-root>/docs/product-requirements/areas.md`. `skills/do-work/SKILL.md`: add `retire [--older-than Nd]` after `cleanup` in the `argument-hint`, and one routing row after the cleanup row: `` | `retire`, `retire old requests`, `show a retired REQ` | `./actions/retire.md` | ``. `skills/do-work/actions/help.md`: one menu line after cleanup, `do-work retire [--older-than Nd]` then a short description in the same column layout. `_dev/tests/staged-skills-contract.sh`: `skills/do-work/actions/retire.md` in `core_files` right after `skills/do-work/actions/cleanup.md`.

### Test names (D-16: use exactly these)

- `internal/repositorymodel/area_map_test.go` (new): `TestParseAreaMapReadsBothTablesByTheParseContract` (header padding, backticks, comma split before strip, `none`, prose around the tables, optional request table), `TestParseAreaMapRefusesMalformedMaps` (one subtest per D-02 refusal), `TestAreaMapMapsRequestOnlyWhenEveryPrimeMatchesOrAssigned` (empty list unmapped, one unrowed value unmapped, assigned by the request table mapped, union of areas, archived prime name matches).
- `internal/repositorymodel/retired_records_test.go` (modify, new tests only): `TestRetiredRecordLinesRoundTripThroughTheSharedParser` (writer output parsed by `ParseRetiredRecords`: ids, `HasID`, `Lookup` path and commit; a title with a backtick and ` — `; a sentence containing ` — `; a line with no sentence), `TestRetiredRecordsLookupReadsPathAndBatchCommit` (two batches; a line above any heading has no commit; a hand-written line with no path is found but not showable).
- `internal/cleanup/retire_test.go` (new): `TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason`, `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks`, `TestShowPrintsRetiredRequestByteForByteFromGit`, `TestRetireHoldsURForEveryUnsafeCondition`, `TestRetireRefusesUnreadableInputsAndInvalidAreaMap`, `TestRetireCommitRollsBackWhenAnyDeleteFails`, `TestRetireCommitRefusesWhenPlanChangesBeforeMutation`, `TestRetireUsageRefusesBadFlags`. Drive `retire` and `show` through `commandruntime.NewRuntime(&output, Handlers())` as `cleanup_commands_test.go` does, so the RED run shows an unknown command, not a compile error. Each test's comment names the failure it pins.

**The RED fixture (`TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason`).** A git repo (`cleanupRepository`) with `docs/product-requirements/areas.md` holding rows `alpha` (prime `src/alpha/prime-alpha.md`, `covered`) and `beta` (prime `src/beta/prime-beta.md`, `not covered`), and these archived URs, each with an `input.md` and completed REQs whose `completed_at` the injected clock places as stated:
- `do-work/archive/UR-001/` — REQ-001 (`prime_files: [src/alpha/prime-alpha.md]`), 90 days old → **eligible**.
- `do-work/archive/UR-002/` — REQ-002 (`prime_files: [src/beta/prime-beta.md]`), 90 days old → `RETIRE-HELD-NOT-COVERED` naming `beta`.
- `do-work/archive/UR-003/` — REQ-003 (alpha), 5 days old → `RETIRE-HELD-TOO-RECENT`.
- `do-work/archive/hold/UR-004/` — REQ-004 (alpha), 90 days old → `RETIRE-HELD-IN-HOLD-FOLDER`.
- `do-work/archive/UR-005/` — REQ-005 with no `prime_files`, 90 days old, not in the request table → `RETIRE-HELD-UNMAPPED`.
Run `retire --dry-run` and bare `retire`: both list exactly UR-001 as `RETIRE-ELIGIBLE` with the reasons above for the others, and HEAD, the index and every file are unchanged. Today: unknown command.

**The commit test (`TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks`)** uses the same fixture plus: a loose `do-work/archive/REQ-006-loose.md` with `user_request: UR-001` (completed, alpha, old), a `## What` paragraph in REQ-001 that wraps over two lines and has two sentences, and `docs/guide.md` with `[the old REQ](../do-work/archive/UR-001/REQ-001-x.md#lessons-learned)` and `[its UR](../do-work/archive/UR-001/)`. After `retire --commit`: exactly one new commit; `do-work/archive/UR-001/` and `REQ-006-loose.md` are gone from disk and from HEAD; `do-work/archive/retired.md` parses back to exactly UR-001, REQ-001, REQ-006, its heading names the previous HEAD, and REQ-001's line ends with the first sentence joined onto one line; `docs/guide.md` reads `[the old REQ](../do-work/archive/retired.md#req-001)` and `[its UR](../do-work/archive/retired.md#ur-001)`, and each anchor exists in `retired.md`; every file under `queue/`, `working/`, `user-requests/` and `archive/hold/` is byte-identical to before; no finding's `next_argv` contains `--commit`.

**`TestRetireHoldsURForEveryUnsafeCondition`** has one subtest per remaining D-03 code, each on a fixture where only that condition stops an otherwise eligible UR: `UR-RECORD` (no `input.md`; and a second `input.md` for the same id in `user-requests/`), `MEMBER-NOT-ARCHIVED` (a completed member in `queue/`), `MEMBER-OPEN` (a `failed` member in the folder), `MEMBER-ELSEWHERE` (a REQ in the folder naming another UR), `ID-COLLISION`, `ALREADY-RETIRED`, `NO-COMPLETION-TIME` (no members; a member without `completed_at`), `CANCELLED-DEPENDENCY` (a cancelled member named in a pending queue REQ's `depends_on`), `FAILED-ORIGINAL` (a member with `addendum_to` naming a failed REQ elsewhere in the archive), `UNCOMMITTED` (an untracked file; a modified file; an ignored file under a `.gitignore` rule), `ASSET-LINK` (a Markdown image of `../do-work/archive/UR-001/assets/shot.png`; an HTML `src=` to it), `CODE-REFERENCE` (a tracked `scripts/check.sh` containing `do-work/archive/UR-001/`). Each subtest asserts its code and that the UR is not `RETIRE-ELIGIBLE`.

**`TestRetireRefusesUnreadableInputsAndInvalidAreaMap`**: subtests for a missing area map (`RETIRE-AREA-MAP-MISSING`, `next_argv` names `baseline-areas`), a map with a bad `State` (`RETIRE-AREA-MAP-INVALID`), `do-work/archive/retired.md` as a directory (`RETIRE-INPUT-UNREADABLE`), a damaged REQ record elsewhere in the tree (`RETIRE-INPUT-UNREADABLE`); each leaves HEAD and the files unchanged, also with `--commit`.

**`TestRetireCommitRollsBackWhenAnyDeleteFails`** sets `beforeRetireDelete` to fail on the second file: the result is a transaction failure, `retired.md` is absent (or unchanged when it existed), every file is back, HEAD is unchanged and the index is empty. **`TestRetireCommitRefusesWhenPlanChangesBeforeMutation`** sets `afterRetirePlan` to add a pending queue REQ naming UR-001: `RETIRE-PLAN-CHANGED`, nothing changed.

## Order of work

1. RED commit, tests only. They must fail by assertion. If a missing symbol (`ParseAreaMap`, `Lookup`, the `Format*` writers, the test seams) stops compilation, add only an empty stub that lets the tests compile and fail on their checks, and say so. Record the failure text; the retire tests should show the unknown-command refusal.
2. GREEN commit (or a few): the source and prose changes above.

## Rules

- Write only the 14 files in the REQ's `## Scope` list. A needed file outside it goes under `## Scope changes` with the reason (for example a second test file if `retire_test.go` grows past what a reader can follow).
- Do not edit `VERSION`, any `CHANGELOG.md`, any lessons file, `skills/do-work/actions/cleanup.md`, or any `do-work/` path except your hand-back and progress log. Nothing under `/Users/t2/.claude/` is ever edited.
- Commit by exact path (`git add <paths>`); never `git add -A` or `git commit -a`. Subjects start with `[REQ-776]`. End each message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Never push, merge, or run the repository gate `_dev/tests/maintainer-verify.sh` (the integrator runs it). Never run `do-work-cli retire --commit` or `cleanup` against the real repository; only against throwaway fixtures. Never run a repository-wide `git worktree prune`. Do not ask the user a question: an open choice becomes a decision (D-19 onward) in the hand-back.

## Verify in the worktree

1. `cd skills/do-work/tools/do-work-cli`: `gofmt -l internal` prints nothing; `go vet ./internal/repositorymodel/... ./internal/cleanup/...` is clean; `go test -count=1 ./internal/repositorymodel/... ./internal/cleanup/...` passes (record the time); `go build ./...`. A 30-second per-file budget that fails once under load is rerun once and both runs are recorded.
2. From the worktree root: `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/staged-skills-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, `git diff --check`.
3. The GREEN probe: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-776-probe.sh`, run with your worktree as the current directory, prints `REQ-776 probe PASS (...)`. It fails at base by design (no `retire_test.go`, so its first check stops it).
4. `git diff --stat main...HEAD` lists only files in the REQ's Scope; `git status --short` shows no stray file.
5. Walk the Red-Green Proof once by hand on a throwaway repo under `$TMPDIR` holding the RED fixture: from the worktree root run `bash skills/do-work/tools/do-work-cli.sh --repo-root <dir> --format json retire --dry-run`, then `... retire --commit`, then `bash skills/do-work/tools/do-work-cli.sh --repo-root <dir> --format text show REQ-001` and compare with `git -C <dir> show HEAD~1:do-work/archive/UR-001/REQ-001-x.md` (`cmp` prints nothing), and `... --format json cleanup --dry-run` on a fixture with nothing to retire and no runs (no finding names retire). Record the relevant lines. If an argv differs from this, use the real one and say so.

## Hand-back headings (write to the hand-back file)

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — the RED failure text after commit 1, the pass after the GREEN commit; the probe failing at base and passing at your tip.
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in `git diff --stat`).
- `## Decisions` — D-19 onward (D-01 to D-18 are taken), each marked DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — title "Retire Removes Old Covered Requests From the Archive" (check no earlier entry uses it), and a "What changes for an installed copy" paragraph: a new `do-work retire` action and `do-work-cli retire [--older-than Nd] [--dry-run] [--commit]` remove archived UR folders whose REQs are all finished, older than the limit, and mapped to `covered` areas in `<project-root>/docs/product-requirements/areas.md`; each removal leaves one line per id in `do-work/archive/retired.md` and one commit; repo docs that linked a removed REQ point at its line; nothing is removed without `--commit`, and a repo with no area map gets a refusal that names `baseline-areas`; `do-work-cli show REQ-NNN` prints a removed file from git.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read.

## Integration seams

| Seam | What you report |
| --- | --- |
| REQ-780 (cleanup routes "delete old requests" to retire) is queued behind you and edits `skills/do-work/actions/cleanup.md` and `skills/do-work/SKILL.md`. | You add only the `argument-hint` token and one routing row in `SKILL.md`, and do not touch `cleanup.md`. Report the exact `SKILL.md` lines you changed so REQ-780 adds its trigger words to your row. |
| REQ-782 (claim and board use shared rules) integrates beside you. It edits `internal/requestmodel/request_model.go` (adds a dependency-binding field on `RequestRecord`), `internal/nextselection/next_selection.go`, `internal/requeststate/state_plan.go`, the board's `verify.go`, and adds `internal/cleanup/worktree_dirty_parity_test.go`, which runs a fixture against `worktreeDirtyPaths`. | You change none of those files and do not change `worktreeDirtyPaths`'s signature or behavior; you only call it. You read `RequestRecord.DependsOn`, which REQ-782 keeps. Report the package names your new files add to `internal/cleanup`. |
| REQ-779 (work close step edits the rule's baseline home) and REQ-774 (triage remedies state their condition) are prose REQs in `skills/do-work/actions/work-review-reference.md` and `skills/do-work-toolbox/actions/validate-feedback.md`. | No shared file; report `none` unless you touched either. |
| REQ-777's parser and fixture blocks; REQ-778's readers. | Report the byte comparison of both marked fixture blocks with the board's copies (the probe checks it). Confirm that `ParseRetiredRecords` returns the same ids for every existing test input. |
| `SKILL.md`, `help.md` and the new action are read by router-budget checks. | The `instruction-reading-volume.py`, `contract-regressions.sh` and `staged-skills-contract.sh` results. |

## Notes for the integrator (the builder does nothing about these)

- **Release:** the integrator writes `CHANGELOG.md`, its byte-identical mirror `skills/do-work/CHANGELOG.md` and `VERSION` (patch from the then-current version). Impact is `impact-user-visible`.
- **Pre-flight probe:** `do-work/runs/work-2026-12-03-222020/REQ-776-preflight-probe.sh` (9 existing CLI tests by name in `repositorymodel` and `cleanup`; green at `11644f20`, about 3 s warm). **GREEN probe** (`-- --probe-file`): `do-work/runs/work-2026-12-03-222020/REQ-776-probe.sh`; it asserts a PASS line for each of 13 new and 6 kept tests, compares both fixture blocks with the board's, and checks the routing.
- **Reader sweep at integration (REQ-778 lesson):** if a sibling landed a new reader of `retired.md` or of the area map while this REQ was building, check it against D-08 and D-02 before merging.
- **This repo has no area map,** so `retire` refuses here by design (E12); do not create one to try it.

Your final message: under 2000 characters. State the branch tip hash, the files changed, the new API names, the RED failure line, the verification results, and anything the integrator must decide.
