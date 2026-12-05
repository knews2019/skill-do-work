---
id: REQ-807
title: 'Testing API counts tester-name and feedback limits in characters'
status: completed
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
review_at: 2026-12-05T00:07:09Z
commit: 3acf4040a0325653e8ab2327805e52a90a2353b0
heavy_verified_at: 2026-12-05T00:07:09Z
heavy_verified_revision: 3acf4040a0325653e8ab2327805e52a90a2353b0
completed_at: 2026-12-05T00:07:18Z
release_at: 2026-12-05T00:07:18Z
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
- [x] **[PLAN]:** Two rune-count comparisons and one handler-level test (D-02, D-03).
- [x] **[APPLY]:** Exactly that, plus the Known gap and area-map lines.
- [x] **[UNIFY]:** git diff --stat e8292d8b 6b5bf093 shows the five planned files; gofmt and go vet clean; the Testing tests pass; no debug output.
*Source: see `do-work/user-requests/UR-218/input.md` (owner answer: count characters, fix the server).*

## Decisions
The REQ has no open questions.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names both comparisons by file and line and gives the test cases. No pre-flight (Route A records none). Value: no exploration for two located lines. Risk: none.
- **D-02 (DECIDE & STATE, scope)** — The `write_set` names `testing_api_test.go`, which does not exist. The Testing API tests live in `testing_test.go`, so `TestTestingApiCountsLimitsInCharacters` goes there, next to `TestTestingApiValidation`. Value: one home for the API tests. Risk: none.
- **D-03 (DECIDE & STATE, plan)** — Both checks use `utf8.RuneCountInString`, which counts Unicode code points. A name with combining marks can count more letters than a person sees, but the browser's `maxlength` counts UTF-16 units, so for Cyrillic and Greek all three agree. The test also checks the 80-letter boundary, not only 50 and 81. Value: the server no longer refuses what the browser accepts. Risk: low; an emoji can count 1 on the server and 2 in the browser, which only makes the server more permissive.

<!-- D-XX counter: last used D-03. Next decision: D-04. -->

## Implementation Summary

**Files changed:**
- `skills/do-work-board/tools/queue-kanban/testing.go` (modified)
- `skills/do-work-board/tools/queue-kanban/testing_api.go` (modified)
- `skills/do-work-board/tools/queue-kanban/testing_test.go` (modified)
- `docs/product-requirements/kanban-board.md` (modified)
- `docs/product-requirements/areas.md` (modified)

**What was done:** `validateTesterProfileName` and the feedback check now compare `utf8.RuneCountInString` with 80 and `testingApiMaxFeedbackChars`, and both comments say the limits count characters. The new test posts 50, 80 and 81 Cyrillic letters as a name and 10000 and 10001 as feedback. The two Known gap lines are gone and both Proof lines name the new test. No Known gap remains, so the `kanban-board` row of the area map is `covered`.

## Discovered Tasks

- None.

## Qualification

**Gate records:** `advance REQ-807 --diff-range e8292d8b..6b5bf093` recorded the `qualify` gate as satisfied with no findings: no debug artifacts, no scope drift.

**Requirement trace against `git diff e8292d8b..6b5bf093`:**
- Tester name: `validateTesterProfileName` (`testing.go`) compares `utf8.RuneCountInString(profileName)` with 80.
- Feedback: the status handler (`testing_api.go`) compares `utf8.RuneCountInString(feedbackText)` with `testingApiMaxFeedbackChars` (10000). The 64 KiB body ceiling still admits 10001 Cyrillic letters (about 20 KB).
- Lock-in test: `TestTestingApiCountsLimitsInCharacters` accepts 50- and 80-letter names, refuses 81, accepts 10000 letters of feedback and refuses 10001 (D-02, D-03).
- Requirements doc: both Known gap lines removed, both Proof lines name the new test; the area map marks `kanban-board` covered, and the requirements file has no open pending question.

**Scope:** Route A has no `## Scope`. The test went to `testing_test.go`, because the `write_set` entry `testing_api_test.go` does not exist (D-02).

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at merge `3acf4040` (run's detached checkout); the GREEN probe `do-work/runs/work-2026-12-05-003500/REQ-807-probe.sh` through `advance` (runs the two named tests and requires a PASS line for each).
**Result:** ✓ Repository gate exit 0 (186 s, first run, load 6.8 at start); probe passed (2 tests); `green-gate` and `run-blocked-check` records satisfied. A first gate run at merge `6b5bf093` was stopped on purpose when the review fix arrived.

**Red-green validation:**
- `TestTestingApiCountsLimitsInCharacters` (`testing_test.go`): ✗ at RED `afd2ea8d` (50- and 80-letter Cyrillic names refused with "tester name must be at most 80 characters"; 10000 Cyrillic letters of feedback refused) → ✓ at GREEN `9ffa0899` and at the merge
- `TestTestingApiValidation`: ✓ at RED and GREEN, unchanged

**New tests added:**
- `TestTestingApiCountsLimitsInCharacters`

**Existing tests updated (cross-REQ impact):** none.

**Heavy verification plan:**
- Range: `e8292d8b85c84252aa3ada8794fb72d9cf2e25c5..3acf4040a0325653e8ab2327805e52a90a2353b0`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the three board files matched subtree `skills`

*Verified by work action*

## Review

**Overall: 99%** | 2026-12-05T00:07:09Z (reviewer: Gemini 4 Neon through T3 delegate, report `do-work/runs/work-2026-12-05-003500/REQ-807-review.md`)

**Checks:** every caller of `validateTesterProfileName` and the only feedback check now count runes; the browser's `maxlength` counts UTF-16 units, which is never fewer than runes, so the server cannot refuse a name the browser accepted; `covered` is honest (no Known gap, no open pending question); no bloat; RED really failed.

**Minor findings:**
- F1 (`testing_test.go`): the test checks status codes but not the error text of the two refusals, and sends no long non-Latin `testedBy` to the status endpoint — impact-negligible → report only (`validateTesterProfileName` is the one check both endpoints call).
- F2 (`testing_api.go`): the feedback-limit comment said the browser input counts the same way, but no browser input limits feedback. Confirmed — impact-negligible → fixed in the branch commit merged as `3acf4040`.

**Acceptance:** Pass at merge `3acf4040`.
**Follow-ups created:** None.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `e8292d8b85c84252aa3ada8794fb72d9cf2e25c5`
- Target: `3acf4040a0325653e8ab2327805e52a90a2353b0`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the three board files matched subtree `skills`

## Heavy Verification Result

- Target: `3acf4040a0325653e8ab2327805e52a90a2353b0`; execution revision `3acf4040a0325653e8ab2327805e52a90a2353b0` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set)
- `queue-kanban-javascript`: executed, exit 0, 8 s
- `queue-kanban-browser`: executed, exit 0, 87 s (no skip)
- `staged-skills`: executed, exit 0, 36 s
