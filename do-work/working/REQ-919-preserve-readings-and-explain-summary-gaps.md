---
id: REQ-919
title: 'Addendum: Preserve finished explanations and flag gaps in spoken summaries'
status: claimed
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
