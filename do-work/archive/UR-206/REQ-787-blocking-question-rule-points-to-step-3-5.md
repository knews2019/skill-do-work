---
id: REQ-787
title: '[impact-rule-change] Blocking-question rule points to Step 3.5 so a claim never waits on a person'
status: completed
created_at: 2026-12-04T09:30:05Z
user_request: UR-206
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-mechanical
claimed_at: 2026-12-04T09:36:41Z
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-04T09:39:11Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
dispatch_at: 2026-12-04T09:42:31Z
builder_handback_at: 2026-12-04T10:05:12Z
integration_at: 2026-12-04T10:05:30Z
review_at: 2026-12-04T10:12:46Z
kb_status: pending
commit: 43db2682bdece0c03aeb0b7865d3f51152ce7d28
completed_at: 2026-12-04T10:13:00Z
release_at: 2026-12-04T10:13:00Z
---
# Blocking-Question Rule Points to Step 3.5 So a Claim Never Waits on a Person
## What
Make the suite say one thing about a question only the user can answer: when the question has a defensible default, the REQ finishes on that default and Step 8 opens the Confirm follow-up, so a claim never waits on a person. Replace the coordinator-shape sentence in `skills/do-work/actions/fan-out-reference.md:136` with a pointer to Step 3.5 instead of a second copy, and state that the Intent failure row applies only when no defensible choice exists.

## Why
In a consumer project, the coordinator kept REQ-2930 and REQ-2942 claimed for about 10 hours waiting on the maintainer. It read "A blocking question becomes a `pending-answers` follow-up, never a wait" as "fail the REQ and recapture", saw that failing would cut the link to 9 built commits, and held the claim instead. A held claim shows as in progress, so no board column, clarify run or notification surfaced the question.

## Context
- Finding F2 of a validate-feedback triage (source: pasted text, consumer run report). Surface-cost: N/A (wording only, no new state or mechanism).
- The rule already exists: `skills/do-work/actions/work-selection-reference.md:112-134` (Step 3.5, "Best Judgment, Not a Gate", including "Why not block?" at line 134), with the Confirm follow-up template at `skills/do-work/actions/work-reference.md:577`.
- The Intent row is at `skills/do-work/actions/work-reference.md:705`. Its "builder couldn't determine what to build" is the only case for failing and recapturing.
- Step 3.5 is worded around Open Questions from capture. The builder checks that the pointer target also covers a question that arises during the build or the integration. If it does not, widen the condition in Step 3.5 itself (one home), never restate the rule at line 136.
- The line-136 sentence came from REQ-689 (adding `do-work run --coordinate`), commit `71c1ee5b`.
- No queued REQ shares this root cause (the queue was empty at capture).

## Red-Green Proof
**RED prompt/case:** A coordinator holds a REQ whose builder branch has landed commits and meets a question only the maintainer can answer. It reads `fan-out-reference.md:136` and the Intent row at `work-reference.md:705`.
**Why RED now:** Line 136 says the question "becomes a `pending-answers` follow-up, never a wait" but not what happens to the original REQ. The Intent row says "fail and recapture" without a no-defensible-choice condition, so failing (and losing the branch link) or holding the claim both look allowed.
**GREEN when:** `grep -n 'never a wait' skills/do-work/actions/fan-out-reference.md` no longer finds a restated rule; line 136's place holds a pointer to `work-selection-reference.md` Step 3.5. Following that pointer reaches "finish on the default; Step 8 opens the Confirm follow-up; never hold a claim", and that text covers questions raised during build and integration. The Intent row names "no defensible choice exists" as its condition.
**Validation:** User confirmed (remedy given in the capture request).

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md`: cost 9024 tokens, over the 2000-token budget and `slugged: partial`, so no targeted form. Matched because the change edits a status contract in action prose.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Apply D-02, D-03, D-04 exactly; touch no other line. Locate each passage by text, not line number. Confirm both cited headings exist with full text: `## Builder-Decided Follow-up Template (Step 8)` and `## Failure Classification (Step 8)` in `work-reference.md`. Confirm "Confirm follow-up" matches the template (its title is `'[<impact token>] Confirm: …'`). (from the builder hand-back)
- [x] **[APPLY]:** One Python replace per file, each asserting its old text occurs exactly once. One commit, files added by exact path. (from the builder hand-back)
- [x] **[UNIFY]:** `git diff --stat main...HEAD` lists exactly the three action files (4 insertions, 2 deletions). `work-finalization-reference.md` is not in the diff. `git status --short` is clean after the commit. Read the full diff: no debug artifacts, no other lines moved. Maintenance check: the change deletes the restated rule in `fan-out-reference.md` and narrows the Intent row; the one addition is the Step 3.5 paragraph, earned by the probe (fails without, passes with). (from the builder hand-back)
*Source: see `do-work/user-requests/UR-206/input.md` (F2, source: pasted text, consumer run report)*

## Triage

**Route: A** - Simple

**Reasoning:** The REQ names the three action files, the exact sentences and the remedy. It is a wording change with no code, so exploration and planning add nothing.

**Planning:** Not required

## Decisions

Pre-dispatch decisions (coordinator run `work-2026-12-04-091316`, unattended). The builder continues from D-07.

- **D-01 — DECIDE & STATE.** Route A, `tdd: false`. The proof is the GREEN grep probe `do-work/runs/work-2026-12-04-091316/REQ-787-probe.sh`, which fails 11 of its 15 checks at base `ca059dfd` and passes all 15 on a scratch copy with the D-02 to D-04 text applied.
- **D-02 — DECIDE & STATE.** Step 3.5 does not yet cover the case that caused the incident. It is worded around capture's `## Open Questions`. Build-time questions reach Step 8 through Step 6's ESCALATE D-XX entries, but a question met by an integrator or coordinator after the build is covered nowhere, and no text says "never hold a claim". So the builder widens Step 3.5 itself (one home): one short paragraph right after the heading. It covers any question only the user can answer, from capture, the build or the integration. It says that when a defensible default exists, the REQ finishes on that default, recorded as an ESCALATE D-XX with Value and Risk, Step 8 opens the Confirm follow-up (`actions/work-reference.md` → **Builder-Decided Follow-up Template (Step 8)**), and no claim is ever held to wait for a person. Only when no defensible choice exists does the REQ fail as Intent (`actions/work-reference.md` → **Failure Classification (Step 8)**). The heading text stays unchanged because it is the anchor other text cites.
  Exact paragraph (the probe pins its phrases; wording may only change where the probe's fixed strings survive):

  > **Any question only the user can answer follows this step**, whether it comes from capture's Open Questions or arises during the build or the integration. When the question has a defensible default, the REQ finishes on that default: record it as an ESCALATE D-XX with Value and Risk, and Step 8 opens the Confirm follow-up (`actions/work-reference.md` → **Builder-Decided Follow-up Template (Step 8)**). A REQ never holds a claim while it waits for a person. Only when no defensible choice exists does the REQ fail as Intent (`actions/work-reference.md` → **Failure Classification (Step 8)**).
- **D-03 — DECIDE & STATE.** In `skills/do-work/actions/fan-out-reference.md`, the coordinator-shape paragraph (the one that starts "Under `--coordinate` this shape is mandatory.") replaces "A blocking question becomes a `pending-answers` follow-up, never a wait." with one pointer sentence: "A question only the user can answer never holds a claim: `actions/work-selection-reference.md` Step 3.5." The words "never a wait" leave the file.
- **D-04 — DECIDE & STATE.** In `skills/do-work/actions/work-reference.md`, the Failure Classification row that starts `| **Intent** |` changes only its Symptoms cell to: "Requirements are ambiguous or contradictory and no defensible choice exists, so the builder couldn't determine what to build. A question with a defensible default is not an Intent failure (`actions/work-selection-reference.md` Step 3.5)." The Recovery cell stays byte for byte. Find the row by its text: REQ-784 edits the same file, so its line number (705 at base `ca059dfd`) can move.
- **D-05 — DECIDE & STATE.** The three-attempt stop in `work-reference.md` ("use `pending-answers` only when progress genuinely requires a user decision") stays unchanged. It already means the no-defensible-choice case, which the new Intent condition makes explicit. Editing it would restate the rule a third time.
- **D-06 — DECIDE & STATE.** `_dev/primes/lessons-action-files.md` stays dropped from `required_lessons`: 9024 tokens against a 2000-token budget, and a `slugged: partial` satellite cannot use the targeted form. The brief points the builder at the two bullets that apply by family name (`restated-mechanism-unchecked` for REQ-689, the source of the line-136 sentence, and `condition-preserving-prose-extraction` for REQ-653). This is guidance, not a listed lesson.

Builder decisions (from the builder hand-back):

- **D-07 — ESCALATE.** Step 3.5's last line still says "If all `- [ ]` items are already `[x]` or `[~]`, or no Open Questions section exists, skip this step entirely." Read literally, a reader with no Open Questions section could skip the new first paragraph too, which now covers build- and integration-time questions. I left it unchanged because the brief forbids rewording any existing Step 3.5 line (`instruction-reading-volume.py` replay). Value: keeps the line-preservation replay intact and the change minimal. Risk: a literal reader may skip the widened rule when the REQ had no capture questions; low, because the new paragraph sits first and the fan-out pointer and Intent row both lead to it; reversible by narrowing the skip line to "skip the Open Questions procedure below". See Discovered Tasks.
- **D-08 — DECIDE & STATE.** The REQ-784 merge was already on the base (`42198437`); my edit sits in **Failure Classification (Step 8)**, far from REQ-784's Step 9 sentence, so no merge was needed and nothing conflicted.

Integrator decisions:

- **D-09 — DECIDE & STATE (resolves D-07, coordinator-accepted).** Before the first merge, commit `cb921965` on the builder branch narrowed Step 3.5's last line to "..., skip the Open Questions scan; the first paragraph of this step still applies to a question that arises later." The same commit adds the old line to the `allowed` set of `_dev/tests/instruction-reading-volume.py`, because that replay pins every original `work.md` line and would otherwise fail. Value: the skip line no longer lets a reader skip the any-question rule. Risk: none beyond one more replay allowance; the probe still passes 15 of 15.
- **D-10 — DECIDE & STATE.** The merge conflicted in `_dev/tests/instruction-reading-volume.py`: main had REQ-785's allowance for REQ-784's step 5 at the same spot. I kept both allowances; the replay passes at the merge.
- **D-11 — DECIDE & STATE.** The three review findings stay report only, with no re-merge. F1 (`crew-members/debugging.md:54` and its toolbox copy gloss `intent` as "ambiguous requirements"): that line classifies a failure after three fix attempts, not a user-only question, and it cites the Failure Classification table, which now carries the full condition. F2 (`restart-with-parallel-handoff.md:117` cites `actions/work.md` Step 3.5): the citation resolves through `work.md`'s pointer to the selection reference and the text agrees. F3 (`docs/work-guide.md:94,125`, `docs/standing-preferences.md:19`): user guides that agree with Step 3.5 at their own altitude.

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/work-selection-reference.md` (modified) — Step 3.5 gains a first paragraph: any question only the user can answer, from capture, the build or the integration, finishes on its defensible default as an ESCALATE D-XX, Step 8 opens the Confirm follow-up, a REQ never holds a claim while it waits for a person, and only a question with no defensible choice fails as Intent. The step's last line now skips only the Open Questions scan (D-09).
- `skills/do-work/actions/fan-out-reference.md` (modified) — the coordinator-shape sentence "A blocking question becomes a pending-answers follow-up, never a wait." is replaced by a pointer to work-selection-reference Step 3.5.
- `skills/do-work/actions/work-reference.md` (modified) — the Intent row's Symptoms cell names "no defensible choice exists" as its condition and points a question with a defensible default to Step 3.5; the Recovery cell is unchanged.
- `_dev/tests/instruction-reading-volume.py` (modified) — the preservation replay allows the reworded Step 3.5 skip line (D-09).

**What was done:** The blocking-question rule now has one home, Step 3.5, which covers questions met during the build and the integration. The coordinator shape points to it instead of restating it, and the Intent failure applies only when no defensible choice exists.

## Discovered Tasks

From the builder hand-back:
- Narrow the skip sentence at the end of Step 3.5 (D-07). → done before the merge as D-09.
- No fourth copy of the blocking-question rule found in `skills/`. → report only.

## Qualification

**Gate records:** `advance --diff-range 8d41bf91..43db2682` returned success with no findings after the Implementation Summary named only real paths (two backticked words read as paths were unquoted first: the known trap).

**Requirement trace against the diff (`git diff 8d41bf91..43db2682 --stat`: 4 files, +7/-3):**
- GREEN "`never a wait` no longer found in `fan-out-reference.md`" — met: the sentence is gone; the coordinator-shape paragraph now ends its claim rule with "A question only the user can answer never holds a claim: `actions/work-selection-reference.md` Step 3.5."
- GREEN "following the pointer reaches finish on the default; Step 8 opens the Confirm follow-up; never hold a claim, covering build and integration questions" — met: Step 3.5's new first paragraph says each, and cites **Builder-Decided Follow-up Template (Step 8)** and **Failure Classification (Step 8)**, both real headings in `work-reference.md`. The skip line (D-09) no longer lets a reader skip that paragraph.
- GREEN "the Intent row names no defensible choice exists" — met: the Symptoms cell carries it; Recovery is byte for byte unchanged.
- Probe `REQ-787-probe.sh`: PASS, 15 checks, at the merge.

**Scope:** Route A, no declared Scope list. The touched set is the three action files the REQ names plus `_dev/tests/instruction-reading-volume.py`, whose one added allowance is required by D-09 (the replay pins every original `work.md` line). No debug artifacts, no CHANGELOG or VERSION hunks.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `43db2682` in the detached drain-head checkout (stage reuse off, 1-minute load 3.45 at start); then `advance REQ-787 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-04-091316/REQ-787-probe.sh`
**Result:** ✓ Gate exit 0 in 155 s, first run, no retry. The probe printed PASS (15 checks); `advance` recorded the green gate. `python3 _dev/tests/instruction-reading-volume.py` passes at the merge (it is part of the gate).

**Red-green validation:** *(tdd: false, Route A grep probe)* `REQ-787-probe.sh` failed 11 of 15 checks at the builder's base `42198437` (hand-back output) → PASS 15 of 15 at `afbfc0cb`, at `cb921965` (D-09) and at the merge `43db2682` (re-run by the integrator).

**New tests added:** none. The one test change is a replay allowance in `_dev/tests/instruction-reading-volume.py` (D-09).

**Heavy verification plan:**
- Range: `8d41bf91696a504a5c5788e30ba18d4b7d3806ca..43db2682bdece0c03aeb0b7865d3f51152ce7d28`
- No lanes selected: `plan-heavy-verification` returned an empty lane list (action prose and a `_dev/tests` script only).

## Review

**Overall: 98%** | 2026-12-04T10:12:46Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 (`skills/do-work/crew-members/debugging.md:54`, `skills/do-work-toolbox/crew-members/debugging.md:54`): 3-attempt escalation rule points to **Failure Classification (Step 8)**, but its inline parenthetical gloss still says `` `intent` for ambiguous requirements `` without `"when no defensible choice exists"` — `impact-rule-change` → report only
- F2 [Nit] (`skills/do-work/actions/restart-with-parallel-handoff.md:117`): agrees with Step 3.5, but uses the indirect two-hop citation `` `actions/work.md` Step 3.5 `` instead of pointing directly to `actions/work-selection-reference.md` Step 3.5 — `impact-negligible` → report only
- F3 [Nit] (`skills/do-work/docs/work-guide.md:94`, `skills/do-work/docs/work-guide.md:125`, `skills/do-work/docs/standing-preferences.md:19`): agree on the defensible-default path, but frame it only around capture Open Questions and builders without noting integration-time questions or the Intent boundary — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration exercised: `REQ-787-probe.sh` failed 11/15 at `8d41bf91` and passed 15/15 at `43db2682`; `instruction-reading-volume.py` and `shipped-package-reference-contract.sh` passed.
**Restatement sweep:** redefined user-only blocking-question home (`work-selection-reference.md` Step 3.5, no held claim) and Intent failure condition (`no defensible choice exists`); wave siblings REQ-784 (release guard per merge) and REQ-786 (retire second-run append test) had no redefined elements recorded and were already swept at REQ-785 (UR-closure link rewriting) with no stale shipped prose; REQ-787 sweep surfaced F1 (Minor), F2 (Nit), F3 (Nit).
**Suggested testing:** 2 items (Deployment and Live acceptance unassessed)
**Follow-ups created:** None (3 findings report only)

**Reviewer:** Gemini 4 Neon (thought level high), T3 delegate, read-only; full report `do-work/runs/work-2026-12-04-091316/REQ-787-review.md`.
**Integrator verdict on findings:** F1, F2 and F3 checked against the files and kept report only (D-11). No re-merge.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `8d41bf91696a504a5c5788e30ba18d4b7d3806ca`
- Target: `43db2682bdece0c03aeb0b7865d3f51152ce7d28`
- No lanes selected: `plan-heavy-verification` returned an empty lane list, so there is no drain.

## Lessons Learned

**What worked:** The grep probe pinned each phrase of the one-home rule, so the narrowing edit (D-09) could be checked in seconds before the merge.
**What didn't:** The builder could not narrow Step 3.5's skip line because the reading-volume replay pins every original `work.md` line; the integrator had to add an allowance, and that allowance then conflicted with REQ-785's at the same spot.
**Worth knowing:** A restated rule in a second file drops conditions. Replace it with a pointer to the rule's one home, and widen the home when the pointer's case is not covered there.

## Orientation

Work-selection Step 3.5 is now the single home of the user-only-question rule for builders, integrators and coordinators; the fan-out coordinator shape and the Intent failure row point to it.

## Timing

Observed 2026-12-04T09:37:15Z to 2026-12-04T10:12:47Z: 35m 32s total, 36m 34s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 22m 41s | 1 |
| review | 6m 02s | 1 |
| planning | 4m 44s | 2 |
| verification-gate | 2m 49s | 1 |
| handback-merge | 18s | 1 |

Slowest stage: builder-work / builder worktree build, 22m 41s, outcome success.
