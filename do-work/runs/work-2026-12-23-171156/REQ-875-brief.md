# Builder brief for REQ-875 (standalone narration at normal speed with a caller-chosen speed option)

You are the builder for one request of the do-work skill suite. The orchestrator claimed the request, explored the code and declared the scope. You implement it on your own branch and hand that branch back. You do not merge.

## Where you work

- Worktree (your only place to edit code): `/Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-875-standalone-narration-normal-speed-and-speed-option`
- Branch (already checked out there): `worktree-agent-REQ-875-standalone-narration-normal-speed-and-speed-option`
- Hand-back file (the only main-tree path you may write): `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-23-171156/REQ-875-handback.md`
- Never write anywhere else under `/Users/t2/2code/skill-do-work2`. Never read or write any `do-work/` path inside the worktree: it is a stale copy. The request text you need is in this brief.

## Read before you touch code (all paths inside the worktree)

1. Crew rules: `skills/do-work/crew-members/general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `testing.md`, `go-style.md` (same folder).
2. Primes: `_dev/primes/prime-action-files.md`, `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, `_dev/primes/prime-shell-commands.md`, `_dev/primes/prime-releases.md`.
3. Required lesson, whole file: `_dev/primes/lessons-releases.md`. Also read a prime's `lessons-*.md` file when your change touches code its Read-first or Traps entries name.
4. `CLAUDE.md` at the worktree root: keep it simple, delete before you add, focused tests only, two-word names for anything with reach.

If a listed file is missing, continue and name it in the hand-back.

## How to work

- **Test first.** The request has `tdd: true`. Write the failing tests first in the existing Go test harness, run them and keep the failure output, then make them pass. The request's `## Red-Green Proof` section is the target. Every new test names the real failure it pins.
- **Stay inside the declared scope.** The `## Scope` section in the request below lists the files you may touch. One exception is already foreseen: if `narrate --list-voices` needs a new field, `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` may be touched, and you record that as a decision with the reason. Any other file outside the scope: stop and report it in the hand-back instead of writing it.
- **Do not touch:** `report_judge_test.go`, `report_audio_publish_test.go` (both must pass unchanged), `CHANGELOG.md`, `VERSION` and any version mirror (the orchestrator writes the release), `_dev/experiments/REQ-875/`, `ai-reports/`, existing recordings, the installed Kokoro tool under `~/.local`.
- **Do not run** `_dev/experiments/REQ-875/narration_speed_sweep.py` or `rebuild-listening-bench.sh`. The first run held 13 GB of memory.
- **Install nothing. Send no text or audio to any outside service.**
- **Decisions.** The request leaves three questions to you (`- [~]` under Open Questions). Record each choice, and any other significant choice the request does not dictate, as `D-01`, `D-02`, … with reasoning. A choice the user would feel (behaviour, messages, which recordings are refused) also gets a `Value:` line and a `Risk:` line. Start at D-01.
- **Out-of-scope finds** go under `## Discovered Tasks` in the hand-back. Do not fix them.
- **Three-attempt stop.** After three failed fix attempts on one problem, stop and report the blocker.
- **Homebrew `ffmpeg` is broken on this Mac.** Use `~/.local/share/kokoro/bin/ffmpeg` for any decode check.

## Commits

- Commit on your branch only. Every commit subject starts with `[REQ-875] `.
- Stage by exact path. Never `git add -A`, never `git commit -a`. Never commit an MP3 or WAV. Never push.
- End each commit message with this line: `Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>`
- Commit the failing tests and the fix as you see fit, but the branch must end green and fully committed.

## Checks to run before you hand back (from the worktree root)

1. `gofmt -l skills/do-work/tools/do-work-cli` prints nothing for your files, and `go vet -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands` passes.
2. Focused tests: `go test -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands -count=1 -run 'Test(Narrat|ReportNarration|ReportAudio)'` (9.5 s before your change).
3. Whole package: `go test -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands -count=1` (about 57 s before your change), and `go test -C skills/do-work/tools/do-work-cli ./internal/resultmodel -count=1` if you touched that package.
4. Real install: with the CLI built from your worktree (`bash skills/do-work/tools/do-work-cli.sh --repo-root "$PWD" --format json narrate …`, speech on stdin), record one short neutral script twice with one voice (set `DO_WORK_NARRATION_VOICES=af_heart`): once at the default speed and once at 2×. Use a neutral sample text, for example the first six sentences of `_dev/experiments/REQ-875/sweep-script.txt`. Check that both files decode (`~/.local/share/kokoro/bin/ffmpeg -v error -i <file> -f null -` exits 0) and that the 2× file lasts about half as long as the 1× file, within 5%. Also show one refused value (for example 3) and its message. Recordings land in `~/Music/Kokoro/`. Leave them there and give their absolute paths.
5. `git status --short` in the worktree is clean and `git diff --stat cfa99567..HEAD` lists only scope files.

You do not need to run the full repository gate (`_dev/tests/maintainer-verify.sh`). The orchestrator runs it on the merged tree.

## Hand-back file

Write the full hand-back to the absolute path above and return only a one-line status to the orchestrator. Use these headings:

- `# REQ-875 hand-back` then the branch name and each commit hash with its subject.
- `## File Manifest`: every file created, modified or deleted, with the verb, and the tests touched.
- `## P-A-U`: `PLAN:` your brief technical approach (written before coding), `APPLY:` one line confirming the scope held, `UNIFY:` the output of `git diff --stat cfa99567..HEAD`, the linters you ran, and each file you checked.
- `## Red-Green Evidence`: for each new or changed test, the test name, the failure before the change (one line of real output) and the pass after.
- `## Decisions`: the D-XX entries.
- `## Discovered Tasks`: out-of-scope finds, or "None".
- `## Real Install Check`: the commands, both absolute MP3 paths, both lengths, the ratio, and the refused value with its message.
- `## Verified And Not Verified`: what you proved, and what still needs a person to listen.
- `## Lesson Evidence`: each required lesson and prime you read, and any that was missing.
- `## Integration Seams`: exact lines the orchestrator must add to shared files, or "None".

---

# The request (copy of the working file at claim time; the orchestrator's sections included)

---
id: REQ-875
title: 'Standalone narration at normal speed with a caller-chosen speed option'
status: claimed
created_at: 2026-12-23T13:17:00Z
user_request: UR-250
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narration_voices.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go, skills/do-work-toolbox/actions/narrate.md, skills/do-work-toolbox/actions/help.md, skills/do-work-toolbox/docs/ai-report-guide.md, skills/do-work-toolbox/docs/narration-voices.md, docs/product-requirements/ai-reports.md]
claimed_at: 2026-12-23T17:05:14Z
route: B
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-23T17:06:47Z
  basis:
    - Route B
    - 10-file write set
    - 2 subsystems involved
    - 12 acceptance criteria
required_lessons: [_dev/primes/lessons-releases.md]
---
# Standalone Narration at Normal Speed With a Caller-Chosen Speed Option

## What

Change how `do-work-toolbox narrate` handles speed. A standalone recording is 1× unless the caller names a speed. A faster recording is made at voice speed 1.25 and then sped up to the chosen speed. Report narration keeps its 2× output and is made the same way.

## Why

The user's rule, in their words:

> ```
> when generating the narration it should be at 1x, then we can speed up the audio to 2x, generating directly at 2x is eating words, you can test it yourself, generate it and listen to it (you can use astra, gemini if you can not)
> ```

Later on 2026-12-23 the user replaced the 1×-only part of this rule after a listening test. The Addendum holds the new rule.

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

## Evidence From the Speed Mix Test

Run on 2026-12-23 after the user's follow-up. One script of 20 sentences and 196 words, nine voices judged completely, two local speech recognition models (Whisper small and Whisper tiny). Each figure pools 3,528 judged words and 360 judged sentence openings. The tenth voice, Fable, was stopped early and is not pooled. The decision report is `ai-reports/2026-12-23_1539_proposal-REQ-875-narration-speed-mix/index.html`. The rows are in `_dev/experiments/REQ-875/results.tsv`.

| Voice speed asked | Real voice speed | Tempo for 2× | Wrong words at 2× in total | Openings lost at 2×, of 360 | Voices that lost an opening before any tempo |
|---|---|---|---|---|---|
| 1 | 1.00× | 2.00 | 2.0% | 6 | 0 of 9 |
| 1.15 | 1.08× to 1.10× | 1.84 | 2.4% | 11 | 3 of 9 |
| 1.25 | 1.15× to 1.19× | 1.70 | 5.6% | 65 | 8 of 9 |
| 2 (today's path for other voice tools) | 1.71× to 1.85× | none | 22.8% | 341 | 9 of 9 |

Openings lost at voice speed 1.25 before any tempo, of 40 per voice: Alloy 0, Michael 1, Isabella 1, Fable 1, Heart 2, Echo 2, Onyx 2, Sarah 10, Puck 13, Kore 14. A Gemini model heard twelve unlabeled clips and found 13 of 20 openings clipped for Kore at voice speed 1.25, and none at voice speed 1 (`_dev/experiments/REQ-875/gemini-listening.json`).

With Kore, Puck and Sarah left out, six of the seven remaining voices were judged at 2× in total. Voice speed 1.25 gave them 3.2% wrong words (76 of 2,352) and 21 lost openings of 240. Voice speed 1 gave 1.5% (35 of 2,352) and 3 of 240. The three voices left out had 10.2% wrong words at voice speed 1.25. Fable's recording at voice speed 1.25 and 2× in total was never judged, so Fable stays in on its figure before the tempo step alone.

The measurements favoured voice speed 1. The user listened and chose voice speed 1.25. This test is finished too. Do not run it again as part of this request: its first run held 13 GB of memory.

## Detailed Requirements

1. A recording faster than 1× is made in two steps. The voice tool speaks at voice speed 1.25, and the tempo step then raises the finished audio to the chosen speed. The voice tool is never asked for more than 1.25. A 1× recording is made at voice speed 1 with no tempo step. This holds for every caller of the shared render function, so it covers standalone narration, report narration and second opinions. (The user's answers of 2026-12-23, see Addendum.)
2. `narrate` with no speed option makes a 1× recording. (Finding 4, answered by the user.)
3. The caller can choose a faster speed for a standalone recording. (Findings 2 and 5.)
4. An invalid speed value is refused before any speech is generated, and the message says which values are allowed. (Finding 7.)
5. New AI reports, revisions, gallery candidates and second opinions keep their 2× output. They are made by the method of requirement 1. (Finding 10, and the user's answer "Reports too".)
6. Tests cover the default speed, a caller-chosen speed and invalid speed values. (Finding 7.)
7. The skill instructions and the help text explain the speed setting. (Finding 9.) Known places that state the speed today: `skills/do-work-toolbox/actions/narrate.md:55`, `skills/do-work-toolbox/actions/help.md:27-28`, the usage line at `narrate.go:38`, `skills/do-work-toolbox/docs/ai-report-guide.md:47-56`, `skills/do-work-toolbox/docs/narration-voices.md:9` and `docs/product-requirements/ai-reports.md:27`. This list is a starting point. Search for other restatements.
8. The generated audio is verified to be complete and playable. (Finding 8.)
9. The hand-back includes a short sample for a person to listen to: one script recorded at 1× and at 2×. (Findings 3 and 8.)
10. The hand-back says what was verified and what still needs a listening check. (Finding 11.)
11. The builder may check the result by generating audio and listening to it. When it cannot listen, it may use another model that accepts audio. The user named "astra, gemini". This is a permission from the user's follow-up, not a duty.
12. A recording faster than 1× never uses the voices Kore (`af_kore`), Puck (`am_puck`) or Sarah (`af_sarah`). A 1× recording still picks from all ten voices. (The user's answer "Leave them out".)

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
- Requirement 1 changes how every report is made, and requirement 12 changes which voices a report can get. Neither may change the speed of a report.

## Red-Green Proof

**RED prompt/case:** With the test voice tool in `narrate_test.go`, run `narrate` three ways: (a) with no option, (b) with a chosen speed of 1.5, (c) with the bad values 3, `fast` and an empty value. Also check (d): any recording faster than 1× on a voice tool that is not the shared Kokoro install. And (e): which voices a recording faster than 1× can get.

**Why RED now:** (a) The recording is 2× and the detail text says `2.00x` (`narrate.go:23`). (b) and (c) end in the same usage error, because every argument except `--list-voices` is refused (`narrate.go:34-39`). (d) Today such a tool is asked for `--speed 2` directly on every run (`narrate.go:131-135`). The report tests use such a tool and expect that argument (`report_narration_test.go:114`). (e) Every recording picks from all ten voices (`narration_voices.go:29-34`).

**GREEN when:** (a) The recording is 1× and the detail text says `1.00x`. (b) The voice tool is asked for speed 1.25, the tempo step raises the audio to 1.5× in total, and the result names 1.5×. (c) Each bad value fails before the voice tool starts, and the message says which values are allowed. (d) The voice tool is never asked for a speed above 1.25. (e) A recording faster than 1× never gets Kore, Puck or Sarah, and a 1× recording can get any of the ten voices. The report narration tests in `report_narration_test.go` still show 2×. The regression checks are new cases in `narrate_test.go` for the default speed, a chosen speed and invalid values. On the real install, a 1× and a 2× recording of one script, made with one voice, both decode, and the hand-back links both. Complete means that the 2× recording lasts about half as long as the 1× recording, within 5%.

**Validation:** Inferred during capture. The three test subjects are the feedback's own: default speed, caller-selected speed, invalid values.

## Open Questions

- [x] When someone runs `do-work-toolbox narrate` without naming a speed, which speed should the MP3 have? → Change to 1×
- [x] For a faster recording, how fast should the voice tool itself speak before the finished audio is sped up? → Voice speed 1.25, then the tempo step
- [x] What should a faster recording do with the three voices that lose first words at voice speed 1.25 (Kore, Puck, Sarah)? → Leave them out of faster recordings
- [x] Should report narration also be made with the chosen mix? → Reports too
- [~] What should happen when a faster speed is wanted but the voice tool is not the shared Kokoro install, so no bundled encoder is known? → Builder decides
  Recommended: Find another way to speed up the audio. If there is none, refuse the faster speed with a clear message.
  Also: For a standalone recording only, deliver 1× and say so in the result. A report never changes speed. It keeps 2×, or it gets no audio and the reason is shown.
- [~] What should happen when a faster recording is wanted and `DO_WORK_NARRATION_VOICES` names only voices among Kore, Puck and Sarah? → Builder decides
  Recommended: Stop with a message that names the voices a faster recording can use.
  Also: Pick from the seven other voices and say so in the result.
- [~] Must a faster file reach the speed in its name exactly? → Builder decides
  Recommended: Use one fixed tempo factor for all voices. The file is then up to about 3% off the speed in its name.
  Also: Measure each recording. That needs a second synthesis at voice speed 1, so each faster recording takes about twice as long to make.

<!-- D-XX counter: none used. Next decision: D-01. -->

## Answer Notes

On 2026-12-23 the user answered the default-speed question through the question tool. The options were "Keep 2× (Recommended)", "Change to 1×" and "Park the choice". The user picked "Change to 1×": the default becomes normal speed, and a chosen speed of 2 gives today's result. The triage had measured 0 wrong words on both voices and a 0.24 s pause at 1×, against 0 to 4 wrong words and about 0.12 s at 2×. The answer replaces the 2× standalone default from 2026-12-22. Report narration was not part of the question and stays at 2×. The later answers below changed one part of this note: a chosen speed of 2 is now made at voice speed 1.25, not by today's method.

On 2026-12-23 the user answered the voice-speed question through the question tool, after a speed test and after listening to samples. The options were "O1: voice at 1x (Recommended)", "O2: voice at 1.15x", "O3: voice at 1.25x" and "Decide later". The user picked "O3: voice at 1.25x". The measurements had favoured voice speed 1: at 2× in total it had 2.0% wrong words against 5.6%, and 6 lost openings of 360 against 65. The question said that only the user's ear can judge how the tempo step sounds, and the user's ear chose the mix with the least tempo. The answer replaces the 1×-only rule in the user's earlier message of the same day. Out of scope: voice speeds other than 1.25, and a change to the speed of reports.

On 2026-12-23 the user answered the weak-voices question through the question tool. The options were "Leave them out (Recommended)", "Use every voice" and "Slow method for these three". The user picked "Leave them out": faster recordings pick only from the seven voices that lost 0 to 2 of 40 openings at voice speed 1.25. A 1× recording still uses all ten voices. Out of scope: a second method for the three voices.

On 2026-12-23 the user answered the reports question through the question tool. The options were "Standalone only (Recommended)" and "Reports too". The user picked "Reports too": one method everywhere. The feedback had asked to leave report narration alone unless a change is explicitly included, and this answer includes it. Reports are 2×, so a report never gets Kore, Puck or Sarah. Out of scope: a change to the 2× speed of reports. The test showed that every mix loses some clarity at 2×, and that question was not asked.

The third builder question is question Q2 of the report. It was not put to the user. The user's standing rule reads a numeric target as approximate unless the user calls it strict, so a file a few percent off its named speed is accepted.

For the three questions left to the builder, three points are fixed whatever the builder chooses. The voice tool is never asked for more than 1.25, which is the user's answer. The result never names a speed far from the real speed of the file, which is a capture inference from the rule that the file name and the detail stay true. A report is never delivered at a speed other than 2×, which is the feedback's own text on reports.

## Dependencies

None. This is the only request from UR-250 (standalone narration at normal speed with a caller-chosen speed option).

## Builder Guidance

- Firm: requirements 1 to 10 and 12, and the first two constraints. They come from the user's own words or the user's answers.
- Capture inferences that stay the proof target: in requirement 4, the words "before any speech is generated" and "the message says which values are allowed" are not the user's words. GREEN (c) still requires both. A builder with a reason to change them writes the reason into this file. The rule that MP3 files stay out of Git is an existing project rule (`skills/do-work-toolbox/docs/ai-report-guide.md`, section Listen to a report), not the user's words.
- The report tests use a voice tool that is not the shared install and expect `--speed 2` (`report_narration_test.go:114`). Requirement 1 changes what those tests must set up and expect: the voice tool is asked for 1.25. Their 2× result must stay.
- Builder's choice: the name and form of the speed option, how values are checked, and how the tempo step takes its value. The feedback asks for "a faster speed". Speeds from 1 to 2 were measured. Nothing in the input asks for a speed below 1 or above 2.
- The file name and the result detail carry the speed today (`narrate.go:94`, `narrate.go:209`). They name the chosen speed for every speed.
- The voice tool does not speak at the speed asked. Asked for 1.25, the seven remaining voices really spoke at 1.15× to 1.19×, with a median of 1.18×. That figure includes the 0.24 s pauses, which do not shrink with the voice speed. The test script had short sentences, so the speech alone was near 1.20×, and a text with long sentences will be nearer that. A fixed tempo of the chosen speed divided by 1.18 lands within about 3% of the chosen speed. That is close enough: the user's standing rule reads a numeric target as approximate unless it is called strict. Builder's choice: a fixed factor, or a measurement of each recording. A second synthesis only to learn the exact length would double the waiting time.
- A chosen speed below about 1.2× is slower than voice speed 1.25 really is. Builder's choice for that range. One simple rule is voice speed 1 and the tempo step.
- Requirement 12 names three voices from one test. A list in code goes stale when the voices change. Say next to the list which test produced it (`_dev/experiments/REQ-875/results.tsv`). Update the comment "Auditioned at 2x" in `narration_voices.go` and the listening notes in `skills/do-work-toolbox/docs/narration-voices.md`.
- The voice is picked before the speed is known today: `chooseNarrationVoice()` takes no argument (`narration_voices.go:75`), and both callers pick first (`narrate.go:40`, `report_narration.go:101`). Requirement 12 needs the pick to know whether the recording is faster than 1×.
- `narrate --list-voices` prints one pool, "Random selection from …" (`narration_voices.go:83-104`). After this change one pool is no longer true. The listing must show which voices a faster recording can get. Builder's choice how. A new field on `NarrationVoice` lives in `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go:771`, which is outside the write list today. If you need it, add that file to `write_set` and write the reason here.
- Recordings that Kore, Puck or Sarah already made stay valid. Publishing keeps each original voice and the player caption still names it (`report_narration.go:327`). `report_audio_publish_test.go:112` pins this with Puck and must pass unchanged. Requirement 12 limits new faster recordings only. It does not remove the three voices from `allowedNarrationVoices`.
- A simpler variant would remove the three voices from the rotation at every speed. The user's answer keeps them for 1× recordings. Do not simplify this without asking.
- Do not run `_dev/experiments/REQ-875/narration_speed_sweep.py` or `rebuild-listening-bench.sh` for this request. The first run held 13 GB of memory. The script now limits its buffer cache, and no full run has checked that limit.
- The prescribed command in `skills/do-work-toolbox/actions/narrate.md` is the non-test caller of the new option. Say there when the agent passes it.
- A person's listening check is the user's step. It is not part of completing this request. Link the sample and say what a person still has to hear.
- Capture inference: if audio goes to another model for listening, send only audio of a neutral sample script, not project text. `narrate.md:57` forbids sending the user's text to an external service.
- This change ships files, so it earns a release. The changelog entry should say that the standalone default changed from 2× to 1×, that faster recordings and reports are now made at voice speed 1.25 with a smaller tempo step, and that Kore, Puck and Sarah no longer narrate reports.

## Addendum (2026-12-23)

User added, after the capture:

> ```
> there is also the posibility to generate it at 1.25 if that is flawless, then speed up the audio by around ~1.5x, lets find the sweet spot.
> They can be showcased in a proper `do-work ai-report` (pick up from the gallery some samples, and then come up with your own design that is best for this case)
> ```

- The speed mix test above answered the first sentence. Voice speed 1.25 is not flawless: eight of nine voices lost a sentence opening.
- The report was written and committed (`c72f28fc`). The user listened and then answered three questions. Answer Notes holds each answer with its options.
- The report asked three questions. The user answered Q1 (which mix). Q2 (exact speed or a few percent off) is the third builder question under Open Questions. Q3 (should a later request test 1.5× or 1.75× for reports) was not asked and is not part of this request.
- Resolved conflict: "The voice tool is never asked for a speed other than 1" (the user's first rule, former requirement 1) → voice speed 1.25 for every recording faster than 1×, then the tempo step.
- Resolved conflict: "Preserve existing behavior for report narration" (finding 10) → reports keep 2× and are made by the new method, because the user chose "Reports too".
- Resolved conflict: every recording picks from ten voices → a recording faster than 1× picks from seven (new requirement 12).
- Resolved conflict: a 2× recording lasts half as long as the 1× recording within 0.1 s → within 5%, because the real voice speed differs by voice.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` (10,000 tokens) matches family `alternate-writer-contract-drift`: the speed is restated in six shipped places. Family coverage is partial, so no targeted entry is legal.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens) matches family `guard-on-one-entry-path`: the voice-speed rule holds on the shared-install path and not on the other path. Family coverage is partial.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers the prescribed command block that gains the speed option. Family coverage is partial.

## Full Context

See `do-work/user-requests/UR-250/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Findings 2 to 11, source: pasted text, and the user's follow-up message of 2026-12-23. Complete input in UR-250.*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome and the files are named, and the request carries line-level context. The build still has to follow existing patterns for the test voice tool, the result model and the changelog, so exploration runs and planning is skipped.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

All Go paths are under `skills/do-work/tools/do-work-cli/internal/toolboxcommands/`. Line numbers are from commit `cfa99567`.

**Key files**

- `narrate.go` holds the whole speed path. `narrationSpeed = 2` (line 23). `handleNarrate` refuses every argument except `--list-voices` (33–39) and picks the voice before it renders (40, 52). `renderNarration(ctx, speech, voice)` takes no speed (106). It asks the shared install for `--speed 1 --format wav` and any other tool for `--speed 2 --format mp3` (131–138). It refuses metadata whose `speechSpeed` differs from the speed asked (142). `doubleTempo` accepts only a fresh file in `~/Music/Kokoro` whose name ends in `-1x.wav`, runs the encoder with `-af atempo=2`, and halves the length (172–203). `saveStandalone` names the file `…-2x-<voice>.mp3` (209).
- `narration_voices.go`: `allowedNarrationVoices` (30–34), `narrationCatalog()` reads `DO_WORK_NARRATION_VOICES` (46–73), `chooseNarrationVoice()` takes no argument (75), `listNarrationVoices()` prints one pool (83–104).
- `report_narration.go`: picks the voice at 101, calls `renderNarration` at 115, and the player caption names the voice at 327.
- The voice tool (`~/.local/share/kokoro/bin/narrate.mjs`) names its file `'session-' + timeStamp + '-' + speechSpeed + 'x.' + format` (line 67). Asked for 1.25 it writes `session-…-1.25x.wav` and reports `"speechSpeed":1.25`. It accepts 0.5 to 2.

**Patterns to follow**

- Two test voice tools exist. `fakeNarrationRenderer` (`report_narration_test.go:17-51`) is a plain script named `kokoro-say`. It is not the shared install, so it takes today's direct path: it expects `--speed 2 --format mp3` and returns a ready MP3. Almost every report test uses it, and so do `report_judge_test.go:353` and `report_audio_publish_test.go:27`. The second tool is the fake shared install in `TestNarrateUsesBundledEncoderWithoutClippingSentenceStarts` (`narrate_test.go:166-214`): `narrate.mjs` plus a fake `ffmpeg` under `$HOME/.local/share/kokoro/bin`, with `kokoro-say` as a symlink. That test pins `--speed 1 --format wav`, `atempo=2`, `5.00 seconds at 2.00x` and the name `session-test-2x-bf_isabella`.
- Tests that pin the speed today: `narrate_test.go:25-36` (`--speed\n2`, metadata 2), `narrate_test.go:55,69` ("wrong speed" is metadata 1.25, which becomes the right speed for a faster recording), `report_narration_test.go:48,114,142-143,251`.
- Command results come from `narrationFailure(reason)`; a refused argument today returns the usage text at `narrate.go:38`.

**Concerns**

- Requirement 1 removes the direct `--speed 2` path, so the shared test tool `fakeNarrationRenderer` must change. Keep what it returns and what callers do with it, so `report_judge_test.go` and `report_audio_publish_test.go` stay unchanged. The judge test overwrites the returned file to make the recording unplayable (`report_judge_test.go:356`).
- The WAV name check in `doubleTempo` must follow the voice speed asked: `-1.25x.wav` for a faster recording.
- A 1× recording needs no encoder: the voice tool can write the MP3 itself (`--speed 1 --format mp3`), which is today's direct path with speed 1.
- The first builder question in the request (a voice tool that is not the shared install) decides whether a faster recording needs an encoder on every install. A report must keep 2× or get no audio with the reason shown.
- `report_audio_publish_test.go:112` sets `DO_WORK_NARRATION_VOICES=am_puck`. It must pass unchanged, so the voice catalog must not refuse that value when no new faster recording is made.
- The canonical repository gate is `bash _dev/tests/maintainer-verify.sh`. Focused tests: `go test ./internal/toolboxcommands/` from `skills/do-work/tools/do-work-cli`.

*Generated by the orchestrator in place of an Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (modify) — speed option, 1× default, voice speed 1.25 plus tempo step, file name and detail
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go` (modify) — default speed, chosen speed, invalid values, voice limits
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narration_voices.go` (modify) — voices for faster recordings, the listing, the stale comment
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (modify) — reports ask for 2× through the new method
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` (modify) — the shared test voice tool and the speed it expects
- `skills/do-work-toolbox/actions/narrate.md` (modify) — explain the speed setting and pass it in the prescribed command
- `skills/do-work-toolbox/actions/help.md` (modify) — show the speed setting
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify) — how reports are narrated now
- `skills/do-work-toolbox/docs/narration-voices.md` (modify) — which voices narrate faster recordings and why
- `docs/product-requirements/ai-reports.md` (modify) — the rule in force for narration speed and voices

**Files I will NOT touch:** `report_judge_test.go` and `report_audio_publish_test.go` (they must pass unchanged), existing reports and recordings, the installed Kokoro tool, `_dev/experiments/REQ-875/`, the report bundle `ai-reports/2026-12-23_1539_proposal-REQ-875-narration-speed-mix/`, `CHANGELOG.md` and `VERSION` (finalization writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] `narrate` with no speed option makes a 1× recording, and the detail text says `1.00x`.
- [ ] With a chosen speed of 1.5 the voice tool is asked for speed 1.25, the tempo step raises the audio to 1.5× in total, and the result names 1.5×.
- [ ] Each bad value (3, `fast`, an empty value) fails before the voice tool starts, and the message says which values are allowed.
- [ ] The voice tool is never asked for a speed above 1.25.
- [ ] A recording faster than 1× never gets Kore, Puck or Sarah, and a 1× recording can get any of the ten voices.
- [ ] Report narration, revisions, gallery candidates and second opinions still deliver 2×.
- [ ] New cases in `narrate_test.go` cover the default speed, a chosen speed and invalid values.
- [ ] The skill instructions and the help text explain the speed setting.
- [ ] On the real install, a 1× and a 2× recording of one script, made with one voice, both decode. The 2× recording lasts about half as long, within 5%. The hand-back links both.
- [ ] The hand-back says what was verified and what still needs a listening check.

## Pre-Flight

**Git:** The claimed request and `do-work/working/baseline.json` are the only local edits. Both belong to this run. The builder starts at `cfa99567`.
**Tests baseline:** ✓ Focused narration tests launched and passed in 9.5 s: `go test -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands -count=1 -run 'Test(Narrat|ReportNarration|ReportAudio)'`. The whole package also passed (57 s).
**Repository gate:** No matching green record for `bash _dev/tests/maintainer-verify.sh` (the last one is at `b62e47c6`). An ordinary request builds without a gate run, and the final gate attributes any red afterwards.
**Dependencies:** ✓ Go 1.27.4 and the shared Kokoro voice tool are installed.

*Checked by work action*
