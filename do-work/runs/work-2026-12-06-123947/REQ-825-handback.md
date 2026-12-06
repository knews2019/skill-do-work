# REQ-825 hand-back

Route B. Branch `t3/req-825-approval-warning`. Build base `ed3bc020`. Scratch evidence and proposed working REQ are in `/tmp/work-2026-12-06-123947/825/`.

## Commits

- `69b9fd9e` RED regression tests.
- `25cd5e5ba20b506df1e5d900a3e511b8d5b785ae` GREEN implementation and docs.

## Files

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` collects path mentions separately from holds.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` emits the advisory beside its eligible UR.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` covers the report and live-reader fixture and verifies an asset hold with a coexisting text mention.
- `skills/do-work/actions/retire.md` presents the warning and live-reference check before approval.
- `docs/product-requirements/core-cli.md` records the rule and test proof.

## Scope changes

None. Queue edits are local and uncommitted. No release, push or live retirement.

## Red-green evidence

`TestRetireDryRunWarnsAboutArchivePathMentions` failed at RED with `RETIRE-HELD-CODE-REFERENCE`. It passed at GREEN alongside `TestRetireHoldsURForEveryUnsafeCondition/embedded_image`. The latter requires the asset hold to be the only hold. The GREEN probe also asserts the warning is presented in Step 2 before approval.

## Verification

- Preflight on `ed3bc020`: named dry-run, independent-hold and exceptional-member tests passed. The supplied gate at `c37346e4` exited 0 in 127s. Only release files and queue records changed between that gate and the build base. Preflight evidence is recorded in the proposed REQ. The shared baseline was not written.
- `go test -count=1 ./internal/cleanup/...` passed in 41.462s.
- Shipped package reference contract, action shell blocks, quiet-grep audit and contract regressions all exited 0. Both probes passed Bash syntax checks and ShellCheck. `git diff --check ed3bc020` passed.
- The integrator owns the post-merge maintainer gate.

## Decisions

One `RETIRE-WARN-CODE-REFERENCE` warning per eligible UR, including the mentioning files and the paths they match. The warning leaves the exit status of an otherwise successful plan intact. The action asks the user to check live reads before approval. REQ-823 covers project tests and approval-gated revert after the commit.

## Integration seams

REQ-821 member evidence and REQ-823 post-commit test instructions are already on the build base. Main merged REQ-822 after the branch point. That work also touches `retire_plan.go`, `retire_test.go` and the core CLI requirements. Check the combined diff and rerun the focused probe after merging.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Retire warns about files that mention archive paths.**

The plan lists the files under each eligible UR so the user can check live reads before approving retirement.

## Proposed lesson

None.
