---
id: REQ-885
title: 'Two tests no longer fail just because the computer is busy'
status: claimed
created_at: 2026-12-25T18:12:41Z
user_request: UR-253
domain: testing
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-883, REQ-884]
batch: fewer-stops-follow-ups
claimed_at: 2026-12-25T18:38:54Z
---
# Two Tests No Longer Fail Just Because the Computer Is Busy
## What
The test file `run_scope_capacity_test.go` runs clearly faster, and the updater test waits longer than 2 seconds for its own small web server. Then both pass when other sessions use the computer too.

## Why
During UR-251 (fewer stops for the user) the full test run needed five tries. All tests in the slow file passed each time, but the file went over its 30-second limit. The updater test failed once because its web server did not answer in time. Each false failure costs a new full run of about five minutes.

## Context
The slow file is `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go`:
- `do-work/test-durations.tsv` shows 18 to 20 seconds on most runs from 22 to 24 December, and 31 to 39 seconds on four busy runs of 25 December.
- Measured alone on 25 December at 20:10 with a load of 2 to 4: 27 tests, all green, 25 seconds. No single test is slow, the longest takes 2 seconds.
- The time goes into starting programs. The file has 33 places that make a new Git repository, and each one costs three Git calls before the test begins, and then a commit. It has 83 places that start the CLI program.

The updater test is `_dev/tests/update-script-behavior.sh`, function `start_archive_server`. Its loop makes 100 checks with a pause of 0.02 seconds, so it gives up after about 2 seconds with `archive fixture server did not start`. It failed at a load above 50 and passed on the next run.

Two lessons in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` cover exactly these cases. Read these two with `grep`:
- `fixture-cost-is-subprocess-spawning`: build each start repository once in `TestMain` and copy it for every test. It also names three traps.
- `fixed-wait-under-parallel-load`: a wait that ends when the event comes costs nothing, so give it a generous limit. That fix used 15 seconds.

## Detailed Requirements
- `run_scope_capacity_test.go` takes clearly less time on the same computer. No number was given. About half of today's time, so about 12 seconds, is the working target: busy runs took up to twice the normal time.
- The updater test gives its web server more than 2 seconds. It still goes on as soon as the server is ready, and it still fails with a clear message when the server never starts.

## Constraints
- Every check in both tests stays.
- The 30-second limit for a test file stays. Moving tests into another file, only to get under the limit, does not count as faster.
- The user asked for the capture only. Nothing is built by it.

## Builder Guidance
Measure first, then change the biggest cost. The setup helpers are in `queue_commands_test.go` and `advance_commands_test.go`, so a fix there helps the whole package. Running these tests in parallel probably does not help: `_dev/tests/run-go-tests-with-budget.sh` adds up the time of each test.

15 seconds for the web server is a good start. Stay below the 120 seconds after which the server ends itself.

## Red-Green Proof
**RED prompt/case:**
1. `go test ./internal/lifecycleadvance/ -count=1 -v` in `skills/do-work/tools/do-work-cli`, and add up the tests of `run_scope_capacity_test.go`. Measure the old and the new version in turn on a calm computer.
2. Start the updater test with a web server that writes its address only after 3 seconds.
**Why RED now:** The file needs about 25 seconds, and the updater test gives up after about 2 seconds.
**GREEN when:** The file needs about 12 seconds with the same tests, and the late server is accepted. A server that never writes its address still makes the test fail. The normal test run and the `updater` part are green.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. The two matching lessons are named under Context.

## Full Context
See `do-work/user-requests/UR-253/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: 1) code-review without a scope must not resume a review that is active in another session. 2) Remove the two leftover lines about asking for the request size: review-work.md:371 and capture.md:268. 3) Make run_scope_capacity_test.go faster and give the updater test more than 2 seconds for its web server.*
