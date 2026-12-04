---
id: REQ-796
title: 'Board verify warns when claims exist but nothing has finished, and reports a single claim only after about 8 hours'
status: claimed
created_at: 2026-12-04T14:57:37Z
user_request: UR-212
domain: backend
prime_files: [_dev/primes/prime-kanban-board.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work-board/tools/queue-kanban/verify.go, skills/do-work-board/tools/queue-kanban/verify_test.go, skills/do-work-board/tools/queue-kanban/generate_test.go, skills/do-work/docs/status-guide.md]
claimed_at: 2026-12-04T14:59:05Z
dispatch_at: 2026-12-04T14:59:28Z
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work/inbox/2026-12-04_do-work-upstream-suggestion-board-warns-on-finish-gap.md plus the maintainer decisions, verbatim in UR-212*
