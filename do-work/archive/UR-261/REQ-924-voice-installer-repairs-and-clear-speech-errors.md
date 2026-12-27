---
id: REQ-924
title: 'Addendum: repairs for the voice installer and clear speech errors'
status: completed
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
route: B
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-26T23:41:53Z
  basis:
    - Route B
    - 6-file write set
    - 2 subsystems involved
    - 5 acceptance criteria
    - full-suite verification
write_set: [skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs, skills/do-work-toolbox/tools/kokoro-speech/bin/narrate.mjs, _dev/tests/kokoro-install-behavior.mjs, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go, docs/product-requirements/ai-reports.md, skills/do-work-toolbox/docs/ai-report-guide.md]
exploration_at: 2026-12-26T23:42:22Z
dispatch_at: 2026-12-26T23:42:36Z
builder_handback_at: 2026-12-26T23:50:55Z
integration_at: 2026-12-26T23:50:55Z
implementation_at: 2026-12-26T23:50:55Z
qualification_at: 2026-12-26T23:50:56Z
review_at: 2026-12-26T23:53:44Z
remediation_at: 2026-12-26T23:59:39Z
re_review_at: 2026-12-27T00:01:20Z
kb_status: pending
testing_at: 2026-12-27T00:11:54Z
commit: fb616a86dc7cd3bc6373e680066e1b13f477cb53
heavy_verified_at: 2026-12-27T00:15:19Z
heavy_verified_revision: 8706bd79899a811e4539f141e4169c94f786cf1c
completed_at: 2026-12-27T00:15:34Z
release_at: 2026-12-27T00:15:34Z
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
- [x] **[PLAN]:** The shell entry runs a Node fixture. Repair installer ownership and probes, catch wrapper errors, and pass a bounded safe cause through the Go process helper.
- [x] **[APPLY]:** The installer checks workspace identity, replaces indirect links atomically and honors an external encoder in the old probe. Narration forwards recognized causes only.
- [x] **[UNIFY]:** Checked the diff and focused tests for the files listed below. Reviewed installer and renderer paths, output handling, both test files and the requirements. Syntax, formatting, vet and focused race checks passed.
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*

## Triage

**Route: B** - Medium

**Reasoning:** The installer and narration command share the error path. Trace both before changing how errors reach the user.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

The shell entry runs a Node fixture. Repair installer ownership and probes, catch wrapper errors, and pass a bounded safe cause through the Go process helper.

## Scope

**Files I will touch:**
- `skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs` (modify)
- `skills/do-work-toolbox/tools/kokoro-speech/bin/narrate.mjs` (modify)
- `_dev/tests/kokoro-install-behavior.mjs` (modify)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go` (modify)
- `docs/product-requirements/ai-reports.md` (modify)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify after review)

**Acceptance criteria (restated from REQ):**
- [x] Keep user folders, direct and indirect commands, and working MLX with external FFMPEG.
- [x] Show concise speech errors and a safe narration cause.
- [x] Use scratch homes only and play no audio.

## Implementation Summary

**Files changed:**
- `_dev/tests/kokoro-install-behavior.mjs` (modified)
- `docs/product-requirements/ai-reports.md` (modified)
- `skills/do-work-toolbox/tools/kokoro-speech/bin/narrate.mjs` (modified)
- `skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)

**What was done:** The installer checks workspace identity, replaces indirect links atomically and honors an external encoder in the old probe. Narration forwards recognized causes only.

## Decisions

- D-01: Leave unmarked folders alone, even from older installers. Check an inode-bound marker. Only pass known short public errors through to keep scripts, paths and secrets private.
- D-02: An older live installer still owns its switch. If the installation is missing and a backup has no verifiable marker, report the path and leave the choice to the owner. Updated the setup guide.

## Qualification

Passed on `bf609eda1a105380336bd3724910fad624ad60fe..fb616a86dc7cd3bc6373e680066e1b13f477cb53`. The cumulative range includes the interrupted-close and retry changes from REQ-922 at add9551c6 and 99b4819ce. Reviewed separately. All eight installer and speech paths are declared. Help and JSON output moved inside the error handler.

## Testing

**Tests run:** Temporary homes, the shipped installer, wrapper and pinned library. Go tests Narrat, OwnedProcess and ReportImage passed with the race detector. Checked standalone and report speech errors, JavaScript syntax, go vet and a built CLI. No real voice installation, recording or playback.

**Result:** Passed. The shared gate `bash _dev/tests/maintainer-verify.sh` exited 0 at `8706bd79899a811e4539f141e4169c94f786cf1c`.

**Red-green validation:** Six failed installer cases went green, 20 of 20. Both cross-version cases then reproduced the review findings and all 22 passed after repair. The invalid voice now exits 1 with empty stdout and 17 bytes on stderr. Four Go assertions for missing error causes failed before the change and passed after it.

**Earlier attempts:** Shared gate at add9551c6 exited 1 on four time limits. All four isolated runs exited 0. At fb616a86d the hook-retry test exited 1 both in the suite and alone. After the repair the test and the full run at d2c2726ff exited 0. The final gate used GOFLAGS=-p=3 with the same limits. REQ-922 has the test names.

**Heavy verification plan:** See the selected lanes and commands below. The first run at add9551c6 returned 1 for a browser skip. With the Chrome path supplied, the browser group returned 0. The final run checks all selected groups again.

## Review

**Approve.** Independent review confirmed the original repairs, then showed that an older paused or interrupted installer could lose the active copy of user files. The recheck approved the two fixes. The 0.385.0 folder deletion issue is named in the release note.

## Remediation

The previous installer had no marker. Look for its running process before touching any workspace. If an old backup may be the only installation, show the path and leave it alone. Both cross-version cases passed in scratch homes.

## Lessons Learned

Separate the live process check from permission to remove a folder. An old installer has no marker and a copied folder may contain the marker of another inode. Bound stderr to 512 bytes and relay only recognized causes.

## Orientation

Voice updates keep user folders, indirect commands and working MLX. A missing installation with an unmarked backup stops with the recovery path. Speech errors are short and private diagnostics stay hidden.

## Heavy Verification Plan

- Base revision: `bf609eda1a105380336bd3724910fad624ad60fe`
- Target revision: `fb616a86dc7cd3bc6373e680066e1b13f477cb53`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 matching path. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 matching path. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 8 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 11 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 8 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 8 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests

## Discovered Tasks

- impact-negligible — The unchanged GPU test can report a tiny overlap. It timestamps exit after releasing the lock, and the system Python 3.9 clock differed across processes. The reviewer saw one 15 microsecond overlap on Python 3.15.2 too. Isolated repeats and the final run passed. Measure inside the locked section in future GPU test work. → report only

## Heavy Verification Result

- **Target revision:** `fb616a86dc7cd3bc6373e680066e1b13f477cb53`
- **Execution revision:** `8706bd79899a811e4539f141e4169c94f786cf1c`
- `queue-kanban-javascript` — exit 0, not skipped, 7 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 59 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 109 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed`.
- `updater` — exit 0, not skipped, 25 s, disposition `executed`.
- `installer` — exit 0, not skipped, 40 s, disposition `executed`.

## Timing

Observed 2026-12-26T23:42:36Z to 2026-12-26T23:50:55Z: 8m 19s total, 8m 19s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 8m 19s | 1 |

Slowest stage: builder-work / builder worktree build, 8m 19s, outcome success.
