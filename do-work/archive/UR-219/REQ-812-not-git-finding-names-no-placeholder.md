---
id: REQ-812
title: 'The not-a-Git-repository finding names no placeholder command'
status: completed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings.go, skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings_test.go]
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:34:37Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:31:42Z
dispatch_at: 2026-12-05T10:32:47Z
builder_handback_at: 2026-12-05T11:18:12Z
integration_at: 2026-12-05T11:18:30Z
review_at: 2026-12-05T11:28:33Z
kb_status: pending
heavy_verified_at: 2026-12-05T11:28:33Z
heavy_verified_revision: 641ab817af8f35fba2f78cd7be160d496ca86724
commit: 641ab817af8f35fba2f78cd7be160d496ca86724
completed_at: 2026-12-05T11:28:53Z
release_at: 2026-12-05T11:28:53Z
---
# The Not-a-Git-repository Finding Names No Placeholder Command
## What
The Git transaction's `not_git_repository` finding gives the next command `do-work-cli --repo-root <git-repository> <command>` (`internal/gittransaction/transaction_findings.go`, near line 45). `<git-repository>` is a placeholder a caller cannot run. Remove it.
## Requirements
- The finding has an empty `next_argv` and its `automation_stop_reason` says in plain words to rerun with `--repo-root` set to the root of a Git repository. `verification_argv` stays `git rev-parse --show-toplevel`.
- `TestEveryRemediationNamesTheRunningCommandRatherThanAPlaceholder` (or a new test beside it) fails on any argv token, in any failure kind's finding, that is a `<…>` placeholder, not only the literal `<command>`.
- When this REQ completes, update the Known gap line of the rule `### Each failure becomes one complete finding` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
A caller follows `next_argv` literally, and the communication rules require commands with every value filled in. The program cannot know which repository the caller meant, so it must not guess one. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** Extend the placeholder test in `transaction_findings_test.go` to reject any `<…>` token.
**Why RED now:** The `not_git_repository` finding's next argv holds `<git-repository>`.
**GREEN when:** No finding's argv holds a placeholder, and the stop reason says what to do.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
**D-01:** The integrated probe will run TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders and TestEveryDeclaredFailureKindProducesACompleteFinding. The former checks both argv lists for bracketed placeholder tokens. The latter checks that FailureNotGit provides a manual next step in prose and retains its exact verification argv.
**D-02:** Update the existing cleanup assertion because it consumes the shared finding and previously expected the placeholder.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Planned the focused finding and proof (from the builder hand-back): drop the placeholder next argv for the not-a-Git-repository kind, widen the placeholder test to any bracketed token in both argv lists, update the one cleanup consumer assertion and the core-cli Known gap line.
- [x] **[APPLY]:** Applied the template fix, regression changes and product-rule update in RED 05d77698 and GREEN e31b80a8 (from the builder hand-back).
- [x] **[UNIFY]:** Unified by reviewing the four-file diff and running go test and go vet on ./internal/gittransaction, ./internal/cleanup and ./internal/resultmodel, git diff --check, and a built-CLI cleanup run on a scratch non-Git folder (from the builder hand-back).
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified)
- `docs/product-requirements/core-cli.md` (modified)

**What was done:** The not-a-Git-repository finding now returns an empty next argv, a stop reason that says to rerun with `--repo-root` set to the root of a Git repository, and the unchanged verification argv `git rev-parse --show-toplevel`. The placeholder test now rejects any whole `<…>` token in either argv list of every declared failure kind, and the cleanup assertion and the core-cli rule follow the new contract.

## Decisions

(from the builder hand-back)

- D-01 — Use `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders` and `TestEveryDeclaredFailureKindProducesACompleteFinding` in the integration probe. The revised test name lets the probe detect a checkout that lacks the regression.
- D-02 — Update the existing cleanup consumer assertion with the changed transaction contract. Cleanup preserves the finding's rerun guidance and verification argv when it wraps the refusal.

## Discovered Tasks

(from the builder hand-back)

None.

## Qualification

Passed. `advance REQ-812 --diff-range dbdf0bae..641ab817` reported phase `qualify`, kind `mechanical`, gate `qualify satisfied success`, with no findings (no debug artifacts, no scope drift). Range diff: 4 files, the 3 named in the hand-back's code list plus `docs/product-requirements/core-cli.md`.

Requirement trace against the merged files:
- Empty `next_argv`, plain stop reason, unchanged verification argv: `transaction_findings.go` `FailureNotGit` now returns `nil` next argv, stop reason `rerun with --repo-root set to the root of a Git repository`, and verification argv `git rev-parse --show-toplevel`. Met.
- Placeholder test rejects any `<…>` token in any failure kind's finding: `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders` (renamed from `…RatherThanAPlaceholder`) checks every declared kind's next and verification argv against `^<[^<>]+>$`. `TestEveryDeclaredFailureKindProducesACompleteFinding` pins the empty next argv, the stop reason and the exact verification argv for this kind. Met for whole-token placeholders, which is the shape the requirement names.
- Product rule: the REQ-812 Known gap line is removed from `### Each failure becomes one complete finding`, and the Proof names the renamed test. Other UR-219 Known gap lines remain in `core-cli.md`, so `areas.md` stays untouched. Met.

Scope: the write set names the two `gittransaction` files. The cleanup test edit (D-02) is a one-line expectation change in a consumer of the shared finding; the core-cli edit is the rule update the REQ requires. Both are justified; no other file changed. RED `05d77698` fails both probe tests for the stated reason (checked by the integrator on an extracted tree: `<git-repository>` placeholder caught, populated next argv and old stop reason caught).

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at merge `641ab817af8f35fba2f78cd7be160d496ca86724` (run's detached gate checkout), then `advance --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-812-probe.sh`.
**Result:** ✓ All passing. Gate `GATE-EXIT=0 WALL=165s` on the first run. The probe passed both named tests, and the green-gate record was written for this revision.

**Red-green validation:**
- `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders` (`internal/gittransaction/transaction_findings_test.go`): ✗ at RED `05d77698` (kind `not_git_repository` emits placeholder `<git-repository>`) → ✓ at GREEN `e31b80a8` and at the merge.
- `TestEveryDeclaredFailureKindProducesACompleteFinding`: ✗ at RED (populated next argv and the old stop reason `mutating commands require a Git repository`) → ✓ at GREEN and at the merge.
- The integrator re-ran both tests on an extracted RED tree and saw these exact failures.

**New tests added:**
- None new. `TestEveryRemediationNamesTheRunningCommandRatherThanAPlaceholder` was renamed to `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders` and widened to any whole `<…>` token in both argv lists.

**Existing tests updated (cross-REQ impact):**
- `internal/cleanup/cleanup_apply_test.go` `TestCleanupPreflightRemediationMatchesEveryReachableFailureKind`: the not-a-Git-repository row now expects an empty next argv. Intentional contract change (D-02); the reason and verification argv expectations are unchanged.

**Heavy verification plan:**
- Range: `dbdf0baed8daaf181af4a3774c6a8d695555aaeb..641ab817af8f35fba2f78cd7be160d496ca86724`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the three Go files matched subtree `skills/do-work/tools/do-work-cli`.
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the three Go files matched subtree `skills`.
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`.
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`.

*Verified by work action*

## Review

**Overall: 95%** | 2026-12-05T11:28:33Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** M1 pre-existing: `requeststate/state_apply.go:138-141` adds a same-command `just` recipe to the not-a-Git-repository finding (unchanged by this diff) — impact-negligible → report only; M2 cleanup test row does not pin the stop reason (`cleanup_apply_test.go:144-154`; code copies it at `cleanup_apply.go:655`) — impact-negligible → report only; N1 placeholder regex misses embedded `--x=<y>` forms, none exist today (`transaction_findings_test.go:137`) — impact-negligible → report only; N2 adjacent `<count>` tokens in advance estimate argv (`advance_commands.go:169`, `evidence_gates.go:44`), outside this REQ — impact-negligible → report only
**Acceptance:** Pass — implementation and integration stages: the named gittransaction, cleanup and resultmodel tests pass at 641ab817; every BuildCommandResult caller and renderer handles an empty next argv.
**Restatement sweep:** redefined the `not_git_repository` finding's `next_argv` (now empty) and stop reason; `git grep` for `<git-repository>`, the old test name and the old stop reason across `skills`, `docs` and `_dev` finds only the updated `core-cli.md` rule and the unchanged underlying error text (`git_transaction.go:874`, used as evidence)
**Suggested testing:** 2 items
**Follow-ups created:** None (4 findings report only)

**Reviewer:** Claude (native Agent tool, general-purpose, foreground, session model; the builder was OpenAI Codex). Full report: `do-work/runs/work-2026-12-05-103058/REQ-812-review.md`. Integrator check: M1 verified at `requeststate/state_apply.go:138-141` (pre-existing, every lifecycle finding gets a same-command `just` recipe; not a placeholder) → report only. M2, N1 and N2 checked against the code and kept as report only. Entry-path sweep and checks (a)-(d) are in the full report; all passed.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `dbdf0baed8daaf181af4a3774c6a8d695555aaeb`
- Target: `641ab817af8f35fba2f78cd7be160d496ca86724`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `cleanup_apply_test.go`, `transaction_findings.go` and `transaction_findings_test.go` matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the same three files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `641ab817af8f35fba2f78cd7be160d496ca86724`; execution revision: `641ab817af8f35fba2f78cd7be160d496ca86724` (run's detached checkout, via `_dev/coordinated-runs/helpers/heavy.sh`)
- `do-work-cli-integrations`: executed, exit 0, 79 s
- `staged-skills`: executed, exit 0, 32 s
- `updater`: executed, exit 0, 70 s
- `installer`: executed, exit 0, 31 s

## Lessons Learned

- **What worked:** returning `nil` next argv for a failure the program cannot repair by itself, and putting the instruction in the stop reason, fit every renderer: JSON prints `[]` and text output skips the `next:` line.
- **What didn't:** nothing beyond the hand-back.
- **Worth knowing:** `plan-heavy-verification` puts its lanes under `heavy_verification.selected_lanes`, not `lanes`; reading the wrong key first showed only two of the four lanes, so the integrator ran `updater` and `installer` in a second drain.

## Orientation

`internal/gittransaction/transaction_findings.go` `failureTemplates` is the one place a transaction failure kind becomes a finding (through `BuildCommandResult`); every mutating command's refusal text and argv come from it.

## Timing

Observed 2026-12-05T10:32:47Z to 2026-12-05T11:28:34Z: 55m 47s total, 1h 01m 35s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 45m 25s | 1 |
| verification-gate | 8m 50s | 2 |
| review | 6m 34s | 1 |
| planning | 32s | 1 |
| handback-merge | 14s | 1 |

Slowest stage: builder-work / builder worktree build, 45m 25s, outcome success.
