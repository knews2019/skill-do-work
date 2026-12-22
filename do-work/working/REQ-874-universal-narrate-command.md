---
id: REQ-874
title: 'Add a universal narrate command to do-work-toolbox'
status: claimed
created_at: 2026-12-22T16:03:27Z
user_request: UR-249
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
claimed_at: 2026-12-22T16:13:51Z
---
# Add a Universal Narrate Command to Do-Work Toolbox

## What

Add `do-work-toolbox narrate` to turn supplied text, a Markdown file, a do-work request or an existing report into a standalone MP3. Return a link to the playable file and leave the source unchanged. For long documents, default to a short spoken summary like an AI report.

## Context

The user wants to listen to material without having to create an AI report. Reuse the local Kokoro speech generation introduced in REQ-870 (voice narration for AI reports). REQ-873 (keep narration matched to the current page) covers the report player. Keep automatic report narration working and make standalone narration available to other actions. Adding automatic voice to other commands is separate work.

## Open Questions

- [x] What should `do-work-toolbox narrate` put in the MP3 for a long document? → Create a short spoken summary by default, like an AI report. Some details will be left out.

## Answer Notes

On 2026-12-22 the user chose a short overview for long documents and accepted that it may omit details. This replaces the initial assumption of a full reading.

## Red-Green Proof

**RED prompt/case:** Ask `do-work-toolbox narrate notes.md` to read a long Markdown update in a project with no report. The update says the bridge opens Monday, the east gate stays closed, and gives several pages of construction history.

**Why RED now:** The toolbox has no standalone narration command. The existing `ai-report-narrate` helper requires an HTML report folder.

**GREEN when:** The command returns a working MP3 link without creating a report or editing the input. For the long update, the audio briefly explains when the bridge opens and which gate stays closed. It can leave out the construction history. Check the same standalone behavior with supplied text, a request and an existing report. If Kokoro is unavailable or fails, explain why no recording was made.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers routing the new toolbox action. Family coverage is partial.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens) covers recording publication and command results. Family coverage is partial.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers passing speech to the local renderer. Family coverage is partial.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: add a universal narrate command to do-work-toolbox*
