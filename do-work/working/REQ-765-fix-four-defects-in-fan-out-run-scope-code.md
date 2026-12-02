---
id: REQ-765
title: 'Fix: four defects in the 0.334.0 fan-out run scope code'
status: claimed
created_at: 2026-12-02T12:29:01Z
user_request: UR-196
related: [REQ-766]
batch: fan-out-run-scope-repair
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go, skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-02T12:32:45Z
---

# Fix: four defects in the 0.334.0 fan-out run scope code

## What

Fix the four defects (F1 to F4) that the code review of release 0.334.0 found in queue-mode `advance`, with one regression test for each. All four are in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`.

## Review Evidence

Source: the session code review of commits `5816077a` and `539af142` on 2026-12-02. Each finding was confirmed by a throwaway test before capture. Surface-cost: N/A, these are direct bug fixes. Line numbers are as of `539af142`.

- **F1 (important).** `queue_commands.go:233` reports `stop_reason: scope-complete` when every frozen member is claimed, not when every member is finished. Observed: `advance --fan-out 2` claims two requests; a replay of the continuation before either finishes returns `scope-complete` with both ids in `capacity.owned_unfinished`. `skills/do-work/actions/work-finalization-reference.md` Step 10 tells the agent to write the session checkpoint and clean up on `scope-complete`, and the coordinator's periodic check replays the continuation while builds run, so a run can be ended mid-build.
- **F2 (important).** `dependencyStillOpen` at `queue_commands.go:405` only checks that a dependency has left `do-work/queue/` and `do-work/working/`. Observed: `advance REQ-711 REQ-712 --fan-out 1`; REQ-711 returns to the queue behind a gate repair; the repair is archived with status `failed`; the replay claims REQ-711 again. `skills/do-work/actions/work-reference.md` says a parent stays pending behind a failed repair. An explicitly named REQ bypasses `depends_on` at selection, so nothing else stops it.
- **F3 (medium).** At `queue_commands.go:375`, an unconsumed member that `queuePathForID` cannot find is marked consumed. Observed: a frozen member's queue file loses its `id` line mid-run; the replay reports `scope-complete` and no finding. Before 0.334.0 the member stayed in the run and `INVALID-REQUEST` was reported.
- **F4 (minor).** A run whose members are all finished reports `scope-complete` but still returns a non-empty `continuation_argv` when the checkout holds any other unfinished claim. Observed: a leftover claim REQ-739 plus a finished `UR-730 --fan-out 3` run.

## Detailed Requirements

- F1: a pass that claims nothing while a member of this run is still claimed reports a stop reason of its own, distinct from `scope-complete`. `scope-complete` is reported only when no member of the run is unfinished. Update every instruction file that reads `stop_reason` so the new reason means "wait for the builds", never "exit".
- F2: a member that returned to the queue is reopened only when its dependencies are satisfied in the sense selection already uses. A failed or cancelled dependency keeps it out.
- F3: a member whose queue file still exists but no longer parses stays in the run, and its exclusion is reported as it was before 0.334.0.
- F4: `stop_reason` and `continuation_argv` agree. A finished scope returns an empty continuation.
- One regression test per finding in `run_scope_capacity_test.go`, each failing before its fix.
- Keep the 12 existing tests in that file passing, and the rest of the CLI suite.

## Constraints

- Do not build this REQ with `do-work run --coordinate --fan-out`: F1 is a defect in that mode. Use the serial run.
- Keep the behaviour 0.334.0 shipped and tested: the ceiling, fixed scope, `--continuous`, the refusal over unfinished claims, and the unchanged serial loop.
- Follow the repository's release rules: this changes shipped files, so it carries a version and a changelog entry.

## Dependencies

None. REQ-766 depends on this REQ.

## Builder Guidance

The findings are certain; the shape of each fix is the builder's choice. For F1 the example name `members-in-flight` was suggested in review and is not binding. Prefer deleting code over adding it where a finding comes from logic that 0.334.0 added (the reopen and gate-repair admission paths), if a smaller rule meets the requirement.

## Red-Green Proof

**RED prompt/case:** Four cases, one per finding, as described under Review Evidence: replay with all members claimed and none finished (F1); explicit parent with a failed repair (F2); member file without its `id` line (F3); finished targeted run beside a leftover claim (F4).
**Why RED now:** At `539af142` the four cases return `scope-complete` mid-build, a second claim of REQ-711, a silent `scope-complete`, and a non-empty continuation.
**GREEN when:** Four new named tests in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` pass, each asserting the corrected result for its case, and `go test ./...` in `skills/do-work/tools/do-work-cli` passes.
**Validation:** Inferred during capture, from the probes run in the review.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 25701 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes `do-work-cli` queue code; its newest bullet, family `per-call-counter-for-a-standing-limit`, records the 0.334.0 change this REQ repairs.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-196/input.md` for complete verbatim input.

*Source: do-work capture-request: fix F1 to F4 from the 0.334.0 code review of queue_commands.go as one REQ, and add exit-summary rows for outside_scope and capacity pause plus a coordinator periodic-check test as a second REQ*
