# REQ-782 builder hand-back

The branch `worktree-agent-REQ-782-claim-and-board-use-shared-rules` is ready at `83f736d9c263d2263a031c17665ac6ff0a9a2e53`. All assigned checks passed.

## Commits

- `1bdc16dbf1a66ad3cd8679dda35a764a2ce7d064` — `[REQ-782] RED: cover deferred claims and hidden worktree edits`
- `83f736d9c263d2263a031c17665ac6ff0a9a2e53` — `[REQ-782] GREEN: enforce repair dependencies and read hidden worktree edits`

## Files

- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` — adds `DependenciesBinding` over normalized gate deferral.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` — calls the shared predicate before the existing selection dependency checks.
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` — calls the same predicate after claim provenance validation.
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go` — exercises the registered claim handler, verifies unchanged queue and checkpoint bytes on refusal, and checks all three controls.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_dirty_parity_test.go` — adds the real Git matrix for dirty paths and flag tags, including the owned symlink control.
- `skills/do-work-board/tools/queue-kanban/verify.go` — reads hidden flags before reporting a checkout clean and reports a failed index read as unknown.
- `skills/do-work-board/tools/queue-kanban/verify_test.go` — tests report category and Fixable for the same matrix and verifies the unreadable-index finding and skipped probe.

## Scope changes

None.

## Red-green evidence

| Test | RED on base with new tests | Wall time |
| --- | --- | ---: |
| `TestClaimExplicitGateDeferredParentWaitsForRepair` | `state_plan_test.go:134: claim outcome = success, findings = [{Code:STATE-APPLIED ...}]; want CLAIM-DEPENDENCY-FAILED`. The queued file disappeared, the working file appeared, and the checkpoint gained the claim. All three controls passed. | 1.58 s |
| `TestWorktreeDirtyPathsMatchesHiddenFlagFixture` | All nine rows passed against canonical cleanup. | 2.83 s |
| `TestVerifyMatchesHiddenFlagFixture` | `verify_test.go:975: worktree findings = [{Category:merged-worktree-leftover ... Fixable:true ...}]; want one worktree-present-uncommitted-work finding ... with Fixable=false`. All five dirty rows failed. All four clean rows passed. | 4.88 s |
| `TestVerifyReportsUnreadableWorktreeIndexFlags` | `verify_test.go:1011: got 0 worktree-present-state-unknown findings, want 1`. The report showed `merged-worktree-leftover [fixable]`. | 3.39 s |
| `TestFreshExplicitDeferredParentWaitsForItsRepair` | Existing selection control passed. | 1.94 s |

Claim previously checked dependencies only for non-explicit provenance. Selection already enforced them for a gate-deferred parent. Board verify stopped after porcelain status, which hides the five flagged conditions and cannot establish whether the index flag read would succeed.

The focused probe passed in 7.01 s before the GREEN commit and 5.60 s on its exact tip. Both runs compared the fixture blocks byte for byte. Tip output:

```text
--- PASS: TestClaimExplicitGateDeferredParentWaitsForRepair (0.23s)
--- PASS: TestWorktreeDirtyPathsMatchesHiddenFlagFixture (1.40s)
--- PASS: TestVerifyMatchesHiddenFlagFixture (2.19s)
--- PASS: TestVerifyReportsUnreadableWorktreeIndexFlags (0.46s)
REQ-782 probe PASS (claim, identical flag fixtures, board index-read error)
```

## Verification

Go 1.27.4 on darwin/arm64 and Git 2.50.1 (Apple Git-155). All rows exited 0.

| Working directory | Command | Result and wall time |
| --- | --- | --- |
| CLI module | `go test -count=1 ./internal/requestmodel/... ./internal/nextselection/... ./internal/requeststate/... ./internal/cleanup/...` | All four packages passed in 29.94 s. |
| CLI module | `go vet ./internal/requestmodel/... ./internal/nextselection/... ./internal/requeststate/... ./internal/cleanup/...` | Passed in 0.91 s. |
| CLI module | `go test -count=1 -run '^TestFreshExplicitDeferredParentWaitsForItsRepair$' ./internal/lifecycleadvance/` | Passed in 8.64 s. |
| Board module | `go test -count=1 .` | Passed in 96.48 s (package time 94.64 s). |
| Board module | `go vet .` | Passed in 2.32 s. |
| Worktree root | `gofmt -l` on all seven changed Go files | Empty output in 0.01 s. |
| Worktree root | `bash _dev/tests/contract-regressions.sh` | Passed in 37.32 s. The longest file was 16 s under the 30 s per-file limit. The fast tier skipped its heavy-only installer probes. |
| Worktree root | `bash _dev/tests/shipped-package-reference-contract.sh` | Passed in 7.90 s. |
| Worktree root | `bash _dev/tests/quiet-grep-pipeline-audit.sh` | Passed in 2.16 s. |
| Worktree root | `git diff --check` and `git diff --check 96acfe95..HEAD` with stat, file list and status | Passed in 0.31 s. |
| Worktree root | `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-782-probe.sh` | Passed in 5.60 s on the tip. |

No budget retries were needed. The integrator owns the repository gate.

## P-A-U

- PLAN. Reproduce the deferred claim through the registered handler. Exercise both worktree readers with the same real Git flag matrix and inject an index-read failure into board verify. Move the dependency predicate to the typed request record and consult index flags before the board returns clean.
- APPLY. Commit the three test paths after observing RED, then commit the four production paths after the focused probe passes.
- UNIFY. Reviewed each of the seven changes listed in Files against `96acfe953c6880f8bb1f775a3abfa76077e3b0cb..83f736d9c263d2263a031c17665ac6ff0a9a2e53`. `git diff --stat` reported 7 files, 317 insertions, 7 deletions. The file list matched Scope exactly, both commits carried the required trailer, and the worktree and index were clean. Verified the dependency checks still use their existing findings, flag reads use `--no-optional-locks`, and the diff carries no debug output or generated files.

## Decisions

No open builder decisions beyond D-01–D-04. D-02 keeps the board independent of the CLI launcher and pins its local flag check to the canonical cleanup reader through identical fixtures.

## Discovered Tasks

None.

## Integration seams

| Sibling | Integration check |
| --- | --- |
| REQ-773 worktree removal | Its changes may reach `internal/cleanup/worktree_lifecycle.go` and `cleanup_linked_worktrees.go`. Rerun parity once both changes land. |
| REQ-777 retired ID allocation | The branch base already includes merge `57c4ac71`. The board suite passed with those allocator changes and the new verify reader. |
| REQ-781 cleanup Pass 4 | Its production and test paths are distinct from the new cleanup parity file. Run the cleanup suite on the combined revision. |
| REQ-777 retired IDs and REQ-781 run manifests | Preserve both edits in `internal/repositorymodel/repository_model.go`. Claim and selection consume that snapshot through the existing callers. |
| REQ-778 retired dependency resolution | Keep retired dependency resolution distinct from claim binding and the board index read scoped to worktree removability. |

## Proposed CHANGELOG entry

### Claim Waits for Repairs and the Board Reports Hidden Worktree Edits

**What changes for an installed copy**

Explicit `claim` returns `CLAIM-DEPENDENCY-FAILED` and leaves a gate-deferred request queued until its repair dependency is satisfied. Kanban verify reports worktree files hidden by Git index flags as uncommitted work under the cleanup rule. When the index read fails, verify reports the checkout as unknown and requires manual inspection.

## Proposed lesson

- [family: paired-predicate-drift] When independently shipped modules must implement the same Git rule, keep the same fixture matrix in each module and make the integration probe compare the matrix bytes and require both readers to pass. Check both the raw Git evidence and the result each caller reports.

## Lessons read

- CLI satellite `lessons-do-work-cli.md` — Package routing, Package direction, Verify, Scoped command contracts on selection and gate deferral, and the `guard-on-one-entry-path`, `cross-module-fact-handoff`, and `canonical-worktree-cleanup` families.
- Board satellite `lessons-do-kanban.md` — `paired-predicate-drift` and `unknown-reads-as-clean` families.
- REQ-505 entry-point coverage — Lessons Learned on public CLI fixtures and default input modes.
- REQ-658 shared core — Lessons Learned on one planner core and backticked Scope paths.
- REQ-693 owned links — Lessons Learned on the owned-link rule and cleanup removal behavior.
- REQ-771 shared selection scope — D-08 and Lessons Learned on shared selection and preserving alternate entry paths.
- REQ-772 cleanup hidden flags — D-07 and Lessons Learned on flag tags, sparse gaps and the shared cleanup reader.
