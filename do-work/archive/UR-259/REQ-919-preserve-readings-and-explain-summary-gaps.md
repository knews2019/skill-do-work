---
id: REQ-919
title: 'Addendum: Preserve finished explanations and flag gaps in spoken summaries'
status: completed
created_at: 2026-12-26T19:33:44Z
user_request: UR-259
addendum_to: REQ-874
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
write_set: [skills/do-work-toolbox/actions/narrate.md, skills/do-work-toolbox/docs/ai-report-guide.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-mechanical
claimed_at: 2026-12-26T19:40:11Z
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-26T19:40:32Z
  basis:
    - Route A
    - 2-file write set
    - 5 acceptance criteria
dispatch_at: 2026-12-26T19:40:32Z
builder_handback_at: 2026-12-26T19:42:59Z
integration_at: 2026-12-26T19:43:00Z
review_at: 2026-12-26T19:44:32Z
remediation_at: 2026-12-26T19:44:32Z
re_review_at: 2026-12-26T19:46:24Z
commit: 4aa2d679f7d5922b7fffc6fef06380789a0b5cff
heavy_verified_at: 2026-12-26T20:59:07Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:34Z
release_at: 2026-12-26T20:59:34Z
---
# Addendum: Preserve Finished Explanations and Flag Gaps in Spoken Summaries

## What

Extend standalone narration so a listener can follow a summary without seeing the source or remembering the conversation. Read a finished explanation in full unless the user asks for a shorter version.

## Prior Implementation

REQ-874 (Universal standalone narration, b62e47c62) added `skills/do-work-toolbox/actions/narrate.md` and the shared local speech renderer in `narrate.go`. The assistant prepares the words before the renderer records them. Commit a15854b21 preserved essential context but still applied the editing guide to every script. The standalone section in `skills/do-work-toolbox/docs/ai-report-guide.md` still says all long sources get summarized. No queued request covers this distinction.

## Requirements

- Follow the user's explicit choice first. For a reading, keep short speakable text and finished explanations intact, including the assistant's own last answer. Preserve the order, context, examples, reasoning and trade-offs. Make only changes needed for safe spoken delivery.
- Apply the editing guide's compression advice only to summaries. Default to a concise summary for long raw material. Explain what happened and why it matters. Define unfamiliar terms in plain words on first use. Keep essential facts, dates, exceptions, uncertainty and follow-ups from the source, even when they appear at the end.
- Use the selected source and reliable context already supplied for the task. If a missing fact could change the listener's decision, say what is unknown. Never guess or automatically search the project for background.
- Before recording, check whether a listener can follow the main idea, why it matters and what remains uncertain. Respect the requested reading when the text is already prepared.
- Align the standalone guidance in the user guide with both behaviors. Preserve existing source handling and speech safeguards. Leave the renderer, speed, voices and embedded report narration alone. No new flags or style presets.

## Red-Green Proof

**RED prompt/case:** Use ordinary narration requests without extra instructions about context. Try a long notice about a bridge opening Monday with the east gate closed and a final footnote directing walkers to the west gate. Repeat without that footnote. Then ask “Read your last answer aloud” after a detailed recommendation comparing alternatives.

**Why RED now:** The action gives conflicting advice on shortening prepared text and no guidance on missing facts. Earlier recordings used a detailed prompt that supplied the desired behavior.

**GREEN when:** Inspect the three resulting speech scripts. The first drops unrelated construction history but keeps the opening date, closure and walking route. The second acknowledges that the notice does not establish whether people can cross on foot. The third retains the examples, recommendation and reasons for rejecting the alternatives. Check the user guide describes the same defaults.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers preserving conditions when narrowing the editing rule. Partial family coverage prevents selecting an excerpt.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: capture o2*

## Implementation Summary

**Files changed:**
- `skills/do-work-toolbox/actions/narrate.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)

**What was done:** Standalone narration now has one clear order: the wish of the user first, then the rules for a reading, then the rules for a summary, then the check before recording. A finished explanation and the last answer of the assistant are read in full. A summary says which fact is missing when it matters. The user guide says the same.

## Decisions

- D-01: Treat a table or code block as spoken words and describe a link without its raw URL, so a full reading remains usable by ear.
- D-02: Retain the existing per-line length and secret omission safeguards for readings.

## Qualification

Passed. The typed check is satisfied. The two files of the request changed, 8 lines added and 3 removed. The rules of REQ-916 and REQ-917 are still there: no player or speed advice in the script, claims checked against the source, Git read only, the guard against instructions in the source.

The hand-back holds the three scripts of the request. The first keeps the date, the closed gate and the way for walkers. The second says that the notice does not tell whether people can cross on foot. The third keeps the examples, the recommendation and the reasons against the alternatives. The builder wrote the old and the new scripts by hand, so they show the intent of the text and are no independent measurement. The renderer, the speeds and the voices are unchanged.

## Remediation

**Fix round 1:** F1 of the review is repaired. A summary says in the script which fact is missing. A reading gets nothing added, and the reply names the gap. The last check before recording has the same limit.

Also repaired on the way: the action says which form it takes when the user names none, the last answer is a source and no longer always a full reading, and `README.md` names the new default.

**Merge:** `bd1bd49b4..4aa2d679f`, branch commit `018faef15`.

**Checks:** `shipped-package-reference-contract.sh` and `audit-lockins.sh` passed on the branch. The coordinator read the diff.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `6d40e97ae`, which contains the last merge of this request: exit 0, 486 s. An earlier run on `8fdf301cf` stopped only on the time limit of two test files (43 s and 40 s of 30 s, busy machine).
- Focused: `shipped-package-reference-contract.sh`, `audit-lockins.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** speech scripts written by hand from the instructions, by the builder and again by the reviewer: ✗ the old text did not ask to name a missing walking route and pulled a finished answer toward a summary → ✓ the notice keeps the date, the closed gate and the way for walkers, the notice without the footnote says what is not known, and the last answer keeps its examples and reasons. No audio was made.

**New tests added:** none, the change is text.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (medium). Verdict: request changes. One blocking finding, accepted.

- F1: the rule about a missing fact follows both paragraphs, the one about readings and the one about summaries. So an agent could add the sentence "the notice does not give the time" to a finished text of the user, which must stay intact. The same holds for the last check before recording.

The reviewer wrote five scripts from the new text. Four cases lead to one clear result, among them the three cases of the request. The fifth, a finished text with a missing fact, had two possible results.

Not blocking, and given to the builder with the repair:
- `README.md` still says that every long document gets a summary.
- The action does not say that a finished explanation is a reading when the user names no form.
- "Read that answer in full" in Step 1 pulls against a wish for a short version.

The rules of REQ-916 and REQ-917 are all kept.

### Fix check

Reviewer: claude-opus-5-6 (medium). Verdict: approve. The fifth case has one clear result now: the script holds only the text of the user, and the reply names the missing time. The other four cases give the same results as before.

Not blocking: the guide uses a finished HTML report as its example and does not say there that a report gets a summary. The rule about gaps in a reading stands twice in Step 2.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `83c6d83a3e867e3079c0122d288da18b978cf57e`
- Target revision: `4aa2d679f7d5922b7fffc6fef06380789a0b5cff`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921

## Heavy Verification Result

- **Target revision:** `4aa2d679f7d5922b7fffc6fef06380789a0b5cff`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:40:32Z to 2026-12-26T19:43:01Z: 2m 29s total, 2m 29s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 2m 28s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 2m 28s, outcome success.
