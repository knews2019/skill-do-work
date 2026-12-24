---
id: REQ-876
title: 'Confirm: no faster recording and no report audio without the shared Kokoro install'
status: claimed
created_at: 2026-12-23T18:29:51Z
user_request: UR-250
addendum_to: REQ-875
builder_decided: true
status_changed_at: 2026-12-23T20:58:53Z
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
