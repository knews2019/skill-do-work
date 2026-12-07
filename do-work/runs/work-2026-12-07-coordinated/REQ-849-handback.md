# REQ-849 hand-back

Route B. Renamed `skills/do-work/actions/restart-with-parallel-handoff.md` to `skills/do-work/actions/session-handoff.md`, updated all live shipped references and routing triggers, and updated `handoff-state-survey` (`handoff.go`) to report unmerged commits and ahead counts for every linked worktree (any branch name or detached `HEAD`), print linked worktrees before main-branch commits and main-tree dirty files, retain orphaned `worktree-agent-*` branch checks, and warn instead of aborting when reading one worktree's status fails. Worktree is clean.

## Commits

- Worktree: `/Users/t2/.t3/worktrees/skill-do-work2/t3-790cac38-86551a50da52f434`
- Branch: `t3/rename-handoff-survey`
- Base: `3d1190ce`
- RED: `1be95911b284bcb8d6675426d0c1972f2ec431c7` (`[REQ-849] RED: pin linked worktree commit survey, ordering, and status-error continuation`)
- GREEN and branch tip: `988f838cabbbfedeb8087aba35baa59c06c0f709` (`[REQ-849] GREEN: rename handoff action to session-handoff and survey all linked worktrees`)

## Files

- `skills/do-work/actions/restart-with-parallel-handoff.md` (deleted / renamed to `session-handoff.md`)
- `skills/do-work/actions/session-handoff.md` (added / renamed from `restart-with-parallel-handoff.md`) — retitled `# Session Handoff Action`, updated shorthand to `session-handoff`, updated Steps 2 and 3 to match linked-worktree-first survey output, `--integration-branch <name>` flag, `HANDOFF-WORKTREE-AHEAD` / `HANDOFF-WORKTREE-COMMIT`, and `HANDOFF-WORKTREE-STATUS-ERROR` handling (preserving REQ-845's Step 0 `full-gate.lock` bullet).
- `skills/do-work/SKILL.md` (modified) — routed `handoff`, `hand off`, `restart prompt`, and `session-handoff` to `./actions/session-handoff.md`, dropping `run-parallel-handoff`, `phandoff`, and `restart-with-parallel-handoff` while keeping `handoff` in `argument-hint`.
- `skills/do-work/crew-members/communication-style.md` (modified) — updated shorthand alias to `session-handoff` pointing to `actions/session-handoff.md`.
- `skills/do-work/actions/work-reference.md` (modified) — updated `actions/restart-with-parallel-handoff.md` reference on line 447 to `actions/session-handoff.md`.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (modified) — parsed porcelain worktrees into structured records, emitted linked worktrees first with `HANDOFF-WORKTREE-AHEAD` and `HANDOFF-WORKTREE-COMMIT` findings for any branch or detached `HEAD`, preserved `HANDOFF-MERGED-BUILDER` / `HANDOFF-UNMERGED-BUILDER` for orphaned `worktree-agent-*` branches, emitted `HANDOFF-WORKTREE-STATUS-ERROR` warning instead of aborting on per-worktree status errors, and resolved symlinks on `filepath.Rel` base so main worktree clean paths report `"."` consistently on macOS.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (modified) — added the three new unit tests covering non-`worktree-agent-*` linked worktree commits and ordering before main commits/dirt (plus orphaned `worktree-agent-*` retention), detached `HEAD` linked worktree commits, and graceful continuation after a per-worktree status failure.

## Scope changes

None. All 7 declared Scope paths match the implemented diff exactly (`write_set` mirrored in frontmatter; no `CHANGELOG.md`, `VERSION`, or `do-work/` edits in the worktree).

## Red-green evidence

- `bash do-work/runs/work-2026-12-07-coordinated/REQ-849-probe.sh` on RED commit `1be95911` (see `/tmp/do-work-coordinated-20261207/integrate-REQ-849/REQ-849-red.log`): exit 1.
  - `TestHandoffSurveyReportsNonAgentLinkedWorktreeCommitsBeforeMain` failed: linked worktree appeared at index 5 with `ahead=-1`, `commits=map[]`, `clean=-1`.
  - `TestHandoffSurveyReportsDetachedWorktreeUnmergedCommits` failed: detached worktree appeared after `HANDOFF-RECENT-COMMIT`.
  - `TestHandoffSurveyWarnsOnWorktreeStatusFailureAndContinues` failed: survey aborted with `outcome="failure"` (`HELPER-USAGE`) on the corrupted worktree index.
- `bash do-work/runs/work-2026-12-07-coordinated/REQ-849-probe.sh` on GREEN tip `988f838c` (see `/tmp/do-work-coordinated-20261207/integrate-REQ-849/REQ-849-tip-probe.log`): exit 0 in 0.912s. All three named tests emitted `PASS`, `skills/do-work/actions/session-handoff.md` exists with `# Session Handoff Action` and `--integration-branch`, `restart-with-parallel-handoff.md` is gone, `SKILL.md` and `communication-style.md` carry `session-handoff`, and zero stale shipped references remain under `skills/` (excluding changelogs).

Additional original GREEN capture: `/tmp/do-work-coordinated-20261207/integrate-REQ-849/REQ-849-green.log`.

## Verification

- Pre-flight baseline (ROOT, locked via `RUN/preflight.lock`): `bash do-work/runs/work-2026-12-07-coordinated/REQ-849-preflight-probe.sh` exit 0 (2 existing `handoff_test.go` tests, 0.67s); `advance REQ-849` recorded `do-work/working/baseline.json` with `preflight` and `green-gate` (ordinary-REQ miss) both `satisfied`.
- Focused Go suite with budget: `bash _dev/tests/run-go-tests-with-budget.sh skills/do-work/tools/do-work-cli ./internal/corehelpers/...` — exit 0, 84 tests in 11s, slowest file `internal/corehelpers/download_credentials_test.go:3.34s` (<30s limit).
- `go vet ./...` (from `skills/do-work/tools/do-work-cli`): exit 0. `gofmt -l`: clean.
- `bash _dev/tests/shipped-package-reference-contract.sh`: PASS (6s).
- `bash _dev/tests/contract-regressions.sh`: PASS (all sub-checks including `core-checks.sh` 5s, `action-shell-blocks.sh` 7s, `suite-manifest-contract.sh` 6s, `audit-lockins.sh` 5s, `quiet-grep-pipeline-audit.sh` 2s).
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: PASS (228 tracked shell files).
- `shellcheck` + `bash -n` on `REQ-849-preflight-probe.sh` and `REQ-849-probe.sh`: PASS.
- `git diff --check 3d1190ce`: exit 0. Repository gate `_dev/tests/maintainer-verify.sh` was NOT run (owned by integrator). Kanban board prime did not apply (no board files touched).

## P-A-U

- `[x] [PLAN]:` Checked in `do-work/working/REQ-849-session-handoff-rename-and-worktree-commit-survey.md` before implementation; read `prime-do-work-cli.md`, `prime-action-files.md`, `lessons-releases.md#canonical-link-outlives-its-target`, and `coding-guardrails.md`.
- `[x] [APPLY]:` Checked in REQ-849; implemented strictly within the 7 declared paths across RED (`1be95911`) and GREEN (`988f838c`).
- `[x] [UNIFY]:` Checked in REQ-849; reviewed `git diff --stat 3d1190ce`, `git diff --check 3d1190ce`, full markdown diffs, line endings, `gofmt -l`, `go vet ./...`, focused tests, contract checks, and zero debug artifacts across all 6 changed/renamed files.

## Decisions

- **D-01** (DECIDE & STATE) Emit linked-worktree commit counts and unmerged commits as separate structured findings (`HANDOFF-WORKTREE-AHEAD` and `HANDOFF-WORKTREE-COMMIT`) rather than widening `HANDOFF-WORKTREE`'s 3-element `Evidence`. Keeps existing structured-record assertions intact.
- **D-02** (DECIDE & STATE) Order findings as: `HANDOFF-INTEGRATION-BRANCH`, all linked worktrees (`records[1:]` with `HANDOFF-WORKTREE`, `HANDOFF-WORKTREE-AHEAD`, `HANDOFF-WORKTREE-COMMIT`, and status finding), `HANDOFF-MERGED-BUILDER` / `HANDOFF-UNMERGED-BUILDER`, `HANDOFF-RECENT-COMMIT` (15), then main worktree (`records[0]` `HANDOFF-WORKTREE` and its status finding).
- **D-03** (DECIDE & STATE) Emit `HANDOFF-WORKTREE-STATUS-ERROR` (`SeverityWarning`, single-line sanitized error evidence, read-only `git -C <path> status --short --untracked-files=all` verification/next argv) when `cleanup.WorktreeDirtyPaths` errors on a worktree, and `HANDOFF-WORKTREE-COMMITS-ERROR` (`SeverityWarning`) if reading unmerged commits fails, continuing with `OutcomeSuccess`.
- **D-04** (DECIDE & STATE) Fixed GREEN probe test names in `handoff_test.go`: `TestHandoffSurveyReportsNonAgentLinkedWorktreeCommitsBeforeMain`, `TestHandoffSurveyReportsDetachedWorktreeUnmergedCommits`, `TestHandoffSurveyWarnsOnWorktreeStatusFailureAndContinues`. Left historical non-shipped files (`_dev/primes/lessons-action-files.md`, `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, changelogs, archives) untouched.

## Discovered Tasks

None.

## Integration seams

- Sibling builder owns `REQ-842` (retirement coverage deletion). Shared reference files (`skills/do-work/SKILL.md`, `skills/do-work/actions/work-reference.md`, `skills/do-work/crew-members/communication-style.md`) have single-line surgical edits here; preserve any unrelated `REQ-842` edits if a merge touches nearby lines.
- `REQ-845` already landed its Step 0 `full-gate.lock` bullet before our base `3d1190ce`, and `skills/do-work/actions/session-handoff.md` preserves it intact.
- Run `bash do-work/runs/work-2026-12-07-coordinated/REQ-849-probe.sh` from the integration checkout after merge. Shipped skill/CLI changes qualify for a patch release under suite release rules.

## Proposed CHANGELOG entry

**Session Handoff Renamed and Survey Covers All Linked Worktrees**

Installed copies now invoke the handoff action as `session-handoff` (while keeping `do-work handoff`), and `handoff-state-survey` prints linked worktrees first with ahead counts and unmerged commits for any branch name or detached `HEAD`, warning instead of aborting if one worktree's status check fails.

## Proposed lesson

none

## Lessons read

- Read `_dev/primes/lessons-releases.md#canonical-link-outlives-its-target` (required lesson, in budget): renaming within `skills/do-work/actions/` kept internal relative paths at the same depth; verified every reference with `shipped-package-reference-contract.sh`.
- Consulted `do-work/lessons-index.md`: `_dev/primes/lessons-action-files.md` and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` remain over the 2,000-token budget (`slugged: partial`) and stay in `## Required Lessons — Dropped for Budget`.
- Read `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, `_dev/primes/prime-action-files.md`, `skills/do-work/crew-members/coding-guardrails.md`, and archived `REQ-772` / `REQ-845` `## Lessons Learned`.
