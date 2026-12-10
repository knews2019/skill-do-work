Branch: worktree-agent-REQ-866-retire-success-with-holds-and-warned-files-once
Tip commit: 1afd29a54a75b24632a94fa738171a14180be7ab

## Files
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified) — removed `result.Outcome = resultmodel.OutcomeFindings` in `planResult` so held candidates no longer flip a retire plan or landed commit away from `success`.
- `skills/do-work/actions/retire.md` (modified) — updated Step 2 to list each file from `RETIRE-WARN-CODE-REFERENCE` findings once, with the candidates that name it.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified) — flipped `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder` and `TestRetireAgeHoldPreventsPlanningAndCommit` (from REQ-842, removing coverage checks) to expect `success` and exit 0, tightened `TestRetireRefusesUnreadableInputs` to assert `refused` and exit 1, and added `TestRetirePlanAndCommitSucceedWithHeldCandidate`.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (modified) — updated `TestRetireStandaloneSharesMemberSafeguards` and `TestRetireStandaloneNeverEscapesParentOwnership` (from REQ-835, standalone retirement safeguards) to expect `success` and exit 0 on held runs while keeping all hold, no-change, and unchanged-tree assertions.

## Tests
- `go test -p 1 ./internal/cleanup/ -run 'Retire'` (baseline before edits) — passed (`ok ... 18.109s`).
- `go test -p 1 -v ./internal/cleanup/ -run 'TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder|TestRetirePlanAndCommitSucceedWithHeldCandidate|TestRetireRefusesUnreadableInputs'` (RED, before editing `retire_commands.go`) — failed as expected (`FAIL ... 1.002s`); refusal test passed at exit 1.
- `go build ./... && go vet ./internal/cleanup/ && gofmt -l internal/cleanup && go test -p 1 -v ./internal/cleanup/ -run 'TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder|TestRetirePlanAndCommitSucceedWithHeldCandidate|TestRetireRefusesUnreadableInputs'` (GREEN) — passed (`ok ... 1.474s`, `gofmt -l` empty).
- `go test -p 1 ./internal/cleanup/ -run 'Retire'` (after edits) — passed (`ok ... 16.699s`).
- `go test -p 1 -v ./internal/cleanup/ -run 'TestShowPrintsRetiredRequestByteForByteFromGit' && gofmt -l internal/cleanup` — passed (`ok ... 0.791s`, `gofmt -l` empty).

Focused tests passed on first try: yes

Cross-REQ test updates: intentionally updated held-candidate exit-code assertions from exit 1 to `success` (exit 0) in REQ-842's `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder` and `TestRetireAgeHoldPreventsPlanningAndCommit` (`retire_test.go`) and REQ-835's `TestRetireStandaloneSharesMemberSafeguards` and `TestRetireStandaloneNeverEscapesParentOwnership` (`retire_standalone_test.go`), because REQ-866 changes held candidates from `findings` (exit 1) to `success` (exit 0) while preserving all hold findings and zero-mutation behavior.

Red-green evidence:
- `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder`
  - RED: `retire_test.go:240: [retire --dry-run]: outcome findings exit 1, want success and 0`
  - GREEN: `--- PASS: TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder (0.30s)`
- `TestRetirePlanAndCommitSucceedWithHeldCandidate`
  - RED: `retire_test.go:916: dry-run: outcome findings exit 1, want success and 0`
  - GREEN: `--- PASS: TestRetirePlanAndCommitSucceedWithHeldCandidate (0.61s)`

## Decisions
- `D-01` (`DECIDE & STATE`): Modified `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` outside the request's `write_set`. Its two all-held tests (`TestRetireStandaloneSharesMemberSafeguards` and `TestRetireStandaloneNeverEscapesParentOwnership`) pinned `exit != 1` under the pre-REQ-866 behavior and run as part of `go test -p 1 ./internal/cleanup/ -run 'Retire'`. Updating them to assert `result.Outcome == resultmodel.OutcomeSuccess && exit == 0` while keeping every hold, zero-change, and unchanged-tree assertion aligns them with REQ-866.

## Discovered Tasks
None.

## Lessons read
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (entries tagged `guard-on-one-entry-path` and `destructive-next-argv`)

## Checks
1. Planned the exact code, action prose, and test changes before editing any file, and worked RED then GREEN.
2. Stayed inside REQ-866's scope, with one required test update outside `write_set` recorded in `D-01`.
3. Ran `git diff --stat main...HEAD`, re-read all four changed files, verified `git status --short` is empty in the worktree, and confirmed no debug output or unfinished markers remain.
