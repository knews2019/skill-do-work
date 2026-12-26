---
id: REQ-924
title: 'Addendum: repairs for the voice installer and clear speech errors'
status: claimed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
addendum_to: REQ-920
domain: general
prime_files: [_dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-922, REQ-923, REQ-925, REQ-926, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:41:44Z
---
# Addendum: Repairs for the Voice Installer and Clear Speech Errors

## What

Close the three review findings that REQ-920 (Install and upgrade shared Kokoro with Apple MLX and CPU fallback) left open, and let an error of the speech program show its cause.

## Why

The installer can delete a folder of the user, break a working command and replace the fast voice by the slow one. Each case is rare. When speech fails, the user sees a long block of program text or no cause at all.

## Prior Implementation

REQ-920 is archived in `do-work/archive/UR-260/` and was released in 0.385.0 (`b448fd470`). It added `skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs`. This script installs, updates and repairs `kokoro-say` under `~/.local/share/kokoro`. It uses Apple MLX where that works and the CPU as fallback. `_dev/tests/kokoro-install-behavior.sh` tests it with 13 cases in scratch home folders. The request closed as `completed-with-issues`: the check of its one repair round accepted three new findings, F8, F10 and F11. The release note of 0.385.0 warns about F8.

## Detailed Requirements

- **F8.** The clean-up of the installer removes only temporary folders that the installer made itself. Today it takes every folder `~/.local/share/kokoro.install-*` for its own, so a folder of the user such as `kokoro.install-backup` is deleted.
- **F10.** A `kokoro-say` command that reaches the script through a second link, for example inside `node_modules`, still works after an update. Today that link breaks. The same place writes the fixed temporary name `.kokoro-say.new`.
- **F11.** When the audio encoder lies outside the installation and `FFMPEG` names it, the test of the old version uses it too. Today that test does not see it. Without `uv`, a working MLX version is then replaced by the CPU version.
- **Errors of the speech program.** An error of `kokoro-say`, for example an invalid voice, shows its message without the source text of a library before it. Today about 80 KB of library source come first.
- **Errors in a narration.** When `kokoro-say` fails inside `do-work narrate`, the result names the cause that `kokoro-say` gave. Today it says only "kokoro-say failed or was interrupted using <voice>". The code is in `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go`.
- The release note says that the known problem of 0.385.0 is repaired.

## Constraints

- Every test uses a scratch home folder. No test changes `~/.local/share/kokoro`, `~/.local/bin/kokoro-say` or `~/Music/Kokoro` of the person who runs it.
- Nothing is played aloud.
- The user asked for the capture only. Nothing is built by it.

## Dependencies

No prerequisite request. No queued candidate in any UR shares this root cause.

## Builder Guidance

The review of REQ-920 proposed one repair for each finding. F8: accept only names with a process id and the six random characters. F10: keep the link only when it names the script directly. F11: keep `FFMPEG` for the test of the old version. These are proposals, not requirements. An error message can hold a path or a secret, so keep the existing rules of narration for what it leaves out.

## Red-Green Proof

**RED prompt/case:** New cases in `_dev/tests/kokoro-install-behavior.sh`, each in a scratch home folder. (1) A folder `kokoro.install-backup` with one file beside the installation, then an update. (2) A `kokoro-say` command that reaches the script through a second link, then an update. (3) An MLX installation, an encoder outside it that `FFMPEG` names, no `uv` on `PATH`, then an update. For the errors: (4) `kokoro-say --voice no_such_voice`, and (5) a test in `narrate_test.go` with a stand-in `kokoro-say` that fails with a message.
**Why RED now:** (1) The folder is gone. (2) The command no longer starts. (3) The installation speaks on the CPU. (4) The output is about 80 KB long. (5) The narration result does not hold the message.
**GREEN when:** (1) The folder and its file are still there. (2) The command still speaks. (3) The working MLX version is not replaced by the CPU version. (4) The output is short and ends with the message. (5) The narration result holds the message of the stand-in.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 4 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`. F8, F10 and F11 are in the Review section of REQ-920. The long error output is in its Discovered Tasks.
- **Verbatim claim:** "**The voice installer and its errors** (REQ-920, F8, F10, F11). It deletes any folder `~/.local/share/kokoro.install-*`. A `kokoro-say` link through a second link inside `node_modules` breaks with the update. An encoder named by `FFMPEG` is not seen when the old version is tested, so without uv a working MLX is replaced by the CPU version. An error of `kokoro-say` comes after about 80 KB of library source, and `narrate.go` hides the cause."
- **Verdict:** Accept. The user asked to capture this point.
- **Evidence:** The second reviewer of REQ-920 showed F8, F10 and F11, and the coordinator accepted them. The builder of REQ-920 saw the long error output in a real run. The message in `narrate.go` was read on 0.385.1.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. Its prime governs `narrate.go`.

## Full Context

See `do-work/user-requests/UR-261/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*
