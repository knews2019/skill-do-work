---
id: REQ-806
title: 'Live board cache hit rebuilds Recently done and future-stamp flags'
status: claimed
created_at: 2026-12-04T23:20:42Z
user_request: UR-218
domain: backend
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-04T23:35:15Z
  basis:
    - Route A
    - 4-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-04T23:33:26Z
route: A
---
# Live Board Cache Hit Rebuilds Recently Done and Future-Stamp Flags
## What
When no `do-work/` file changed, the live board (`queue-kanban serve`) reuses its cached board and refreshes only the generation time and the Timeline. Make a cache hit also rebuild everything else that depends on the current time: Recently done membership and the future-stamp flags and warnings.
## Requirements
- On a cache hit in `serve.go` (the branch near `serve.go:364-379` at 0.335.37), recompute from the cached parsed tickets, with the same single fresh instant used for `GeneratedAt`: column bucketing (`bucketColumns(..., now, recentWindow)`, `model.go:1755`) so a REQ whose completion left the Recently done window leaves that column, and `detectFutureTimestampFields` (`model.go:523`) with its data warnings, so a stamp that is no longer in the future loses its flag.
- Every other payload field that depends on the current time is rebuilt from that same instant too. Parsing and Markdown rendering stay cached.
- A lock-in test: with a warm cache and no file change, advance the server clock past the Recently done window (and past a future stamp) and assert the next response moves the REQ out of Recently done and drops the future-stamp flag and warning.
- When this REQ completes, update the "Known gap" line of the rule `### Time-based fields are rebuilt on every response` in `docs/product-requirements/kanban-board.md`. If no known gap remains in that file, set the `kanban-board` row of `docs/product-requirements/areas.md` to `covered`.
## Why
The owner ruled on 2026-12-05 that the maintainer prime's rule is right: "a tree fingerprint invalidates parsed inputs, not wall-clock outputs" (`_dev/primes/prime-kanban-board.md`, now moved to the kanban-board requirements). Today a REQ can stay in Recently done for hours after its window ends, and a corrected clock can keep a stale `⚠ future stamp`, on the live board only. The static board rebuilds everything, so the two disagree.
## Red-Green Proof
**RED prompt/case:** In `serve_test.go`, build a live server over a fixture with one REQ completed 23h before the fake clock (window 24h) and one REQ with a `claimed_at` 10 minutes ahead. Request `/board-data.js`, then advance the fake clock by 2 hours without touching any file and request again.
**Why RED now:** the cache hit keeps the first build's columns and flags, so the completed REQ is still in Recently done and the future-stamp flag remains.
**GREEN when:** the second response has the completed REQ out of Recently done, the future-stamp flag and its warning gone, and the existing `TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime` still passes.
**Validation:** Inferred during capture.
## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers live payload cache inputs and the `cache-fingerprint-inventory` family.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — cost 10,000 tokens (over budget; `slugged: partial`). Matching reason: its row covers queue-kanban model, UI and testing behaviour.

## Capture Decisions
- `effort-substantive`: bucketing mutates per-ticket placement fields and appends warnings, so re-running it on cached tickets needs a careful split between parse-time and time-derived state.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-218/input.md` (owner answer: the prime is right, fix the code).*
