---
id: REQ-921
title: 'Verify standalone and report narration and measure MLX savings'
status: completed
created_at: 2026-12-26T19:45:22Z
user_request: UR-260
domain: testing
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-shell-commands.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-920]
batch: shared-kokoro-mlx
depends_on: [REQ-920]
claimed_at: 2026-12-26T20:01:49Z
route: A
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-26T20:01:50Z
  basis:
    - Route A
    - 6-file write set
    - 4 new files
    - 6 acceptance criteria
dispatch_at: 2026-12-26T20:01:50Z
builder_handback_at: 2026-12-26T20:48:08Z
integration_at: 2026-12-26T20:48:09Z
review_at: 2026-12-26T20:49:29Z
remediation_at: 2026-12-26T20:49:29Z
re_review_at: 2026-12-26T21:01:28Z
commit: 053a509a1a8fa875eecafffb96422e2be41e6b16
heavy_verified_at: 2026-12-26T21:10:04Z
heavy_verified_revision: 4407d15a0b1986cc833a97aa9e6241fda915de80
completed_at: 2026-12-26T21:10:15Z
---
# Verify Standalone and Report Narration and Measure MLX Savings

## What

Verify the installed Kokoro command through real standalone and report narration. Make the CPU and wall-time comparison repeatable so future upgrades can be checked against the working local implementation.

## Why

The user reported that five concurrent narrations consumed nearly two CPU cores on an eight-core machine. With identical speech, voice and playback speed through `do-work narrate`, CPU time fell from 12.86 s to 1.69 s (87%) and wall time from 11.03 s to 5.96 s (46%). The user also reported successful GPU generation in virtualized macOS and successful automatic fallback. These are reference measurements from the user. Reproduce the comparison and report any material regression.

## Context

The Go tests in `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` use a fake wrapper and encoder. The earlier speed experiment for REQ-875 (standalone speed control) in `_dev/experiments/REQ-875/` measures speech quality and recording length. Neither establishes backend performance. No candidate in any open UR covers the real comparison.

## Detailed Requirements

- Exercise the actual installed command on compatible Apple Silicon after a clean install and after upgrade or reinstall. Confirm which backend ran. Check automatic selection and a real unavailable or failing MLX case. Verify CPU compatibility without Apple dependencies.
- Use identical reviewed speech, a fixed eligible voice such as `DO_WORK_NARRATION_VOICES=af_heart`, and the same playback speed for each CPU/MLX pair. Force each backend for the timed runs to prevent a silent fallback from counting as a GPU result.
- Exercise `do-work narrate` at 1×, an intermediate speed such as 1.5× and the default 2×. Check playable MP3s, the voice and speed, and exact matching speech files. Verify the direct wrapper's WAV, MP3 and JSON contract. Compare pronunciation, sentence openings, names, numbers, pauses and audio quality by listening.
- Exercise `ai-report-narrate` on a fresh local report. Verify that the player and download address the new recording, speech matches the page and the file plays. Preserve the existing 2× path, with 1× synthesis and FFmpeg doubling the tempo. Check that automatic CPU fallback still supplies usable report audio.
- Record elapsed wall time and total user plus system CPU time including child processes. Compare repeated single narrations and separately repeat the workload with five narrations running at once. Keep the machine, cache conditions and background test load comparable. Record commands, inputs, backend evidence, environment, results and any checks that could not run. Distinguish processing time from the recording's duration.

## Constraints

Keep the checks in `skill-do-work` and exercise one shared installation. Keep hardware measurements independent of the test-runner changes. Coordinate by using comparable CPU accounting and stating the test load. No service or queue is needed to run the comparison. Keep recordings and report fixtures local. Preserve the user's working installation.

## Dependencies

Requires REQ-920 (install and upgrade shared Kokoro with MLX and CPU fallback) so the checks exercise the reproducible installation.

## Builder Guidance

See `narrate.go`, `narration_voices.go` and `report_narration.go` in the toolbox commands package. Use the existing CPU measurement approach in `_dev/tests/test-duration-log.sh` where useful. Use the reported percentages as a baseline and explain differences between machines. Record enough detail for a maintainer to repeat the measurement.

**Surface-cost:** N/A. These are verification and measurement steps.

## Red-Green Proof

**RED prompt/case:** Try to confirm both end-to-end paths and the reported CPU savings from a new checkout using the current narration tests and speed experiment.

**Why RED now:** The tests simulate audio generation and the timing experiment measures audio length. They cannot establish that the installed MLX path ran, played correctly or saved CPU.

**GREEN when:** Repeat the paired CPU/MLX benchmark with identical inputs. Provide measured CPU and wall times for the single and concurrent cases, verify the backend, and show that standalone playback, report playback, speech correspondence, quality and automatic fallback pass on the installed version. Investigate any loss of the measured advantage.

**Validation:** User confirmed

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens) covers backend identity and checking real behavior across command entry points.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers measurement commands and parity between fixtures and real execution. Both entries have partial family coverage, so targeted excerpts are unavailable.

## Full Context

See UR-260 (shared Kokoro narration) in `do-work/user-requests/UR-260/input.md` for the user’s words and repository clarification.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: Make the shared Kokoro installation reproducible with Apple MLX acceleration and automatic CPU fallback, preserving the existing local implementation and CLI contract. Add a repeatable installer, upgrade support, documentation and performance verification.*

## Implementation Summary

**Files changed:**
- `_dev/experiments/REQ-921/compare_backends.py` (new)
- `_dev/experiments/REQ-921/results.md` (new)
- `_dev/experiments/REQ-921/speech-text.txt` (new)

**What was done:** A repeatable comparison of speech on the processor and on the graphics chip for do-work narrate, its measured results, and a list for listening. Real checks of the installed speech command, of standalone narration and of report narration. The files are for maintainers and are not shipped.

## Decisions

- **D-01** The timed runs and most checks are not repeated after the merge, as the coordinator asked. The repair changes how the command reads its input, not how speech is made.
- **D-02** No speech-to-text run. `mlx-whisper`, which REQ-875 used, was not installed (only its models were cached).
  - Value: nothing extra was downloaded for a one-off check.
  - Risk: a lost sentence opening or a wrong number is found only by the listener.
- **D-03** For the report check I put Playwright's `chrome-headless-shell` on `PATH` as `chromium`. The publisher's playback check is the same, muted.
- **D-04** The five-at-once group ran twice per backend and was not repeated.
- **D-05** After the restart I recreated the lost listening files and added three short-text pairs, one generation at a time.

## Discovered Tasks

- `kokoro-say` splits text after "Dr." into two sentences (`Intl.Segmenter`), so there is a pause between "Dr." and the name. Both backends do this, and the splitting code predates the installer. impact-user-visible → report only
- The report publisher skips audio when headless Chrome is very slow on a loaded Mac. The reason it prints ("Narration playhead did not advance", "could not load the playback check") does not say that load can cause it. impact-negligible → report only
- A forced `mlx` run without MLX installed prints a Node stack trace around the plain message. impact-negligible → report only
- Homebrew's `ffprobe` on this Mac does not start (missing `libx265.216.dylib`). The speech setup uses its own FFmpeg and is not affected. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. The change adds three files in `_dev/experiments/REQ-921/` that do not ship.

Measured on this Mac with real speech: for one narration, MLX used 86 to 92 percent less processor time than the normal processor. For five narrations at once it used 82 percent less, but the whole group was only 10 percent faster. The user had reported 87 percent for one narration.

The builder checked for real: a clean installation, a second installation, an upgrade with the repaired installer, an installation without Apple parts, a blocked graphics chip, missing model files, standalone narration at three speeds, and report narration with both ways of speaking.

Open: nobody has listened to the recordings. Only a person can judge names, numbers, sentence openings and sound. The coordinator saved the recordings for the user outside Git. The real installation was not touched, so the check on it is also the user's step.

## Remediation

**Fix round 1** (`54577014a`, one file, no shipped file changed)

- F1 accepted and fixed: `_dev/experiments/REQ-921/results.md` now gives the command, the input, the installer version and the observed output of every other check (C1 to C8).
- C8, the report narration, was run again because the first round had no backend proof for it. With MLX the record shows `Kokoro backend mlx`. With the weights moved away it shows the retry on the CPU, then `Kokoro backend cpu`. Both runs made a working MP3 and a player.
- C1 to C7 quote the first round and were not repeated.
- The remarks that did not block are done too: two guesses removed, raw times added, one line about the user's own installation.
- The coordinator read the whole change. It answers the finding.
- Open at that time: nobody had listened to the recordings, so the request closed as `completed-with-issues`.
- Closed on 2026-12-26 after the run: the user listened to the 1× pair and said "checked the voices, they are good". No issue is left, so the status is now `completed`.

## Testing

**Tests run:**
- `bash _dev/tests/maintainer-verify.sh` on `4407d15a0`, which holds this change: exit 0, 1165 command-line tests, 320 s
- Real speech in scratch home folders: installation, reinstallation, upgrade, processor only, blocked graphics chip, missing model files; `do-work narrate` at 1×, 1.5× and 2×; `ai-report-narrate` with both ways of speaking. Every recording decoded completely, and every speech file equals its input.
- Focused: `kokoro-install-behavior.sh` (13 of 13), `shipped-package-reference-contract.sh`, `audit-lockins.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** before this change nothing could force a way of speaking or measure processor time (`git grep KOKORO_BACKEND` found no test or experiment) → ✓ `compare_backends.py` ran to the end and wrote the results.

**New tests added:** none. The comparison is a script for maintainers, not a part of the automatic tests.

**Not tested:** how the recordings sound. Nobody has listened to them.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (medium). Verdict: request changes. One blocking finding, accepted.

- F1: the commands in `results.md` repeat only the timing. For the other checks (report narration, the three output forms, the fallback) the commands, the input, the installer version and the proof of the backend are missing. The request asks for them.

The numbers are right. The reviewer recomputed every median and percentage, and a stand-in program proved that the processor time of all child processes is counted, also for five at once.

Not blocking: a guess about the length of the user's text, an explanation of the pauses that the table cannot prove, and three extra pairs without their raw wall times.

Nobody has listened to the recordings. The report says so. Only the user can do that.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `e3fe7e418d11f1b31fb4548236e1ebcc2fdf6bc8`
- Target revision: `053a509a1a8fa875eecafffb96422e2be41e6b16`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt, do-work/calibration-log.tsv
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt, do-work/calibration-log.tsv
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt, do-work/calibration-log.tsv
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt, do-work/calibration-log.tsv
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt, do-work/calibration-log.tsv
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt, do-work/calibration-log.tsv

## Heavy Verification Result

- **Target revision:** `053a509a1a8fa875eecafffb96422e2be41e6b16`
- **Execution revision:** `4407d15a0b1986cc833a97aa9e6241fda915de80`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 76 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 291 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 41 s, disposition `executed`.
- `updater` — exit 0, not skipped, 52 s, disposition `executed`.
- `installer` — exit 0, not skipped, 55 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T20:01:50Z to 2026-12-26T20:48:09Z: 46m 19s total, 46m 19s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 46m 18s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 46m 18s, outcome success.
