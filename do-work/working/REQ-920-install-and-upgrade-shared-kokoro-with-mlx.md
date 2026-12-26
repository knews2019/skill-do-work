---
id: REQ-920
title: 'Install and upgrade shared Kokoro with Apple MLX and CPU fallback'
status: claimed
created_at: 2026-12-26T19:45:22Z
user_request: UR-260
domain: general
prime_files: [_dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md, skills/do-work/tools/prime-do-work-update.md]
required_lessons: [_dev/primes/lessons-releases.md, skills/do-work/tools/lessons-do-work-update.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-921]
batch: shared-kokoro-mlx
claimed_at: 2026-12-26T19:46:20Z
route: A
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-26T19:46:56Z
  basis:
    - Route A
    - 12-file write set
    - 9 new files
    - 9 acceptance criteria
    - persistence changes
dispatch_at: 2026-12-26T19:46:56Z
builder_handback_at: 2026-12-26T20:01:28Z
integration_at: 2026-12-26T20:01:29Z
review_at: 2026-12-26T20:05:46Z
remediation_at: 2026-12-26T20:05:46Z
re_review_at: 2026-12-26T20:17:58Z
---
# Install and Upgrade Shared Kokoro With Apple MLX and CPU Fallback

## What

Make the working local Kokoro setup reproducible from `skill-do-work`. Provide a repeatable way to install, upgrade and reinstall the shared `kokoro-say`. Prefer Apple MLX on compatible Apple Silicon systems and keep CPU narration available everywhere it works today.

## Why

The user reported nearly two cores in use for five simultaneous CPU narrations on a busy eight-core machine. MLX reduced both CPU and wall time in their test. The working change lives in the installed copy. Replacing it with the original CPU wrapper would silently lose acceleration.

## Context

The user confirmed that this work belongs in `skill-do-work`. The original CPU scripts came from `knews2019/weekly-signal-diff` commit `4f95a7958` and were copied by hand. That project has no committed shared installer. No candidate in any open UR covers this installation gap. Existing narration work covers callers, voice selection, pacing and speech preparation.

Inspect the user's working files before designing the change. Under `~/.local/share/kokoro/`, read `bin/narrate.mjs`, `bin/mlx.mjs`, `mlx/render.py` and `mlx/requirements.txt`. The existing ONNX q8 CPU path is in `bin/narrator.mjs`. Compare with `mlx/narrate-original.mjs` to see what the local change preserved.

## Detailed Requirements

- Make a clean installation possible without the original checkout, a populated model cache or a copy of the user's home directory. Record the sources and compatible versions of runtime dependencies, tokenizer, models, configuration, voices and FFmpeg. The local Python pins alone omit the model configuration and weights.
- Keep the CPU path usable without Python or MLX. On supported Apple Silicon, enable the existing MLX path when Metal works, including in a capable macOS VM. Skip unnecessary MLX setup and preprocessing on unsupported systems. A missing optional dependency or failed MLX setup must leave a usable CPU installation.
- Preserve `KOKORO_BACKEND=auto|mlx|cpu`. Default to `auto`. On an MLX error in auto mode, render the full script once on the existing CPU backend. Discard partial GPU output. Forced `mlx` must expose failure and forced `cpu` must skip MLX. Keep diagnostics on stderr and document how to identify the backend with `KOKORO_DEBUG=1` on `kokoro-say`.
- Preserve stdin, `--voice`, `--speed` (0.5 to 2), `--format`, `--help`, defaults, voice IDs, pronunciation, trimming, loudness, quality, WAV and MP3 output. On success return one JSON object on stdout with an absolute `outputPath`, the requested `speechSpeed` and positive `durationSeconds`. Verify decoding and keep the existing output naming and location.
- Preserve the shared layout on a fresh install, an upgrade from CPU-only or locally accelerated Kokoro, and a repeated installation. Keep `~/.local/bin/kokoro-say` resolving to the same file as `~/.local/share/kokoro/bin/narrate.mjs`. Retain the bundled `bin/ffmpeg`, existing session-audio links and users' recordings.
- Document prerequisites, installation from scratch, updates, reinstalls, platform support, automatic fallback, forcing each backend, and how to diagnose missing MLX, models or FFmpeg. Point users to these steps from the existing narration setup guide.

## Constraints

Keep one shared command for standalone and report narration. Reuse the working implementation and existing speech libraries. Avoid embedding another speech engine in do-work. Keep the shared setup separate from ordinary project-local suite updates. Leave other repositories alone. Keep narration independent of test-runner optimization. Add no persistent service, global queue or extra infrastructure without measurements showing a need.

## Dependencies

No prerequisite request. REQ-921 (verify narration and performance) exercises the installed result.

## Builder Guidance

The installer and integration belong here. Choose the simplest distribution method that works on a clean machine. The local files are reference material. Use an isolated home for destructive test cases. The Go caller in `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` checks file identity, the WAV filename and its directory. A forwarding script would downgrade standalone output to 1× and skip report audio. See also `skills/do-work-toolbox/docs/ai-report-guide.md` and `docs/product-requirements/suite-update.md`.

**Surface-cost:** Earned for automatic fallback. Missing Metal, a missing Python environment and a failed render are concrete cases. A single fallback in the shared command covers both callers. Keep the existing CPU implementation and test the failure paths below.

## Red-Green Proof

**RED prompt/case:** From an isolated empty home, try to install the shared command using only this repository. Repeat over a CPU-only fixture and a fixture with the local MLX wrapper. Exercise the resulting command with two sentences and a renderer that fails on sentence two.

**Why RED now:** The current guide assumes an externally prepared wrapper. The repository cannot recreate the MLX setup or upgrade it.

**GREEN when:** A repeatable installer test covers fresh install, upgrade and reinstall. It verifies executable identity, bundled encoder, preserved recordings and valid output after each pass. A backend selection test proves that failed or unavailable MLX in auto mode yields one complete CPU result, forced MLX fails visibly, and CPU-only systems do not invoke MLX. Check both formats and parse stdout as one JSON object.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers shipped setup commands and realistic installation fixtures. The index has partial family coverage, so no targeted entry is eligible.

## Full Context

See UR-260 (shared Kokoro narration) in `do-work/user-requests/UR-260/input.md` for the user’s words and repository clarification.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: Make the shared Kokoro installation reproducible with Apple MLX acceleration and automatic CPU fallback, preserving the existing local implementation and CLI contract. Add a repeatable installer, upgrade support, documentation and performance verification.*

## Implementation Summary

**Files changed:**
- `_dev/tests/contracts/probe-lanes.sh` (modified)
- `_dev/tests/kokoro-install-behavior.mjs` (new)
- `_dev/tests/kokoro-install-behavior.sh` (new)
- `docs/product-requirements/ai-reports.md` (modified)
- `skills/do-work-toolbox/actions/narrate.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)
- `skills/do-work-toolbox/docs/narration-voices.md` (modified)
- `skills/do-work-toolbox/tools/kokoro-speech/README.md` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/bin/mlx.mjs` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/bin/narrate.mjs` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/bin/narrator.mjs` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/downloads.json` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/mlx/render.py` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/mlx/requirements.txt` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/package-lock.json` (new)
- `skills/do-work-toolbox/tools/kokoro-speech/package.json` (new)

**What was done:** One command installs, updates and repairs the shared speech program. On a Mac with Apple Silicon it uses Apple MLX, everywhere else and after an MLX error it uses the normal processor.

## Decisions

- **D-01** Installer in Node, not shell. Node 22 is needed for the command anyway.
- **D-02** An upgrade stops when MLX worked before and its new setup fails.
  - Value: the user never loses the faster speech without notice.
  - Risk: without uv, an update is refused until uv is back or `~/.local/share/kokoro/mlx` is deleted. The message says so.
- **D-03** MLX setup needs uv. It brings the right Python and checks the hashes. Without uv, a new installation uses the CPU.
- **D-04** A `kokoro-say` of another tool is never replaced. The installer stops and says so.
- **D-05** FFmpeg that works is kept, even when it is not the pinned build.
- **D-06** Hand edits in the installed scripts are replaced without a backup.
  - Value: every installation is the same and can be repeated.
  - Risk: local experiments in `bin/*.mjs` or `mlx/render.py` are lost.
- **D-07** `kokoro-js` is now a link to the npm copy at the old path, so the scripts and other projects still find it.
- **D-08** MLX needs macOS 15 or newer, because the pinned `mlx` 0.33.0 has no build for older versions.

## Discovered Tasks

- An invalid voice or another CPU error in `kokoro-say` prints about 80 KB of library source before the message. The same happens in the user's current version. impact-negligible → report only
- `narrate.go` replaces the error of the voice tool with "kokoro-say failed or was interrupted", so the user does not see the cause. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. A new checkout can install, update and repair the shared `kokoro-say` with one command. The repository holds only scripts, pinned versions and checksums. Models, voices and FFmpeg are downloaded and checked.

The builder tested with fixtures (7 of 7, about 7 seconds, no network) and for real in isolated home folders: an installation from nothing (53 seconds, Metal works in this virtual Mac), an upgrade of a copy of the working installation, both backends, and one complete recording on the CPU after the MLX model was removed. It broke the installer in six ways, and each one made a test fail.

The coordinator read the installer and the speech scripts and compared them, read-only, with the working installation of the user: `render.py` is identical, and the differences in the two other scripts are the removed paths of the other project and clearer MLX errors. The real installation was not changed. That step belongs to the user.

Not proved: real installations on Linux and on Intel Macs. Nobody has listened to the recordings yet, that is REQ-921.

## Remediation

Fix round 1 (claude-opus-5-6, high), merged as `6cb97aba3`. F1 to F6 of the review are repaired, each with a test that fails on the first version of the installer:

- F1, F2: each installer works in its own folder with its process id in the name. A later run first moves the old installation back after a killed run, and a second installer stops while another one works. Tested with a real kill after each of the two renames.
- F3: the installer walks the whole old folder and copies everything that it does not make itself, with modes, times and links.
- F4: the new link replaces the old command in one step.
- F5: an Intel Node on Apple Silicon is refused.
- F6: when the old version does not speak with MLX any more and uv is missing, the speech on the CPU is repaired and the files of the user stay.
- F7 (not blocking): macOS older than 15 skips MLX.

The builder found one more fault: `kokoro-say` failed when its text arrived late (`EAGAIN`). The script now waits for its input.
