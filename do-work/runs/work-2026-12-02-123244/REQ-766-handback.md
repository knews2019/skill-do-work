# REQ-766 hand-back: exit-summary rows and the periodic-check test

Builder: the orchestrator session, on the worktree rung. Branch `worktree-agent-REQ-766-exit-summary-rows-and-periodic-check-test`, one commit: `7292f540`.

## File manifest

- `skills/do-work/actions/work-reference.md` (modified): Composed Exit Summary (Step 1)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified, one test added)

## What changed

- Row 10, "Outside-this-run section", lists `queue_advance.outside_scope`: ready requests that were not members of the run.
- Row 11, "Unfinished-claims section", is for a session that stops while the run still waits on unfinished claims. It covers the three stop reasons that name such claims (`capacity-paused`, `members-in-flight`, `unfinished-claims`) and says where each one's ids are.
- The opening paragraph maps every stop reason: `scope-complete` gets its own headline, `nothing-selected` and `no-claimable-member` use the queue-state headlines, the other three are row 11.
- The judgment paragraph says when row 11 renders at all, and the closing sentence no longer says that only a committed claim continues the loop (addendum from the REQ-765 review).
- `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` walks a coordinator's periodic replay through its states: builds running with full slots, a capture mid-run, a freed slot, the last build running, a fresh selection at a check, and the end.

## Evidence

- RED before, by the captured proof: `grep -c 'outside_scope\|capacity-paused' skills/do-work/actions/work-reference.md` was 0 at `5a53bfa7`. GREEN: both terms are in the table.
- The new test passes on the current code. With `queue_commands.go` from `539af142` (release 0.334.0) it fails: `last build running: the run was reported finished with claims still in do-work/working/: [REQ-773]`.
- `go vet` clean and `go test ./internal/lifecycleadvance/ -count=1` ok on the branch; `_dev/tests/shipped-package-reference-contract.sh` exit 0; `python3 _dev/tests/instruction-reading-volume.py` exit 0; `gofmt -l` empty; `git diff --check` clean.

## Decisions

- D-02 DECIDE & STATE: one row (row 11) covers the three stop reasons that name unfinished claims. The reader's action is the same for all three: continue a claim, then replay the continuation. The trigger cell says where each reason keeps its ids.
- D-03 DECIDE & STATE: row 11 renders only when the session stops before the run has ended. A pass with one of these stop reasons is a wait in the loop, so in a normal run the row never appears.
- D-04 DECIDE & STATE: `scope-complete` gets a headline of its own, `This run's requests are finished.`, because the existing headlines all describe an empty or blocked queue, and a finished fixed-scope run can leave ready work in the queue (row 10).
- D-05 DECIDE & STATE: the test lives in `run_scope_capacity_test.go` beside the tests whose helpers it uses. It repeats single states that other tests cover, on purpose: its subject is the sequence a periodic check walks.

## Discovered Tasks

- A member that `no-claimable-member` leaves behind because its queue file is damaged (`INVALID-REQUEST`, `REQUEST-SNAPSHOT-STALE`) has no row in the Composed Exit Summary. Rows 2 to 5 cover the other reasons. impact-negligible → report only

## Lesson evidence

Read `_dev/primes/prime-action-files.md` (cross-referencing rules, the alternate-writer trap) and `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`. The dropped satellite `lessons-do-work-cli.md`: read its two newest bullets, both about this code. No required entry was missing.

## P-A-U

- PLAN: two rows, one headline, two corrected sentences in the exit summary; one sequence test with the existing helpers.
- APPLY: two files, as planned.
- UNIFY: `git diff --stat` shows the two files; checked the table still has one header and that rows 10 and 11 have five cells each; `gofmt -l` empty, `go vet` clean, `git diff --check` clean, no debug output.
