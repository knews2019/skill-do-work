---
id: UR-239
title: 'Context on the December 8 run where the Sol fix check jammed the board'
created_at: 2026-12-09T13:37:21Z
requests: []
word_count: 486
---
## Folded Requests

- REQ-863 — the whole context: Sol as the strict fix-check gate with no severity filter, the run's one-fix-round rule that archived REQs as failed, and the resulting pileup of failed cards on the board

## Full Verbatim Input
> ```
> here is some context, you may ask followup questions if this is not clear:
> 
> In your December 8 queue run, **`gpt-6.2-sol`** played the role of the hyper-strict final gatekeeper whose combination of **no severity filter** and a **one-fix-round hard stop** jammed the Kanban board.
> 
> ### 1. How it got put at the end of the pipeline
> The December 8 run (`2026-12-08-coordinated-queue-run-with-council-and-model-rotation.md`) used a two-tiered review setup. A softer, faster model (`claude-opus-5-5` or `gemini-4-carbon`) handled the Round 1 review for standard tasks, while `gpt-6.2-sol` was brought in at the very end to judge the **fix check** after the builder's single allowed fix round. The idea was resource management—saving the computationally heavy, expensive `gpt-6.2-sol` for a final check rather than spending it on early drafts.
> 
> ### 2. Why it became a "brick wall"
> Instead of acting as a final sanity check, `gpt-6.2-sol` operated with **no severity filter**, meaning it treated a minor wording mismatch in a doc or a small test-fixture flaw with the exact same `NEW-MUST-FIX` weight as a major bug. Because builders only saw the softer reviewer in Round 1 on non-risky tasks, they never saw `gpt-6.2-sol`’s strict bar until the fix check—at which point **Rule F1** (one fix round maximum) immediately killed the task and archived it as `failed`.
> 
> According to `model-report.md`, `gpt-6.2-sol` returned **`NEW-MUST-FIX` on 26 of 28 judged fix checks**, turning **24 requests into `failed`**. That single loop caused 21 of the 29 failed cards and 6 of the 7 `pending-answers` cards on the board.
> 
> ### 3. What it actually stopped
> While `gpt-6.2-sol` did catch real faults on complex builds (such as 5 fixture-reproduced bugs in the Ubuntu trial refresh `REQ-3141`, and gaps in the 8,600-word deploy design `REQ-3146`), it also halted finished, working code over tiny details:
> * **One-sentence doc discrepancies (`REQ-3138`, `REQ-3144`):** Both features had working, reviewed code, but `gpt-6.2-sol` rejected them because two document sentences slightly overstated what the code did (forgetting to mention a quiet-measurement frame exception in `REQ-3138`, and omitting two status labels like `"finalization pending"` in `REQ-3144`).
> * **A 5-line test fixture (`REQ-3143`):** `gpt-6.2-sol` proved the product code for the restore-point notes was correct, yet stopped the entire merge because one test fixture tripped an earlier check with the same exit status.
> * **Minor edge cases (`REQ-3095`):** It held the backup alias rename feature over a test using one pull instead of two and a flag accepting spaces, even though neither flaw could let a wrong restore through.
> 
> ### 4. The resulting pileup
> Because the Kanban code (`model.go`, Rule F2) keeps every archived `failed` card visible in `NEEDS INPUT · BLOCKED` until someone manually runs `do-work abandon`, those 24 rejections piled up alongside older retries and already-shipped features, leaving 39 cards stalled on the board.
> 
> 💬 If you want, we can look at how the Round 1 rule change you already approved fixes this going forward, or walk through any of the specific `REQ` cards `gpt-6.2-sol` held.
> ```
