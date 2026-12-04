---
id: REQ-796
title: 'Board verify warns when claims exist but nothing has finished, and reports a single claim only after about 8 hours'
status: completed
created_at: 2026-12-04T14:57:37Z
user_request: UR-212
domain: backend
prime_files: [_dev/primes/prime-kanban-board.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
route: B
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work-board/tools/queue-kanban/verify.go, skills/do-work-board/tools/queue-kanban/verify_test.go, skills/do-work-board/tools/queue-kanban/generate_test.go, skills/do-work/docs/status-guide.md]
claimed_at: 2026-12-04T14:59:05Z
dispatch_at: 2026-12-04T14:59:28Z
builder_handback_at: 2026-12-04T15:06:18Z
review_at: 2026-12-04T15:14:57Z
heavy_verified_at: 2026-12-04T15:14:32Z
heavy_verified_revision: 166aaa2e4e9a6aae95998b2dae18447db2f2c62d
integration_at: 2026-12-04T15:06:35Z
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-04T15:01:26Z
  basis:
    - Route B
    - 4-file write set
    - 4 acceptance criteria
kb_status: pending
commit: 166aaa2e4e9a6aae95998b2dae18447db2f2c62d
completed_at: 2026-12-04T15:15:38Z
release_at: 2026-12-04T15:15:38Z
---
# Board Verify Warns When Claims Exist but Nothing Has Finished, and Reports a Single Claim Only After About 8 Hours
## What
The board's verify probe today reports every claimed REQ older than 3 hours as `claim-needs-attention`, which floods the VERIFY panel on a healthy day in a repo with slow reviews and gates. It says nothing when the whole run stops finishing. Add one run-level finding for "claims exist, nothing completed for about 2 hours" (C1), raise the per-claim threshold to about 8 hours with a corrected comment (C2), and remove the number from the status guide's C7 row label (C3).

## Why
In one consumer run, 7 of 9 requests that finished normally were claimed for more than 3 hours, so the panel showed one warning per healthy request. Later nothing finished for 3 hours 2 minutes while 6 requests were claimed, and no line said so. The user asked twice whether the claims were healthy and got a true answer to the wrong question; about 4 hours passed before the real cause (the merge line) was fixed. Claim-to-finish spans of the nine finished requests were 79 to 471 minutes, none over 480.

## Detailed Requirements
- **C1, run-level finding** in `skills/do-work-board/tools/queue-kanban/verify.go`, called next to `appendClaimFindings` (call site `verify.go:205`). Suggested shape from the source: `appendFinishGapFinding(report, board, now)`, a constant `finishGapThreshold = 2 * time.Hour`, a new category constant such as `claims-without-recent-finish` beside the others (`verify.go:19-48`).
  - If `board.Columns.Claimed` is empty, report nothing.
  - Otherwise the clock starts at the later of: (a) the newest completion instant among **completed** tickets in `board.Columns.RecentlyDone`, and (b) the oldest `claimed_at` among the claimed tickets. With no completed ticket in the window, use (b). Instant (b) keeps the first claim after a quiet night from raising the finding at once.
  - Count completed tickets only. `RecentlyDone` holds completed* **and cancelled** tickets (`model.go:400`, filled through `isTerminalResolvedStatus`, `model.go:1103`); a cancelled ticket releases a claim but finishes no work, so it must not reset the clock. `failed` never enters `RecentlyDone`.
  - If `now` minus the clock start is at least the threshold, append exactly one finding. Suggested text: Detail `"6 requests claimed, none finished for 2h24m (threshold 2h0m) — reported, not judged stalled"`; Remedy `"run `do-work status` to see what each claim waits on; a long gate or a full merge line can legitimately exceed this"`. `Fixable: false`.
- **C2, per-claim threshold** at `verify.go:74-80`: change `const staleClaimThreshold = 3 * time.Hour` to about 8 hours and replace the comment. The current comment says the value "mirrors the takeover threshold in actions/work-reference.md → Crash Recovery (Step 1)"; that is stale (see Context). Source's replacement comment: it bounds how long a dead claim goes unnoticed while other REQs keep finishing; the finish-gap finding covers the case where nothing finishes; it is NOT a liveness test; it reports and never authorizes anything. Two other comments point at "staleClaimThreshold's own comment" (`verify.go:984-986`, `verify.go:1200-1202`); they must still read true after the rewrite.
- **C3, status guide** at `skills/do-work/docs/status-guide.md:30` (the source wrote `docs/status-guide.md`; this is the real path): replace the row label `**C7** claim past 3 hours` with `**C7** claim past threshold`, matching the CLI label at `skills/do-work/tools/do-work-cli/internal/runstatus/run_status.go:56` and `skills/do-work/actions/status.md:52`.
- **Tests** in `skills/do-work-board/tools/queue-kanban/verify_test.go`:
  - T1: six claimed tickets, two older than 8 hours, newest completed ticket 2h24m ago. Expect exactly one finish-gap finding and exactly two `claim-needs-attention` findings.
  - T2: no claimed ticket, newest completion 3 days ago. Expect no finish-gap finding.
  - T3: one claim 30 minutes old, newest completion 14 hours ago. Expect no finding (the morning case).
  - T4: one claim 3 hours old, one completion 20 minutes ago. Expect no finding at all (the healthy day).
  - Capture adds (from the completed-only rule above): a cancelled ticket newer than the last completion does not reset the clock. The builder may fold this into T1-T4 instead of a fifth test.
- **Acceptance** (from the source):
  - With the 13:50 timeline state (6 claimed; A 17h26m, B 14h33m, C 7h14m, D 5h6m, E 3h40m; newest completion 2h24m earlier), verify prints 3 findings, not 5: the run-level line and the per-claim lines for A and B.
  - With the 09:47 state (A 13h22m, B 10h30m, C 3h11m; newest completion 63 minutes earlier), verify prints the lines for A and B only. No run-level line.
  - `grep -n 'claim past 3 hours' skills/do-work/docs/status-guide.md` prints nothing.
  - `go test ./...` in `skills/do-work-board/tools/queue-kanban` passes with T1-T4.

## Constraints
- Both numbers are approximate targets, not strict values (maintainer decision 2).
- Both findings stay reports that authorize nothing. No liveness test, heartbeat, lock, PID check or mtime check is added (maintainer decision 3). `claimed_at` stays append-only.
- Unchanged: the findings for a missing, unparseable or future-dated `claimed_at` (`verify.go:784-812` at 0.335.27; the source cited `785-813`), the exit-code rule of `verify` (any finding exits 1, `verify.go:149-154`), the `stale_claim_threshold_minutes` key in `open-work --format json` (`open_work.go:205`), and recovery, which still decides from structural evidence only.
- Out of scope: a configuration flag for either number; a new `do-work status` class; a new `open-work` JSON key; any warning built on per-request activity (`last_activity_at`, `open_work.go:191`); the consumer's merge-line slowness itself.

## Dependencies
None. The queue held no other REQ at capture.

## Builder Guidance
- **Board version and build-output rule** (`_dev/primes/prime-kanban-board.md` § Conventions): the tool has no version of its own. A change to it gets a root `CHANGELOG.md` entry and a normal suite version bump, like any action (`_dev/primes/prime-releases.md`). Never commit build outputs: the compiled `queue-kanban` binary is gitignored by `skills/do-work-board/tools/queue-kanban/.gitignore`, and the `do-work-board static` artifact lands in `build/`. The parser lock-step rule (status vocabulary ↔ `model.go`) is not triggered: C1 reads existing board columns and adds no parsed field. No `web/` change is expected, because the findings strip renders producer text verbatim (`verify.go:50-59`).
- **Subject of the run-level finding:** `VerifyFinding.Subject` may stay empty when a probe has no natural subject (`verify.go:100-106`). Check how the board's VERIFY panel renders an empty-subject finding before choosing empty versus a fixed label.
- **Existing tests that pin the old 3-hour value and will fail under about 8 hours** (none uses a `3h0m` literal; they use claim ages between 3 and 8 hours):
  - `verify_test.go:318-347` `TestVerifyFlagsStaleAndMalformedClaims`: its stale claim is 5 hours old and must be flagged.
  - `verify_test.go:~2085-2110`: advances `now` by 4 hours and expects exactly one claim finding.
  - `generate_test.go:~3060-3100`: `moment := claimedAt.Add(4 * time.Hour)` and expects a `claim-needs-attention` finding in board data.
  - Fixtures with claimed tickets and no recent completion may also start producing the new C1 finding; adjust any test that counts findings. The all-categories producer test at `verify_test.go:~2615-2636` may need the new category in its fixture if the builder lists it there.
- **Tests that follow automatically, no edit needed:** `open_work_test.go:216` compares against the constant. `skills/do-work/tools/do-work-cli/internal/runstatus/run_status_test.go:62` feeds its own `stale_claim_threshold_minutes: 180` fixture and does not read the board constant.
- **Prose that restates 3 hours for this threshold:** only `skills/do-work/docs/status-guide.md:30` (C3). Historical release text also says it and stays as written: `skills/do-work/CHANGELOG.md:959` ("the board's 3-hour threshold") and `docs/changelog/CHANGELOG-2026-09-05-up-to-v0.303.6.md:4428` ("over three hours old"). `skills/do-work/actions/status.md:52` already says "the board's stale-claim threshold".
- Certainty: high on what to change; the numbers are the builder's to tune within "about".

## Context
Every citation in the source was written against 0.335.16 and was re-checked at capture against main at 0.335.27 (`skills/do-work/actions/version.md:5`):

| Source citation | At 0.335.27 |
| --- | --- |
| `verify.go:80` `staleClaimThreshold = 3 * time.Hour` | unchanged, line 80 |
| `verify.go:74-79` comment ("mirrors the takeover threshold in … Crash Recovery (Step 1)") | unchanged, lines 74-79 |
| `verify.go:205` call site | unchanged: `appendClaimFindings(&report, board, now)` at 205 |
| `verify.go:814-822` threshold branch of `appendClaimFindings` | unchanged, 814-821; the function spans 781-823 |
| `verify.go:785-813` missing/unparseable/future `claimed_at` findings | now 784-812 |
| `verify.go:1200-1202` rule-out of lock, heartbeat, PID, mtime and time threshold | unchanged, 1200-1202; the same rule also appears at 984-986 |
| `open_work.go:205` `StaleClaimThresholdMinutes` | unchanged |
| `model.go:398` `Claimed`, `model.go:400` `RecentlyDone` | unchanged |
| `main.go:105` 7-day window | unchanged: `defaultRecentWindow = 7 * 24 * time.Hour` |
| `run_status.go:149` and `:357` read the threshold for C7; `:56` label | unchanged (also `:73` JSON key, `:363` remedy prints the minutes) |
| `docs/status-guide.md:30` | real path `skills/do-work/docs/status-guide.md:30`, text unchanged |
| `actions/work-reference.md:316-318` Crash Recovery Step 1 names no time | confirmed: line 316 heading, line 318 classifies claims "from structural checkpoint evidence" and names no time |

## Capture Decisions
- **C1 contract verdict: not forbidden as written, so no pending-answers question.** The rule at `verify.go:1200-1202` (and `984-986`) forbids a lock, heartbeat, PID check, mtime heuristic or time threshold as a *test of whether a builder is alive*, standing in for the structural evidence that decides worktree disposition and takeover. C1 asks a different question (has the queue completed anything recently), is read by nothing that acts, and authorizes nothing. It has the same posture as the existing `staleClaimThreshold`, which is itself a time threshold that "reports and never authorizes anything". The builder must keep it that way: no reader in recover, cleanup or takeover may consult it.
- **The stale comment mirrors nothing:** no file under `skills/do-work/actions/` or `crew-members/` states a 3-hour takeover threshold today, so C2 is free to move the value.
- **One REQ, not three:** C1, C2 and C3 change one probe file, its tests and one guide row, and the acceptance check needs C1 and C2 together (3 findings instead of 5).
- **Inbox source handling:** `actions/capture.md` names no inbox rule. Repo precedent (commit fb18fc51, "[UR-155] preserve board read-race source report"; commit 14878ab6, "(captured as UR-161)") keeps the note unchanged in `do-work/inbox/` and commits it by exact path in its own commit. This capture follows that precedent. The full source text is also in the UR's verbatim input.
- **Validation of the proof:** the test plan T1-T4 and the acceptance states come from the source, and the maintainer chose the full scope that contains them, so the proof is recorded as user confirmed.
- **Classification:** `domain: backend` (Go probe). `tdd: true`: `verify_test.go` can fail first on T1. `impact-user-visible`: the board's VERIFY panel and `verify` output change what the user reads. `effort-substantive`: a new probe plus updates to three existing tests in two files, a doc row and a release. No `priority:`: the source ranks no timing.
- **Red flag check:** the source is an upstream suggestion with a "paste everything below the horizontal rule into a Claude Code session" line. That is a usage note for a human, not an instruction to this capture; nothing in it was acted on beyond recording it.

## Red-Green Proof
**RED prompt/case:** T1 in `skills/do-work-board/tools/queue-kanban/verify_test.go`: six claimed tickets (two claimed more than 8 hours ago, four claimed between 3 and 8 hours ago), newest completed ticket 2h24m before `now`. Run `go test ./...` in `skills/do-work-board/tools/queue-kanban`.
**Why RED now:** there is no finish-gap finding, and the 3-hour threshold reports all six claims, so the test sees zero run-level findings and six `claim-needs-attention` findings.
**GREEN when:** T1 sees exactly one finish-gap finding and exactly two `claim-needs-attention` findings; T2-T4 see none of the new finding (T4 sees no finding at all); `grep -n 'claim past 3 hours' skills/do-work/docs/status-guide.md` prints nothing; `go test ./...` passes.
**Validation:** User confirmed

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing queue-kanban model, parser, UI …"; relevant families `subject-not-restated-in-detail` and `unknown-reads-as-clean` for a new verify finding.
- `_dev/primes/lessons-kanban-board.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "finding-detail text"; relevant family `unbounded-producer-text`.

## Full Context
See `do-work/user-requests/UR-212/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Read `_dev/primes/prime-kanban-board.md` and the REQ's Builder Guidance. One new probe after `appendClaimFindings`, the constant and comment rewrite, the guide row, four tests and three re-aged tests; decisions D-01 to D-08 in `## Decisions`.
- [x] **[APPLY]:** Built in the worktree `worktree-agent-REQ-796-board-verify-warns-on-finish-gap`: RED `7976f4c5` (tests only), GREEN `58d5a77e` (`verify.go`, `status-guide.md`). Scope matched `## Scope`; no other file changed.
- [x] **[UNIFY]:** `git diff --stat 6a555526..58d5a77e` names the four Scope files only. `gofmt -l` and `go vet` clean on the package; no debug output, no build artifacts. Checked `verify.go` (category, two constants, comment, call site, probe), `verify_test.go` (T1-T4 and the re-aged claim tests), `generate_test.go` (re-aged moment), `status-guide.md` (C7 label).
*Source: do-work/inbox/2026-12-04_do-work-upstream-suggestion-board-warns-on-finish-gap.md plus the maintainer decisions, verbatim in UR-212*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** The REQ names every change exactly (one new probe function, one constant and its comment, one guide row, four new tests and three existing tests to re-age), all in one Go package plus one doc row. The only unknowns are local reads: how a ticket's completion instant is resolved, how the board renders an empty-subject finding, and which tests count claim findings. No design choice is open beyond the D-XX decisions below.

**Planning:** Not required

## Decisions

The REQ has no Open Questions. The choices the capture left to the builder are fixed here.

- **D-01 (DECIDE & STATE, plan)** — The run-level finding has an empty `Subject`. The VERIFY panel names an unsubjected finding by its category words (`web/board-cards.js:715-720`), so it reads "claims without recent finish"; a made-up subject label would be fake. Value: no web change. Risk: none.
- **D-02 (DECIDE & STATE, plan)** — Clock instant (b) uses only claimed_at stamps that parse and are not past the skew horizon; a missing, unparseable or future-dated stamp is skipped, because `appendClaimFindings` already reports each one. If no completed ticket is in the window and no claim stamp is usable, the probe reports nothing (each bad stamp already has its own line, so nothing is silent). Value: the new finding never guesses an age. Risk: none.
- **D-03 (DECIDE & STATE, plan)** — Instant (a) is the newest `CompletionTime` among `RecentlyDone` tickets whose normalized status passes `isCompletedStatus` (`model.go:1072`). `CompletionTime` is the board's resolved instant (completed_at, then the commit date, `model.go:1496`). Cancelled tickets are skipped; `failed` never reaches `RecentlyDone`.
- **D-04 (DECIDE & STATE, plan)** — The numbers are exactly the source's: `finishGapThreshold = 2 * time.Hour`, `staleClaimThreshold = 8 * time.Hour`. "About" leaves room to tune, and no data argues for another value.
- **D-05 (DECIDE & STATE, plan)** — Detail text is the source's, with a singular form at one claim: `"1 request claimed, none finished for …"` / `"6 requests claimed, none finished for 2h24m (threshold 2h0m) — reported, not judged stalled"`. Remedy is the source's text verbatim. `Fixable: false`. Category `claims-without-recent-finish`.
- **D-06 (DECIDE & STATE, plan)** — The three tests that pinned the 3-hour value (`verify_test.go:318`, `verify_test.go:2085`, `generate_test.go:3059`) now age their claim by `staleClaimThreshold + time.Hour` instead of a literal 5 h / 4 h. Value: the next tune of the constant does not break them again. Risk: none; each still proves "past the threshold is flagged".
- **D-07 (DECIDE & STATE, plan)** — New test names (fixed for the probe): `TestVerifyFinishGapReportsOnceWhenClaimsWaitAndNothingFinishes` (T1, the 13:50 state, plus a cancelled ticket 30 minutes old that must not reset the clock), `TestVerifyFinishGapSilentWithoutClaims` (T2), `TestVerifyFinishGapSilentForTheFirstClaimAfterAQuietNight` (T3), `TestVerifyFinishGapAndClaimSilentOnAHealthyDay` (T4). T1-T4 run the full `runVerifyProbes` over a fixture tree, so they prove the board wiring and the cancelled rule end to end.
- **D-08 (DECIDE & STATE, plan)** — The all-categories producer test (`verify_test.go:~2615`) is not extended: T1 already pins the new category, and the run-level finding has no subject for that test's subject check to read.

- **D-09 (DECIDE & STATE, build)** — T1-T4 match the category by its wire string `"claims-without-recent-finish"` (a test-local constant), not the producer constant. Value: the RED commit compiles and fails on behavior, and the test pins the name that board payload readers match. Risk: renaming the category needs a test edit, which is intended.

- **D-10 (DECIDE & STATE, integration)** — Reviewer finding F1 (a claim set whose stamps are all unusable falls back to the newest completion for the clock) stays report-only. Value: the case already raises one finding per broken stamp, and the extra run-level line only reports, which errs toward visible over silent (family unknown-reads-as-clean). Risk: one possibly early run-level line in a repo whose claim stamps are already broken.

<!-- D-XX counter: last used D-10. Next decision: D-11. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Checked at main HEAD `91537114` (code identical to `c465da5d`; only release files and `do-work/` records changed since). Paths are under `skills/do-work-board/tools/queue-kanban/` unless they start at the repository root.

**Required lessons consult.** Both matching satellites were dropped for budget at capture (see the section above); their named families still guide the build: `subject-not-restated-in-detail` (the new detail names no REQ id, and the subject is empty, D-01), `unknown-reads-as-clean` (an unusable claim stamp is never read as "no gap"; it is already its own finding, D-02), `unbounded-producer-text` (the detail is one fixed-shape line, no list). Archived Lessons Learned: `git log` on `verify.go` shows REQ-782 and REQ-778 as the last changes; neither touched the claim probe.

**Code.**
- `verify.go:19-48` category constants; add `verifyCategoryClaimsWithoutRecentFinish = "claims-without-recent-finish"` beside `verifyCategoryClaimNeedsAttention` (`:38`).
- `verify.go:74-80` the `staleClaimThreshold` comment and value (C2); add `finishGapThreshold` with its own comment next to it.
- `verify.go:205` call site; add `appendFinishGapFinding(&report, board, now)` right after it.
- `verify.go:781-823` `appendClaimFindings`; the new function goes right after it and reuses `parseTimestamp`, `futureTimestampSkewAllowance` (`model.go:56`) and `formatApproximateDuration` (`verify.go:1610`).
- `verify.go:984-986` and `verify.go:1200-1202` point at "staleClaimThreshold's own comment" as the source of "not a liveness test"; the new comment keeps that sentence, so both stay true unedited.
- `model.go:397-400` `Claimed` and `RecentlyDone`; `model.go:1786` fills `RecentlyDone` from `isTerminalResolvedStatus`; `model.go:94` `Status` is normalized; `model.go:294` `CompletionTime` is resolved; `model.go:1072` `isCompletedStatus`.
- `web/board-cards.js:715-720` renders an empty subject as its category words; no web change.

**Tests.**
- `verify_test.go:318` `TestVerifyFlagsStaleAndMalformedClaims` (5 h stamp), `verify_test.go:2085` `TestCollectVerifyFindingsSeesAClaimGoStaleWithoutAnyFileChanging` (advance 4 h), `generate_test.go:3059` `TestGeneratedBoardDataCarriesVerifyFindingsWithoutTheOnesTheBoardAlreadyShows` (moment 4 h): re-age per D-06. All three count only their own category, so the new finding does not disturb them.
- `timestamp_test.go:148` and `timeline_test.go:752` read claim findings by content or subject; unaffected. `open_work_test.go:216` reads the constant; follows automatically.
- `verify_test.go:72` `TestVerifyPassesOnACleanTree` has no claim, so C1 stays silent there.

**Prose.** `skills/do-work/docs/status-guide.md:30` only (C3). Historical CHANGELOG text stays.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work-board/tools/queue-kanban/verify.go` (modify) — new category, finish-gap threshold and probe, stale-claim threshold 8 h with the corrected comment
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modify) — four finish-gap tests, two claim tests re-aged past the constant
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modify) — board-data claim test re-aged past the constant
- `skills/do-work/docs/status-guide.md` (modify) — C7 row label names the threshold without a number

**Files I will NOT touch:** `skills/do-work-board/tools/queue-kanban/open_work.go`, `skills/do-work-board/tools/queue-kanban/web/board-cards.js`, `skills/do-work/tools/do-work-cli/internal/runstatus/run_status.go`, `skills/do-work/actions/status.md`, historical CHANGELOG text, `VERSION` and changelogs (integrator).

**Acceptance criteria (restated from REQ):**
- [ ] The 13:50 state yields exactly one finish-gap finding and two claim findings (T1); a cancelled ticket newer than the last completion does not reset the clock.
- [ ] No claim, the morning case and the healthy day raise no finish-gap finding (T2-T4); T4 raises no finding at all.
- [ ] `grep -n 'claim past 3 hours' skills/do-work/docs/status-guide.md` prints nothing.
- [ ] `go test ./...` in `skills/do-work-board/tools/queue-kanban` passes.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `91537114` (main HEAD, the UR-212 claim and run-folder commits); only the claimed working file, `do-work/working/baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-145905/REQ-796-preflight-probe.sh`: 4 existing tests, about 1s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (171s) at `c465da5d` (REQ-795's merge, run by its integrator). Since that merge only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`) and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (plan-and-build agent)*

## Implementation Summary

**Files changed:**
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified) — adds the claims-without-recent-finish category, a 2-hour finish-gap threshold and a probe called right after the per-claim probe; raises the stale-claim threshold from 3 to 8 hours and rewrites its comment so it no longer claims to mirror a Crash Recovery time
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modified) — adds the four finish-gap tests T1 to T4 with three small fixture helpers; two claim tests now age their claim past the threshold constant plus one hour
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modified) — the board-data claim test ages its claim past the threshold constant plus one hour
- `skills/do-work/docs/status-guide.md` (modified) — the C7 row label reads "claim past threshold" without a number

**What was done:** Verify now reports one run-level line when REQs are claimed and no REQ has completed for 2 hours (clock = the later of the newest completed ticket and the oldest usable claim; cancelled tickets do not reset it), and a single claim is reported only after 8 hours. Both findings only report. Built RED `7976f4c5`, GREEN `58d5a77e`; merged as `166aaa2e` (from the builder hand-back).

## Discovered Tasks

none (from the builder hand-back)

## Qualification

**Gate records:** `advance --diff-range 3a9b4164..166aaa2e` satisfied the qualify and scope-drift gates on the first call: no debug artifacts, 4 declared files = 4 touched files (+182/-10).

**Requirement trace (against the diff and the merged files):**
- C1: verify.go adds the claims-without-recent-finish category beside the claim category, a 2-hour finish-gap constant, and a probe called on the line after the per-claim probe. No claim → returns. Clock = the later of the newest CompletionTime among RecentlyDone tickets that pass the completed-status check (cancelled skipped) and the oldest parseable, non-future claimed_at. At or past 2 hours → exactly one finding, empty subject, not fixable, detail and remedy in the source's words (singular "request" at one claim, D-05).
- C2: the stale-claim constant is 8 hours; the comment no longer says it mirrors a Crash Recovery threshold and keeps "NOT a liveness test … reports and never authorizes anything", so the two comments that point at it stay true.
- C3: status-guide.md C7 row reads "claim past threshold"; `grep -n 'claim past 3 hours'` on it prints nothing.
- Tests: T1 (13:50 state + a cancelled ticket 30 minutes old: 1 run-level + REQ-951/952 only, 3 findings total), T2 (no claim), T3 (morning case, no finding), T4 (healthy day, no finding). The three tests that pinned 3 hours now age by the constant plus one hour (D-06).
- Unchanged: the missing/unparseable/future claim findings, the exit-code rule, open-work's stale_claim_threshold_minutes key (still derived from the constant), and every recovery path; nothing outside verify.go reads the new constant.

**Scope:** declared = touched; no Scope change.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `166aaa2e` (detached drain-head checkout, stage reuse off): exit 0, 202 s, first run, 1-minute load 3.89 at start. No file over the 30 s budget; slowest were do-work-cli `internal/lifecycleadvance/run_scope_capacity_test.go` 29.99 s and queue-kanban `strict_behavior_regression_test.go` 28.61 s.
- GREEN probe `do-work/runs/work-2026-12-04-145905/REQ-796-probe.sh` through `advance`: 4 of 4 named tests PASS, status-guide grep empty; `advance` recorded the green gate.
- Acceptance states (scratch copy of the package plus a throwaway test file, not committed): the 09:47 state prints the REQ-991 (13h22m) and REQ-992 (10h30m) claim lines only, no run-level line; the 13:50 state prints 3 findings: the two claim lines (17h26m, 14h33m, threshold 8h0m) and "6 requests claimed, none finished for 2h24m (threshold 2h0m) — reported, not judged stalled".

**Result:** pass.

**Red-green validation (from the builder hand-back, checked at the merge):**
- T1 TestVerifyFinishGapReportsOnceWhenClaimsWaitAndNothingFinishes: RED at `7976f4c5` ("got 0 finish-gap findings, want exactly 1", five claim lines at threshold 3h0m); PASS at `166aaa2e`.
- T4 TestVerifyFinishGapAndClaimSilentOnAHealthyDay: RED at `7976f4c5` (the 3-hour claim was flagged); PASS at `166aaa2e`.
- T2 and T3 guard silence, so they pass at base and at the merge by design.

**New / updated tests:** 4 new (T1 to T4) in verify_test.go; 3 re-aged to the threshold constant plus one hour (TestVerifyFlagsStaleAndMalformedClaims, TestCollectVerifyFindingsSeesAClaimGoStaleWithoutAnyFileChanging, TestGeneratedBoardDataCarriesVerifyFindingsWithoutTheOnesTheBoardAlreadyShows).

**Heavy verification plan:** range `3a9b4164..166aaa2e`. Selected lanes: queue-kanban-javascript, queue-kanban-browser (queue-kanban subtree changed), staged-skills (shipped skill file changed); argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`.

## Review

**Overall: 97%** | 2026-12-04T15:14:57Z

Reviewer: Gemini 4 Neon (high) via delegate_task, standard review (Route B), range `3a9b4164..166aaa2e`. Full report: `do-work/runs/work-2026-12-04-145905/REQ-796-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Checks (a) to (g):** all pass. (a) the finish-gap rule matches the UR; (b) T1 to T4 exist, pass and pin the four UR cases plus the cancelled ticket; (c) 8-hour constant, corrected comment, the two pointer comments still true, three tests re-aged on purpose; (d) report only, exit codes unchanged, open-work JSON derives 480 from the constant, C7 follows it; (e) entry-path sweep: verify CLI, generate, serve (uncached), the VERIFY panel (empty subject renders as "claims without recent finish"), open-work and C7 all show the new behaviour, and the board's already-shown filter neither drops nor duplicates the category; (f) anti-bloat: no unlisted production symbol, flag, status class, JSON key or decorative test (one test constant and three fixture helpers); (g) Restatement Sweep: no stale prose.

**Important findings:** None

**Minor findings:** F1 (verify.go:846-864): when every claim stamp is missing, unparseable or future-dated, the clock falls back to the newest completion, so a fresh claim with a broken stamp plus an old completion adds a run-level line. Verified against the code. The broken stamp already has its own finding, and an extra report line authorizes nothing (D-10) — impact-user-visible → report only

**Acceptance:** Pass — implementation and integration verified (gate, probe, both acceptance states); live board unassessed
**Restatement sweep:** stale-claim threshold redefined (3h to 8h, comment); 0 stale non-exempt prose (reviewer and integrator greps agree)
**Follow-ups created:** None (1 finding report only)

*Reviewed by review-work action*

## Heavy Verification Plan

Base `3a9b41640389b23702fb06f18294505fd8b2bbf0`, target `166aaa2e4e9a6aae95998b2dae18447db2f2c62d`.
- queue-kanban-javascript — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — queue-kanban subtree changed (verify.go, verify_test.go, generate_test.go)
- queue-kanban-browser — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — queue-kanban subtree changed
- staged-skills — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — skills/do-work/docs/status-guide.md changed

## Heavy Verification Result

Target `166aaa2e4e9a6aae95998b2dae18447db2f2c62d`, execution revision `166aaa2e4e9a6aae95998b2dae18447db2f2c62d` (detached drain-head checkout, browser variable set). All exit 0, no skips.
- queue-kanban-javascript — executed, exit 0, 12 s
- queue-kanban-browser — executed, exit 0, 115 s
- staged-skills — executed, exit 0, 57 s

## Lessons Learned

**What worked:** the RED commit held only tests, and T1 failed on behaviour (zero run-level findings, five claim lines at 3h0m), so the GREEN change was proven, not assumed. Aging the re-pinned tests by the constant plus one hour means the next tune of the number breaks no test.

**What didn't:** nothing in this integration; gate, probe, heavy lanes and review all passed on the first run.

**Worth knowing:**
- A threshold comment that says it "mirrors" another rule went unchecked for months: the 3-hour value mirrored nothing in Crash Recovery, which names no time. A comment that cites another rule should name that rule's file, so the next reader can check it.
- A per-item age warning answers "is this item old", not "is the run moving". On a healthy slow day it floods the panel, and on a real stall it says nothing new; one run-level line keyed on the last completion answers the user's real question.

## Orientation

Board verify probes (skills/do-work-board/tools/queue-kanban/verify.go) now hold two report-only time thresholds: the per-claim one (8 hours, read by open-work JSON and do-work status C7) and the run-level finish gap (2 hours, read by nothing else).

## Timing

Observed 2026-12-04T14:59:28Z to 2026-12-04T15:14:57Z: 15m 29s total, 27m 02s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 10m 03s | 2 |
| review | 7m 23s | 1 |
| verification-gate | 7m 02s | 2 |
| planning | 2m 12s | 1 |
| handback-merge | 22s | 1 |

Slowest stage: review / independent review, 7m 23s, outcome success.
