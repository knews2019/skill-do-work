## Review: REQ-802

**Approve with follow-ups** — Core Route A record shortening works end to end, but a recovered Route A request can skip review on its second attempt, five prose files still ask Route A for removed sections, and the preservation replay script fails on main from sibling REQ-803.
Route B | `477ea9a5..8feb29a7`

### What's built
- `advance` now skips `## Triage`, `## Plan`, and `## Orientation` for Route A requests in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go`, while Routes B and C keep every check.
- `advance` accepts either `review_at` in frontmatter or `## Review` as Route A review evidence. Old Route A records with the removed sections still pass.
- `skills/do-work/actions/work.md` states the short Route A record set once, and `skills/do-work/actions/capture-reference.md` keeps `effort-mechanical` requests on the Simple template.

### Decisions / risks for you
- **R1 — Review bypass after crash takeover (F1):** If a request stamps `review_at`, is reset by `recover --take-over` or `recover --assume-sole-authority`, and is later built as Route A, `advance` jumps straight from `## Testing` to `finalize` with no review of the new build. Fix: ignore `review_at` when `status_changed_at` is newer, or require `## Review` after a takeover.
- **R2 — Stale Route A instructions in coordinated runs (F2, F3, F4):** `work-review-reference.md:21`, `review-work.md:396`, and `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:47,50` still tell agents to append `## Review`, `## Lessons Learned`, and `## Orientation` on every passing request. Agents following them will keep writing long Route A records until those lines point to `work.md`.
- **R3 — Preservation replay script red at merged HEAD (F5):** `uv run python _dev/tests/instruction-reading-volume.py` fails on main because REQ-803 (deleting restated rules to pointers) shortened `work-review-reference.md:15` without adding an allow entry.

### Named Checks

- **(a) Only Route A lost Triage, Plan, and Orientation — PASS.**
  - `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go:151` guards `## Triage` with `record.RouteValue != "A"`.
  - `advance_commands.go:180` guards `## Plan` with `record.RouteValue != "A"`. Route B still stops at `"agent judgment: record planning not required"`; Route C still stops at `"agent judgment: planning"` and requires `planning_at` (`:193`).
  - `advance_commands.go:201,208,215` keep `## Exploration`, `## Scope`, and `write_set` required for Routes B and C.
  - `advance_commands.go:248-259` sets `routeAReviewed` only when `record.RouteValue == "A"`. Routes B and C still require `## Review`.
  - `advance_commands.go:260,267` keep `## Lessons Learned` and `## Orientation` required for Routes B and C.
  - `advance_commands_test.go:110-174` leaves every Route B and Route C matrix row unchanged, and `optional_lessons_test.go:27-42` verifies Routes B and C still refuse missing `Lessons Learned` and require `Orientation`.

- **(b) Route A cannot reach finalization with no review at all — PARTIAL (FAIL on recovery takeover).**
  - On a fresh request, `review_at` cannot be present before review: `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go:266-270` rejects every `*_at` field except `created_at` and `blocked_at`.
  - Only Step 7 (`skills/do-work/actions/work-review-reference.md:30`) and `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:47` stamp `review_at` via `frontmatter set REQ-NNN review_at --at now` (`internal/corehelpers/request_writers.go:27-73`, which validates UTC RFC3339 format and enforces append-only writes).
  - **Gap (F1):** `TransitionRecover` (`internal/requeststate/state_apply.go:607-619`, pinned by `state_apply_test.go:288-318`) strips `## Review` and deletes `route` on `recover --take-over` and `recover --assume-sole-authority`, while preserving `review_at` and writing a newer `status_changed_at`. `TransitionClaim` (`state_apply.go:573-591`) updates `status_changed_at` and deletes `commit` and `heavy_verified_*`, but keeps `review_at`. On the replacement attempt, `advance_commands.go:248` checks only `strings.TrimSpace(record.FieldEvidenceByName["review_at"].ScalarValue) != ""`. Reproduced live with the built CLI: after `recover --take-over` and re-claim as Route A, `advance` jumped from `## Testing` straight to `phase: "finalize"` with no review of Attempt 2.

- **(c) Old records carrying Triage, Plan, and Orientation stay valid — PASS.**
  - `advance_commands.go:177` rejects only `Exploration`, `Scope`, and `Pre-Flight` on Route A. `Triage`, `Plan`, `Review`, `Lessons Learned`, and `Orientation` remain accepted.
  - `advance_commands_test.go:98-108` ("route A record with the old Triage and Plan sections" and "route A test gate") and `optional_lessons_test.go:10-45` (`A/orientation=true`, which carries `Triage`, `Plan`, `Review`, and `Orientation` without `review_at`) all pass and reach `implementation`, `test-gate`, and `finalize`.

- **(d) Route A record set stated once in `work.md` and pointed to elsewhere — PARTIAL.**
  - `skills/do-work/actions/work.md:31` ("Request Files as Living Logs") is the single home.
  - `skills/do-work/actions/work-review-reference.md:38` properly points to `actions/work.md` → **Request Files as Living Logs**.
  - `skills/do-work/actions/work-selection-reference.md:104`, `work-implementation-reference.md:43`, and `work-reference.md:470-476,784` carry step-local route guards without restating the full Route A record set.
  - **Gaps:** `skills/do-work/actions/work-review-reference.md:21` still tells Step 7 to unconditionally append `## Review` on Pass >= 75% (F2); `skills/do-work/actions/work-reference.md:455` still shows `[A/B/C] - [Simple/Medium/Complex]` in the `## Triage` template (F6); `skills/do-work/docs/work-guide.md:53` restates the Route A Review rule inline instead of pointing to `work.md` (F7); `skills/do-work/actions/work.md:31` omits that the P-A-U checkboxes stay ticked with no text per D-03 (F10).

- **(e) D-04 (`effort-mechanical` uses Simple template) drops no section a later step requires — PASS.**
  - `skills/do-work/actions/capture-reference.md:120` excludes only the five Complex body sections (`## Detailed Requirements`, `## Constraints`, `## Dependencies`, `## Builder Guidance`, `## Full Context`). Frontmatter fields (`depends_on`, `related`, `batch`, `write_set`) stay available (`capture-reference.md:149-168`), and `## What` plus `## AI Execution State (P-A-U Loop)` remain in the Simple template (`:86-106`).
  - `skills/do-work/actions/review-work.md:57-58,89` reads `What/Detailed Requirements` and UR `input.md` (via `user_request:` frontmatter); `Builder Guidance` is already absent on Simple REQs.
  - `skills/do-work/actions/verify-requests.md:70,105,124-125` compares the REQ against UR `input.md` without requiring Complex sections.
  - `skills/do-work/actions/trace-reference.md:27,53` explicitly falls back to `## What` when `## Detailed Requirements` is absent (`"A REQ with neither section counts its ## What as the one criterion"`).
  - `skills/do-work/actions/work-planning-reference.md:13` reads `What/Detailed Requirements`.
  - Go readers: `git grep` across all `.go` files finds 0 readers of those five section headings.

### Entry-Path Sweep

Every entry path into `classifyWorkingAdvance` (`internal/lifecycleadvance/advance_commands.go:127`) and its downstream lifecycle callers:

1. `advance REQ-NNN` (read-only phase projection, `advance_commands.go:46-63` → `classifyAdvance` → `classifyWorkingAdvance`) — checked; skips Triage/Plan/Orientation on Route A, requires `review_at` or `## Review`, preserves B/C.
2. `advance REQ-NNN --request-path P -- <estimator-argv>` (`advance_commands.go:67` → `evidence_gates.go:39-49`) — checked; Route A reaches `estimate-p50` without `## Triage`.
3. `advance REQ-NNN --request-path P --diff-range <pre>..<merge>` (`evidence_gates.go:61-74`) — checked; Route A runs `qualify` and skips `scope-drift` (`:71`).
4. `advance REQ-NNN --request-path P --gate-arg ... -- --probe-file ...` (`evidence_gates.go:75-95`) — checked; Route A runs `run-blocked-check` + `green-gate` and skips `scope-drift` (`:79`).
5. `advance REQ-NNN --request-path P --finalization-manifest M` (`advance_commands.go:56-66` → `finalization_gate.go:17-42`) — checked; admits `complete` only when `advance.Phase == "finalize"`, and admits only early `fail` before then (`finalization_gate.go:32-34`).
6. `advance REQ-NNN --request-path P` (no manifest when at `finalize`, `advance_commands.go:64-66` → `finalization_gate.go:26-28`) — checked; returns projected `finalize` result.
7. `advance` queue mode / `advance --run-member ...` (`advance_commands.go:43-45,70` → `queue_commands.go`) — checked; does not call `classifyWorkingAdvance`.
8. `advance --checkpoint` (`advance_commands.go:38-40` → `checkpoint_commands.go`) — checked; does not call `classifyWorkingAdvance`.
9. `recover` observe mode and heavy-lane hold (`recovery_commands.go:91-124`) — checked; `heldForHeavyLanes` checks only `commit:` + `## Heavy Verification Plan`, and hands off to `advance REQ-NNN`.
10. `recover --take-over REQ-NNN` and `recover --assume-sole-authority` (`recovery_commands.go:125-153` → `requeststate/state_apply.go:592-619`) — **FAIL (F1)**: strips `## Review` (and absent Route A headings as a no-op) while preserving `review_at`, causing a re-claimed Route A attempt to skip review in `classifyWorkingAdvance`.
11. `finalize --auto-manifest` and `finalize --manifest` (`internal/finalization/`) — checked; reads only `## Implementation Summary` (`finalization_discovery.go:1585`), never Triage/Plan/Review/Orientation.
12. `doctor` (`internal/doctor/doctor_scan.go`), `run-status` (`internal/runstatus/run_status.go`), and `queue-kanban` (`skills/do-work-board/tools/queue-kanban/model.go,durations.go`) — checked; `doctor` reads `## Implementation Summary`, `queue-kanban` reads frontmatter stamps (`review_at` included) and `## Instances` only, and `run-status` reads board facts and frontmatter stamps.

### Anti-Bloat Count

- **Added helpers, options, or decorative tests not named in REQ-802:** **0**. `advance_commands.go` adds only one local variable (`routeAReviewed`) and three `record.RouteValue != "A"` guards. The only new test (`TestAdvanceWalksShortRouteARecordToFinalization`) is explicitly required by REQ-802's GREEN line and D-05.
- **Files added beyond initial Scope:** **2** (`skills/do-work/actions/sample-archived-req.md` and `_dev/tests/instruction-reading-volume.py`), both declared in Scope before qualification and justified. Note a small benign trim outside D-06: `work-reference.md:455-458,470-476` and `sample-archived-req.md:58,62` also removed two unused lines (`**Planning:**` and `*Skipped by work action*`) from Route B templates (-4 lines total; F9).

### Restatement Sweep (UR-215 wave end; siblings REQ-801, REQ-803)

Inherited sibling sweep status:
- REQ-801 (using `finalize --auto-manifest` and deleting `make-manifests.py`): `do-work/archive/REQ-801-coordinated-runs-finalize-auto-manifest.md:178-204` has no `**Restatement sweep:**` line (`unread for the sweep: REQ-801` per `review-work.md` Step 6 item 1).
- REQ-803 (deleting restated rules to pointers): `do-work/archive/REQ-803-restated-rule-deleted-to-pointer.md:146` redefined the stale-restatement fix remedy in `review-work.md` Step 6 item 3.

Sweep results across `skills/`, `_dev/coordinated-runs/`, and `_dev/primes/` (excluding `do-work/archive/` and `CHANGELOG.md`):
- **(a) REQ-801 (`make-manifests`, `NO_RELEASE`, placeholder payloads):** **0 hits.**
- **(b) REQ-802 (Route A writes Triage, Plan, Orientation, or Review after a clean review):** **6 hits across 5 files:**
  1. `skills/do-work/actions/work-review-reference.md:21` — tells Step 7 to append `## Review` unconditionally on Pass >= 75% (F2).
  2. `skills/do-work/actions/review-work.md:396` — tells orchestrated-mode reviewers to append `## Review` with no pointer to `work.md`'s Route A clean-pass exception (F3).
  3. `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:47` and `:50` — tells integrators to always append `## Review`, `## Lessons Learned` (explicitly naming Route A), and `## Orientation` (F4).
  4. `skills/do-work/actions/work-reference.md:455` — Triage Section Template still lists `[A/B/C] - [Simple/Medium/Complex]` (F6).
  5. `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md:7` — lists `Triage` and `the Plan skip note` without limiting them to Routes B/C (F8).
  6. `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:226,228,231` — live `## Advance phase table` reference still lists Route A as having `planning-skip judgment`, `lessons/orientation`, and `After orientation` (F8).
- **(c) REQ-803 (telling a reviewer to reword a restated rule):** **0 hits.**

### Findings

**Important:**
- **F1** — `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go:248` (`routeAReviewed`) accepts any non-empty `review_at`, so a request reset by `recover --take-over` or `recover --assume-sole-authority` (`internal/requeststate/state_apply.go:607-619`, which keeps `review_at` and advances `status_changed_at`) skips review on a re-claimed Route A attempt and jumps straight from `## Testing` to `finalize` (reproduced live with `do-work-cli`) — `impact-user-visible` → report only
- **F2** — `skills/do-work/actions/work-review-reference.md:21` unconditionally instructs Step 7 to append `## Review` on Pass >= 75% (and says minor findings go in the report only), contradicting `skills/do-work/actions/work.md:31` and `work-review-reference.md:38`; delete the duplicated append rule to a pointer to `actions/work.md` → **Request Files as Living Logs** — `impact-rule-change` → report only
- **F3** — `skills/do-work/actions/review-work.md:396` unconditionally instructs orchestrated-mode review to append `## Review` without pointing to `actions/work.md` → **Request Files as Living Logs** for the clean Route A pass exception — `impact-rule-change` → report only
- **F4** — `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:47,50` instructs coordinated-run integrators to always append `## Review`, `## Lessons Learned` (naming Route A), and `## Orientation`; delete the Route A restatements and point to `skills/do-work/actions/work.md` → **Request Files as Living Logs** — `impact-rule-change` → report only
- **F5** — `_dev/tests/instruction-reading-volume.py:165` fails with exit 1 at merged HEAD `8feb29a7` on the `**Restatement sweep (MUST).**` line that sibling REQ-803 shortened in `skills/do-work/actions/work-review-reference.md:15` (REQ-802's own five lines at `:161-164` are accounted for; the failure surfaces only after both UR-215 branches merged) — `impact-user-visible` → report only

**Minor:**
- **F6** — `skills/do-work/actions/work-reference.md:455` still shows `**Route: [A/B/C]** - [Simple/Medium/Complex]` in `## Triage Section Template (Step 3)` even though Route A writes no `## Triage` section — `impact-rule-change` → report only
- **F7** — `skills/do-work/docs/work-guide.md:53` restates the Route A Review rule inline instead of pointing to `actions/work.md` → **Request Files as Living Logs** — `impact-rule-change` → report only
- **F8** — `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md:7` still lists `Triage` and `the Plan skip note` without restricting them to Routes B/C, and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:226,228,231` (`## Advance phase table`) still lists Route A as requiring `planning-skip judgment` and `lessons/orientation` — `impact-rule-change` → report only
- **F9** — Diff `477ea9a5..8feb29a7` is +79 / -45 (net +34 lines) because of the required 41-line walk test (explained in `REQ-802-handback.md`, and UR-215 overall is net -2 lines), and `work-reference.md:455-458,470-476` + `sample-archived-req.md:58,62` trim two Route B template lines outside D-06 — `impact-negligible` → report only

**Nit:**
- **F10** — `skills/do-work/actions/work.md:31` omits that `## AI Execution State (P-A-U Loop)` checkboxes stay ticked with no text on Route A (D-03, `work-implementation-reference.md:43`) — `impact-negligible` → report only

### Requirements Checklist

- [x] `advance` skips `## Triage`, `## Plan`, and `## Orientation` for Route A — delivered (`advance_commands.go:151,180,267`)
- [x] Routes B and C keep every existing requirement — delivered (`advance_commands.go:151-270`, `advance_commands_test.go`, `optional_lessons_test.go`)
- [ ] Route A review evidence is `review_at` or `## Review` and blocks unreviewed finalization — partially delivered (fresh runs work; post-review `recover --take-over` bypasses review, F1)
- [x] Old Route A records carrying Triage, Plan, Review, and Orientation stay valid — delivered (`advance_commands_test.go:98-108`, `optional_lessons_test.go:10-45`)
- [x] `TestAdvanceWalksShortRouteARecordToFinalization` walks a short Route A record to `finalize` and archives — delivered (`finalization_gate_test.go:445-480`)
- [ ] `work.md` states the Route A record set once and other files point to it — partially delivered (contradictions/restatements remain in F2, F3, F4, F6, F7, F8)
- [x] `effort-mechanical` capture uses Simple template without breaking downstream readers (D-04) — delivered (`capture-reference.md:120`)
- [x] Board renders short Route A records — delivered (`queue-kanban/model.go` and `durations.go` read frontmatter stamps only)
- [ ] Net deletion across the diff — partially delivered (+79/-45 explained in hand-back; UR-215 batch total is net -2 lines, F9)

### Acceptance Testing

**Result: Partial** (Implementation and Integration stages covered; Deployment and Live acceptance unassessed)
- `bash do-work/runs/work-2026-12-04-180923/REQ-802-probe.sh`: exit 0 (`REQ-802 probe: PASS`).
- `go test -count=1 ./internal/lifecycleadvance/ -run 'TestAdvanceWalksShortRouteARecordToFinalization|TestAdvanceCommandPhaseMatrix|TestAdvanceAllowsOnlyRouteAToOmitLessons|TestAdvanceCommandRefusesMalformedAmbiguousAndImpossibleStates|TestAdvanceFinalizesEarlyFailureWithoutAdmittingEarlyCompletion'`: exit 0 (3.786 s).
- `bash _dev/tests/shipped-package-reference-contract.sh` and `bash _dev/tests/action-shell-blocks.sh`: both exit 0.
- Live `do-work-cli` test in a temporary git repo: fresh short Route A record stopped at `agent judgment: review` (missing `review_at`), then advanced to `finalize` after `frontmatter set REQ-901 review_at --at now` (PASS); after `recover --take-over REQ-901` and re-claim as Route A without review, `advance REQ-901` skipped review and returned `phase: "finalize"` (FAIL, F1).
- `uv run python _dev/tests/instruction-reading-volume.py` at `8feb29a7`: exit 1 (`AssertionError` on REQ-803's shortened line in `work-review-reference.md:15`, F5).

### Suggested Additional Testing

- **Live acceptance (unassessed):** Run one real Route A REQ after fixing F1–F4 and confirm it archives without `## Triage`, `## Plan`, `## Orientation`, or a clean-pass `## Review`, renders on `queue-kanban`, and shrinks to roughly half of REQ-798's size.
- **Deployment (unassessed):** Install the packaged `skills/do-work` into a consumer repo and verify `do-work-cli` advances a short Route A record there.
- **Edge case:** Add a Go regression test in `internal/lifecycleadvance/` that stamps `review_at`, runs `recover --take-over`, re-claims as Route A, and asserts `advance` stops at `agent judgment: review` rather than `finalize`.

### Scores (on the record — not the headline)

**Overall: 73%** (dimension average 83%, minus 10 points for Acceptance = Partial)

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 80% | Core classifier and D-04 work; recovery review bypass (F1) and stale prose copies (F2–F4, F6–F8) remain |
| Code Quality | 80% | Minimal, clear Go diff with zero bloat; misses stale `review_at` after recovery and two touched-file contradictions |
| Test Adequacy | 80% | Good walk test and RED-before-GREEN proof; missing post-takeover test, and replay script fails at merged HEAD |
| Scope | 92% | 12 declared + 2 accepted build-time files; minor Route B template trim outside D-06 |
| Risk | Low | Narrow recovery edge case (post-review takeover re-triaged as Route A) and stale prose |
| Acceptance | Partial | Implementation and Integration exercised; fresh Route A passes, takeover replay and replay script fail |

### Follow-ups created
- None (10 findings report only)

## Review

**Overall: 73%** | 2026-12-04T19:31:09Z

| Dimension | Score |
|-----------|-------|
| Requirements | 80% |
| Code Quality | 80% |
| Test Adequacy | 80% |
| Scope | 92% |
| Risk | Low |
| Acceptance | Partial |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1: `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go:248` accepts any non-empty `review_at`, so a REQ reset by `recover --take-over` or `recover --assume-sole-authority` (`state_apply.go:607-619` preserves `review_at`) skips review on a re-claimed Route A attempt and jumps straight to `finalize` — `impact-user-visible` → report only
- F2: `skills/do-work/actions/work-review-reference.md:21` unconditionally tells Step 7 to append `## Review` on Pass >= 75%, contradicting `work.md:31` and `work-review-reference.md:38`; delete to a pointer to `actions/work.md` → **Request Files as Living Logs** — `impact-rule-change` → report only
- F3: `skills/do-work/actions/review-work.md:396` unconditionally tells orchestrated-mode review to append `## Review` with no pointer to `actions/work.md` → **Request Files as Living Logs** for clean Route A passes — `impact-rule-change` → report only
- F4: `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:47,50` tells integrators to always append `## Review`, `## Lessons Learned` (naming Route A), and `## Orientation`; delete Route A restatements to a pointer to `work.md` — `impact-rule-change` → report only
- F5: `_dev/tests/instruction-reading-volume.py:165` exits 1 at merged HEAD `8feb29a7` on the `**Restatement sweep (MUST).**` line sibling REQ-803 shortened in `work-review-reference.md:15` — `impact-user-visible` → report only

**Minor findings:**
- F6: `skills/do-work/actions/work-reference.md:455` still lists `[A/B/C] - [Simple/Medium/Complex]` in `## Triage Section Template (Step 3)` — `impact-rule-change` → report only
- F7: `skills/do-work/docs/work-guide.md:53` restates the Route A Review rule inline instead of pointing to `actions/work.md` → **Request Files as Living Logs** — `impact-rule-change` → report only
- F8: `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md:7` lists Triage and Plan skip note without limiting them to Routes B/C, and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:226,228,231` still lists Route A planning-skip and orientation in `## Advance phase table` — `impact-rule-change` → report only
- F9: Diff `477ea9a5..8feb29a7` is +79 / -45 (net +34 lines, explained by the required 41-line walk test; UR-215 batch total is net -2) and trims two Route B template lines outside D-06 — `impact-negligible` → report only
- F10 (Nit): `skills/do-work/actions/work.md:31` omits that Route A keeps the P-A-U checkboxes ticked with no text (D-03) — `impact-negligible` → report only

**Acceptance:** Partial — Implementation and Integration stages exercised: `REQ-802-probe.sh`, focused `lifecycleadvance` tests, `shipped-package-reference-contract.sh`, `action-shell-blocks.sh`, and fresh Route A CLI walk pass; post-takeover Route A review bypass reproduced live and `instruction-reading-volume.py` exits 1 at `8feb29a7`. Deployment and Live acceptance unassessed.
**Restatement sweep:** redefined Route A required lifecycle sections and review evidence (`advance_commands.go`, `work.md` Request Files as Living Logs) and `effort-mechanical` capture template (`capture-reference.md`); 6 stale Route A restatements found (F2, F3, F4, F6, F8), 0 hits for REQ-801 or REQ-803; `unread for the sweep: REQ-801`
**Suggested testing:** 3 items
**Follow-ups created:** None (10 findings report only)

*Reviewed by review-work action*
