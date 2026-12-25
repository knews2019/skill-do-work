---
id: REQ-885
title: 'Two tests no longer fail just because the computer is busy'
status: completed
created_at: 2026-12-25T18:12:41Z
user_request: UR-253
domain: testing
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-883, REQ-884]
batch: fewer-stops-follow-ups
claimed_at: 2026-12-25T18:38:54Z
route: B
commit: 407bb6eb5e45f92c7298aa5e6cdaa08de6afacb3
heavy_verified_at: 2026-12-25T19:20:50Z
heavy_verified_revision: a15854b21b3ea07fb4b25724a914305e94dc4afa
kb_status: pending
write_set:
  - skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go
  - skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go
  - skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go
  - skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go
  - skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go
  - skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go
  - skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go
  - _dev/tests/update-script-behavior.sh
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-25T18:45:43Z
  basis:
    - Route B
    - 4-file write set
    - 2 subsystems involved
    - 2 acceptance criteria
    - performance instrumentation
    - full-suite verification
dispatch_at: 2026-12-25T18:47:16Z
builder_handback_at: 2026-12-25T18:55:13Z
integration_at: 2026-12-25T18:55:15Z
review_at: 2026-12-25T19:14:48Z
completed_at: 2026-12-25T19:21:29Z
release_at: 2026-12-25T19:21:29Z
---
# Two Tests No Longer Fail Just Because the Computer Is Busy
## What
The test file `run_scope_capacity_test.go` runs clearly faster, and the updater test waits longer than 2 seconds for its own small web server. Then both pass when other sessions use the computer too.

## Why
During UR-251 (fewer stops for the user) the full test run needed five tries. All tests in the slow file passed each time, but the file went over its 30-second limit. The updater test failed once because its web server did not answer in time. Each false failure costs a new full run of about five minutes.

## Context
The slow file is `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go`:
- `do-work/test-durations.tsv` shows 18 to 20 seconds on most runs from 22 to 24 December, and 31 to 39 seconds on four busy runs of 25 December.
- Measured alone on 25 December at 20:10 with a load of 2 to 4: 27 tests, all green, 25 seconds. No single test is slow, the longest takes 2 seconds.
- The time goes into starting programs. The file has 33 places that make a new Git repository, and each one costs three Git calls before the test begins, and then a commit. It has 83 places that start the CLI program.

The updater test is `_dev/tests/update-script-behavior.sh`, function `start_archive_server`. Its loop makes 100 checks with a pause of 0.02 seconds, so it gives up after about 2 seconds with `archive fixture server did not start`. It failed at a load above 50 and passed on the next run.

Two lessons in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` cover exactly these cases. Read these two with `grep`:
- `fixture-cost-is-subprocess-spawning`: build each start repository once in `TestMain` and copy it for every test. It also names three traps.
- `fixed-wait-under-parallel-load`: a wait that ends when the event comes costs nothing, so give it a generous limit. That fix used 15 seconds.

## Detailed Requirements
- `run_scope_capacity_test.go` takes clearly less time on the same computer. No number was given. About half of today's time, so about 12 seconds, is the working target: busy runs took up to twice the normal time.
- The updater test gives its web server more than 2 seconds. It still goes on as soon as the server is ready, and it still fails with a clear message when the server never starts.

## Constraints
- Every check in both tests stays.
- The 30-second limit for a test file stays. Moving tests into another file, only to get under the limit, does not count as faster.
- The user asked for the capture only. Nothing is built by it.

## Builder Guidance
Measure first, then change the biggest cost. The setup helpers are in `queue_commands_test.go` and `advance_commands_test.go`, so a fix there helps the whole package. Running these tests in parallel probably does not help: `_dev/tests/run-go-tests-with-budget.sh` adds up the time of each test.

15 seconds for the web server is a good start. Stay below the 120 seconds after which the server ends itself.

## Red-Green Proof
**RED prompt/case:**
1. `go test ./internal/lifecycleadvance/ -count=1 -v` in `skills/do-work/tools/do-work-cli`, and add up the tests of `run_scope_capacity_test.go`. Measure the old and the new version in turn on a calm computer.
2. Start the updater test with a web server that writes its address only after 3 seconds.
**Why RED now:** The file needs about 25 seconds, and the updater test gives up after about 2 seconds.
**GREEN when:** The file needs about 12 seconds with the same tests, and the late server is accepted. A server that never writes its address still makes the test fail. The normal test run and the `updater` part are green.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. Matches `skills/do-work/tools/do-work-cli/` and `prime-do-work-cli.md`. The two matching bullets (`fixture-cost-is-subprocess-spawning`, `fixed-wait-under-parallel-load`) were read directly under touch-conditional Lessons Discipline.
- `_dev/primes/lessons-shell-commands.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. Matches `_dev/tests/update-script-behavior.sh`.

## Full Context
See `do-work/user-requests/UR-253/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Read `prime-do-work-cli.md`, `lessons-do-work-cli.md` (`fixture-cost-is-subprocess-spawning`, `fixed-wait-under-parallel-load`), `prime-shell-commands.md`, `prime-releases.md`, and crew rules (`general`, `coding-guardrails`, `testing`, `go-style`, `shared-principles`). Approach: (1) batch per-path `git ls-files` and `git status` queries in `internal/gittransaction/git_transaction.go` and `exact_commit.go`, skip redundant `indexIsEmpty` when batched preflight status is empty, avoid re-checking `committableChangedPaths` for targets already verified via `git status` in `changedTargets`, skip `merge-base` in `ownCommitID` when `headBefore` is a direct parent of `id` or `id == headAfter`, and return early before `BlobPrefixFromOrigin` in `internal/markdownlinks/move_rewrites.go` when no external Markdown files are tracked; (2) build one shared template-free Git repository (with empty `.git/hooks`) lazily in `internal/lifecycleadvance/advance_commands_test.go` (cleaned up in `TestMain` and pinned in `TestAdvanceCLIBinaryTempDirCleanup`), copy it in `newAdvanceQueueRepository`, and run `runScopeJSON` in-process via `commandruntime.NewRuntime` while keeping `TestContinuationFromOlderReleaseFailsWithUsage` on `advanceCLIBinary`; (3) raise `start_archive_server` timeout in `_dev/tests/update-script-behavior.sh` from ~2s to a 15s `$SECONDS` deadline with early exit if the server dies and cleanup on timeout.
- [x] **[APPLY]:** Implemented all planned changes across the 8 declared files on `worktree-agent-REQ-885-two-tests-survive-a-busy-computer` (`37bd1908f`), merged into `main` as `407bb6eb5` (`327f78d6a..407bb6eb5`).
- [x] **[UNIFY]:** Ran `git diff --stat` and `git diff --check` (8 declared files, +288/-76, zero debug artifacts or whitespace issues), `gofmt -l`, `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `GOOS=windows GOARCH=amd64 go vet`, `go test -race -count=1 ./internal/gittransaction ./internal/markdownlinks`, `go test ./internal/lifecycleadvance/ -count=1 -v -json`, and `bash -n _dev/tests/update-script-behavior.sh`. Verified each changed file (`git_transaction.go`, `exact_commit.go`, `git_transaction_test.go`, `move_rewrites.go`, `advance_commands_test.go`, `queue_commands_test.go`, `run_scope_capacity_test.go`, `_dev/tests/update-script-behavior.sh`).
*Source: do-work capture-request: 1) code-review without a scope must not resume a review that is active in another session. 2) Remove the two leftover lines about asking for the request size: review-work.md:371 and capture.md:268. 3) Make run_scope_capacity_test.go faster and give the updater test more than 2 seconds for its web server.*

---

## Triage

**Route: B** - Medium

**Reasoning:** The goal is clear and sibling packages already establish the `TestMain` fixture-template pattern, but we need to measure where `run_scope_capacity_test.go` spends time across `lifecycleadvance` helpers before choosing the exact edits alongside the updater server wait in `_dev/tests/update-script-behavior.sh`.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Baseline measurement of `go test ./internal/lifecycleadvance/ -count=1 -v -json` on a calm machine:
- `run_scope_capacity_test.go`: **25.14s** across 27 top-level tests (longest: `TestTargetedSerialContinuationReachesDone` at 2.06s, `TestDeferredParentsDoNotCountInSelectionEstimates` at 1.88s, `TestTargetedURReplayAdmitsFoldedGateRepair` at 1.74s).
- `finalization_gate_test.go`: 9.21s; `evidence_gates_test.go`: 8.02s; `queue_commands_test.go`: 7.12s; total package ~60s.

Subprocess cost breakdown measured directly:
- `newAdvanceQueueRepository` (`33x` in `run_scope_capacity_test.go`, each running `git init -q` + 2 `git config`): **1.08s** vs **0.04s** for copying a template-free Git repo built once (matches the `TestMain` template pattern in `internal/finalization/finalization_commands_test.go` and `internal/publication/publication_commands_test.go`, including recreating empty `.git/hooks`). Note: `advance_commands_test.go` has `TestAdvanceCLIBinaryTempDirCleanup`, which re-executes the test binary under a private `TMPDIR` and asserts zero residue on exit, so any shared git template temp dir must be initialized lazily or registered for cleanup in `TestMain`.
- `runScopeJSON` (`83x` `exec.Command(advanceCLIBinary(t), ...)` spawns): **~0.86s** process-spawn overhead. Running `runScopeJSON` in-process via `commandruntime.NewRuntime(&output, Handlers()).Run(...)` runs the identical runtime, flag parsing, JSON rendering, and exit-code path while `TestContinuationFromOlderReleaseFailsWithUsage` and the sibling test files keep testing the compiled CLI binary seam.
- **Largest cost (>80% of runtime, ~21s of 25.14s):** tracing `TestTargetedSerialContinuationReachesDone` recorded **160 `git` subprocess calls (2,116ms)** in one test, and tracing a single `advance` claim recorded **27 `git` subprocess calls (~365ms each)**:
  - `internal/gittransaction/git_transaction.go`: `inspectTargets` runs `git ls-files --error-unmatch` once per path (3 calls -> 1 batched `git ls-files -z -- <paths...>`). `ExecuteTransaction` preflight, `changedTargets`, and `committableChangedPaths` each loop `targetIsDirty` (`git status --porcelain=v1 -z --untracked-files=all -- <path>`) once per path (9 calls -> 2 batched calls, skipping `committableChangedPaths` re-checks for ordinary targets already verified by `changedTargets`, and skipping `indexIsEmpty` when the preflight batched `status` returned empty output since all staged changes surface in porcelain v1 status).
  - `internal/gittransaction/exact_commit.go`: `CommitExactPaths` loops `targetIsDirty` per path (batch into one query), and `ownCommitID` runs two `git merge-base --is-ancestor` calls on every normal commit even when `headBefore` is a direct parent (`%P`) of `id` and `id == headAfter`.
  - `internal/markdownlinks/move_rewrites.go`: `PlanMoveRewrites` calls `BlobPrefixFromOrigin` (`git remote get-url origin`) even when `git ls-files -z -- *.md :(exclude)do-work/**` returns empty output.
- Cutting 27 -> ~14 `git` calls per claim (~48% reduction) plus template cloning and in-process `runScopeJSON` targets ~10–12s for `run_scope_capacity_test.go` while also speeding up the rest of `do-work-cli`.

Updater server wait in `_dev/tests/update-script-behavior.sh`:
- `start_archive_server` (lines 281–291) polls `100` times with `sleep 0.02` (~2s total) and prints `archive fixture server did not start` without calling `stop_archive_server` on failure. Raising the wait to a 15-second `$SECONDS`-based wall-clock deadline (well below the server's 120s self-exit), exiting early if the server process dies, and calling `stop_archive_server` on timeout satisfies `fixed-wait-under-parallel-load`.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (modify) — add lazy shared git repository template built once (with an empty hooks directory), cleaned up in `TestMain`, and cover its cleanup in `TestAdvanceCLIBinaryTempDirCleanup`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modify) — clone the shared git template in `newAdvanceQueueRepository` via `os.CopyFS`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modify) — execute `runScopeJSON` in-process through `commandruntime.NewRuntime` and `Handlers()` while leaving `TestContinuationFromOlderReleaseFailsWithUsage` on the compiled CLI binary
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modify) — batch per-path `git ls-files` and `git status` queries, avoid redundant `indexIsEmpty` when batched preflight status is empty, and avoid re-running `git status` in `committableChangedPaths` for paths already checked by `changedTargets`
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modify) — batch `CommitExactPaths` dirty check and skip redundant `git merge-base` calls in `ownCommitID` when `headBefore` is a direct parent of `id` or `id == headAfter`
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go` (modify) — add focused unit tests for batched `parseDirtyTargets` (exact file, rename/copy, child path under target, sibling prefix non-match)
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modify) — skip `BlobPrefixFromOrigin` (`git remote get-url origin`) when there are no tracked Markdown files outside `do-work/`
- `_dev/tests/update-script-behavior.sh` (modify) — replace the 2-second poll count in `start_archive_server` with a 15-second deadline, stop early if the server process exits, and stop the server on timeout

**Files I will NOT touch:**
- `_dev/tests/run-go-tests-with-budget.sh` — the 30-second per-file budget stays unchanged
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` test assertions or test-file boundaries — all 27 tests and all checks stay in this file
- `skills/do-work/tools/do-work-cli/internal/requeststate/` — no changes needed there to hit the target

**Acceptance criteria (restated from REQ):**
- [ ] `run_scope_capacity_test.go` runs clearly faster on the same calm machine (target ~12s, down from ~25s) with all 27 tests and all assertions kept in the same file and the 30-second budget unchanged
- [ ] `_dev/tests/update-script-behavior.sh` `start_archive_server` accepts a web server that writes its URL after 3 seconds, continues immediately once ready, and still fails with a clear message when the server never writes its address
- [ ] Full `do-work-cli` tests (`go test -count=1 ./...`), `go vet ./...`, `_dev/tests/maintainer-verify.sh`, and the `updater` heavy lane are green

## Pre-Flight

**Git:** ✓ Clean after removing local `lifecycleadvance.test` profiling binary (untracked prior-run handbacks under `do-work/runs/work-2026-12-25-092740/` preserved untouched)
**Tests baseline:** ✓ All passing (`go -C skills/do-work/tools/do-work-cli test -count=1 ./internal/gittransaction ./internal/markdownlinks`)
**Dependencies:** ✓ Installed

*Checked by work action*

## Decisions

- **D-01 (DECIDE & STATE):** Batch redundant per-path `git` subprocesses in `internal/gittransaction/` and skip unnecessary `git` queries in `internal/markdownlinks/move_rewrites.go` and `exact_commit.go` in addition to cloning the fixture repo in `lifecycleadvance`. Reasoning: direct measurement showed `newAdvanceQueueRepository` (`33x git init` + 2 `git config`) accounted for only ~1.1s and `83x` CLI binary spawns only ~0.9s out of 24.4s, whereas ~80% of runtime came from 27 `git` subprocesses per `advance` claim; batching those calls cuts per-claim `git` spawns in half and speeds up both `run_scope_capacity_test.go` and real CLI execution.
- **D-02 (DECIDE & STATE):** Execute `runScopeJSON` in-process through `commandruntime.NewRuntime(&output, Handlers())` while keeping `TestContinuationFromOlderReleaseFailsWithUsage` (and all sibling `lifecycleadvance` test files) on `advanceCLIBinary`. Reasoning: exercises the exact same runtime, flag parser, JSON renderer, and exit codes while avoiding 83 duplicate CLI subprocess launches and preserving compiled-binary seam coverage.
- **D-03 (DECIDE & STATE):** Use a 15-second `$SECONDS` deadline in `start_archive_server` (`_dev/tests/update-script-behavior.sh`) with an early `kill -0` exit check and `stop_archive_server` cleanup on timeout. Reasoning: matches the `fixed-wait-under-parallel-load` lesson and Builder Guidance (well below the server's 120s self-exit), keeps normal runs fast, fails immediately if the server crashes, and prevents leaking a hung background server on failure.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)
- `_dev/tests/update-script-behavior.sh` (modified)

**What was done:** Batched per-path `git ls-files` and `git status` queries in `gittransaction`, eliminated redundant `indexIsEmpty`, `committableChangedPaths` status re-checks, self/direct-parent `merge-base` checks, and unchanged post-commit index listings, and short-circuited `PlanMoveRewrites` before `BlobPrefixFromOrigin` when no external Markdown files are tracked. Added a lazily created shared Git repository template in `lifecycleadvance` (cleaned up in `TestMain` and covered by `TestAdvanceCLIBinaryTempDirCleanup`), copied it in `newAdvanceQueueRepository`, and ran `runScopeJSON` in-process via `commandruntime.NewRuntime`. Raised `start_archive_server` in `_dev/tests/update-script-behavior.sh` from a ~2s fixed loop to a 15s deadline with crash detection and timeout cleanup. Read `lessons-do-work-cli.md` (`fixture-cost-is-subprocess-spawning`, `fixed-wait-under-parallel-load`, `#verify`) and `_dev/primes/lessons-releases.md` (whole satellite).

## Qualification

**Result:** PASS (merged range `327f78d6a..407bb6eb5`)
- `advance` `qualify`: satisfied, 0 findings (no debug artifacts, P-A-U boxes complete and verified against diff).
- `advance` `scope-drift`: satisfied, 0 findings (all 8 declared files touched; 0 undeclared touches).
- Direct diff check: confirmed substantive behavioral changes across all 8 files matching both REQ requirements and constraints (`run_scope_capacity_test.go` keeps all 27 tests and assertions under the unchanged 30s budget; `start_archive_server` raises its wait to 15s while returning immediately when ready and failing with cleanup when the server never starts).

## Testing

**Tests run:**
- Canonical repository gate: `bash _dev/tests/maintainer-verify.sh` (unpiped, exit 0, wall 151s: ShellCheck 279 files, `gofmt` 410 files, all contract probes, `queue-kanban` 448 tests slowest `verify_test.go:8.58s`, `do-work-cli` 1,254 tests slowest `exact_commit_test.go:28.20s`, `run_scope_capacity_test.go:12.80s` in `do-work/test-durations.tsv`; recorded in `green-gate` at `407bb6eb5e45f92c7298aa5e6cdaa08de6afacb3`)
- Focused `advance` probe: `go -C skills/do-work/tools/do-work-cli test -count=1 ./internal/markdownlinks` + `TestParseDirtyTargetsMatchesExactRenamedAndChildPaths` + `Test(AdvanceCLIBinaryTempDirCleanup|TargetedSerialContinuationReachesDone|FreshExplicitDeferredParentWaitsForItsRepair)` (exit 0)
- Race and cross-compile checks: `go test -race -count=1 ./internal/gittransaction ./internal/markdownlinks` (exit 0), `GOOS=windows GOARCH=amd64 go build ./...` and `GOOS=windows GOARCH=amd64 go vet ./internal/ownedprocess ./internal/gittransaction ./internal/toolboxcommands ./internal/heavyverification ./internal/markdownlinks` (exit 0)
- Calm head-to-head benchmark (`go test ./internal/lifecycleadvance/ -count=1 -v -json`): old `run_scope_capacity_test.go` 24.36s (package total 60.41s) → new 11.92s (package total 37.95s), all 27 tests green

**Result:** ✓ All passing (1,254 `do-work-cli` tests, 448 `queue-kanban` tests, all contract probes)

**Red-green validation:**
- `run_scope_capacity_test.go` calm runtime (`go test ./internal/lifecycleadvance/ -count=1 -v -json`): ✗ 24.36s before (25.14s earlier baseline; >30s under load) → ✓ 11.92s standalone / 12.80s inside full parallel `maintainer-verify.sh`, all 27 tests kept
- `_dev/tests/update-script-behavior.sh` `start_archive_server` with 3-second delayed server: ✗ `FAIL: archive fixture server did not start` (rc=1, empty URL) before → ✓ rc=0, URL read after 3s; immediate server returns immediately; crashed server fails in 0s; hung server fails cleanly after 15s (`archive fixture server did not start within 15s`) and cleans up its PID

**New tests added:**
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go`: `TestParseDirtyTargetsMatchesExactRenamedAndChildPaths`

**Existing tests updated (cross-REQ impact):**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (from REQ-783): extended `TestAdvanceCLIBinaryTempDirCleanup`'s child probe to also verify `advanceQueueRepositoryTemplate` lands under `privateRoot` and is cleaned up by `TestMain` on both pass and fail.

**Heavy verification plan:**
- Range: `327f78d6a64c38962a96f2baea3fb07f494010d4`..`407bb6eb5e45f92c7298aa5e6cdaa08de6afacb3`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — `_dev/tests/update-script-behavior.sh` matched subtree `_dev/tests`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — `_dev/tests/update-script-behavior.sh` matched subtree `_dev/tests`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — matched subtrees `_dev/tests` and `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — matched subtrees `_dev/tests` and `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtrees `_dev/tests` and `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtrees `_dev/tests` and `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Discovered Tasks

- **impact-user-visible** `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` already reaches 28–38s under parallel gate load in `do-work/test-durations.tsv` (28.20s in this run, 33–38s in earlier busy runs) and is now the slowest test file near the 30s budget → report only

## Review

**Overall: 96%** | 2026-12-25T19:13:31Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go:1370` (`TestParseDirtyTargetsMatchesExactRenamedAndChildPaths`): covers `parseDirtyTargets` on synthetic porcelain text without direct integration tests for a real `git mv` across batched targets, `committableChangedPaths`'s `needsStatusCheck` branch when an `ExistingDirtyTargetPaths` file is reverted to `HEAD`, or `PlanMoveRewrites` skipping `BlobPrefixFromOrigin` with no external tracked Markdown — `impact-negligible` → report only
- (Nit) `_dev/tests/update-script-behavior.sh:296-299` (`start_archive_server`): an early server exit reports `"did not start within 15s"` rather than distinguishing an immediate crash from a timeout — `impact-negligible` → report only
- (Nit) `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go:624-625` (`runAdvanceTempCleanupChild`): doc comment mentions only the CLI binary after adding the `advanceQueueRepositoryTemplate` check — `impact-negligible` → report only

### Domain Review

- **Testing (`testing.md`):** Red-green proof confirmed on both targets (11.73s calm / 12.80s parallel gate across all 27 `run_scope_capacity_test.go` tests; `start_archive_server` accepts 3s delay, breaks in 0s on crash, cleans up PID on 15s timeout), cross-REQ update to `TestAdvanceCLIBinaryTempDirCleanup` traced to REQ-783, compiled CLI binary seam preserved in `TestContinuationFromOlderReleaseFailsWithUsage` and sibling tests.
- **Go Style (`go-style.md`):** `gofmt -l .` and `go vet ./...` clean; imports grouped in three blocks; `%w` error wrapping; searchable multi-word names per `coding-guardrails.md` § 5; comments explain *why*.

**Acceptance:** Pass — Implementation and local integration verified (27 `run_scope_capacity_test.go` tests in 11.73s calm, targeted `gittransaction`/`markdownlinks`/`TestAdvanceCLIBinaryTempDirCleanup` green, `start_archive_server` verified for 3s delay, crash, and 15s timeout cleanup); `updater` heavy lane unassessed in review.
**Restatement sweep:** nothing redefined
**Suggested testing:** 2 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked:**
- Tracing actual `git` subprocess invocations before editing showed that >80% of `run_scope_capacity_test.go`'s 24.4s runtime came from 27 `git` calls inside every `advance` claim rather than `newAdvanceQueueRepository` (~1.1s) or CLI spawns (~0.9s). Batching per-path `git ls-files`/`git status` queries and removing no-op `indexIsEmpty`, `merge-base`, `diff-index`, and `remote get-url` calls cut `run_scope_capacity_test.go` from 24.36s to 11.92s calm (12.80s in parallel `maintainer-verify.sh`) and sped up the rest of `lifecycleadvance` and `do-work-cli`.
- Extending `TestAdvanceCLIBinaryTempDirCleanup` to exercise the new lazy `advanceQueueRepositoryTemplate` directly caught any risk of leaving shared fixture directories behind in `TMPDIR`.

**What didn't:**
- Relying on the initial fixture-setup hypothesis alone (`newAdvanceQueueRepository` template + in-process `runScopeJSON`) would have saved only ~2s out of 24.4s and missed the ~12s target completely.
- Skipping `currentHeadDespiteCancellation` in `commitStagedPaths` in favor of reading entry 0 of `git log -g` would have missed a `HEAD` advance made by a post-commit hook when `core.logAllRefUpdates=false`; keeping `currentHeadDespiteCancellation` avoided that edge case.

**Worth knowing:**
- In `internal/gittransaction`, `git status --porcelain=v1 -z --untracked-files=all -- <paths...>` reports every staged change (including force-added ignored files, staged deletions, and `assume-unchanged` staged edits), so empty stdout guarantees `diff --cached` is clean on those targets.
- `internal/gittransaction/exact_commit_test.go` is now the slowest test file in `do-work-cli` (28.20s in this run, 33–38s in earlier busy runs) and recorded under `## Discovered Tasks`.

## Orientation

`run_scope_capacity_test.go` now runs in about half its prior time (~12s calm, 12.80s in parallel full-gate runs) by reducing per-transaction Git subprocesses in `skills/do-work/tools/do-work-cli/` and reusing a shared Git fixture template and in-process runtime in `lifecycleadvance` tests; `_dev/tests/update-script-behavior.sh` now waits up to 15s for its fixture archive server to start and cleans up its process on timeout. Touched prime `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` spot-checked: all referenced paths still exist.

## Heavy Verification Plan

- Base revision: `327f78d6a64c38962a96f2baea3fb07f494010d4`
- Target revision: `407bb6eb5e45f92c7298aa5e6cdaa08de6afacb3`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — `_dev/tests/update-script-behavior.sh` matched subtree `_dev/tests`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — `_dev/tests/update-script-behavior.sh` matched subtree `_dev/tests`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — matched subtrees `_dev/tests` and `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — matched subtrees `_dev/tests` and `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtrees `_dev/tests` and `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtrees `_dev/tests` and `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target revision: `407bb6eb5e45f92c7298aa5e6cdaa08de6afacb3`
- Execution revision: `a15854b21b3ea07fb4b25724a914305e94dc4afa`
- `queue-kanban-javascript`: PASS (exit 0, 7s, executed — fingerprint_uncertain)
- `queue-kanban-browser`: PASS (exit 0, 48s, executed with `QUEUE_KANBAN_BROWSER="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"` — fingerprint_uncertain)
- `do-work-cli-integrations`: PASS (exit 0, 121s, executed — fingerprint_uncertain)
- `staged-skills`: PASS (exit 0, 35s, executed — fingerprint_uncertain)
- `updater`: PASS (exit 0, 73s, executed — fingerprint_uncertain)
- `installer`: PASS (exit 0, 41s, executed — fingerprint_uncertain)
