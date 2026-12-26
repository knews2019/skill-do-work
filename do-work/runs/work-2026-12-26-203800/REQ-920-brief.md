# Builder brief for REQ-920

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-920-install-and-upgrade-shared-kokoro-with-mlx`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-920-handback.md`
- Subject prefix of every commit: `[REQ-920] `
- Extra crew files to read: `testing.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-260/input.md`

## Notes from the coordinator
The user put this request first. Read `do-work/user-requests/UR-260/input.md` before you design.
**The working installation of the user is read-only for you.** Never write to, move, upgrade or delete anything in `~/.local/share/kokoro`, `~/.local/bin`, `~/Music/Kokoro`, `~/.claude`, `~/.codex` or a shell profile. Other sessions on this Mac use that installation right now. Do not stop any process that you did not start. Every install, upgrade and reinstall in your tests runs with an isolated `HOME` in a scratch folder outside the repository. The step that changes the real installation belongs to the user; write in the hand-back which command it will be and what it changes.
This repository is public. The working files come from a private machine: copy the logic, but no home path, name, host name, recording or private text. Keep the licence notes that the libraries and the model need, and say in the hand-back what you distribute and what is downloaded.
Shape: the smallest thing that works. A folder in the toolbox package with the scripts of the wrapper (`narrate.mjs`, `narrator.mjs`, `mlx.mjs`, `render.py`), pinned dependencies with a lock file or hashes, and one install command that can run again and again. Do not put models, voices or FFmpeg into Git; download them from a pinned source and check a hash. Do not make the ordinary suite update run or change this installation. Test files must not be shipped (see `.gitattributes` and `skills/do-work/tools/do-work-cli/` for how other tests are kept out).
Write into a new folder first and switch over at the end, so a broken download leaves the old installation working. An upgrade keeps the recordings, the `session-audio` folder and links, and a `bin/ffmpeg` that works.
`skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` checks that `kokoro-say` and `~/.local/share/kokoro/bin/narrate.mjs` are the same file. Do not change the Go callers. When you think that they must change, write it down and leave it.
Bugs that you find in the working scripts: repair only what the request asks for (for example "discard partial GPU output", "render the full script once on the CPU"). Report the rest.
Proof: a repeatable installer test that needs no network and no model (small fixtures, a fake Python renderer that fails on the second sentence, a fake encoder where needed), quick enough for the fast test run, and one real run from an empty isolated `HOME` with real downloads, real MLX and real CPU output. Measure the size of the downloads first (`df -h /` shows about 40 GB free) and delete your scratch installations at the end. When Metal does not work in your sandbox, say so and prove the fallback instead.
The user complains about CPU load from speech programs. Run at most one real speech generation at a time, use two short sentences, and play nothing aloud.
Go no further than this request: the measurement and the listening checks are REQ-921, directly after you.
Documentation: extend the section "Set up local speech generation" in `skills/do-work-toolbox/docs/ai-report-guide.md`, which REQ-904 shortened just before you, and link from the narration docs. Keep it short: install, update, reinstall, platforms, fallback, force a backend, diagnose. Add a product requirement in `docs/product-requirements/` where the narration rules stand.
Shell that ships must work in the shells that `_dev/primes/prime-shell-commands.md` names. ShellCheck runs over it.
Checks at the end, at the same time: your new test, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/action-shell-blocks.sh`, `bash _dev/tests/prescribed-shell-canonicalization.sh`, and `go vet ./...` when you touched Go. The full gate is the coordinator's. End every background command with `< /dev/null`.

---

# The request (copy of the working file)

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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: Make the shared Kokoro installation reproducible with Apple MLX acceleration and automatic CPU fallback, preserving the existing local implementation and CLI contract. Add a repeatable installer, upgrade support, documentation and performance verification.*
