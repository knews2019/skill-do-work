## Review: REQ-807 (Testing API counts tester-name and feedback limits in characters)

**Approve** — Both server length checks now count Unicode characters (runes), the lock-in test failed before the fix and passes after it, and the kanban-board area map status is honest.
Route A | `e8292d8b..6b5bf093` (merge `6b5bf093`, RED `afd2ea8d`, GREEN `9ffa0899`)

### What's built
- `validateTesterProfileName` (`skills/do-work-board/tools/queue-kanban/testing.go:147`) and the feedback check (`skills/do-work-board/tools/queue-kanban/testing_api.go:188`) now compare `utf8.RuneCountInString` against 80 and `testingApiMaxFeedbackChars` (10000) instead of UTF-8 byte length.
- `TestTestingApiCountsLimitsInCharacters` (`skills/do-work-board/tools/queue-kanban/testing_test.go:522`) pins 50, 80, and 81 Cyrillic letters for tester names and 10000 and 10001 Cyrillic letters for feedback.
- Both Known gap lines are gone from `docs/product-requirements/kanban-board.md`, and `docs/product-requirements/areas.md` marks `kanban-board` as `covered`.

### Decisions / risks for you
- None. All three builder decisions (D-01 Route A, D-02 placing the test in `testing_test.go`, D-03 using `utf8.RuneCountInString` and testing the 80-letter boundary) are sound and documented.

### Targeted Review Checks

1. **Entry-path sweep (no remaining byte checks):** `validateTesterProfileName` has exactly two callers: `appendTestingProfile` (`testing.go:163`, used by `POST /api/testing/profile`) and `serveTestingStatusApi` (`testing_api.go:175`, used by `POST /api/testing/status` for `testedBy`). Both now count runes. Feedback length is checked only at `testing_api.go:188`, now in runes. In `web/`, `web/template.html:556` sets `maxlength="80"` on `#testing-profile-add-name`; `web/board-testing.js` sets no `maxlength` on the feedback textarea and does not truncate tester names or feedback; `web/board-cards.js:354-356` and `web/board-detail.js:657-666` do not truncate either field. The 64 KiB body cap (`testingApiMaxBodyBytes` at `testing_api.go:30`) still fits 10000 4-byte UTF-8 runes (~40.5 KiB total JSON).
2. **Browser UTF-16 vs server rune count:** HTML `maxlength="80"` counts UTF-16 code units, while Go `utf8.RuneCountInString` counts Unicode code points (runes). Every Unicode scalar value encodes as 1 UTF-16 code unit (BMP) or 2 UTF-16 code units (supplementary planes), so `runeCount <= utf16Length` always holds. The server cannot refuse a tester name the browser accepted on length. For supplementary characters such as emoji, the browser stops earlier (40 emoji = 80 UTF-16 units) while the server is more permissive (up to 80 runes). The feedback textarea has no client-side `maxlength`.
3. **Honesty of `covered` for `kanban-board`:** Clean. `docs/product-requirements/kanban-board.md` has zero `Known gap` entries left (line 7 legend now states `None is open.`) and zero open `- [ ]` or `- [~]` pending questions (all five items under `## Pending questions` at lines 1087–1091 are `[x]`). Pre-existing line 906 still mentions `(see Pending questions)` for the already-resolved reservation-marker item on line 1087, which is not an open question and not part of REQ-807.
4. **Anti-bloat:** Clean. The diff touches five files (+51 / -13 lines): two 1-line `len()` → `utf8.RuneCountInString()` changes with synced comments and stdlib imports, one 39-line test, and the two requested doc updates. No unrelated refactors or debug lines exist.
5. **RED-before-GREEN proof (`afd2ea8d` vs `9ffa0899`):** Verified. Commit `afd2ea8d` adds only `TestTestingApiCountsLimitsInCharacters` while `testing.go:146` still checks `len(profileName) > 80` and `testing_api.go:186` still checks `len(feedbackText) > testingApiMaxFeedbackChars`. Because each Cyrillic `Ж`/`ж` is 2 UTF-8 bytes, three assertions fail at `afd2ea8d` (50-letter name = 100 bytes → 400; 80-letter name = 160 bytes → 400; 10000-letter feedback = 20000 bytes → 400), and commit `9ffa0899` turns all five assertions green.

### Findings

**Important:**
- None.

**Minor:**
- None.

**Nit:**
- **F1** (`skills/do-work-board/tools/queue-kanban/testing_test.go:536-552`, Nit) — `TestTestingApiCountsLimitsInCharacters` asserts HTTP status codes (`200` / `400`) without checking `apiResponse.Error` on the two `400` boundary cases (81-letter name, 10001-letter feedback), and uses `"testedBy": "A"` rather than a 50+ letter Cyrillic name on `/api/testing/status`. Evidence: both endpoints share `validateTesterProfileName` and no other `400` branch can fire for those payloads, so the test still locks in the fix. Suggested fix: optionally assert `strings.Contains(apiResponse.Error, "80 characters")` / `"10000 characters"` on the `400` cases and reuse a 50-letter Cyrillic `testedBy` in the status loop. — `impact-negligible` → report only
- **F2** (`skills/do-work-board/tools/queue-kanban/testing_api.go:32-33`, Nit) — The comment on `testingApiMaxFeedbackChars` says "like the tester-name limit and the browser input", which can read as saying the feedback textarea enforces a browser `maxlength`. Evidence: `web/template.html:556` sets `maxlength="80"` only on `#testing-profile-add-name`; `makeTestingFeedbackForm` (`web/board-testing.js:259`) sets no `maxlength` on the feedback textarea. Suggested fix: narrow the comment to "like the tester-name limit and the error message". — `impact-negligible` → report only

### Requirements Checklist

- [x] `validateTesterProfileName` compares rune count against 80 (`testing.go:147`) — delivered
- [x] Feedback check compares rune count against 10000 (`testing_api.go:188`) — delivered
- [x] Lock-in test accepts 50-letter (and 80-letter) Cyrillic name, refuses 81, accepts 10000-letter Cyrillic feedback, refuses 10001 (`testing_test.go:522-554`) — delivered
- [x] Known gap lines removed from `docs/product-requirements/kanban-board.md` (`### Tester profiles`, `### What each transition writes`) and `kanban-board` set to `covered` in `docs/product-requirements/areas.md` — delivered
- [x] Matches UR-218 (board live cache and tester-name limit fixes from the kanban-board baseline) owner decision: count characters on the server — delivered

### Acceptance Testing

**Result: Pass** (Implementation and Integration stages exercised)
- Ran `go test -v -count=1 -run 'TestTesting' .` in `skills/do-work-board/tools/queue-kanban/` — exited 0; all 10 `TestTesting*` tests passed in 0.387s, including `TestTestingApiCountsLimitsInCharacters`.
- Verified the RED commit (`afd2ea8d`) against the GREEN commit (`9ffa0899`) by inspecting the exact committed code and byte math.

### Suggested Additional Testing

- **Live acceptance: unassessed.** Start the rebuilt board (`do-work-board board`) and submit a 50–80 letter Cyrillic tester name and returned feedback through the browser UI to confirm end-to-end rendering and round-trip display.

### Scores (on the record — not the headline)

**Overall: 99%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All four REQ bullets and UR-218 intent delivered |
| Code Quality | 100% | Clean `utf8.RuneCountInString` checks, no bugs or debug residue |
| Test Adequacy | 95% | Real RED-before-GREEN lock-in test; minor room to assert 400 error text |
| Scope | 100% | Five planned files, +51 / -13 lines, D-02 explains `testing_test.go` |
| Risk | None | `runeCount <= utf16Length` prevents browser/server refusal mismatch |
| Acceptance | Pass | Implementation and Integration verified via `go test` |

### Follow-ups created
- None (2 findings report only)

---

## Review

**Overall: 99%** | 2026-12-05T00:00:11Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None

**Nit findings:**
- F1: `TestTestingApiCountsLimitsInCharacters` (`skills/do-work-board/tools/queue-kanban/testing_test.go:536-552`) checks HTTP status codes without asserting `apiResponse.Error` text on the two `400` cases or passing a 50+ letter Cyrillic `testedBy` on `/api/testing/status` — `impact-negligible` → report only
- F2: `testingApiMaxFeedbackChars` comment (`skills/do-work-board/tools/queue-kanban/testing_api.go:32-33`) mentions "the browser input" although only the tester-name input has `maxlength` — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration verified (`go test -v -count=1 -run 'TestTesting' .` passed all 10 tests, exit 0); Live acceptance unassessed.
**Restatement sweep:** redefined tester-name (80) and feedback (10000) server limit units from UTF-8 bytes to characters (runes); swept `web/`, `skills/do-work-board/`, `skills/do-work/actions/work-reference.md`, `_dev/primes/prime-kanban-board.md`, and `docs/product-requirements/` — no stale byte-count restatements found.
**Suggested testing:** 1 item
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
