# REQ-796 hand-back (plan-and-build agent)

Branch `worktree-agent-REQ-796-board-verify-warns-on-finish-gap`, tip `58d5a77e210047ea8a70e7e09cb9efae57ab3b34`, base `6a555526`. Not pushed.

## Commits
- `7976f4c5` [REQ-796] RED: finish-gap tests T1-T4; claim tests aged past the threshold constant
- `58d5a77e` [REQ-796] GREEN: verify reports a finish gap once; per-claim threshold 8h

## Files
- `skills/do-work-board/tools/queue-kanban/verify.go` — category `claims-without-recent-finish`; `staleClaimThreshold` 3h -> 8h with the source's corrected comment; `finishGapThreshold = 2h`; `appendFinishGapFinding` called right after `appendClaimFindings`.
- `skills/do-work-board/tools/queue-kanban/verify_test.go` — T1-T4 plus three small fixture helpers; `TestVerifyFlagsStaleAndMalformedClaims` and `TestCollectVerifyFindingsSeesAClaimGoStaleWithoutAnyFileChanging` age their claim by `staleClaimThreshold + time.Hour`.
- `skills/do-work-board/tools/queue-kanban/generate_test.go` — `TestGeneratedBoardDataCarriesVerifyFindingsWithoutTheOnesTheBoardAlreadyShows` moment is `claimedAt.Add(staleClaimThreshold + time.Hour)`.
- `skills/do-work/docs/status-guide.md` — C7 row label "claim past threshold".

ROOT files written (coordinator commits by exact path): `do-work/working/REQ-796-board-verify-warns-on-finish-gap.md`, `do-work/working/baseline.json` (through pre-flight advance), `do-work/runs/work-2026-12-04-145905/REQ-796-preflight-probe.sh`, `REQ-796-probe.sh`, `REQ-796-handback.md`.

## Scope changes
None. The diff names exactly the four Scope files (182 insertions, 10 deletions).

## Red-green evidence
- RED at `7976f4c5`: `go test -count=1 -run 'FinishGap|...' .` -> FAIL. T1: "got 0 finish-gap findings, want exactly 1", with five `claim-needs-attention` lines at "threshold 3h0m" (REQ-951..955). T4: the 3h0m claim is flagged on a healthy day. T2 and T3 pass at base (they guard silence). The three re-aged tests pass at base too.
- GREEN at `58d5a77e`: all 7 named tests PASS; `bash do-work/runs/work-2026-12-04-145905/REQ-796-probe.sh` from the worktree -> "REQ-796 GREEN probe: 4 tests passed" (guide grep empty).
- The cancelled REQ 30 minutes old in T1 is what proves "completed only": counting it would start the clock 30 minutes ago and T1 would see no finding. The 30-minute claim in T3 proves instant (b).

## Verification
- `go test -count=1 ./...` in `skills/do-work-board/tools/queue-kanban`: ok, 75.6s (one run, no budget failure).
- `go test -count=1 ./internal/runstatus/` in the core CLI (reads the board threshold for C7): ok.
- `gofmt -l .` and `go vet .` in the board package: clean.
- `grep -n 'claim past 3 hours' skills/do-work/docs/status-guide.md`: empty. A repo-wide grep for the old label, "threshold 3h0m" and `staleClaimThreshold` finds only archived `do-work/` records, the inbox source and historical CHANGELOG text (left as written).
- Acceptance 09:47 state by reasoning: newest completion 63m < 2h, so no run-level line; C at 3h11m < 8h, so only A and B. T4 pins the same shape.
- Not run: `_dev/tests/maintainer-verify.sh` (integrator's gate). Probe complies with the quiet-grep rule by hand (here-strings only; the audit scans tracked files only).

## Decisions
D-01..D-08 (plan) and D-09 (build) are in the REQ's `## Decisions`. The ones the integrator should know:
- D-01: the run-level finding has an empty Subject; the VERIFY panel labels it by its category words. No `web/` change.
- D-02: missing, unparseable or future claim stamps are skipped for the clock (each already has its own finding); with nothing usable, no run-level line.
- D-04: exactly 2h and 8h, the source's values.
- D-06: the three pinned tests now follow the constant, so the next tune does not break them.
- D-09: tests match the wire string `claims-without-recent-finish`, not the producer constant.
Kanban prime rules that applied: versioning folded into the suite (the integrator writes the root CHANGELOG entry and bump); no build outputs committed (none produced in the tree). Parser lock-step did not apply: no parsed field changed.

## Discovered Tasks
none

## Proposed CHANGELOG entry
**Board Verify Says When Nothing Has Finished, and Flags a Single Claim Only After 8 Hours**
What changes for an installed copy: `do-work-board` verify and the board's VERIFY panel add one `claims-without-recent-finish` line when REQs are claimed and none has completed for 2 hours, and a single claim is reported only after 8 hours instead of 3; `do-work status` C7 follows the new 8-hour threshold. Both findings report and authorize nothing.

## Proposed lesson
- A time-threshold probe whose comment says it "mirrors" another rule must name that rule's file and line; REQ-796 found the 3-hour value mirrored nothing, which is why it went unquestioned while it flooded the panel.
