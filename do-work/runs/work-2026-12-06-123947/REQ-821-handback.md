## Commits

- `e94ae714` RED — Pin eligible retire member status evidence.
- `619abf4b` GREEN — Show eligible retire members with exceptional statuses.
- Branch `t3/implement-req-821`.

## Files

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go`
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`
- `skills/do-work/actions/retire.md`

## Scope changes

Reused the existing typed member records. The planned edit to `retire_plan.go` was unnecessary and was dropped during triage.

## Red-green evidence

`TestRetireDryRunReportsNonCompletedMemberDetails` failed with empty member evidence before the implementation and passed after. The test verifies eligibility, both exceptional statuses, and omission of completed members.

## Verification

- Focused baseline and GREEN probes passed.
- Uncached cleanup package tests passed (34.514 s). Cleanup go vet passed.
- `shipped-package-reference-contract.sh`, `quiet-grep-pipeline-audit.sh`, gofmt and `git diff --check` passed.
- Baseline gate at `461befda` exited 1 in 84s. `TestLiveArchiveDurationsMatchTheCalibratedFigures` failed on the August archive count and median. Advance recorded the baseline and refused green evidence.

## Decisions

- Added one `member_status` evidence line per exceptional member to the eligible finding in dry-run output. Status uses the normalized request record.
- REQ-822 owns lookup formatting. Preserve the Step 2 reporting instruction when integrating REQ-823's action edits.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Retire dry-run reports exceptional member outcomes.** Installed copies show the ID, title and status of each eligible member with a status other than completed before asking to retire it.

## Proposed lesson

None.
