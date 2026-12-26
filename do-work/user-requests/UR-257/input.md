---
id: UR-257
title: 'Standalone narration from core, clean endings and verified Git summaries'
created_at: 2026-12-26T18:24:29Z
requests: [REQ-915, REQ-916, REQ-917]
word_count: 13
---
## Summary
The user promoted all three accepted findings from validate-feedback. The original pasted feedback had no severity labels.

## Extracted Requests
| Request | What it covers |
| --- | --- |
| REQ-915 | F1 · Route narration through core and list both missing toolbox commands |
| REQ-916 | F2 · Keep playback advice out of speech and say it once in the reply |
| REQ-917 | F3 · Narrate verified commits and repository answers |

## Batch Constraints
Capture only. No prerequisite order. F2 and F3 edit different sections of the same toolbox action. Keep the existing renderer and speed behavior.

## Original Feedback
> ```
> do-work validate-feedback: Smooth out `do-work narrate` routing, source coverage, and reply/audio endings across core and toolbox:
> 
> 1. Core routing & help (`skills/do-work/SKILL.md`, `skills/do-work/actions/help.md`): forward `narrate`, `narrate --list-voices`, and `spoken summary` in `skills/do-work/SKILL.md` to `../do-work-toolbox/actions/narrate.md` before the unmatched-multi-word `capture.md` catch-all (matching `validate-feedback`), so typing `do-work narrate ...` never falls through into request capture. Add `narrate` and `agent-instructions` to the `do-work-toolbox` sibling list in `skills/do-work/actions/help.md` per its sibling-sync rule.
> 2. Stop playback advice from leaking into the MP3 or duplicating as a closing next step (`skills/do-work-toolbox/actions/narrate.md`): in Step 2 ("keep the facts, dates, exceptions, uncertainty, next action"), clarify that `next action` means a follow-up from the source material—never put player or playback-speed instructions inside the spoken script (where the listener only hears them as the recording ends). In Output Format, note that stating the 1× player reminder once with the recording details is sufficient; when delivering a standalone narration with no real follow-up decision, do not manufacture a "press play at 1×" next-step command at the end of the reply.
> 3. Read-only Git/repo narration sources (`skills/do-work-toolbox/actions/narrate.md` Step 1): explicitly list a Git commit or read-only repository question (such as "the last commit" or a commit hash) alongside files, request IDs, and literal text—inspect the read-only Git evidence first and narrate that verified summary without modifying Git or the working tree.
> ```

## Full Verbatim Input
> ```
> do-work capture-request: Capture all three accepted findings F1–F3 from the preceding validate-feedback report.
> ```
