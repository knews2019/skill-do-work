---
id: REQ-849
title: 'Rename handoff action to session-handoff and inspect commits in every linked worktree'
status: completed
created_at: 2026-12-07T19:35:26Z
user_request: UR-233
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
required_lessons: ['_dev/primes/lessons-releases.md#canonical-link-outlives-its-target']
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
route: B
write_set: [skills/do-work/actions/restart-with-parallel-handoff.md, skills/do-work/actions/session-handoff.md, skills/do-work/SKILL.md, skills/do-work/crew-members/communication-style.md, skills/do-work/actions/work-reference.md, skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go, skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go]
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-07T20:35:30Z
  basis:
    - Route B
    - 7-file write set
    - 2 subsystems involved
    - 5 acceptance criteria
claimed_at: 2026-12-07T20:29:35Z
dispatch_at: 2026-12-07T20:30:32Z
builder_handback_at: 2026-12-07T20:43:16Z
integration_at: 2026-12-07T20:43:26Z
review_at: 2026-12-07T20:55:58Z
kb_status: pending
commit: 3838e82c6a1d91866ff1f57a3bf865bb5492ddb8
heavy_verified_at: 2026-12-07T21:01:02Z
heavy_verified_revision: 3838e82c6a1d91866ff1f57a3bf865bb5492ddb8
completed_at: 2026-12-07T21:01:02Z
release_at: 2026-12-07T21:01:02Z
---
# Rename Handoff Action to Session-Handoff and Inspect Commits in Every Linked Worktree

## What

Rename the core handoff action from `restart-with-parallel-handoff` to `session-handoff` (file, title, shorthand, routing, and shipped references), and update `handoff-state-survey` so it inspects unmerged commits in every linked Git worktree regardless of branch name, prints linked worktrees first, and warns instead of aborting when one worktree's status check fails.

## Why

The action is a general session-handoff tool rather than a parallel-only tool, and its survey currently misses committed-but-unmerged work in linked worktrees whose branch does not start with `worktree-agent-` (such as T3 Code worktrees or detached worktrees), buries linked worktrees behind main-repo output, and aborts the entire survey if one worktree fails `git status`.

## Detailed Requirements

1. **Rename to `session-handoff`:**
   - Rename `skills/do-work/actions/restart-with-parallel-handoff.md` to `skills/do-work/actions/session-handoff.md` with title `# Session Handoff Action`.
   - Keep `do-work handoff` as the main menu command (`skills/do-work/actions/help.md`, `skills/do-work/SKILL.md`).
   - Update the shorthand in `skills/do-work/crew-members/communication-style.md` to `session-handoff`.
   - Update every shipped reference to `actions/restart-with-parallel-handoff.md` across the repo — search the repo at build time outside changelogs and archived `do-work/` records (illustrative examples: `skills/do-work/SKILL.md`, `skills/do-work/actions/work-reference.md`, `skills/do-work/crew-members/communication-style.md`).
   - Keep `handoff`, `hand off`, `restart prompt`, and `session-handoff` in `skills/do-work/SKILL.md` routing, and drop the old `run-parallel-handoff`, `phandoff`, and `restart-with-parallel-handoff` names (the prompt's default, which the user submitted unchanged after being offered the option to keep legacy fallbacks).

2. **Inspect every linked worktree in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go`:**
   - For every linked worktree returned by `git worktree list`, report how many commits ahead of the integration branch its `HEAD` is and list those unmerged commits. This must work for any branch name and for detached `HEAD`, not only `worktree-agent-*` branches.
   - Keep the existing `worktree-agent-*` branch check for orphaned branches whose worktree folder is gone.
   - Print linked worktree findings before the 15 main-branch commits (`HANDOFF-RECENT-COMMIT`) and main-tree dirty files so linked worktrees are not buried at the end of the survey output.
   - If reading status fails on one worktree, emit a warning finding for that worktree and continue surveying the rest instead of aborting the whole command.

3. **Update handoff instructions and unit tests:**
   - Update `skills/do-work/actions/session-handoff.md` Step 2 and Step 3 to match the new survey output (including passing `--integration-branch <name>` when the repo does not use `main`, since `handoff.go` requires the flag rather than a positional branch name).
   - Add unit tests in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` covering:
     - a linked worktree on a non-`worktree-agent-*` branch with unmerged commits;
     - a detached worktree with unmerged commits;
     - a worktree whose status check fails without stopping the rest of the survey.

## Constraints

- Keep `do-work handoff` as the main menu command.
- Keep the existing `worktree-agent-*` branch check for orphaned branches whose worktree folder is gone.
- Do not scan outside `git worktree list` for separate clones.
- Leave changelogs, archived `do-work/` records, and historical narrative lessons (such as the historical `phandoff` entry in `_dev/primes/lessons-action-files.md`) untouched when updating references.

## Dependencies

None. Note: queued `REQ-845` (A stopped test command leaves no child process behind and is not reported as a code failure) also edits a line in the handoff action file (Step 0's `full-gate.lock` bullet); this is a shared-file overlap handled at merge time, not a prerequisite.

## Builder Guidance

- Check existing assertions in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (for example line 34's `len(finding.Evidence) != 3` check on `HANDOFF-WORKTREE`): either emit separate structured findings for linked-worktree ahead counts / unmerged commits or update the assertion cleanly without weakening structured-record guarantees.
- Search the whole repo outside changelogs and archived `do-work/` records for `restart-with-parallel-handoff`, `run-parallel-handoff`, and `phandoff` so no live shipped reference or test breaks (including `_dev/tests/shipped-package-reference-contract.sh`).
- The prompt parenthetical "(drop the old `run-parallel-handoff`, `phandoff`, and `restart-with-parallel-handoff` names unless you want them kept as legacy fallbacks)" carries the user's chosen default to drop them — do not pause to ask.

## Red-Green Proof

**RED prompt/case:** Three fixtures against `handleHandoffSurvey` in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go`, plus a reference check:
1. A linked worktree on a branch not starting with `worktree-agent-` with unmerged commit(s) ahead of the integration branch, in a repo whose main tree also has dirty files.
2. A linked worktree on a detached `HEAD` with unmerged commit(s) ahead of the integration branch.
3. Two linked worktrees where reading status fails on the first while the second is valid.
4. A repository search outside changelogs and archived `do-work/` records for `restart-with-parallel-handoff`, `run-parallel-handoff`, and `phandoff`, and presence of `skills/do-work/actions/session-handoff.md`.

**Why RED now:** `handoff.go:56` checks merged/unmerged status only for `worktree-agent-*` branches and never reports ahead counts or unmerged commits for linked worktrees; `handoff.go:44-116` emits the 15 main-branch commits and main-tree dirty files before linked worktrees; `handoff.go:95-97` aborts the whole command when status fails on one worktree; and the action still lives at `skills/do-work/actions/restart-with-parallel-handoff.md` with old triggers in `SKILL.md` and `communication-style.md`.

**GREEN when:**
- `handleHandoffSurvey` reports the ahead count and unmerged commits for both the non-`worktree-agent-*` branch fixture and the detached-`HEAD` fixture while keeping the `worktree-agent-*` branch check for orphaned branches without a worktree.
- Linked worktree findings appear before `HANDOFF-RECENT-COMMIT` and main-tree `HANDOFF-WORKTREE-DIRTY` findings.
- Status failure on one worktree emits a warning finding for that worktree and still returns findings for the remaining worktrees with `OutcomeSuccess`.
- `skills/do-work/actions/session-handoff.md` exists (titled `# Session Handoff Action`, Step 2/3 updated including `--integration-branch <name>`), `skills/do-work/actions/restart-with-parallel-handoff.md` is removed, `SKILL.md` routes `handoff`, `hand off`, `restart prompt`, and `session-handoff`, `communication-style.md` uses `session-handoff`, and no live shipped reference to the old file path or dropped aliases remains.
- Proven by Go tests in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` and the shipped-package reference check.

**Validation:** User confirmed (test fixtures and requirements specified in the user's input).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches structured evidence projection, read-only Git checks, and its owning prime governs `handoff.go`. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches changing action routing, renaming an action file, and updating downstream references. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Read `prime-do-work-cli.md`, `prime-action-files.md`, `lessons-releases.md#canonical-link-outlives-its-target`, and `coding-guardrails.md`. Approach: rename `restart-with-parallel-handoff.md` → `session-handoff.md` (title `# Session Handoff Action`, `session-handoff` shorthand, updated Steps 2–3 including `--integration-branch <name>`), update live shipped references (`SKILL.md`, `communication-style.md`, `work-reference.md`), and update `handoff.go` to emit linked worktrees first with separate `HANDOFF-WORKTREE-AHEAD`/`HANDOFF-WORKTREE-COMMIT` findings for all linked worktrees (any branch and detached HEAD), retain orphaned `worktree-agent-*` checks, and emit `HANDOFF-WORKTREE-STATUS-ERROR` warning instead of aborting on per-worktree status errors.
- [x] **[APPLY]:** Implemented strictly within the 7 declared paths across tests-only RED commit `1be95911` and GREEN commit `988f838c` on branch `t3/rename-handoff-survey`.
- [x] **[UNIFY]:** Reviewed `git diff --stat 3d1190ce`, `git diff --check 3d1190ce`, full markdown diffs, line endings, `gofmt -l`, `go vet ./...`, focused Go suite with budget (84 tests, 11s), `shipped-package-reference-contract.sh`, `contract-regressions.sh`, `quiet-grep-pipeline-audit.sh`, and `shellcheck` on both probes. Verified zero debug artifacts and zero stale shipped references across `skills/do-work/SKILL.md`, `skills/do-work/actions/session-handoff.md`, `skills/do-work/actions/work-reference.md`, `skills/do-work/crew-members/communication-style.md`, `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go`, and `handoff_test.go`.

## Full Context

See `do-work/user-requests/UR-233/input.md` for complete verbatim input.

## Triage

**Route: B** - Medium

**Reasoning:** The rename target, routing changes, and survey behavior are completely specified in REQ-849, and exploration locates exact files, lines, and live references across the core skill and `internal/corehelpers`.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

### Codebase Findings (at main HEAD `3d1190ce`)

- **`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go`**:
  - `handleHandoffSurvey` (lines 16–118) resolves `--integration-branch` (defaulting to `main`/`master`/`trunk`), emits `HANDOFF-INTEGRATION-BRANCH` (line 43), then emits up to 15 `HANDOFF-RECENT-COMMIT` findings (lines 44–51), then `HANDOFF-MERGED-BUILDER` / `HANDOFF-UNMERGED-BUILDER` for `worktree-agent-*` branches only (lines 52–63), and finally iterates `git worktree list --porcelain` (lines 64–116).
  - First porcelain record is the main worktree (`mainRoot`, line 85); subsequent records are linked worktrees.
  - Line 87 emits `HANDOFF-WORKTREE` with 3-element `Evidence` (`path=`, `head=`, `branch=`).
  - Lines 94–97 call `cleanup.WorktreeDirtyPaths(context.Background(), mainRoot, worktreePath)` and return `usageResult(...)` on error, aborting the whole survey.
- **`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go`**:
  - `TestHandoffSurveyNamesIntegrationAndDirtyCheckout` (lines 15–47) asserts `len(finding.Evidence) == 3` and single-line evidence on `HANDOFF-WORKTREE`, and `len(finding.AffectedIDs) == 1` / `len(finding.Evidence) == 1` on `HANDOFF-RECENT-COMMIT`.
  - `TestHandoffSurveyReportsHiddenEditInLinkedWorktree` (lines 51–81) verifies skip-worktree dirt detection via `cleanup.WorktreeDirtyPaths`.
- **Live shipped references to old handoff names** (`git grep` outside changelogs, `do-work/`, `ai-reports/`, `_dev/experiments/`):
  - `skills/do-work/actions/restart-with-parallel-handoff.md` (title line 1, shorthand line 15, Step 2 lines 45–52, Step 3 lines 53–68; Step 0 line 37 already updated by REQ-845 and must be preserved).
  - `skills/do-work/SKILL.md:33` (`run-parallel-handoff`, `phandoff`, `handoff`, `hand off`, `restart prompt`, `restart-with-parallel-handoff` → `./actions/restart-with-parallel-handoff.md`; line 4 `argument-hint` already uses `handoff`).
  - `skills/do-work/crew-members/communication-style.md:100` (`run-parallel-handoff` (old name `phandoff`) → `actions/restart-with-parallel-handoff.md`).
  - `skills/do-work/actions/work-reference.md:447` (`actions/restart-with-parallel-handoff.md`).
  - `skills/do-work/actions/help.md:34` already uses `do-work handoff` (no change needed).
- **Historical non-shipped matches left untouched**:
  - `_dev/primes/lessons-action-files.md:9` (historical `phandoff` lesson), `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md:72,76` (dated capture prompt), `skills/do-work/CHANGELOG.md`, `docs/changelog/`, `do-work/archive/`, `ai-reports/`, `_dev/experiments/`.
- **Required-lessons consult**:
  - Read `_dev/primes/lessons-releases.md#canonical-link-outlives-its-target` (in budget): renaming within `skills/do-work/actions/` keeps all internal relative links at the same directory depth (`actions/...`, `crew-members/...`).
  - Consulted `do-work/lessons-index.md`: `_dev/primes/lessons-action-files.md` and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` remain over the 2,000-token budget (`slugged: partial`) and stay listed in `## Required Lessons — Dropped for Budget`. Also reviewed archived REQ-772 and REQ-845 `## Lessons Learned`.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work/actions/restart-with-parallel-handoff.md` (delete) — old path for the handoff action rename
- `skills/do-work/actions/session-handoff.md` (new) — renamed handoff action (`# Session Handoff Action`), updated shorthand and Steps 2–3
- `skills/do-work/SKILL.md` (modify) — update handoff routing triggers and target path
- `skills/do-work/crew-members/communication-style.md` (modify) — update alias to `session-handoff` and target path
- `skills/do-work/actions/work-reference.md` (modify) — update handoff action path reference
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (modify) — inspect commits in every linked worktree, emit linked worktrees first, warn instead of aborting on per-worktree status errors
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (modify) — add RED/GREEN tests for non-agent branch commits, detached HEAD commits, ordering, and graceful status failure

**Files I will NOT touch:** `skills/do-work/actions/help.md` (already `do-work handoff`), `skills/do-work/CHANGELOG.md`, `VERSION`, `docs/changelog/`, `docs/run-prompts/`, `_dev/primes/lessons-action-files.md`, `do-work/archive/`, or any other REQ.

**Acceptance criteria (restated from REQ):**
- [ ] `skills/do-work/actions/session-handoff.md` replaces `restart-with-parallel-handoff.md` with title `# Session Handoff Action`, `session-handoff` shorthand, and Steps 2–3 updated (including `--integration-branch <name>`).
- [ ] `skills/do-work/SKILL.md` routes `handoff`, `hand off`, `restart prompt`, and `session-handoff` to `./actions/session-handoff.md` and drops `run-parallel-handoff`, `phandoff`, and `restart-with-parallel-handoff`; `communication-style.md` and `work-reference.md` point to `actions/session-handoff.md`; `do-work handoff` remains in `help.md` and `SKILL.md`.
- [ ] `handleHandoffSurvey` reports ahead count and unmerged commits for every linked worktree returned by `git worktree list` (any branch name and detached `HEAD`), while preserving the `worktree-agent-*` branch check for orphaned branches.
- [ ] Linked worktree findings are emitted before `HANDOFF-RECENT-COMMIT` and main-tree `HANDOFF-WORKTREE-DIRTY`.
- [ ] Reading status failure on one worktree emits a warning finding (`HANDOFF-WORKTREE-STATUS-ERROR`) and continues surveying remaining worktrees with `OutcomeSuccess`.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at main HEAD `f23b2f76` (worktree base `3d1190ce`); only coordinated run state under `do-work/` is present.
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-07-coordinated/REQ-849-preflight-probe.sh`, 2 existing `handoff_test.go` tests passing in 0.67s). No full repository gate run before building (ordinary REQ; existing gate evidence at `2a958c44` invalidated by newer commits, deferred to integration).
**Dependencies:** ✓ None added.

*Checked by work action (plan-and-build agent)*

## Implementation Summary

**Files changed:**

- `skills/do-work/actions/restart-with-parallel-handoff.md` (deleted) — moved to the new action path
- `skills/do-work/actions/session-handoff.md` (new) — renamed action with updated title, shorthand, and survey instructions
- `skills/do-work/SKILL.md` (updated action routing)
- `skills/do-work/crew-members/communication-style.md` (updated shorthand)
- `skills/do-work/actions/work-reference.md` (updated action reference)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (surveyed linked-worktree heads first and continued past status errors)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (added regression coverage)

**What was done:** The session handoff now shows committed work in any linked checkout ahead of the integration branch, with a warning when a checkout's status is unavailable.

## Decisions

*(from the builder hand-back)*

- **D-01** (DECIDE & STATE) Emit linked-worktree commit counts and unmerged commits as separate structured findings (`HANDOFF-WORKTREE-AHEAD` and `HANDOFF-WORKTREE-COMMIT`) rather than widening `HANDOFF-WORKTREE`'s 3-element `Evidence`. Keeps existing structured-record assertions intact.
- **D-02** (DECIDE & STATE) Order findings as: `HANDOFF-INTEGRATION-BRANCH`, all linked worktrees (`records[1:]` with `HANDOFF-WORKTREE`, `HANDOFF-WORKTREE-AHEAD`, `HANDOFF-WORKTREE-COMMIT`, and status finding), `HANDOFF-MERGED-BUILDER` / `HANDOFF-UNMERGED-BUILDER`, `HANDOFF-RECENT-COMMIT` (15), then main worktree (`records[0]` `HANDOFF-WORKTREE` and its status finding).
- **D-03** (DECIDE & STATE) Emit `HANDOFF-WORKTREE-STATUS-ERROR` (`SeverityWarning`, single-line sanitized error evidence, read-only `git -C <path> status --short --untracked-files=all` verification/next argv) when `cleanup.WorktreeDirtyPaths` errors on a worktree, and `HANDOFF-WORKTREE-COMMITS-ERROR` (`SeverityWarning`) if reading unmerged commits fails, continuing with `OutcomeSuccess`.
- **D-04** (DECIDE & STATE) Fixed GREEN probe test names in `handoff_test.go`: `TestHandoffSurveyReportsNonAgentLinkedWorktreeCommitsBeforeMain`, `TestHandoffSurveyReportsDetachedWorktreeUnmergedCommits`, `TestHandoffSurveyWarnsOnWorktreeStatusFailureAndContinues`. Left historical non-shipped files (`_dev/primes/lessons-action-files.md`, `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, changelogs, archives) untouched.

- **D-05** (DECIDE & STATE) Qualification found that calling the survey from a linked checkout showed that checkout’s HEAD history in recent integration commits. The same fixture showed that a newline in the worktree directory made its path unusable for reporting. Use the resolved integration branch for recent history and Git’s NUL-delimited worktree listing for paths. Require positive clean status before proposing removal.

## Discovered Tasks

*(from the builder hand-back)*

None.

## Qualification

The `qualify` and `scope-drift` gates passed at `07d65c08..3838e82c`. The qualifier warned that the old action path was absent from its rename-aware file list. The no-renames diff confirms the old path was deleted and the new path added. Those two paths and the five modified files match the seven declared paths. `git diff --check` passed. The requirement trace follows the merged code and the live action entry points.

- `do-work handoff`, `hand off`, `restart prompt`, and `session-handoff` route to the renamed action. The help command, shorthand, work reference, and REQ-845 lock guidance resolve. Shipped references use the new path and aliases.
- Git's NUL-delimited worktree listing provides each linked path and HEAD, including detached and conventionally or independently named branches. The survey reads commits reachable from that HEAD and absent from the integration branch, then reports ahead counts and commit IDs. Orphaned `worktree-agent-*` branches still receive the legacy classifications.
- Linked findings precede recent integration commits and primary checkout dirt. A failing per-worktree status emits a warning and leaves subsequent worktrees in the report. Removal guidance requires positive clean status.
- The explicit integration branch governs linked ahead counts and the 15-commit history even when the caller runs from a linked checkout. Qualification's extra fixture reproduces the history error and exercises an escaped worktree path.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` in the coordinated run's dedicated gate checkout at `3838e82c6a1d91866ff1f57a3bf865bb5492ddb8`. `advance REQ-849` also ran `do-work/runs/work-2026-12-07-coordinated/REQ-849-probe.sh` against the green merge.

**Result:** The full gate exited 0 in 121s (448 board Go tests and 1,178 CLI Go tests). The focused probe passed its three tests and reference checks. The CLI returned satisfied scope, probe, and revision-bound green gate records.

**Red-green validation:**

- `TestHandoffSurveyReportsNonAgentLinkedWorktreeCommitsBeforeMain` failed at `1be95911` because linked ahead counts and commits were missing and the worktree followed recent history. It passed at `3838e82c`.
- `TestHandoffSurveyReportsDetachedWorktreeUnmergedCommits` failed at `1be95911` because the detached worktree followed recent history. It passed at `3838e82c`.
- `TestHandoffSurveyWarnsOnWorktreeStatusFailureAndContinues` failed at `1be95911` because the corrupt fixture index aborted the survey. It passed at `3838e82c`.
- `TestHandoffSurveyUsesExplicitIntegrationBranchFromLinkedCheckout` failed before `24cf8c8a` because linked HEAD history replaced integration history and a newline in the worktree path prevented commit and status attribution. It passed with the fix and ran again in the pinned full gate.
- The live reference check passed for the new action name, flag, routing, and removal of the old shipped references. The maintainer gate also passed the shipped-package reference contract.

**Command entry points:** The pinned compatibility wrapper and direct JSON CLI passed from an isolated linked fixture with `release/train` as the integration branch. The linked commit appeared before integration history, and the direct CLI rejected a positional branch name. The archived package tree contains the renamed action and omits the old path.

**New tests added:** Four survey regressions in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go`. Original RED failures were replayed from the tests-only commit. Preserved logs are in `/tmp/do-work-coordinated-20261207/integrate-REQ-849`.

**Heavy verification plan:**

- Range: `07d65c0881647b6b6196f8c106130b9489483eac..3838e82c6a1d91866ff1f57a3bf865bb5492ddb8`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched subtree skills).
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` (changed paths matched subtree skills/do-work/tools/do-work-cli).

*Verified by work action*

## Review

**Overall: 96%** | 2026-12-07T20:55:58Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- Unquoted `record.path` in `Evidence` (`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:146,159,172,186,204,225`) produces multiline `observed_evidence` and splits text-mode finding lines when a worktree path contains `\n` (unlike `strconv.Quote(record.path)` on line 245) — impact-negligible → report only
- Unrequested `HANDOFF-WORKTREE-COMMITS-ERROR` fallback branch (`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:166-178`) has no unit test in `handoff_test.go` — impact-negligible → report only
- Nit: pre-existing `git branch --merged/--no-merged` check (`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:78,83`) passes bare `integrationBranch` instead of `refs/heads/` + `integrationBranch` — impact-negligible → report only
- Nit: Step 3 removal template (`skills/do-work/actions/session-handoff.md:66`) writes `git worktree remove <path>` without `--` or quoting guidance for paths with spaces/leading dashes — impact-negligible → report only

**Acceptance:** Pass — Implementation and Integration stages verified (6 Go tests, `REQ-849-probe.sh`, `shipped-package-reference-contract.sh`, full gate at `3838e82c`, and live multi-worktree wrapper/CLI fixture across linked checkout, detached HEAD, odd paths, orphaned `worktree-agent-*` branches, and corrupt-index status failure); Deployment and Live acceptance (pending heavy lanes) unassessed.
**Restatement sweep:** redefined handoff action filename/title/routing/alias (`session-handoff`, keeping `do-work handoff`) and `handoff-state-survey` output/flag/ordering/removal contract
**Suggested testing:** 2 items
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*

I confirmed the four report-only observations against the target. The newline issue affects text display. The commit-query warning covers an additional failure path. The bare ref disambiguation and removal-command spelling predate this change. Independent reviewer: Gemini 4 Neon High.

## Heavy Verification Plan

- Base: `07d65c0881647b6b6196f8c106130b9489483eac`
- Target: `3838e82c6a1d91866ff1f57a3bf865bb5492ddb8`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched subtree skills).
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` (changed paths matched subtree skills/do-work/tools/do-work-cli).

## Heavy Verification Result

Target and execution revision: `3838e82c6a1d91866ff1f57a3bf865bb5492ddb8`.

- `do-work-cli-integrations` executed and passed in 94s.
- `staged-skills` executed and passed in 42s.
- `updater` executed and passed in 72s.
- `installer` executed and passed in 37s.

The pinned gate checkout was clean after verification.


## Lessons Learned

**What worked:** Testing from a linked checkout exposed differences that a primary-checkout fixture could not exercise. Git's NUL-delimited listing preserved the path bytes used in the test.

**What didn't:** Implicit HEAD history described the invoking checkout when the user selected a different integration branch.

**Worth knowing:** The structured worktree header retains its original three evidence fields. Ahead counts and commit IDs travel in their own findings. A rename-aware diff can hide the old path from the qualifier, while a no-renames comparison shows both declared paths.

## Orientation

[MAP CHANGED] The core skill routes session handoffs to `session-handoff`. The CLI survey shows every linked checkout's unmerged commits before the integration history and continues when an individual checkout's status is unreadable.

## Timing

Observed 2026-12-07T20:30:32Z to 2026-12-07T21:01:02Z: 30m 30s total, 38m 10s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 17m 32s | 2 |
| review | 7m 35s | 1 |
| verification-gate | 7m 20s | 2 |
| exploration-preflight | 5m 32s | 1 |
| handback-merge | 11s | 1 |

Slowest stage: builder-work / builder worktree build, 12m 44s, outcome success.
