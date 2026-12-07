---
id: REQ-849
title: 'Rename handoff action to session-handoff and inspect commits in every linked worktree'
status: claimed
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
- `skills/do-work/actions/restart-with-parallel-handoff.md` (delete) — renamed to `session-handoff.md`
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

## Decisions

- **D-01** (DECIDE & STATE) Emit linked-worktree commit counts and commits as separate structured findings (`HANDOFF-WORKTREE-AHEAD` and `HANDOFF-WORKTREE-COMMIT`) rather than widening `HANDOFF-WORKTREE`'s 3-element `Evidence`. Keeps existing structured-record assertions intact and gives each unmerged commit its own verifiable finding.
- **D-02** (DECIDE & STATE) Order survey findings as: `HANDOFF-INTEGRATION-BRANCH`, all linked worktrees (`records[1:]` with `HANDOFF-WORKTREE`, `HANDOFF-WORKTREE-AHEAD`, `HANDOFF-WORKTREE-COMMIT`, and status finding), `HANDOFF-MERGED-BUILDER` / `HANDOFF-UNMERGED-BUILDER`, `HANDOFF-RECENT-COMMIT` (15), then main worktree (`records[0]` `HANDOFF-WORKTREE` and its status finding). Linked worktrees always appear before main commits and main-tree dirty files.
- **D-03** (DECIDE & STATE) Emit `HANDOFF-WORKTREE-STATUS-ERROR` (`SeverityWarning`, single-line sanitized error evidence, read-only `git -C <path> status --short --untracked-files=all` verification/next argv) when `cleanup.WorktreeDirtyPaths` errors on a worktree, and `HANDOFF-WORKTREE-COMMITS-ERROR` (`SeverityWarning`) if reading unmerged commits fails, continuing with `OutcomeSuccess`.
- **D-04** (DECIDE & STATE) Fix the GREEN probe test names in `handoff_test.go` as `TestHandoffSurveyReportsNonAgentLinkedWorktreeCommitsBeforeMain`, `TestHandoffSurveyReportsDetachedWorktreeUnmergedCommits`, and `TestHandoffSurveyWarnsOnWorktreeStatusFailureAndContinues`. Leave non-shipped historical files (`_dev/primes/lessons-action-files.md`, `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, changelogs, archives) untouched.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at main HEAD `f23b2f76` (worktree base `3d1190ce`); only coordinated run state under `do-work/` is present.
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-07-coordinated/REQ-849-preflight-probe.sh`, 2 existing `handoff_test.go` tests passing in 0.67s). No full repository gate run before building (ordinary REQ; existing gate evidence at `2a958c44` invalidated by newer commits, deferred to integration).
**Dependencies:** ✓ None added.

*Checked by work action (plan-and-build agent)*
