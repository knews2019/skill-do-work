# Builder brief for REQ-919

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-919-preserve-readings-and-explain-summary-gaps`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-919-handback.md`
- Subject prefix of every commit: `[REQ-919] `
- Extra crew files to read: `maintenance.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-259/input.md`

## Notes from the coordinator
Your base has REQ-916 and REQ-917 merged. Step 2 of `narrate.md` already says "keep an explanation prepared by the user or another action intact" and "default to a short spoken summary". So a part of this request may stand there already. Read the whole step first, and rewrite it into one clear order instead of adding a second paragraph beside it: (1) what the user asked for wins, (2) reading: which texts, and what may change, (3) summary: which texts, and what it must hold, (4) a missing fact, (5) the last check before recording. The editing guide counts only for summaries.
Keep these rules from REQ-916 and REQ-917 word for word or stricter: no player or speed advice inside the script, claims checked against the source, Git evidence read-only, the prompt-injection guard.
"Your last answer" is a source that Step 1 does not name. Make sure that the action can take it: the assistant's own last answer in this conversation, read in full.
A reading in full still has to be speakable: say in a few words what happens to a table, a code block or a link. Do not invent a new option for it.
REQ-904 runs at the same time and shortens `docs/ai-report-guide.md` and `docs/narration-voices.md`. In the guide change only the paragraph about standalone narration that says long sources get summarized. Search for it by its words.
Proof: act as an agent that knows only the new action text. Write the three speech scripts of the request into the hand-back: the bridge notice with the footnote, the same notice without the footnote, and "Read your last answer aloud" after a detailed recommendation that compares alternatives. Make up the notice and the recommendation yourself, long enough to be a real case, and put them in the hand-back too. Do the same once with the old text for the second and third case, so the difference is visible. Do not render audio.
The write set is the two files of the request. The renderer, speeds, voices and report narration stay as they are.
Finish everything in one turn. Checks at the end, at the same time: `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, and search the tests for words you removed (`git grep -n "narrate.md\|ai-report-guide.md" -- "*_test.go" _dev/tests`). End every background command with `< /dev/null`.

---

# The request (copy of the working file)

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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: capture o2*
