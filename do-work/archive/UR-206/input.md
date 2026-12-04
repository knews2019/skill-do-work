---
id: UR-206
title: 'Blocking-question rule points to Step 3.5 so a claim never waits on a person'
created_at: 2026-12-04T09:30:05Z
requests: [REQ-787]
word_count: 130
---
## Summary
Accepted finding F2 from a validate-feedback triage of a consumer run report. A coordinator held two built REQs claimed for about 10 hours waiting on the maintainer, because the coordinator-shape sentence about blocking questions does not say the original REQ completes on its default.

## Full Verbatim Input
> ```
> do-work capture-request: F2 (source: pasted text, consumer run report). Claim: in a consumer project, the coordinator kept REQ-2930 and REQ-2942 claimed for about 10 hours waiting on the maintainer, because fan-out-reference.md "A blocking question becomes a pending-answers follow-up, never a wait" does not say what happens to the original REQ; it read it as "fail and recapture" and held the claim to keep 9 built commits. Evidence: fan-out-reference.md:136, work-selection-reference.md:112-134 (Step 3.5), work-reference.md:705 (Intent row). Surface-cost: N/A (wording). Remedy: when a question has a defensible default, the REQ finishes on it and Step 8 opens the Confirm follow-up, so a claim never waits on a person; replace the line-136 sentence with a pointer to Step 3.5 rather than a second copy; the Intent row applies only when no defensible choice exists.
> ```
