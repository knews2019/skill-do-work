## Commits

- `787db3b2` RED. Retire a completed and a cancelled member and demonstrate the missing outcome on both committed lines.
- `d32a2c1b1cf4257f3f11efc76f4bee9a3c2e0f2b` GREEN. Branch `t3/implement-req-822-backfill`.

## Files

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go`
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go`
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go`
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go`
- `do-work/archive/retired.md`
- `docs/product-requirements/core-cli.md`

## Scope changes

All seven planned files landed. The maintainer explicitly approved the historical backfill in the implementation worktree.

## Red-green evidence

`TestRetireCommitPreservesMemberOutcomes` failed on both missing statuses before implementation. At GREEN it read completed and cancelled from both the committed text and the shared parser.

## Verification

- Focused baseline and GREEN probes passed. Full CLI repositorymodel and cleanup suites passed, including show, link anchors and later batches. The board grammar test passed and the marked fixture blocks matched byte for byte.
- Rechecked all 78 statuses from the source paths at e504db45. The counts were 70 completed, 6 cancelled and 2 completed-with-issues. Removing the inserted fields restored every original byte. Show returned the bytes of historical cancelled REQ-454.
- Board build wrote its binary to private scratch. Go vet passed for both CLI packages and the board module. Gofmt, quiet-grep audit and git diff --check passed.
- The full board suite reproduced TestLiveArchiveDurationsMatchTheCalibratedFigures (August 15 count 22 vs 25, median 19.875 vs 19.6). Both canonical baselines at 461befda exited 1, in 84s and 58s. Pre-flight recorded the passing focused baseline with actual gate exit 1. Advance refused green evidence with GATE-EVIDENCE-NOT-GREEN.

## Decisions

- The labeled status field follows the path and precedes the optional What sentence. The CLI exposes the copied value as FinalStatus. UR records and the shared ID prefix retain their grammar.
- The board reads only ID membership. Its paired fixture changed with the CLI fixture. Suite versioning belongs to integration.
- REQ-821 also edits the cleanup test file. Preserve the tests from both requests when integrating. REQ-823 owns the action change.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Retired work items show their final status.** Each new REQ lookup line shows the archived item's outcome, so readers can distinguish cancelled work from completed work directly in the retired list.

## Proposed lesson

None.
