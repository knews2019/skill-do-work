# REQ-802 hand-back (Route A records keep only What, the GREEN check and Decisions)

Route B. Branch `worktree-agent-REQ-802-route-a-records-keep-what-green-decisions`, tip `1f616a11`, based on `a67a3d44`.

## Commits
- `1e19e7cc` [REQ-802] RED: a short Route A record walks to finalize without Triage, Plan, Review or Orientation prose
- `1f616a11` [REQ-802] GREEN: a Route A record authors only What, Red-Green Proof and Decisions

## Files
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (modified) — Route A skips Triage, Plan and Orientation; Route A review evidence is `review_at` or `## Review`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate_test.go` (modified) — new `TestAdvanceWalksShortRouteARecordToFinalization`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (modified) — Route A estimate row has no Triage; the Route A planning-skip row is deleted; the old-record row is renamed
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/optional_lessons_test.go` (modified) — Route A finalizes without Orientation
- `skills/do-work/actions/work.md` (modified) — the Route A record set, stated once under Request Files as Living Logs
- `skills/do-work/actions/work-reference.md` (modified) — Plan Skip Note is Route B only; Decision Brief uses a Route A REQ's title; two redundant template lines dropped
- `skills/do-work/actions/work-selection-reference.md` (modified) — Triage section for Routes B and C
- `skills/do-work/actions/work-review-reference.md` (modified) — no Review section after a clean Route A review; Orientation is Routes B and C
- `skills/do-work/actions/work-implementation-reference.md` (modified) — Route A ticks the P-A-U boxes with no text
- `skills/do-work/actions/capture-reference.md` (modified) — an `effort-mechanical` REQ never carries the Complex sections
- `skills/do-work/actions/sample-archived-req.md` (modified) — matches the shorter templates
- `skills/do-work/docs/work-guide.md` (modified) — section list notes Route A
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (modified) — Route A writes no Triage or Plan
- `_dev/tests/instruction-reading-volume.py` (modified) — the replay check allows the five reworded original work.md lines

## Scope changes
- Added `skills/do-work/actions/sample-archived-req.md` and `_dev/tests/instruction-reading-volume.py` (not in Scope). The sample mirrors the two template lines I dropped. The replay check failed on the five original `work.md` lines this REQ rewords, so it needed a REQ-802 allow entry.

## Red-green evidence
- RED at `1e19e7cc`: `TestAdvanceWalksShortRouteARecordToFinalization` failed with phase `agent judgment: triage and open questions` where `agent judgment: implementation and summary` was expected. `TestAdvanceCommandPhaseMatrix/route_A_needs_estimate_without_a_Triage_section` and `TestAdvanceAllowsOnlyRouteAToOmitLessons/A/orientation=false` failed too.
- GREEN at `1f616a11`: `bash do-work/runs/work-2026-12-04-180923/REQ-802-probe.sh` prints `REQ-802 probe: PASS` (all three tests PASS).

## Verification
- `go test -count=1 ./internal/lifecycleadvance/ ./internal/requestmodel/ ./internal/requeststate/`: all ok (72 s, 0.5 s, 11 s). `go vet ./internal/lifecycleadvance/` and `gofmt -l` are clean.
- `python3 _dev/tests/instruction-reading-volume.py`: preservation replay passes.
- `_dev/tests/contract-regressions.sh` exit 0 (42 s), `_dev/tests/action-shell-blocks.sh` exit 0, `_dev/tests/shipped-package-reference-contract.sh` exit 0.
- `_dev/tests/staged-skills-contract.sh` did not run: it is heavy-only (exit 2 without `DO_WORK_MAINTAINER_TIER=heavy`).
- The repository gate did not run here. The integrator runs it.
- Not a board change, so `_dev/primes/prime-kanban-board.md` does not apply. The board reads only frontmatter stamps, and a short record has the same stamps.

## Decisions
- D-01..D-06 are in the REQ's `## Decisions`. The integrator needs to know these:
- D-02: Route A review evidence is `review_at` OR `## Review`. A clean Route A pass writes only the stamp. A review with findings still writes the section.
- D-03: the P-A-U boxes stay, because qualify reads them (`QUALIFY-PAU-UNCHECKED` is an error).
- D-04: capture shrinks only for `effort-mechanical`, because capture cannot know the route.
- Net lines: the branch adds 79 and deletes 45 lines. The GREEN commit (code and prose) is about flat at +32/−26. The RED commit adds 47 and deletes 19 lines, mostly the new walk test that the GREEN line requires, and that makes the total positive. The deletion lands in each future record. Measured on REQ-798 (193 lines): Review (24), Triage (8), Plan (6) and Orientation (4) go, and the Complex sections (14) go when the REQ is `effort-mechanical`. That gives about 135 lines, not half. The rest is frontmatter (37) and command-written sections (Timing 13, Qualification 12, Testing 8, Heavy Verification 10).

## Discovered Tasks
- Command-written sections now make up most of a Route A record: `## Timing`, `## Qualification` and the heavy-verification pair are 35 lines on REQ-798. Shortening their writers in code is the next step toward the "roughly half" target. → report only

## Proposed CHANGELOG entry
**Route A records keep only What, the GREEN check and Decisions.** `advance` no longer asks a Route A record for `## Triage`, `## Plan` or `## Orientation`. Its review is the `review_at` stamp, and a `## Review` section is written only when the review leaves a finding. What changes for an installed copy: a simple (Route A) REQ finishes with a shorter record, and records that still carry the old sections stay valid.

## Proposed lesson
- [family: lifecycle-section-evidence] REQ-802: when a section only proves that a step happened, move that fact to an existing frontmatter stamp (`review_at`) instead of deleting the check. The classifier keeps its guard against skipped work, and the record loses the prose.
