---
id: REQ-876
title: 'Confirm: no faster recording and no report audio without the shared Kokoro install'
status: completed
created_at: 2026-12-23T18:29:51Z
user_request: UR-250
addendum_to: REQ-875
builder_decided: true
status_changed_at: 2026-12-23T20:58:53Z
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go, skills/do-work-toolbox/actions/narrate.md, skills/do-work-toolbox/actions/help.md, skills/do-work-toolbox/docs/ai-report-guide.md, skills/do-work-toolbox/docs/narration-voices.md, docs/product-requirements/ai-reports.md]
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-24T12:58:25Z
  basis:
    - Route B
    - 6-file write set
    - 5 acceptance criteria
    - cross-route regression gates
    - full-suite verification
required_lessons: [_dev/primes/lessons-releases.md]
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
claimed_at: 2026-12-24T12:57:51Z
dispatch_at: 2026-12-24T13:00:38Z
builder_handback_at: 2026-12-24T13:11:10Z
integration_at: 2026-12-24T13:11:21Z
review_at: 2026-12-24T13:16:46Z
remediation_at: 2026-12-24T13:17:07Z
re_review_at: 2026-12-24T13:20:08Z
kb_status: pending
commit: e788c2525796b8e5b2b52892df3ff00010c0892b
heavy_verified_at: 2026-12-24T13:24:36Z
heavy_verified_revision: e788c2525796b8e5b2b52892df3ff00010c0892b
completed_at: 2026-12-24T13:24:36Z
release_at: 2026-12-24T13:24:36Z
---

# Confirm: No Faster Recording and No Report Audio Without the Shared Kokoro Install

## What
During REQ-875 (standalone narration at normal speed, with a `--speed` option), the builder had to choose what happens when the voice tool `kokoro-say` is not the shared Kokoro install. The shared Kokoro install is the copy under `~/.local/share/kokoro`. It brings its own FFmpeg, the program that speeds the audio up. The builder chose to refuse every recording faster than 1× on any other voice tool. This follow-up confirms whether that choice matches your intent or if you'd prefer a different approach.

The choice is yours because it takes away something that worked before. Up to release 0.353.1, a project with its own `kokoro-say` wrapper got 2× report audio. From release 0.354.0 it gets none. The builder could not test a second voice tool on this Mac, so it built no other way to speed the audio up.

## What the Builder Chose
With a `kokoro-say` that is not the shared Kokoro install:

- `narrate --speed 1.5`, or any speed above 1, fails with this message: `a recording faster than 1x needs the shared Kokoro install with its bundled FFmpeg under ~/.local/share/kokoro. This kokoro-say can record at 1x only`.
- An AI report is delivered without audio, and its result shows the same reason.
- A standalone recording at 1× still works.

On the shared Kokoro install nothing is refused.

One gap is known. The setup guide (`skills/do-work-toolbox/docs/ai-report-guide.md`) does not say what makes an install "shared". A `kokoro-say` that only forwards to the shared tool counts as another voice tool, so it gets no report audio. The source decision is D-01 in REQ-875.

## What Would Change
- **Keep the refusal:** no code changes. The setup guide can gain one paragraph that says what counts as the shared install.
- **Add a second way to speed up the audio:** a new request makes the suite use an `ffmpeg` found on `PATH` when the voice tool is not the shared install. It needs a test on a real second voice tool, and a rule for where the temporary file is kept and removed.
- **Deliver 1× in place of the chosen speed:** a new request changes standalone recordings only. Reports stay without audio on those voice tools.

## Open Questions
- [x] What should happen when someone wants a recording faster than 1×, or report audio, and their `kokoro-say` is not the shared Kokoro install? → Deliver 1× in place of the chosen speed for a standalone recording on another voice tool, and say so in the result. A report still gets no audio there.
  Recommended: Keep the refusal that is built. A faster recording stops with a clear message. A report is delivered without audio and shows the reason. Recordings at 1× still work.
  Value: no file carries a speed in its name that it does not have, and no voice tool is asked to speak faster than 1.25.
  Risk: a project with its own `kokoro-say` wrapper had 2× report audio before and has none now. The choice is easy to reverse, because a second way can be added later without undoing it.
  Also: Add a second way that uses an `ffmpeg` found on `PATH`. Other voice tools keep their report audio, but nobody has tested it on a real second voice tool, and the speed in the file name may be wrong there.
  Also: For a standalone recording only, deliver 1× and say so in the result. A report still gets no audio on those voice tools.


## Answer Notes

- 2026-12-23 - [ ] What should happen when someone wants a recording faster than 1×, or report audio, and their `kokoro-say` is not the shared Kokoro install?: Deliver 1× in place of the chosen speed for a standalone recording on another voice tool, and say so in the result. A report still gets no audio there.
> ```
> Chosen by the user in do-work clarify on 2026-12-23, from four options.
> 
> Option picked: "Deliver 1× instead"
> Shown with this text: "I turn this into a build task: a standalone recording on another voice tool comes out at 1× and says so. Value: the user always gets a file. Risk: the file is not the speed that was asked for, and reports still get no audio there."
> 
> What this replaces: the builder's choice in REQ-875 (decision D-01), which refuses every recording faster than 1× when the voice tool is not the shared Kokoro install.
> 
> What to build, as the clarify session understood the answer: when a standalone narration asks for a speed above 1 and the voice tool is not the shared Kokoro install, make the recording at 1×. The result says that the chosen speed was not possible with this voice tool and why. The file name and the reported speed say 1×.
> 
> Out of scope by this answer: report audio on those voice tools (a report still gets no audio and shows the reason), a second way to speed up the audio with an FFmpeg found on the system, and any change on the shared Kokoro install.
> ```

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens, partial coverage) covers returning a default after a refusal and keeping output consistent.
- `_dev/primes/lessons-action-files.md` (10,000 tokens, partial coverage) covers instructions that restate the command result.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]** Set the standalone speed before choosing a voice. Keep the report path strict.
- [x] **[APPLY]** Test the old refusal, then change the standalone result and instructions.
- [x] **[UNIFY]** Checked all seven paths listed in the summary against the diff. The builder checked formatting, ran go vet and passed focused tests with and without race detection.

---

## Triage

**Route: B** - Medium

**Reasoning:** The answer settles the fallback. Trace voice selection, output metadata and the shared render path to keep reports and the shared install unchanged.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

The former refusal applied to both callers in `renderNarration`. In `narrate.go`, `handleNarrate` selects a voice before checking the renderer. Resolve the standalone speed before voice selection so 1× favorites still work. Distinguish a different executable from a missing encoder on the shared installation. The existing identity test uses `os.SameFile`. Reports go through `narratePage` and need to retain their strict 2× path.

Generic wrappers choose an MP3 name that may already include the speed or voice. Preserve exclusive naming, pair the transcript and report the actual speed with the reason in the result. The combined refusal test uses a copy of the shared tool to simulate a different wrapper. Keep its report assertions and check the new standalone contract with fresh output.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (modify) — standalone speed, naming and result
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go` (modify) — wrapper and report regression cases
- `skills/do-work-toolbox/actions/narrate.md` (modify) — instructions for reporting the fallback
- `skills/do-work-toolbox/actions/help.md` (modify) — speed option summary
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify) — shared setup and fallback behavior
- `skills/do-work-toolbox/docs/narration-voices.md` (modify) — voice choice at the delivered speed
- `docs/product-requirements/ai-reports.md` (modify) — speed contract and proof

**Files I will NOT touch:** Report implementation, voice catalog, installed tools, experiment scripts or dependencies.

**Acceptance criteria (restated from REQ):**
- [x] A valid speed above 1 on a different standalone wrapper produces one 1× MP3, using the normal voice rotation.
- [x] The result identifies the requested speed, the 1× output and why it changed.
- [x] The filename carries 1x and the voice. The matching speech file preserves the input. Existing files are safe.
- [x] Reports still skip audio with the reason there. Shared installations, plain 1× requests and invalid speeds keep their behavior.
- [x] Help, guides and tests agree with the command. No system encoder is used.

## Pre-Flight

**Git:** The claim is at `50b7ad009`. Recovery passed after a local exclusion of the single generated hand-back for the previous narration run. No project edits preceded this run.
**Tests baseline:** The focused Go tests for standalone narration, reports and publishing launched and exited 0. No reusable repository gate matched the claim.
**Dependencies:** Go and the local Kokoro command are available.

*Checked by work action*

## Decisions

- D-01 (DECIDE & STATE) — Resolve the wrapper once and keep its expected shared encoder path separate from the encoder availability check. This keeps the missing-encoder failure and lets invalid voices or speech retain their existing priority over a missing wrapper.
- D-02 (DECIDE & STATE) — On fallback only, remove the selected voice ID and trailing numeric speed tag in either order before adding `-1x-VOICE`. Reuse an already correct name and retain exclusive linking for a new name. This avoids duplicate tags without changing ordinary 1× filenames.

## Implementation Summary

**Files changed:**
- `docs/product-requirements/ai-reports.md` (modified)
- `skills/do-work-toolbox/actions/help.md` (modified)
- `skills/do-work-toolbox/actions/narrate.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)
- `skills/do-work-toolbox/docs/narration-voices.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go` (modified)

**What was done:** A faster request on a separate wrapper used to fail because standalone recordings shared the report requirement for an encoder. Standalone narration now chooses 1× before selecting a voice on those wrappers, labels both files with that speed and explains the fallback in the audio detail. Report narration keeps its 2× requirement. The regression tests, instructions, help and setup guide cover the difference. I clarified the help line after review to limit the explanation to faster requests.

## Discovered Tasks

None.

## Qualification

The qualification and scope checks passed on `5db42f6cb..6130cf56a`. The first run could not recognize my plain P-A-U checkbox labels. I applied the expected Markdown formatting and both checks passed with no findings. The diff changes exactly seven declared files. Selecting 1× before voice choice allows 1× favorites. Only the standalone caller substitutes this speed, and it reports the substitution after the recording passes validation. A broken shared encoder remains an error. The report caller still requires 2×. The cumulative range `5db42f6cb..e788c2525` passed both checks again with no findings after the help change.

## Testing

**Tests run:** `go test -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands -count=1 -run 'Test(Narrat|ReportNarration|ReportAudio)'` and `bash _dev/tests/maintainer-verify.sh`.

**Result:** The focused baseline and merged tests passed (12.247 s after the merge). Maintainer verification exited 0 in 134 s on the first attempt at `6130cf56a`, including 1,240 CLI tests and 447 board tests. The builder also passed gofmt, go vet and the focused tests with race detection.

**Final verification:** After a one-line help clarification, the same full command passed at `e788c2525` in 134 s. The focused tests passed again in 18.581 s and the scope check was clean. The final change contains no Go edits.

**Red-green validation:**
- `TestNarrationFallsBackOnlyForStandaloneOnAnotherWrapper` failed in all six fallback cases at the tests-only commit `4b7624102`. Heart hit the old refusal and Puck could not be selected. The cases passed at `43c34fff4` and after the merge. I independently confirmed all six failures with a Go overlay of the old source, then confirmed the new behavior without the overlay.
- Before the change the public CLI exited 2 before invoking a forwarding wrapper for 1.5×. After the merge the wrapper received exactly one call for `--voice af_heart --speed 1 --format mp3` and the CLI exited 0. Both files ended in `-1x-af_heart` before their extensions. The result named the requested 1.5× and explained the missing shared setup. The script matched the exact input.
- The same three sentences through the same forwarding script at normal speed and at the requested 1.5× fallback each decoded fully to 243,072 identical samples at 48 kHz. Direct shared 1.5× audio before and after the merge also decoded identically (165,888 samples). Listening to the two final clips, the orchestrator heard all three sentence starts and the final words “at noon”. No person has assessed these samples. This exercise used one forwarding wrapper around the real local Kokoro tool, with no speed sweep.
- Separate command checks covered Puck alone at a requested 1.1×, text and JSON output, invalid speed before rendering, existing voice suffixes, a destination collision, a missing bundled encoder and an unused system encoder. A real report on the shared tool kept 2× and decoded. On the forwarding wrapper the report skipped audio with the same reason and left the page unchanged. Both report checks ran before and after the merge.

**New tests added:** `TestNarrateDoesNotFallBackWhenSharedEncoderIsMissing` keeps the shared-install failure even with another encoder on PATH.

**Existing tests updated (cross-REQ impact):** The old combined refusal test in `narrate_test.go` from REQ-875 (the original speed control) became `TestNarrationFallsBackOnlyForStandaloneOnAnotherWrapper`. The user reversed only standalone refusal. Report skips and normal 1× behavior remain covered.

**Heavy verification plan:** The planner selected CLI integrations, staged skills, updater and installer for `5db42f6cb..e788c2525`. The exact commands and matching paths appear in the Heavy Verification Plan below.

*Verified by work action*

## Review

**Overall: 100%** | 2026-12-24T13:16:09Z

| Dimension | Score |
| --- | --- |
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None. Independent review found no blocking defect.
**Minor findings:** None.
**Nit:** The help line at `skills/do-work-toolbox/actions/help.md:29` could imply an explanation for an explicit 1× request too. Only a faster request that falls back should have an explanation. — impact-negligible → report only
**Acceptance:** Pass for local implementation and integration. The independent reviewer checked seven Go fixture tests and the diff. The orchestrator also verified a real forwarding wrapper. No consumer installation was changed.
**Restatement sweep:** Checked active action, help, guide, voice guidance, product rules and tests. No stale refusal found.
**Suggested testing:** Listen to the sample and check a consumer installation after updating.
**Follow-ups created:** None.

*Reviewed by review-work action*

## Remediation

I clarified one line of help in `9aeb69313` and merged it as `e788c2525`. The first review approved the implementation. This wording adjustment needs no follow-up request. Rechecking the help against the public command confirmed that an omitted speed, `1` and `1.00` give a plain result. A separate wrapper at requested speeds `1.1` and `2` explains the fallback. The full diff remains within the same seven paths.

## Lessons Learned

**What worked:**
- A forwarding wrapper exercised the different-file check while using the same real voice. With the script and voice held constant, the fallback decoded to exactly the same samples as the original 1× recording.

**What didn't:**
- Deciding fallback at the encoder would be too late. A Puck-only favorites list already rejected the faster speed at voice selection.

**Worth knowing:**
- The identity check in `kokoroEncoderPath` distinguishes a separate wrapper from a shared tool with a missing encoder. Only the former gets a 1× fallback.

## Orientation

[MAP CHANGED] Standalone narration can now deliver a 1× MP3 when a separate Kokoro wrapper cannot meet a faster request. The command explains the change and uses the voice rotation for the speed delivered. Report narration still requires 2×. The three primes retained their referenced files.

## Heavy Verification Plan

- **Base revision:** `5db42f6cbe7bd1bbfcee10761c6528f2274e53fb`
- **Target revision:** `e788c2525796b8e5b2b52892df3ff00010c0892b`
- **Lanes:**
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `skills/do-work-toolbox/actions/help.md matched subtree skills`, `skills/do-work-toolbox/actions/narrate.md matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-guide.md matched subtree skills`, `skills/do-work-toolbox/docs/narration-voices.md matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `e788c2525796b8e5b2b52892df3ff00010c0892b`
- **Execution revision:** `e788c2525796b8e5b2b52892df3ff00010c0892b`
- `do-work-cli-integrations` — exit 0, 108 s, `executed` (`fingerprint_uncertain`).
- `staged-skills` — exit 0, 33 s, `executed` (`fingerprint_uncertain`).
- `updater` — exit 0, 70 s, `executed` (`fingerprint_uncertain`).
- `installer` — exit 0, 37 s, `executed` (`fingerprint_uncertain`).

## Timing

Observed 2026-12-24T13:00:38Z to 2026-12-24T13:19:22Z: 18m 44s total, 15m 01s attributed across 3 events, 3m 43s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 10m 33s | 1 |
| verification-gate | 4m 28s | 2 |

Slowest stage: builder-work / builder worktree build, 10m 33s, outcome success.
Slowest command: verification-gate / maintainer verification, 2m 14s, exit 0, bash (2 argv tokens).
