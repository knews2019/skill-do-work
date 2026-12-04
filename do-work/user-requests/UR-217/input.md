---
id: UR-217
title: 'Board verify finish-gap line ignores a future-dated completion stamp'
created_at: 2026-12-04T19:47:39Z
requests: [REQ-805]
word_count: 310
---
## Summary
Follow-up to REQ-796 (board verify warns when claims wait and nothing finishes, 0.335.28) from the consumer-repo session "Check REQ Claim Health" (T3 thread 7bac0452-44b4-427c-9562-0f47fc46cf3c), which carries the maintainer's approval. Received 2026-12-04 during run work-2026-12-04-180923. Reply-to: send the released version back to that thread.

## Full Verbatim Input
> ````
> Follow-up from the consumer repo on the 0.335.28 board change (REQ-796, `claims-without-recent-finish`). We reviewed it as installed at v0.335.31. The spec items C1–C3 are correct, T1–T4 pass, and the live probe behaves as expected. We found one gap. Please capture it as a small REQ for after the current integrations, and do not interrupt REQ-802 or REQ-804.
> 
> **Gap: a future-dated completion stamp hides the run-level line.** In `skills/do-work-board/tools/queue-kanban/verify.go` → `appendFinishGapFinding`, the claim loop skips a claimed_at later than `now + futureTimestampSkewAllowance`. The completion loop has no such guard:
> 
> ```go
> for _, doneTicket := range board.Columns.RecentlyDone {
>     if isCompletedStatus(doneTicket.Status) && doneTicket.CompletionTime.After(clockStart) {
>         clockStart = doneTicket.CompletionTime
>     }
> }
> ```
> 
> `isWithinRecentWindow` (model.go) lets future instants into RecentlyDone, because it checks only the lower bound. A future-dated `completed_at` therefore moves `clockStart` into the future. The gap is then negative, and the line stays hidden until that stamp is more than 2 hours in the past. The usual cause is the one `futureStampCauseClause` names: local wall-clock time written with a Z suffix. In a UTC+2 zone that hides the line for an extra 2 hours, which is exactly its threshold. `verify` does not report the bad stamp itself either. Only the board's warning strip (`detectFutureTimestampFields`) shows it.
> 
> **Reproduced** in a scratch copy of the package, with now = 13:50Z. Fixtures: one claim 6h old, one completion 3h ago, and one completion stamped 4h in the future. Result: `verify` printed "OK: no findings". Without the future stamp it prints the finish-gap line, with a 3h gap.
> 
> **Fix (one condition):** in the completion loop, skip `doneTicket.CompletionTime.After(skewHorizon)`. That variable is already computed above.
> 
> **Lock-in test (T5):** the fixture above. Expect exactly one finish-gap finding whose detail says "none finished for 3h0m".
> 
> Out of scope: whether `verify` should also report future completion stamps as their own finding. That is a separate question, and the board warning covers it today.
> ````
