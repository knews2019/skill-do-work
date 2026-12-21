---
id: UR-244
title: 'Green repair gate must check the cause before closing with no change'
created_at: 2026-12-21T09:17:00Z
requests: [REQ-869]
word_count: 1382
---
## Summary

The maintainer ran `validate-feedback` on `do-work/inbox/2026-12-21_do-work-upstream-suggestion-flaky-repair-not-already-green.md`. A consumer repo wrote that suggestion against v0.347.0. It says a repository-gate repair must not close with no change after one green gate run when its failure is intermittent, meaning the failure appears or disappears by chance.

The triage kept four findings. After the first report the maintainer asked whether the fix is needed at all:

> ```
> do we need to fix it?
> think as a pragmatic senior software developer, KISS YAGNI, I don’t want to revisit it continuously (that is a fragile solution).
> ```

The triage then withdrew two accepts. The maintainer chose the option "Prose-only fix" over "Full typed fix" and "Do nothing". There were no Discuss items.

## Extracted Requests

| Finding | Verdict | Outcome |
| --- | --- | --- |
| F1: one green pre-build run closes an intermittent repair with no change | Accept, with the remedy narrowed to prose | REQ-869 (green repair gate checks the cause first) |
| F2: a typed `Intermittent: yes\|no` label in the repair intake | Push back. First triage said Accept, then withdrew it. | Not captured. The label is a guess, and it misses a flaky test that failed on every classification attempt. |
| F3: the validator refuses with `REPAIR-INTERMITTENT` | Push back. First triage said Accept, then withdrew it. | Not captured. The validator would only read back that guess. |
| F4: a `Cause removed by:` line that lets an intermittent repair take the no-op anyway | Push back | Not captured. The validator cannot check that the named commit removed the cause. |

The input's "Out of scope" heading lists three side ideas. The author marked them as separate suggestions, so this capture leaves them out.

## Batch Constraints

- Prose only. No Go code, no new intake label, no validator change.
- This capture stops before implementation.

## Full Verbatim Input
> ```
> # Upstream suggestion for `knews2019/skill-do-work` — one green pre-build run must not close a repair whose failure is intermittent
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.347.0**; all line numbers are from that tag.
> 
> ---
> 
> ## Request
> 
> Today a repository-gate repair whose pre-build gate exits 0 always takes the already-green no-op path. The
> rule assumes the defect "was repaired elsewhere". That holds when a red gate turns green because another
> commit fixed it. It is wrong when the recorded failure is intermittent (a timeout, a race, a network-timed
> step): one green run then proves only that the dice landed well once. The repair closes with no change, the
> parent resumes, and its final gate goes red again on the same fingerprint. In one consumer repo the user
> had to step in by hand to stop exactly that, in their words: "do-work treats 'green before any edit' as
> 'already fixed', which is wrong for flaky tests."
> 
> Please make the no-op path depend on whether the repair's failure was intermittent:
> 
> 1. **Repair intake** (`defer-gate` manifest and the `## Repository Gate Repair Intake` block): add one typed
>    label, `Intermittent: yes|no`. The action sets `yes` when its own classification saw the same argv both
>    pass and fail at one revision, or when the deciding failure is a timeout.
> 2. **Branch table** (`actions/work-reference.md:354`): split the "Repair, exit 0" row by that label.
> 3. **No-op branch** (`actions/work-reference.md:386`) and **exploration** (`actions/work-exploration-reference.md:47`):
>    say the branch does not exist for an intermittent repair.
> 4. **Validator** (`tools/do-work-cli/internal/repairvalidation/already_green.go:95-195`, `Validate`): refuse
>    `tdd_allowed` and `review_allowed` when the intake says `Intermittent: yes`.
> 
> Nothing here changes the other rows: a matching red still authorizes implementation, a different red still
> fails the repair, and a non-intermittent repair that turns green still completes as a reviewed no-op.
> 
> ## What happened, in one consumer repo (timeline)
> 
> A parent REQ (REQ A, a one-line data update) merged cleanly, but its final gate failed on a test that the
> change could not reach. All times are Dec 20, UTC, suite v0.347.0 throughout.
> 
> | When (UTC) | REQ | Event |
> | --- | --- | --- |
> | 21:21 | A | Full gate at A's merge passes (under a different argv spelling). |
> | ~21:30 | A | Canonical gate at the same merge: exit 1, one failure, a shell-suite step "timed out after 10 seconds". |
> | ~21:35 | A | Isolated retry at the merge fails twice. At the saved pre-merge base the suite passes once (41.9 s), then fails with the same timeout. |
> | 21:37 | A, B | A run orchestrator calls `defer-gate`: repair REQ B. Its intake evidence lines record the pass-then-fail in free text. |
> | ~21:57 | B | Pre-build gate at revision R1: exit 0. The branch table selects the no-op path. The orchestrator asks the user. |
> | 22:16 | B, C | The user picks the no-op for B plus a new REQ C for the real fix. C is captured. |
> | ~22:20 | B | Pre-build gate at R2 (another session's commit had moved HEAD): exit 0 again. |
> | ~22:27 | B | At R3: exit 1, on a different flaky assertion. The one retry (~22:32): exit 1 with B's exact intake fingerprint. |
> | 22:37 | B | Matching red, so B implements the fix after all. C is cancelled as a duplicate. B's final gate is green. |
> | ~23:05 | A | A resumes through the saved-range proof; final gate green; archived. |
> 
> The root cause was an unconditional live network search inside an offline test fixture: 4.4 s of a 7.3 s
> step under a 10 s per-step timeout. A green run meant only that the search answered fast.
> 
> Cost: two extra full gate runs (about 4 minutes each), one REQ captured and then cancelled, and a decision
> prompt to the user. If the orchestrator had followed the table after the first green, B would have closed
> with no change, and A's final gate would have kept failing about half the time.
> 
> ## Where the behaviour lives today
> 
> - `actions/work-reference.md:354` (branch table): "| Repair, exit 0 | Complete through the reviewed no-change
>   path; the defect was repaired elsewhere and parents may resume. |". No row asks whether the failure could
>   pass by chance.
> - `actions/work-exploration-reference.md:47` (Repository-gate repair): "A green baseline takes the durable
>   reviewed no-op completion path in `actions/work-reference.md` → **Already-green repair no-op completion**".
> - `actions/work-reference.md:386` (Already-green repair no-op completion): "This branch exists only when a
>   claimed `repository_gate_repair: true` REQ's pre-build gate exits 0 before source edits."
> - `actions/work-reference.md:332-335` (One retry before classification): the retry starts only "When a full
>   run finishes with a test failure". A first green is never repeated, so for a repair the surprising
>   outcome gets the least scrutiny.
> - `tools/do-work-cli/internal/repairvalidation/already_green.go:146-160` (`Validate`): reads the intake's
>   fingerprint, argv, status, parent and dependency, and never reads the diagnostic evidence lines. The
>   pass-then-fail that the action had already observed is invisible to it.
> - The neighbouring case is already handled: `actions/work-reference.md:335` says "Only a successful full run
>   supplies green evidence for the full command". The suite already distrusts a partial green; this extends
>   the same caution to a green that contradicts recorded intermittency.
> 
> ## Proposed direction
> 
> Option A (prose only) adds the rows and sentences below and lets the action judge intermittency from the
> evidence lines. Option B adds the typed intake label and the validator check. B matches the suite's own
> contract better: the validator is "the sole decision authority" for the no-op (`actions/review-work.md:54`),
> so the condition belongs where it decides.
> 
> **C1. `actions/work-reference.md:354`, replace the row:**
> 
> > | Repair, exit 0, intake `Intermittent: no` | Complete through the reviewed no-change path; the defect was
> > repaired elsewhere and parents may resume. |
> > | Repair, exit 0, intake `Intermittent: yes` | A green run does not show the defect is gone. Implement
> > against a deterministic RED of the diagnosed cause: a test that fails without the fix and does not depend
> > on timing, load or the network. The final gate then decides as usual. Take the no-change path only when
> > exploration names the commit that removed the cause. |
> 
> **C2. `actions/work-reference.md:386`, append to the first sentence:**
> 
> > It does not exist for a repair whose intake says `Intermittent: yes` unless exploration names the commit
> > that removed the cause (branch table above).
> 
> **C3. Intake shape** (the `defer-gate` manifest and the intake block the action authors): add
> 
> > - **Intermittent:** yes | no — `yes` when the classification saw the same argv pass and fail at one
> >   revision, or the deciding failure is a timeout.
> 
> **C4. `already_green.go`, `Validate`:** read the label next to the fingerprint (lines 152-158). On `yes`,
> return `tdd_allowed: false` and `review_allowed: false` with a new reason code `REPAIR-INTERMITTENT`, unless
> the no-op block carries a new `Cause removed by:` line naming a commit that resolves. Add a table test:
> intake `yes` plus a well-formed no-op block refuses; `no` plus the same block passes as today.
> 
> ## Acceptance check
> 
> - `grep -n 'Intermittent: yes' skills/do-work/actions/work-reference.md` finds the new branch-table row and
>   the sentence at the no-op branch.
> - `do-work-cli validate-already-green-repair` on a fixture REQ whose intake says `Intermittent: yes` and
>   that carries a valid no-op block returns `review_allowed: false` with `REPAIR-INTERMITTENT`.
> - Unchanged: a fixture with `Intermittent: no` (or the label absent, read as `no`) and the same no-op
>   block still validates; a matching red still authorizes implementation; a different red still fails.
> 
> ## Out of scope
> 
> - Green records that bind only to the exact HEAD, so a concurrent session's commit voids a green run: already
>   reported as `2026-12-07_do-work-upstream-suggestion-gate-binds-to-pinned-candidate` (suite inbox).
> - Separate suggestions, if wanted: the 30-second default `--timeout-seconds` of `run-blocked-check`; the
>   hand-built `--release-manifest` needs the `{"operation":"release","release":{…}}` wrapper, which no doc
>   shows; `cancel` writes "Decided by: user" when the orchestrator decides under a standing user rule.
> - No retry count or "green N times" rule: repeated runs only lower the odds, while a deterministic RED of
>   the cause removes them.
> - The consumer has already fixed its own flaky test (the network call is now gated on config state).
> ```
