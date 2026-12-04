---
id: REQ-807
title: 'Testing API counts tester-name and feedback limits in characters'
status: claimed
created_at: 2026-12-04T23:20:42Z
user_request: UR-218
domain: backend
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work-board/tools/queue-kanban/testing.go, skills/do-work-board/tools/queue-kanban/testing_api.go, skills/do-work-board/tools/queue-kanban/testing_api_test.go]
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-04T23:55:09Z
  basis:
    - trivial short-circuit
claimed_at: 2026-12-04T23:55:02Z
route: A
---
# Testing API Counts Tester-Name and Feedback Limits in Characters
## What
The Testing view limits a tester name to 80 characters and returned feedback to 10000 characters. The browser input (`web/template.html:556`, `maxlength="80"`) and both error messages count characters, but the server uses Go `len()`, which counts UTF-8 bytes. Make the server count characters (runes).
## Requirements
- `validateTesterProfileName` (`testing.go:145`) compares the rune count, not the byte length, against 80.
- The feedback check (`testing_api.go:186`, constant `testingApiMaxFeedbackChars`) compares the rune count against 10000.
- A lock-in test: a 50-letter Cyrillic name is accepted, an 81-letter name is refused, and a feedback text of 10000 Cyrillic letters is accepted while 10001 is refused.
- When this REQ completes, update the "Known gap" lines of the rules `### Tester profiles` and `### What each transition writes` in `docs/product-requirements/kanban-board.md`. If no known gap remains in that file, set the `kanban-board` row of `docs/product-requirements/areas.md` to `covered`.
## Why
The owner ruled on 2026-12-05 that the limits count characters. Today a 50-letter Cyrillic or Greek name (100 bytes) is accepted by the browser and then refused by the server with "must be at most 80 characters", which is false.
## Red-Green Proof
**RED prompt/case:** POST a 50-letter Cyrillic tester name to `/api/testing/profile` in `testing_api_test.go`.
**Why RED now:** `len()` counts 100 bytes, which is over 80, so the server answers 400.
**GREEN when:** the 50-letter name is saved, an 81-letter name is refused, and the same character rule holds for feedback at 10000.
**Validation:** Inferred during capture.
## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers live payload cache inputs and the `cache-fingerprint-inventory` family.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — cost 10,000 tokens (over budget; `slugged: partial`). Matching reason: its row covers queue-kanban model, UI and testing behaviour.

## Capture Decisions
- `effort-mechanical`: two comparisons and one test in named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-218/input.md` (owner answer: count characters, fix the server).*
