---
id: UR-212
title: 'Board verify warns when claims exist but nothing has finished, and reports a single claim only after about 8 hours'
created_at: 2026-12-04T14:57:37Z
requests: [REQ-796]
word_count: 1775
---
## Summary
Source: the upstream suggestion `do-work/inbox/2026-12-04_do-work-upstream-suggestion-board-warns-on-finish-gap.md`, written by the maintainer's consumer-repo session and observed against 0.335.16. Its line numbers were re-checked against 0.335.27 at capture (see REQ-796, Context). The maintainer's two ask-user answers from that session are stored verbatim at the end of the Full Verbatim Input, after the source text: full scope (C1 + C2 + C3), approximate numbers, and both findings stay reports that authorize nothing.

The request has three parts that change one probe file and one guide row, so it is one REQ:
- C1: a new run-level verify finding when at least one REQ is claimed and no REQ has completed for about 2 hours.
- C2: raise the per-claim `claim-needs-attention` threshold from 3 hours to about 8 hours and correct its stale comment.
- C3: the status guide's C7 row names the threshold without the number.

## Extracted Requests
| REQ | Title | Depends on |
| --- | --- | --- |
| REQ-796 | Board verify warns when claims exist but nothing has finished, and reports a single claim only after about 8 hours | none |

## Batch Constraints
- Both numbers (about 2 hours for C1, about 8 hours for C2) are approximate targets from one repo's data, not strict values.
- Both findings stay reports that authorize nothing. No liveness test, heartbeat, lock, PID or mtime check is added, and recovery still decides from structural evidence only.
- No configuration flag for either number, no new `do-work status` class, and no new key in `open-work --format json`. `do-work status` class C7 keeps reading the board's `stale_claim_threshold_minutes`.
- If the suite's contract forbids C1 as written, C2 and C3 still ship and C1 becomes a pending-answers question with a recommended alternative. Capture judged that it does not forbid it (REQ-796, Capture Decisions).

## Full Verbatim Input
> ```
> # Upstream suggestion for `knews2019/skill-do-work` — the board warns when nothing finishes, not when a healthy claim is 3 hours old
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.335.16**; all line numbers are from that tag. Still
> present in v0.335.27.
> 
> ---
> 
> ## Request
> 
> Today the board's verify probe reports every claimed REQ older than 3 hours as `claim-needs-attention`. That
> is right for the case the number was written for: a claim whose worker died. It goes wrong on a normal day in
> a repo whose requests carry two reviews and a slow test gate. There, 7 of 9 requests that finished normally in
> one run were claimed for longer than 3 hours, so the panel filled with one warning per healthy request. On the
> same day finishing really did slow down: nothing finished for 3 hours while 6 requests were claimed. No line
> said so. The user looked at the panel twice, asked twice whether the claims were healthy, and got an answer
> about the wrong question.
> 
> 0.335.19 ("A Question Only the User Can Answer Never Holds a Claim") removes one cause of very old claims. It
> does not change the number and adds no signal for the whole run.
> 
> Please make three changes:
> 
> 1. **C1, new run-level finding** (`skills/do-work-board/tools/queue-kanban/verify.go:205`, next to
>    `appendClaimFindings`): one finding for the whole queue when at least one REQ is claimed and no REQ has
>    finished for about 2 hours.
> 2. **C2, later per-request finding** (`skills/do-work-board/tools/queue-kanban/verify.go:80`): raise
>    `staleClaimThreshold` from 3 hours to about 8 hours, and correct its comment.
> 3. **C3, status guide** (`docs/status-guide.md:30`): the row label carries the number ("C7 claim past 3
>    hours"). Name the threshold without the number.
> 
> Both numbers are approximate targets from one repo's data, not strict values.
> 
> Nothing here changes queue semantics or the recovery contract: both findings stay reports that authorize
> nothing, no liveness test is added, `claimed_at` stays append-only, and `do-work status` class C7 keeps
> reading the board's `stale_claim_threshold_minutes`.
> 
> ## What happened, in one consumer repo (timeline)
> 
> A consumer repo ran one coordinated fan-out run for about 24 hours: up to 6 claims at a time, one integrator,
> two independent reviews for data changes, and a slow test gate of about 21 minutes that most requests
> triggered. The installed suite moved from 0.335.4 to 0.335.16 during the day. The board printed "threshold
> 3h0m" under both.
> 
> | When (UTC) | Event |
> | --- | --- |
> | Dec 3, 20:24 | The run orchestrator claimed REQ A (two runtimes must agree on a date format). |
> | Dec 3, 23:17 | It claimed REQ B (a backup must prove it copied one consistent state). A and B then kept their claims overnight while they waited for the user's answer. This is the case 0.335.19 now handles. |
> | Dec 4, 06:03 to 11:25 | Seven requests finished. The gaps between their `completed_at` stamps were 18, 48, 33, 62, 87 and 75 minutes. |
> | Dec 4, 09:47 | The user looked at the board. The VERIFY panel listed 3 findings, one line per REQ: A 13h22m, B 10h30m, C 3h11m. REQ C (verify recovery after a restore) was healthy: its builder had committed at 08:43 and its review had passed at 08:49. The last request had finished 63 minutes earlier. |
> | Dec 4, 11:25 to 14:27 | Nothing finished for 3 hours 2 minutes. Six REQs were claimed. The cause was merge speed: one integrator, one machine-wide test lock, and gates that ran twice because the main branch moved. |
> | Dec 4, 13:50 | The user looked again and wrote: "it did not really work, now we have even more old claimed reqs". The panel listed 5 findings: A 17h26m, B 14h33m, C 7h14m, D 5h6m, E 3h40m, each with "(threshold 3h0m) — reported, not judged dead". C, D and E were built and reviewed and waited in the merge line. No line said that nothing had finished for 2 hours 24 minutes. |
> | Dec 4, 14:27 | C and D finished. |
> 
> Claim-to-finish spans of the nine requests that finished in this window, from `claimed_at` to `completed_at`,
> in minutes: 79, 159, 181, 222, 237, 245, 343, 352, 471. Seven of nine are over 180. None is over 480.
> 
> Cost: about 4 hours passed between the user's first look and the run steer that fixed the merge line. The
> first answer the user got ("each worker is alive") was true and missed the real problem, because the panel
> pointed at the age of each claim.
> 
> ## Where the behaviour lives today
> 
> - `skills/do-work-board/tools/queue-kanban/verify.go:80`: `const staleClaimThreshold = 3 * time.Hour`.
> - `skills/do-work-board/tools/queue-kanban/verify.go:74-79`, the comment above it: "It mirrors the takeover
>   threshold in actions/work-reference.md → Crash Recovery (Step 1), and carries the same meaning there: it
>   bounds how long a dead claim goes unnoticed. It is NOT a liveness test — a Route C REQ with a remediation
>   loop can legitimately run longer". The first half is stale. `actions/work-reference.md:316-318` (Crash
>   Recovery, Step 1) names no time. It "classifies every working claim from structural checkpoint evidence".
>   No file under `actions/` or `crew-members/` states a 3-hour takeover threshold. So the number mirrors
>   nothing today and is free to move.
> - `skills/do-work-board/tools/queue-kanban/verify.go:814-822` (`appendClaimFindings`): one finding per claimed
>   REQ past the threshold, "has been claimed for %s (threshold %s) — reported, not judged dead", with the
>   remedy "a long build can legitimately exceed this". The probe already says its own warning is expected on
>   long builds.
> - `skills/do-work-board/tools/queue-kanban/verify.go:1200-1202`: the suite "rules out a lock, heartbeat, PID
>   check, mtime heuristic and time threshold alike" as a test of whether a builder is alive. Both changes
>   below respect this. They report and they do not judge.
> - `skills/do-work-board/tools/queue-kanban/open_work.go:205`:
>   `StaleClaimThresholdMinutes: int(staleClaimThreshold / time.Minute)`.
>   `tools/do-work-cli/internal/runstatus/run_status.go:149` and `:357` read that value for class C7. So C7
>   follows C2 with no CLI change.
> - `docs/status-guide.md:30`: "**C7** claim past 3 hours". The label in
>   `tools/do-work-cli/internal/runstatus/run_status.go:56` is already "claim past threshold".
> - The data C1 needs is already on the board model: `skills/do-work-board/tools/queue-kanban/model.go:398`
>   (`Claimed`, "status claimed") and `model.go:400` (`RecentlyDone`, "completed*/cancelled whose completion
>   instant is within the window"). The window is 7 days (`main.go:105`).
> 
> ## Proposed direction
> 
> **C1. `skills/do-work-board/tools/queue-kanban/verify.go`, new function called after line 205.** Add
> `appendFinishGapFinding(report, board, now)`, a constant `finishGapThreshold = 2 * time.Hour` and a category
> such as `claims-without-recent-finish`. The rule:
> 
> > If `board.Columns.Claimed` is empty, report nothing. Otherwise the clock starts at the later of two
> > instants: (a) the newest completion instant among completed tickets in `RecentlyDone`, and (b) the oldest
> > `claimed_at` among the claimed tickets. With no completed ticket in the window, use (b). If `now` minus the
> > clock start is at least `finishGapThreshold`, append exactly one finding.
> 
> Instant (b) is needed for the morning after a quiet night. The last finish is then many hours old, and the
> first claim of the day must not raise the finding at once. Count completed tickets only. A cancelled ticket
> releases a claim but finishes no work.
> 
> The finding, ready to paste:
> 
> > Detail: "6 requests claimed, none finished for 2h24m (threshold 2h0m) — reported, not judged stalled"
> >
> > Remedy: "run `do-work status` to see what each claim waits on; a long gate or a full merge line can
> > legitimately exceed this"
> 
> **C2. `skills/do-work-board/tools/queue-kanban/verify.go:74-80`, replace the comment and the value:**
> 
> > // staleClaimThreshold is how long a `claimed` REQ may sit before verify reports
> > // it on its own line. It bounds how long a dead claim goes unnoticed while other
> > // REQs keep finishing; the finish-gap finding covers the case where nothing
> > // finishes. It is NOT a liveness test — a REQ with two reviews and a remediation
> > // loop can legitimately run for hours — so this probe reports and never
> > // authorizes anything.
> > const staleClaimThreshold = 8 * time.Hour
> 
> **C3. `docs/status-guide.md:30`, replace the row label:**
> 
> > | **C7** claim past threshold | Claimed longer than the board's stale-claim threshold | …
> 
> **Tests, in `skills/do-work-board/tools/queue-kanban/verify_test.go`:**
> 
> - T1: six claimed tickets, two of them older than 8 hours, newest completed ticket 2h24m ago. Expect exactly
>   one finish-gap finding and exactly two `claim-needs-attention` findings.
> - T2: no claimed ticket, newest completion 3 days ago. Expect no finish-gap finding.
> - T3: one claim 30 minutes old, newest completion 14 hours ago. Expect no finding (the morning case).
> - T4: one claim 3 hours old, one completion 20 minutes ago. Expect no finding at all (the healthy day).
> 
> ## Acceptance check
> 
> - With the 13:50 state of the timeline, verify prints 3 findings and not 5: one run-level line ("6 requests
>   claimed, none finished for 2h24m") and the per-request lines for A and B.
> - With the 09:47 state (newest completion 63 minutes earlier), verify prints the lines for A and B only. REQ C
>   at 3h11m is silent, and there is no run-level line.
> - `grep -n 'claim past 3 hours' skills/do-work/docs/status-guide.md` prints nothing.
> - `go test ./...` in `skills/do-work-board/tools/queue-kanban` passes with T1 to T4.
> - Unchanged: the findings for a missing, unparseable or future-dated `claimed_at` (`verify.go:785-813`), the
>   exit codes of `verify`, the `stale_claim_threshold_minutes` key in `open-work --format json`, and recovery,
>   which still decides from structural evidence only.
> 
> ## Out of scope
> 
> - No liveness test, heartbeat, lock or mtime check. The suite's rule against them stays as written.
> - No configuration flag for either number. Constants are enough until a repo with much shorter requests asks.
> - No new `do-work status` class and no new key in `open-work --format json`.
> - No warning built on per-request activity. The board already carries `last_activity_at`
>   (`skills/do-work-board/tools/queue-kanban/open_work.go:191`). Using it for a warning is a separate
>   suggestion.
> - The slow merge line itself was handled in the consumer with a run steer.
> 
> Maintainer decisions (2026-12-04, consumer-repo session "Check REQ Claim Health", two ask-user answers):
> 1. Scope is the full version (C1 + C2 + C3). The smaller version (C2 + C3 only) was offered and not chosen. Value of C1: it is the only line that would have shown the real problem in the consumer run (nothing finished for 3 hours with 6 claims). Risk: one new finding and four tests to maintain.
> 2. Both numbers are approximate targets, not strict values.
> 3. Both findings stay reports that authorize nothing. No liveness test, heartbeat, lock or mtime check is added.
> If the suite's contract forbids C1 as written, do not drop it silently: finish C2 and C3, and record C1 as a pending-answers question with a recommended alternative.
> ```
