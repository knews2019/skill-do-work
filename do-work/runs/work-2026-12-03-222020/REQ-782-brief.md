# Builder brief for REQ-782 — deferred claims and hidden worktree edits

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-782-claim-and-board-use-shared-rules`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-782-claim-and-board-use-shared-rules`. The coordinator creates it from main HEAD immediately before dispatch.
- Read the current REQ, including D-01–D-04 and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-782-claim-and-board-use-shared-rules.md`. The verbatim source is `do-work/user-requests/UR-203/input.md`.
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-782-handback.md`.
- Append a `<UTC> <phase> <command>` line before and after any command expected to run for more than a minute to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-782-progress.log`.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. Both REQ primes, including `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` as linked by the maintainer's board prime. Read the CLI's Scoped command contracts on selection and gate deferral in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`.
3. The REQ's Exploration pointers, archived REQ-771 D-08 and REQ-772 D-07 and both archives' Lessons Learned. Read the applicable lessons from REQ-505 (entry-point coverage), REQ-658 (one shared core and backticked scope), and REQ-693 (owned links).
4. Read the dropped lessons by family. In the CLI satellite, use `guard-on-one-entry-path`, `cross-module-fact-handoff` and `canonical-worktree-cleanup`. In the board satellite, use `paired-predicate-drift` and `unknown-reads-as-clean`.

## Commit 1 — RED, tests only

Use these exact top-level names from D-04. Run the new claim and board tests individually on base and record their failing assertions. The canonical cleanup fixture is a control and should already pass. Reuse the existing real-repository helpers.

- `TestClaimExplicitGateDeferredParentWaitsForRepair` in `internal/requeststate/state_plan_test.go`. Use the real claim handler with a pending repair and queued parent carrying `gate_deferred: true` and `depends_on: [<repair-id>]`. Run a real explicit claim and require `CLAIM-DEPENDENCY-FAILED`, unchanged queued parent bytes and no working file or checkpoint claim. In independent fixtures, prove the default refusal, ordinary explicit bypass, and successful explicit claim of a deferred parent with a completed repair. RED must fail because explicit claim accepted the deferred parent. Keep the existing selection regression green.
- `TestWorktreeDirtyPathsMatchesHiddenFlagFixture` in `internal/cleanup/worktree_dirty_parity_test.go`. Create real linked Git worktrees and run `WorktreeDirtyPaths` for the shared matrix below. Check the dirty path and flag tag for dirty cases, and empty results for clean cases.
- `TestVerifyMatchesHiddenFlagFixture` in `queue-kanban/verify_test.go`. Use a real linked builder checkout whose branch is merged and whose REQ is archived, following `TestVerifyDoesNotAdvertiseADirtyMergedWorktreeAsFixable`. Run `runVerifyProbes` on the same matrix. Dirty rows must emit a non-fixable uncommitted-work finding for that checkout. Clean rows must emit fixable finished residue. In the owned-link control, create a configured symlink to the same path under the main tree and check that it stays clean. RED must fail because the board classifies the hidden edit as clean.
- `TestVerifyReportsUnreadableWorktreeIndexFlags` in the same board file. Build another clean, finished merged fixture. Use a Git wrapper in `t.TempDir()` (prepend to PATH with `t.Setenv`) that delegates to the real Git except when invoked for the linked checkout's `ls-files -v -z`, where it exits nonzero. Require a present, unknown, non-fixable finding and a skipped removability probe naming both `git ls-files` and the checkout. The status command still succeeds. Use the existing skipped-probe assertion.

### Shared flag fixture (D-02 and D-03)

Embed the table below byte-for-byte in both test files, including its marker lines. Both tests read these rows directly. Verify the actual `git ls-files -v -z` tag before each assertion and keep only the chosen fixture condition in each checkout. Verify that porcelain status is empty for the hidden-flag rows. Use a tracked filename with a space so any accidental field splitting is visible. Apply the two flags in separate commands for lowercase `s`. For absent skip rows, leave the file absent with its skip-worktree bit set. The current cleanup sparse fixture shows how to reproduce a real sparse gap.

```go
// hidden-flag-fixture:begin
var hiddenFlagFixture = []struct {
	name         string
	tag          string
	worktreeFile string
	wantDirty    bool
}{
	{"ordinary-clean", "H", "unchanged", false},
	{"assume-unchanged-edited", "h", "edited", true},
	{"assume-unchanged-present", "h", "unchanged", true},
	{"assume-unchanged-deleted", "h", "missing", true},
	{"skip-worktree-present", "S", "unchanged", true},
	{"skip-worktree-missing", "S", "missing", false},
	{"both-flags-present", "s", "unchanged", true},
	{"both-flags-missing", "s", "missing", false},
	{"owned-link-only", "H", "owned-link-only", false},
}

// hidden-flag-fixture:end
```

For the owned-link row, leave the tracked file unchanged. Make the configured symlink the only extra worktree path in both fixtures. The board test should check the report category and Fixable field for each row so the probe verifies the user-facing result as well as the predicate.

## Commit 2 — GREEN, implementation

- In `requestmodel.RequestRecord`, add `DependenciesBinding(explicit bool) bool` with REQ-771 D-08's existing expression and rationale. Replace the inline expression in `nextselection` and use the method in `validateTransition`'s claim branch after provenance validation. Reuse the typed, normalized gate flag. Leave the existing dependency graph checks and their messages in their owners.
- In `worktreeHasUncommittedWork`, keep the board's existing read-only status check and owned-link filter. When they would return clean, run `git --no-optional-locks -C <checkout> ls-files -v -z`. Split NUL records at the first space. Follow D-03's tag and absence cases, with `Lstat` for skip-worktree paths. Match cleanup's conservative behavior when presence is uncertain. Use the existing error route if the Git read fails. Reference `cleanup.WorktreeDirtyPaths` by source path and point to the parity test in a comment beside the flag predicate.
- The Scope list is the production and test file manifest. Put any necessary extra path and its reason in Scope changes. Put unrelated findings in Discovered Tasks.

## Verify before hand-back

1. In `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/requestmodel/... ./internal/nextselection/... ./internal/requeststate/... ./internal/cleanup/...` and `go vet` on the same packages. Run `go test -count=1 -run '^TestFreshExplicitDeferredParentWaitsForItsRepair$' ./internal/lifecycleadvance/` for the existing selection behavior.
2. In `skills/do-work-board/tools/queue-kanban`, run `go test -count=1 .` and `go vet .`. Run `gofmt -l` on changed Go files in both modules. Record runtimes. If a 30-second per-file budget fails once under load, rerun it once and report both runs.
3. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check`. Review the branch diff and exact file list. Record the test probe's elapsed time and PASS lines using the absolute path below with the worktree as CWD.

Commit by exact path with subjects starting `[REQ-782]`. End both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Keep the branch local. Up to three builders share this run. The repository gate `_dev/tests/maintainer-verify.sh`, merge and release belong to the integrator. Leave `VERSION`, changelogs, every other `do-work/` path, `/Users/t2/.claude/` and board build outputs out of your changes. Use D-05 onward for any open choice and continue unattended.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — assertion failures on RED and passes on GREEN, including probe output and the root causes.
- `## Verification` — commands, results, elapsed times and any retry.
- `## P-A-U` — PLAN, APPLY, UNIFY, including exact branch diff checks.
- `## Decisions` — D-05 onward, using DECIDE & STATE or ESCALATE with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a short “What changes for an installed copy” paragraph describing the deferred claim refusal and board finding.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Sibling | Seam to check |
| --- | --- |
| REQ-773 | It may edit `internal/cleanup/worktree_lifecycle.go` for `worktree remove`, in the same source file as the canonical `WorktreeDirtyPaths` reader tested here. It also works in `cleanup_linked_worktrees.go`. REQ-782 adds a separate cleanup test file. Rerun parity after both land. |
| REQ-777 | `queue-kanban/allocate.go` and its tests are in the same module as `verify.go`. Its hand-back lists distinct paths. Run the board suite with both changes present. |
| REQ-781 | `internal/cleanup/` is shared at the package level. Its hand-back lists Pass 4 source and tests, distinct from REQ-782's parity file. Run the cleanup suite with both changes present. |
| REQ-777 and REQ-781 | Both edit `internal/repositorymodel/repository_model.go`. Keep the retired ID allocator and run-manifest evidence changes in the integrated snapshot. REQ-782 reads that snapshot through the existing claim and selection paths. |
| REQ-778 | Later dependency and board readers may touch the same downstream logic. Keep claim binding separate from resolution of a retired dependency and keep the flagged-file probe scoped to worktree removability. |

## Notes for the integrator

- The integrator picks the patch version at finalization and writes the root changelog, its installed mirror and version metadata.
- Focused baseline — `do-work/runs/work-2026-12-03-222020/REQ-782-preflight-probe.sh` passed ten named tests at `07599cda` in 5.83 s and again in 4.92 s while main advanced from `d2004e9f` to `600059b9` with run-artifact changes. The coordinator records pre-flight after the repository gate.
- GREEN probe — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-782-probe.sh`. Pass it via `-- --probe-file` for the test gate. On base it failed as expected because the canonical fixture file was absent. On the builder tip it compares the two fixture blocks and requires four named test passes within the focused probe budget.

Return the branch tip, RED and GREEN results, verification and anything the integrator needs to resolve.
