---
id: REQ-875
title: 'Standalone narration at normal speed with a caller-chosen speed option'
status: pending
created_at: 2026-12-23T13:17:00Z
user_request: UR-250
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go, skills/do-work-toolbox/actions/narrate.md, skills/do-work-toolbox/actions/help.md, skills/do-work-toolbox/docs/ai-report-guide.md, skills/do-work-toolbox/docs/narration-voices.md, docs/product-requirements/ai-reports.md]
---
# Standalone Narration at Normal Speed With a Caller-Chosen Speed Option

## What

Change how `do-work-toolbox narrate` handles speed. The voice is always made at 1×, and a faster recording is made by speeding up that finished audio. A standalone recording is 1× unless the caller names a speed. Report narration keeps its 2× output.

## Why

The user's rule, in their words:

> ```
> when generating the narration it should be at 1x, then we can speed up the audio to 2x, generating directly at 2x is eating words, you can test it yourself, generate it and listen to it (you can use astra, gemini if you can not)
> ```

A recording made by an installed copy of version 0.351.2 dropped the first word of most sentences. That version asked the voice tool to speak at 2× directly. Feedback about that recording was triaged with `do-work-toolbox validate-feedback` on 2026-12-23, and this request carries the accepted findings.

## Context

All Go paths below are under `skills/do-work/tools/do-work-cli/internal/toolboxcommands/`. Line numbers are from commit `e9bf9dc7`.

- Version 0.353.0 (commit `fee084c6`) already makes the voice at 1× and doubles the tempo with the bundled FFmpeg. It does this only when the voice tool is the shared Kokoro install (`kokoroEncoder`, `narrate.go:155-168`).
- For any other voice tool the code still asks for 2× directly (`narrate.go:131-135`). This is the method that drops words.
- The speed is a constant (`narrate.go:23`). `narrate` refuses every argument except `--list-voices` (`narrate.go:34-39`). The tempo step and the file name are fixed to 2 (`narrate.go:195`, `narrate.go:209`).
- Report narration and second opinions call the same function, `renderNarration` (`report_narration.go:115`).
- The voice tool refuses a speed outside 0.5 to 2 with its own message (`~/.local/share/kokoro/bin/narrate.mjs:22-23`). `narrate` hides that message and reports only "kokoro-say failed" (`narrate.go:140`).
- The voice tool leaves 0.24 s between sentences at every speed it makes (`narrate.mjs:56-57`). A tempo step shortens that pause.
- The 2× standalone default was the user's choice on 2026-12-22 (commits `c6c856c6` and `b74d1046`). The answer under Open Questions replaces it for standalone narration only.

## Evidence From the Triage

One script of 10 sentences and 109 words, voices Heart (`af_heart`) and Puck (`am_puck`), which are 2 of the 10 voices in the rotation. "Wrong words" is a count from local speech recognition (Whisper small.en), run from a temporary tool outside the repo. Speech recognition probably copes with fast speech better than a person does.

| Method | Speed | Wrong words of 109, Heart / Puck | Pause between sentences, Heart |
|---|---|---|---|
| Voice made at 1× | 1× | 0 / 0 | 0.24 s |
| Voice made fast (method of 0.351.2, and of today's branch for other voice tools) | 1.25× | 2 / 4 | 0.24 s |
| | 1.5× | 15 / 14 | 0.24 s |
| | 2× | 25 / 34 | 0.24 s |
| Voice made at 1×, tempo raised afterwards (method of 0.353.0 on the shared install) | 1.25× | 0 / 0 | about 0.19 s |
| | 1.5× | 0 / 0 | about 0.16 s |
| | 2× | 0 / 4 | about 0.12 s |

The three questions the feedback asked:

- Is speech cut off? Yes, but only when the voice is made fast. Sentence openings such as "The", "A", "I" and "Could" disappear.
- Do sentences run together? At 2× the pause shrinks to about 0.12 s.
- Is the voice itself unclear? No. Both voices score 0 wrong words at 1×.

This investigation is finished. Do not repeat it.

## Detailed Requirements

1. The voice tool is never asked for a speed other than 1. Every faster recording is made by speeding up 1× audio. This holds for every caller of the shared render function, so it covers standalone narration, report narration and second opinions. (The user's rule.)
2. `narrate` with no speed option makes a 1× recording. (Finding 4, answered by the user.)
3. The caller can choose a faster speed for a standalone recording. A choice of 2× gives the result that 0.353.0 gives today on the shared install. (Findings 2 and 5.)
4. An invalid speed value is refused before any speech is generated, and the message says which values are allowed. (Finding 7.)
5. New AI reports, revisions, gallery candidates and second opinions keep their 2× output. (Finding 10.)
6. Tests cover the default speed, a caller-chosen speed and invalid speed values. (Finding 7.)
7. The skill instructions and the help text explain the speed setting. (Finding 9.) Known places that state the speed today: `skills/do-work-toolbox/actions/narrate.md:55`, `skills/do-work-toolbox/actions/help.md:27-28`, the usage line at `narrate.go:38`, `skills/do-work-toolbox/docs/ai-report-guide.md:47-56`, `skills/do-work-toolbox/docs/narration-voices.md:9` and `docs/product-requirements/ai-reports.md:27`. This list is a starting point. Search for other restatements.
8. The generated audio is verified to be complete and playable. (Finding 8.)
9. The hand-back includes a short sample for a person to listen to: one script recorded at 1× and at 2×. (Findings 3 and 8.)
10. The hand-back says what was verified and what still needs a listening check. (Finding 11.)
11. The builder may check the result by generating audio and listening to it. When it cannot listen, it may use another model that accepts audio. The user named "astra, gemini". This is a permission from the user's follow-up, not a duty.

## Accepted Findings

The source of each finding is pasted text, triaged by `do-work-toolbox validate-feedback` on 2026-12-23. No finding carried a severity. Surface-cost says whether the remedy adds lasting defensive code and whether a real incident earned it.

- **Finding 2, source: pasted text.** Claim: "The current implementation sets the voice speed to 2× and does not let the caller choose a different speed." Evidence: `narrate.go:23`, `narrate.go:34-39`. Surface-cost: N/A. Remedy: requirement 3.
- **Finding 3, source: pasted text.** Claim: "Investigate the sound quality before assuming that speed is the only cause. Check whether speech is being cut off, whether sentences run together, or whether the voice itself sounds unclear. Compare recordings at 2× and 1× using the same text." Evidence: the table above. Surface-cost: N/A. Remedy: none left to build. Requirement 9 gives the listener the 1× and 2× pair.
- **Finding 4, source: pasted text.** Claim: "Make standalone narration clear and easy to understand by default." The triage verdict was Discuss, and the user then answered "Change to 1×". Evidence: 1× is the only speed with 0 wrong words on both voices and the full 0.24 s pause. Surface-cost: N/A. Remedy: requirement 2.
- **Finding 5, source: pasted text.** Claim: "Allow the caller to choose a faster speed when wanted." Evidence: `narrate.go:195` fixes the tempo to 2. At 1.5× the tempo method has 0 wrong words on both voices, and the fast method loses 14 to 15. Surface-cost: Earned. Incident: the reported recording and the table. Lasting surface: one option and one range check. Test: requirement 6. Remedy: requirements 1 and 3.
- **Finding 6, source: pasted text.** Claim: "Keep the solution small: use the existing local voice tool and avoid adding services or dependencies unless they are necessary." Evidence: the bundled FFmpeg tempo step already exists at `narrate.go:195`. Surface-cost: N/A. Remedy: the first constraint below.
- **Finding 7, source: pasted text.** Claim: "Add tests for the default speed, a caller-selected speed, and invalid speed values." Evidence: `narrate_test.go:36` and `narrate_test.go:141` pin `--speed 2`, and `narrate_test.go:166-214` pins the tempo step at 2. `narrate.go:140` hides the voice tool's error text. Surface-cost: Earned. Each test names a real failure: the default changed twice on 2026-12-22, the tempo value and file name are fixed to 2, and a bad speed would return only "kokoro-say failed". Remedy: requirements 4 and 6.
- **Finding 8, source: pasted text.** Claim: "Verify that the generated audio is complete and can be played. Include a short sample for a person to listen to, because automated checks alone cannot prove that the words are clear." Evidence: the voice tool decodes each file it writes (`narrate.mjs:75`). `narrate.go:196` checks the tempo output only for an MP3 header. Surface-cost: N/A as a hand-back step. A shipped speech-recognition check would be a new dependency and is not earned. Remedy: requirements 8 and 9.
- **Finding 9, source: pasted text.** Claim: "Update the skill instructions and help text to explain the speed setting." Evidence: the six places listed in requirement 7. Surface-cost: N/A. Remedy: requirement 7.
- **Finding 10, source: pasted text.** Claim: "Preserve existing behavior for report narration unless the investigation shows it has the same problem and the change is explicitly included." Evidence: `report_narration.go:115`, and the changelog entry 0.351.2 "One Speed for Every Narration". Reports share today's method, so they share the short pause at 2×. Surface-cost: N/A. Remedy: requirement 5.
- **Finding 11, source: pasted text.** Claim: "Report what you verified and what still needs a listening check." Evidence: it matches the hand-back rule in `skills/do-work/crew-members/communication-style.md`, section Response Boundaries. Surface-cost: N/A. Remedy: requirement 10.

Finding 1 ("generated an MP3 that sounded like it was swallowing words") got the verdict Already done and is not part of this request. Its recording came from version 0.351.2.

## Constraints

- Keep the solution small. Use the existing local voice tool. Add no service and no dependency unless it is necessary.
- Report narration, revisions, gallery candidates and second opinions keep 2× output.
- MP3 files stay out of Git. The listening sample is a local file that the hand-back links.
- Requirement 1 may change how a report is made on a setup that is not the shared Kokoro install. It must not change the speed of a report.

## Red-Green Proof

**RED prompt/case:** With the test voice tool in `narrate_test.go`, run `narrate` three ways: (a) with no option, (b) with a chosen speed of 1.5, (c) with the bad values 3, `fast` and an empty value. Also check (d): any recording faster than 1× on a voice tool that is not the shared Kokoro install.

**Why RED now:** (a) The recording is 2× and the detail text says `2.00x` (`narrate.go:23`). (b) and (c) end in the same usage error, because every argument except `--list-voices` is refused (`narrate.go:34-39`). (d) Today such a tool is asked for `--speed 2` directly on every run (`narrate.go:131-135`). The report tests use such a tool and expect that argument (`report_narration_test.go:114`).

**GREEN when:** (a) The recording is 1× and the detail text says `1.00x`. (b) The voice tool is asked for speed 1, the tempo step gets 1.5, and the result names 1.5×. (c) Each bad value fails before the voice tool starts, and the message says which values are allowed. (d) The voice tool is never asked for a speed other than 1. The report narration tests in `report_narration_test.go` still show 2×. The regression checks are new cases in `narrate_test.go` for the default speed, a chosen speed and invalid values. On the real install, a 1× and a 2× recording of one script both decode, and the hand-back links both. Complete means that the 2× recording lasts half as long as the 1× recording, within 0.1 s. During the triage the pair measured 35.06 s and 17.54 s.

**Validation:** Inferred during capture. The three test subjects are the feedback's own: default speed, caller-selected speed, invalid values.

## Open Questions

- [x] When someone runs `do-work-toolbox narrate` without naming a speed, which speed should the MP3 have? → Change to 1×
- [~] What should happen when a faster speed is wanted but the voice tool is not the shared Kokoro install, so no bundled encoder is known? → Builder decides
  Recommended: Find another way to speed up the 1× audio. If there is none, refuse the faster speed with a clear message.
  Also: For a standalone recording only, deliver 1× and say so in the result. A report never changes speed. It keeps 2×, or it gets no audio and the reason is shown.

## Answer Notes

On 2026-12-23 the user answered the default-speed question through the question tool. The options were "Keep 2× (Recommended)", "Change to 1×" and "Park the choice". The user picked "Change to 1×": the default becomes normal speed, and a chosen speed of 2 gives today's result. The triage had measured 0 wrong words on both voices and a 0.24 s pause at 1×, against 0 to 4 wrong words and about 0.12 s at 2×. The answer replaces the 2× standalone default from 2026-12-22. Report narration was not part of the question and stays at 2×.

For the second question, the user's rule fixes two points whatever the builder chooses. The voice is never made above 1×. The result never names a speed that the file does not have. A report is never delivered at a speed other than 2×.

## Dependencies

None. This is the only request from UR-250 (standalone narration at normal speed with a caller-chosen speed option).

## Builder Guidance

- Firm: requirements 1 to 10 and the first two constraints. They come from the user's own words or the user's answer.
- Capture inferences, open to the builder's judgment: in requirement 4, the words "before any speech is generated" and "the message says which values are allowed". The rule that MP3 files stay out of Git is an existing project rule (`skills/do-work-toolbox/docs/ai-report-guide.md`, section Listen to a report), not the user's words.
- The report tests use a voice tool that is not the shared install and expect `--speed 2` (`report_narration_test.go:114`). Requirement 1 changes what those tests must set up. Their 2× result must stay.
- Builder's choice: the name and form of the speed option, how values are checked, and how the tempo step takes its value. The feedback asks for "a faster speed". Speeds from 1 to 2 were measured. Nothing in the input asks for a speed below 1 or above 2.
- The file name and the result detail carry the speed today (`narrate.go:94`, `narrate.go:209`). Keep them true for every speed.
- The prescribed command in `skills/do-work-toolbox/actions/narrate.md` is the non-test caller of the new option. Say there when the agent passes it.
- A person's listening check is the user's step. It is not part of completing this request. Link the sample and say what a person still has to hear.
- Capture inference: if audio goes to another model for listening, send only audio of a neutral sample script, not project text. `narrate.md:57` forbids sending the user's text to an external service.
- This change ships files, so it earns a release. The changelog entry should say that the standalone default changed from 2× to 1×.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` (10,000 tokens) matches family `alternate-writer-contract-drift`: the speed is restated in six shipped places. Family coverage is partial, so no targeted entry is legal.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens) matches family `guard-on-one-entry-path`: the 1× rule holds on the shared-install path and not on the other path. Family coverage is partial.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers the prescribed command block that gains the speed option. Family coverage is partial.

## Full Context

See `do-work/user-requests/UR-250/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Findings 2 to 11, source: pasted text, and the user's follow-up message of 2026-12-23. Complete input in UR-250.*
