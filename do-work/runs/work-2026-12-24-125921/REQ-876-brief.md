# Builder instructions for the standalone 1× fallback

Use the assigned isolated branch. Read CLAUDE.md, the listed primes and required lessons, and the general, coding-guardrails, shared-principles, communication-style, go-style and testing crew files before editing. The checked answer and Answer Notes below supersede the original refusal. Follow Exploration and Scope. Preserve existing behavior for the shared tool when its encoder is missing and for invalid input. Keep changes small. The saved MP3 and script should end in -1x-VOICE on fallback, even if the wrapper supplies its own name with a voice or speed suffix. Use the actual speed when selecting favorites. Explain the fallback in the returned audio detail. Keep the report path strict.

Work test-first. Commit the failing test change separately. Commit every implementation change on the assigned branch only. Prefix each commit with [REQ-876]. Check gofmt, go vet and focused narration tests. The parent runs the repository and heavy gates. Do not edit queue, release files, installed copies, catalog, or other paths beyond Scope. Do not run any speech sweep. No push or merge.

Write a hand-back at the absolute main checkout path supplied with this brief, the sole run artifact you may write. Include branch and hashes, file manifest, red and green evidence, P-A-U, Decisions, Discovered Tasks, integration seams and lesson reads. The parent records queue progress.

---
id: REQ-876
title: 'Confirm: no faster recording and no report audio without the shared Kokoro install'
status: claimed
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

- [x] [PLAN] Set the standalone speed before choosing a voice. Keep the report path strict.
- [ ] [APPLY] Test the old refusal, then change the standalone result and instructions.
- [ ] [UNIFY] Check the diff, formatting, vet and narration tests.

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
- [ ] A valid speed above 1 on a different standalone wrapper produces one 1× MP3, using the normal voice rotation.
- [ ] The result identifies the requested speed, the 1× output and why it changed.
- [ ] The filename carries 1x and the voice. The matching speech file preserves the input. Existing files are safe.
- [ ] Reports still skip audio with the reason there. Shared installations, plain 1× requests and invalid speeds keep their behavior.
- [ ] Help, guides and tests agree with the command. No system encoder is used.

## Pre-Flight

**Git:** The claim is at `50b7ad009`. Recovery passed after a local exclusion of the single generated hand-back for the previous narration run. No project edits preceded this run.
**Tests baseline:** The focused Go tests for standalone narration, reports and publishing launched and exited 0. No reusable repository gate matched the claim.
**Dependencies:** Go and the local Kokoro command are available.

*Checked by work action*
