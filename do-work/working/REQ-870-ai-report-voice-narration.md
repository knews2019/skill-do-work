---
id: REQ-870
title: 'Generate voice narration for ai-report'
status: claimed
created_at: 2026-12-21T18:54:41Z
user_request: UR-245
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
claimed_at: 2026-12-21T19:08:15Z
---
# Generate Voice Narration for ai-report

## What

When `do-work-toolbox ai-report` creates an HTML report, also generate spoken narration of that report.

## Builder Guidance

The user shared a tested local setup via [Motion graphics techniques](t3-thread://v2/344b608c-b133-4724-a50e-9ac6cd780e62/fcaf0445-c307-4adc-bf0d-826d0d484853). Keep the skill portable. Detect `kokoro-say` on `PATH` or at `$HOME/.local/bin/kokoro-say` and document setup. Keep machine-specific paths, model binaries and private project dependencies out of the shipped skill.

The example below uses Heart, an American English voice, at the user's suggested starting speed for reports. The speed is baked into the MP3, so play it at 1×. The other tested voice is `bf_emma`. The 0.93× preset is for motion graphics.

```sh
"$HOME/.local/bin/kokoro-say" --voice af_heart --speed 1.25 --format mp3 <<'NARRATION'
The report explains what changed, why it matters, and what to do next.
NARRATION
```

- Pass arguments as an array and feed the finished plain-English narration on standard input. Lead with the takeaway and evidence. Use one short sentence per line, each under 240 characters. Omit HTML, raw links, internal logs and secrets.
- On exit 0, read `outputPath`, `speechSpeed` and `durationSeconds` from the JSON on standard output. The renderer checks decoding. Copy the MP3 from `outputPath` into the staged report bundle, for example at `audio/narration.mp3`.
- Use a relative path for a labeled `<audio controls preload="none">` player and a download link. Leave autoplay off. Regenerate narration when the story changes.
- If the command is missing or synthesis fails, keep the text report readable and tell the user audio was skipped.

The shared runtime on the source Mac uses Node 22+, `kokoro-js` 1.2.1, `onnx-community/Kokoro-82M-v1.0-ONNX` (q8 on CPU) and FFmpeg. It runs locally without an API key. The reference scripts are `narrate.mjs` and `narrator.mjs` in `~/.local/share/kokoro/bin/`.

## Red-Green Proof

**RED prompt/case:** Run `do-work-toolbox ai-report most recent` for completed work and try to listen to the report.

**Why RED now:** The report workflow produces HTML and visual assets without generating narration.

**GREEN when:** With Kokoro available, move the completed bundle and open the HTML report. The reader can play and download narration of the same work. With synthesis unavailable, the report stays readable and the run reports that it skipped audio.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers changes to the report action and its output. The index has only partial family coverage.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers the proposed command invocation. The index has only partial family coverage.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: ai-report should also have voice generated*
