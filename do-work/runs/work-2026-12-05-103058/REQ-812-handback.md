# REQ-812 hand-back

Route A. Branch `worktree-agent-REQ-812-not-git-finding-names-no-placeholder` from `010bab90`.

## Commits

- RED `05d7769884acb93647751efdad6763f8c392b43a` exercises the missing behavior with tests only.
- GREEN `e31b80a893abd16f7ddf77ea9bb02692c05b96e2` supplies the manual next step and updates the cleanup expectation and product rule.

## Files

- `skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings.go` — Tell callers to rerun with `--repo-root` set to the root of a Git repository. The rendered finding carries `next_argv: []` and verifies with `git rev-parse --show-toplevel`.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings_test.go` — Check both argv lists across all declared failure kinds for angle-bracketed placeholders. Require manual guidance and the exact verification argv for this refusal.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` — Expect empty next argv when cleanup projects this refusal.
- `docs/product-requirements/core-cli.md` — Remove the REQ-812 known gap and point to the revised test name.

## Scope changes

Cleanup's existing table test needed a one-line expectation update because it consumes the shared finding. The core-cli proof points to the revised test name. Other known gaps remain, so the area still reads `not covered`.

## Red-green evidence

- The probe exits 1 on the original revision because the revised test name has no PASS line.
- At RED, `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders` caught `<git-repository>`. `TestEveryDeclaredFailureKindProducesACompleteFinding` caught the populated next argv and missing rerun guidance.
- Both tests passed on GREEN. The cleanup preflight test also passed with its updated expectation.

## Verification

- `bash do-work/runs/work-2026-12-05-103058/REQ-812-probe.sh` passed when run from the builder worktree.
- `go test -count=1 ./internal/gittransaction/... ./internal/cleanup/... ./internal/resultmodel` and `go vet ./internal/gittransaction ./internal/cleanup ./internal/resultmodel` passed.
- A built CLI running cleanup on a scratch non-Git repository returned a refusal, empty JSON next argv, the rerun guidance, and the original verification argv. The queued file remained in place and the result listed zero changes.
- Probe syntax, quiet-grep audit, and `git diff --check 010bab90..HEAD` passed. Reviewed all four changed files and confirmed the builder worktree was clean.
- Pre-flight recorded **no**. Route A skips pre-flight. The coordinator's baseline reported `GATE-EXIT=1 WALL=111s REV=b21dae95c05f6823e7ef524911f1c8aef84cd118` in the board suite. The builder ran focused verification.
- P-A-U evidence for integration. Planned the focused finding and proof. Applied the template fix, regression changes and product-rule update in RED and GREEN commits. Unified by reviewing the four-file diff and running the focused suites, static checks and CLI fixture.

## Decisions

- D-01 — Use `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders` and `TestEveryDeclaredFailureKindProducesACompleteFinding` in the integration probe. The revised test name lets the probe detect a checkout that lacks the regression.
- D-02 — Update the existing cleanup consumer assertion with the changed transaction contract. Cleanup preserves the finding's rerun guidance and verification argv when it wraps the refusal.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Git Repository Root Required**

When a write command cannot find a Git repository, do-work-cli tells you to rerun with `--repo-root` set to the repository root and provides `git rev-parse --show-toplevel` to verify it.

## Proposed lesson

None.
