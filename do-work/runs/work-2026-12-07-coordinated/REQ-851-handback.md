# REQ-851 hand-back — serial CLI queue claims

The builder branch is ready for integration. Both retired flags now return usage errors. Queue-mode advance commits at most one claim per pass and still holds archive duplicates before dispatch.

| Item | Value |
| --- | --- |
| Builder branch | `t3/implement-req-851-serial-workflow` |
| Builder worktree | `/Users/t2/.t3/worktrees/skill-do-work2/t3-a8b0eaf2-149cf926ba9a495c` |
| Base | `ef52adf19a55a0ae1c39a67eb2e25b61bf8fd546` |
| Tests-only RED | `64e6706a5752c08843b2058171dd38be1b4b4264` |
| GREEN and branch tip | `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662` |
| Worktree status | Clean after the GREEN commit |

## Implementation summary and checked scope

All 12 changed paths match `## Scope` and `write_set` in the main REQ. Scope changes and integration seams are empty.

| Verb | Path | Verified change |
| --- | --- | --- |
| Modify | `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands.go` | Removes the retired grammar and its simple-mode conflict. Unknown tokens use the existing validator. |
| Modify | `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` | Removes synthetic exclusions and argv forwarding. Plain selection reports the first ranked record and its estimate, while the full projection remains available. |
| Modify | `skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go` | Removes the retired option field. |
| Modify | `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` | Removes capacity logic, stops dispatch after one committed claim, and holds lower-ranked archive duplicates. Fixed scope, blocked-probe evidence, ownership, repair ordering and typed stops continue to drive the serial path. |
| Modify | `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` | Removes capacity and dispatch-bound fields and their text output. |
| Modify | `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go` | Checks plain ranking and genuine exclusions through the CLI and keeps the full wave priority proof. |
| Modify | `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection_test.go` | Exercises serial projections, priority, probe evidence, explicit and UR targeting, and targeted dependency closure with supported options. |
| Modify | `skills/do-work/tools/do-work-cli/internal/nextselection/next_types_test.go` | Checks the surviving wave, simple and skip-impact grammar. |
| Modify | `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` | Adds three exact usage proofs and a lower-ranked archive collision proof. Checks one claim per wave pass, skip-impact targeting and serial partial progress. |
| Modify | `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` | Adapts the fixtures to serial passes. Keeps saved membership, continuous admission, repair priority, malformed members, stop reasons, foreign and held claims, and symlink-equivalent ownership covered. |
| Modify | `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` | Verifies the surviving typed queue state in text and JSON. |
| Modify | `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` | Updates the current selector routing line. |

## Red-green and checks

- **Locked preflight** — Canonical `advance` bound the focused probe to the working REQ, and the baseline recorded `launched: true`, exit `0`. The canonical repository gate was consulted for existing evidence. The earlier green had been invalidated by an intervening commit. Evidence is in `REQ-851-preflight-advance.json` and the executable baseline command is `bash do-work/runs/work-2026-12-07-coordinated/REQ-851-preflight-probe.sh`.
- **RED** — `go test -count=1 -v -run '^TestQueueCommandsRejectRetiredOptions$' ./internal/lifecycleadvance` exited `1`. All three forms returned CLI exit `0` in fixtures with eligible `REQ-001`. The tests-only RED commit holds the same final assertions as GREEN.
- **GREEN** — The same Go command exited `0`. `next --fan-out 2` returns `NEXT-USAGE`. `advance --fan-out 2` and `advance --run-member REQ-001 --active-ceiling 2` return `ADVANCE-USAGE`. Each exits `2`, names the exact unrecognized token, and leaves queue bytes, HEAD, the index bytes and Git status unchanged. The first implementation run exposed that the test expected the message without its existing usage suffix. The assertion was corrected, then rerun and recorded RED on the tests-only revision before the final GREEN run.
- **Focused regression** — 4 Go packages passed with `DO_WORK_HEAVY_TESTS=1` for the targeted tests, including selector, lifecycle, recovery, worktree lifecycle, hidden-flag parity, and result rendering. `TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim` proves a lower-ranked duplicate is held before the top-ranked request is claimed, with a second ordinary request left pending.
- **Full CLI Go suite** — The repository budget runner executed `go test -json -count=1 ./...` from the CLI module. Exit `0` with 1,170 tests in 85 seconds. The slowest test file took 19.99 seconds against the strict 30-second file budget.
- **Native checks** — `go vet ./...` exited `0`. `gofmt -l` on all changed Go files was empty. `git diff --check` passed. The deletion sweep found only the three rejection rows across live code and instructions. Historical lessons and changelog entries retain their original text.
- **Environment and logs** — Go `1.27.4` on `darwin/arm64`. Physical `TMPDIR` was `/private/tmp/do-work-coordinated-20261207/build-REQ-851/tmp`, owned by `t2:staff` with process group `staff` verified explicitly for the setgid fixtures. Logs are in its parent as `red.log`, `green.log`, `focused.log`, `go-test-budget.log`, `go-vet.log`, `gofmt.log`, and `deletion-search.log`.
- **Integration verification** — The maintainer gate, any selected heavy lanes, and the post-merge release check belong to the integrator.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]** Route C triage, frozen 55-minute P50 reuse, plan validation, exploration, scope mirror, lesson consult and focused preflight are recorded in the main REQ and run records.
- [x] **[APPLY]** Tests-only RED followed by the serial GREEN implementation, confined to the declared paths.
- [x] **[UNIFY]** Reviewed the merge-base diff, matched all file paths to scope, ran native lint and regression checks, and confirmed the committed builder checkout is clean.

## Decisions

- **D-01 — Keep the full ready input for collision holds.** Plain `advance` keeps the public one-record projection. The queue checks the other ready records for actual archive collisions, preserving hold order and the serial selection and estimate without synthetic exclusions.
- **D-02 — Use the existing usage validator.** Both entry points report their own typed usage code. Saved replay retains its current member and filter syntax. The tests pin the current validator’s exact flag name and usage suffix.
- **D-03 — Prove partial progress with one claim.** The retired fixture attempted two claims and refused the second. The surviving partial-result proof reports an earlier blocker and a later successful claim in the same pass.

## Discovered Tasks

None.

## Continuation after integration

Remove `--active-ceiling 3`, retain `--continuous` and every saved `--run-member`, and use one claim per advance. For the latest saved run state, replay:

```sh
do-work-cli --format json advance --continuous --run-member REQ-842 --run-member REQ-849 --run-member REQ-850 --run-member REQ-851
```

## Proposed changelog

**Serial CLI queue claims**

Queue advance now claims one request at a time. Saved runs still resume through their member IDs, and `--continuous` still admits newly eligible work.

- Removed the retired `--fan-out` and `--active-ceiling` CLI flags and their capacity output.
- Archived duplicates still enter a hold before the pass claims eligible work.

Proposed minor bump to `0.342.0` from `0.341.3` because direct CLI callers lose accepted arguments and result fields. This delivery closes UR-234 after integration and finalization.

## Proposed lesson and lesson reads

- [family: closed-enumeration-for-a-condition] **Before deleting a synthetic selection finding, trace its consumers to any state change.** Plain advance used omitted ready records to discover archive duplicates. Preserve the actual hold predicate on the complete ready input and pin it with a duplicate ranked below the ordinary selected request. `TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim` verifies both the hold and the claim order.
- Consulted `do-work/lessons-index.md`. No `required_lessons` entry fit the indexed budget. The CLI satellite is marked `slugged: partial` and was read separately under the CLI prime’s touch rule, with particular attention to collision holds, projection before dispatch, and in-flight stop evidence. No required lesson path was missing.
