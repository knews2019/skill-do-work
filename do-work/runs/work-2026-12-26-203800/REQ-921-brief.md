# Builder brief for REQ-921

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-921-verify-kokoro-narration-and-measure-mlx-savings`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-921-handback.md`
- Subject prefix of every commit: `[REQ-921] `
- Extra crew files to read: none
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-260/input.md`

## Notes from the coordinator
The user put this request first. Read `do-work/user-requests/UR-260/input.md` and the hand-back of REQ-920 (`do-work/runs/work-2026-12-26-203800/REQ-920-handback.md` in the main checkout) before you start.
**The working installation of the user is read-only for you.** Never write to, move, upgrade or delete anything in `~/.local/share/kokoro`, `~/.local/bin`, `~/Music/Kokoro`, `~/.claude`, `~/.codex` or a shell profile. Do not stop a process that you did not start. Install with the installer of REQ-920 into an isolated `HOME` in a scratch folder outside the repository, once from nothing, then once as an upgrade or reinstall over it, and measure there. "The installed version" in this request means that isolated installation. The step on the real installation belongs to the user; write the exact command for it in the hand-back.
This repository is public. Fixture texts and reports are made up. No home path, name, host name or recording goes into Git. Recordings stay in the scratch folder; delete the scratch installation at the end, and keep the MP3 files for listening until the coordinator has closed the request. Name their folder in the hand-back.
Put the comparison script, its input text and one results file under `_dev/experiments/REQ-921/`. It is a maintainer tool, so it must not ship. Keep it small: one script that runs the pairs, forces each backend, and prints a table with wall time and user plus system CPU time including child processes. State the CPU load of the machine before each group (`uptime`), because other builders and tests run on this Mac. Repeat single runs at least three times and take the median. Run the pairs alternately (CPU, MLX, CPU, MLX), so a change of the background load hits both. Run the group with five narrations at once only once or twice per backend, with short texts, because the user complains about CPU load from speech programs. Play nothing aloud.
You cannot listen. Do what a program can do: length, silence at the start and end, clipping, and a transcript with the speech-to-text tool that REQ-875 used in `_dev/experiments/REQ-875/`, when it is installed already. Compare the transcript with the text for names, numbers and sentence openings. Say clearly that a person has not listened, and leave a short listening list for the user (file, what to listen for). Never write that the sound is good.
Compare your numbers with the numbers of the user: CPU time 12.86 s to 1.69 s, wall time 11.03 s to 5.96 s. Explain a big difference (length of the text, load, cold or warm model). When the advantage is lost, look for the cause and report it. Do not change the speech program in this request, except for a small defect that makes a requirement of REQ-920 false; write such a repair down and commit it alone.
`ai-report-narrate` needs a fresh local report: make a small one in a scratch project. Check the player address, the download address, the speech text file next to the recording, and that the MP3 can be decoded from start to end.
When Metal does not work in your sandbox, say so at once in the hand-back, measure what you can, and leave the command that the coordinator can run.
Checks at the end, at the same time: `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/audit-lockins.sh`, and the installer test of REQ-920. End every background command with `< /dev/null`.

---

# The request (copy of the working file)

---
id: REQ-921
title: 'Verify standalone and report narration and measure MLX savings'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: Make the shared Kokoro installation reproducible with Apple MLX acceleration and automatic CPU fallback, preserving the existing local implementation and CLI contract. Add a repeatable installer, upgrade support, documentation and performance verification.*
