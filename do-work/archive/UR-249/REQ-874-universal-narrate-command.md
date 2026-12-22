---
id: REQ-874
title: 'Add a universal narrate command to do-work-toolbox'
status: completed
commit: b62e47c626b730caf135f54a7dc76a47d352183b
heavy_verified_revision: b62e47c626b730caf135f54a7dc76a47d352183b
kb_status: pending
route: C
write_set: [skills/do-work-toolbox/actions/narrate.md, skills/do-work-toolbox/SKILL.md, skills/do-work-toolbox/actions/help.md, skills/do-work-toolbox/docs/ai-report-guide.md, README.md, _dev/tests/staged-skills-contract.sh, skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go]
estimate:
  p50_active_minutes: 55
  confidence: medium
  basis:
    - Route C
    - 10-file write set
    - 4 new files
    - 2 subsystems involved
    - 6 acceptance criteria
    - cross-route regression gates
    - full-suite verification
  calculated_at: 2026-12-22T16:14:10Z
created_at: 2026-12-22T16:03:27Z
user_request: UR-249
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
claimed_at: 2026-12-22T16:13:51Z
planning_at: 2026-12-22T16:16:30Z
dispatch_at: 2026-12-22T16:18:11Z
builder_handback_at: 2026-12-22T16:22:18Z
integration_at: 2026-12-22T16:22:29Z
review_at: 2026-12-22T16:24:14Z
heavy_verified_at: 2026-12-22T16:34:07Z
completed_at: 2026-12-22T16:34:08Z
release_at: 2026-12-22T16:34:08Z
---
# Add a Universal Narrate Command to Do-Work Toolbox

## What

Add `do-work-toolbox narrate` to turn supplied text, a Markdown file, a do-work request or an existing report into a standalone MP3. Return a link to the playable file and leave the source unchanged. For long documents, default to a short spoken summary like an AI report.

## Context

The user wants to listen to material without having to create an AI report. Reuse the local Kokoro speech generation introduced in REQ-870 (voice narration for AI reports). REQ-873 (keep narration matched to the current page) covers the report player. Keep automatic report narration working and make standalone narration available to other actions. Adding automatic voice to other commands is separate work.

## Open Questions

- [x] What should `do-work-toolbox narrate` put in the MP3 for a long document? → Create a short spoken summary by default, like an AI report. Some details will be left out.

## Answer Notes

On 2026-12-22 the user chose a short overview for long documents and accepted that it may omit details. This replaces the initial assumption of a full reading.

## Red-Green Proof

**RED prompt/case:** Ask `do-work-toolbox narrate notes.md` to read a long Markdown update in a project with no report. The update says the bridge opens Monday, the east gate stays closed, and gives several pages of construction history.

**Why RED now:** The toolbox has no standalone narration command. The existing `ai-report-narrate` helper requires an HTML report folder.

**GREEN when:** The command returns a working MP3 link without creating a report or editing the input. For the long update, the audio briefly explains when the bridge opens and which gate stays closed. It can leave out the construction history. Check the same standalone behavior with supplied text, a request and an existing report. If Kokoro is unavailable or fails, explain why no recording was made.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers routing the new toolbox action. Family coverage is partial.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens) covers recording publication and command results. Family coverage is partial.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers passing speech to the local renderer. Family coverage is partial.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]** Resolve the source and review speech in the toolbox action. Reuse a single Kokoro renderer for standalone and report audio.
- [x] **[APPLY]** Added a standalone narrate action and CLI. The action reviews one source and condenses long material. The CLI shares Kokoro synthesis with AI reports, verifies the MP3 and returns its absolute path.
- [x] **[UNIFY]** Checked the diff, formatting, Go vet and tests. Verified the files listed below against the scope and found no debug output.
*Source: add a universal narrate command to do-work-toolbox*

## Triage

**Route: C** - Complex

**Reasoning:** A new toolbox action resolves several input types and prepares concise speech. The CLI must generate an independent recording without changing the existing AI report workflow.

## Plan

1. Write failing toolbox command tests for dispatch, prepared speech, a playable independent MP3, source preservation and missing or broken synthesis. Confirm failure without a standalone command.
2. Share Kokoro synthesis and audio checks with report narration. Add a stdin command that reports the new recording path on success and a safe reason on failure. Preserve both report player workflows. Run focused Go tests, formatting and vet.
3. Add the narrate action, routing and help. Resolve all four kinds of input as data and condense long material by default. Check the bridge update, plain text, a request and an existing report with real local speech and unchanged inputs. Run review and repository verification.

*Generated by Plan agent*

## Exploration

The toolbox router supplies next-step discovery. The menu and staged package check list actions separately. The CLI registers the toolbox handler map, whose count is tested. Reuse the report renderer, speech constraints and MP3 checks but keep report page publication separate. Kokoro returns the path of a local MP3. Exercise the four source forms in the action and use the fake renderer for command results and failure tests.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work-toolbox/actions/narrate.md` (new) — read one source and prepare reviewed speech
- `skills/do-work-toolbox/SKILL.md` (modify) — route narration
- `skills/do-work-toolbox/actions/help.md` (modify) — show the new command
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify) — explain listening without a new report
- `README.md` (modify) — give a standalone command example
- `_dev/tests/staged-skills-contract.sh` (modify) — check the installed action and launcher
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go` (modify) — register the CLI verb
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go` (modify) — check command inventory
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (new) — generate and validate a local recording
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (modify) — share rendering while preserving report publication
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go` (new) — cover standalone success and failure
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` (modify) — reuse the stdin harness and renderer fixture

**Files I will NOT touch:** Existing reports and recordings, installed Kokoro, report templates, other action triggers and project input documents.

**Acceptance criteria (restated from REQ):**
- [x] Resolve supplied text, Markdown, a do-work request or an existing report.
- [x] Summarize long sources by default, keeping the Monday opening and east gate closure in the bridge example.
- [x] Return a link to a playable standalone MP3.
- [x] Keep sources unchanged and require no report generation.
- [x] Reuse Kokoro and preserve automatic report narration. Other actions can call the same command on demand.
- [x] Explain unavailable or failed synthesis without claiming a recording.

## Pre-Flight

**Git:** The claimed request is the only pre-existing local edit. The builder starts at `f5bcff3c`.
**Tests baseline:** Focused toolbox narration tests launched and passed. Both pre-build gates are satisfied.
**Dependencies:** Go and the local Kokoro wrapper are installed.

*Checked by work action*

## Decisions

**D-01 (DECIDE & STATE)** Link directly to the new recording created by Kokoro. This keeps standalone MP3s out of the project and avoids duplicating the audio. The renderer must use a unique path for each run.

**D-02 (DECIDE & STATE)** The action reads and summarizes each source. The reusable CLI takes only reviewed speech on stdin, so it never needs to open the source document or report page.

## Implementation Summary

**Files changed:**
- `README.md` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `skills/do-work-toolbox/SKILL.md` (modified)
- `skills/do-work-toolbox/actions/help.md` (modified)
- `skills/do-work-toolbox/actions/narrate.md` (new)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (new)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` (modified)

**What was done:** Added a standalone narrate action and CLI. The action reviews one source and condenses long material. The CLI shares Kokoro synthesis with AI reports, verifies the MP3 and returns its absolute path.

## Qualification

The range `28f26446..b62e47c6` implements the six acceptance points across all twelve declared paths. Both qualification and scope comparison passed. The one static reference warning concerns `narrate_test.go`. Go finds tests by naming convention, and the verbose run executed both new tests. The router selects the action, its launcher reaches the registered handler, and the success path names the validated recording. Only report publication changes a page. Repeated and failed runs, source integrity, the bridge summary and existing player behavior were exercised.

## Testing

**Tests run:** `go test -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands -count=1 -run 'Test(Narrate|HandlersRegister|ReportNarration|AIReportNarrat)'` with `DO_WORK_HEAVY_TESTS=1`. Go vet, gofmt, diff checks and the shipped package reference contract passed.

**Red-green validation:**
- The launcher returned `UNKNOWN-COMMAND` and exit 2 for the bridge speech before implementation. `TestNarrateReturnsEachNewMP3WithoutCreatingAReport` and `TestNarrateNeverLinksFailedOrStaleAudio` first failed with “narrate is not registered”. Both passed after registration and shared rendering. The final focused run took 14.306 seconds and included actual browser playback checks for moved and invalid report recordings.
- Exercised the action as the summarizing agent and used the real local Kokoro wrapper for each source. A 3,016-word Markdown fixture in a project with no report became a 2.90-second summary. Listening confirmed both the Monday opening and the east gate closure. The supplied sentence took 1.49 seconds, the request summary 12.24 seconds and the existing report summary 10.72 seconds.
- All four MP3s decoded with `afconvert`. Nine input files in the disposable project, including the report and its existing recording, matched by path and SHA-256 afterwards. The merged CLI returned the matching speech and audio using a test renderer. Missing and failing renderers exited nonzero with a reason, no link and no prior file.
- The standalone staged contract script refused to run outside its designated heavy lane. That lane is included in the verification plan below.

**Existing tests updated (cross-REQ impact):**
- Extended the canonical command list and shared the stdin harness and fake Kokoro fixture from REQ-870. Retained the report player checks from REQ-873.
- Extended the staged toolbox inventory and sibling launcher check from REQ-142 for the new action.

**Reviewer follow-up:** Exported both skills at `b62e47c6` into a disposable tree. With spaces in the suite, project, report and audio paths, the shipped launcher returned the exact MP3 path from a renderer fixture using the real report sample. The decoded recording matched, and the report file inventory and contents did too.

**Result:** The merged tree passed `bash _dev/tests/maintainer-verify.sh` with `GOFLAGS=-p=2` in 253 seconds. The command exited 0 after contracts, vet, lint, formatting, 447 board tests and 1,225 CLI tests. All test files met the time limit. Scope, focused testing and the repository gate are satisfied.

**Heavy verification plan:**
- Range: `28f264464a83e35f1dada3f40f624c884ebc0370..b62e47c626b730caf135f54a7dc76a47d352183b`
- `queue-kanban-javascript` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` for _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
- `queue-kanban-browser` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` for _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` for _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` for _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` for _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` for README.md matched exact path README.md

## Review

**Approve** — All six acceptance criteria passed on `28f26446..b62e47c6`. The standalone command returns an MP3 independently of report publication.

**Overall: 98%** | 2026-12-22T16:23:30Z

| Dimension | Score |
|---|---|
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Findings:** No blocking or minor findings. No follow-ups created.

**Acceptance:** The reviewer heard both constraints in the bridge recording, matched the nine source hashes and checked CLI refusal of blank input, markup and missing Kokoro. The two report workflows retained their playback checks.

**Restatement sweep:** Router, help, guide, launcher, command registration and renderer contracts agree. All twelve paths match scope. The documented Kokoro contract supplies a unique, decoded MP3 per invocation.

**Self-validation:** The action prepares speech using the selected source. Automated tests cover the CLI boundary. No new issue found.

## Lessons Learned

**What worked:** Testing the bridge summary with the closure at the end of the document made omissions audible. Comparing the complete project file list and hashes caught potential report or input edits.

**What didn't:** The original page command required a report directory and owned HTML updates. Calling it from a standalone action would have coupled audio to page publication.

**Worth knowing:** A report carries a copy of the recording. A standalone link points to the original Kokoro file, so keep that file at the returned path.

## Orientation

[MAP CHANGED] The toolbox can now narrate a source directly. Its new CLI command accepts reviewed speech on stdin. The report publisher uses the same local renderer and still owns the player and download. The four declared primes still resolve their links.

## Heavy Verification Plan

- **Base revision:** `28f264464a83e35f1dada3f40f624c884ebc0370`
- **Target revision:** `b62e47c626b730caf135f54a7dc76a47d352183b`
- **Lanes:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: `_dev/tests/staged-skills-contract.sh matched subtree _dev/tests`
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: `_dev/tests/staged-skills-contract.sh matched subtree _dev/tests`
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `_dev/tests/staged-skills-contract.sh matched subtree _dev/tests`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `_dev/tests/staged-skills-contract.sh matched subtree _dev/tests`, `skills/do-work-toolbox/SKILL.md matched subtree skills`, `skills/do-work-toolbox/actions/help.md matched subtree skills`, `skills/do-work-toolbox/actions/narrate.md matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-guide.md matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `_dev/tests/staged-skills-contract.sh matched subtree _dev/tests`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `README.md matched exact path README.md`, `_dev/tests/staged-skills-contract.sh matched subtree _dev/tests`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `b62e47c626b730caf135f54a7dc76a47d352183b`
- **Execution revision:** `b62e47c626b730caf135f54a7dc76a47d352183b`
- `queue-kanban-javascript` — exit 0, not skipped, 5 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 44 s, disposition `executed` (reason `fingerprint_uncertain`).
- `do-work-cli-integrations` — exit 0, not skipped, 203 s, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 31 s, disposition `executed` (reason `fingerprint_uncertain`).
- `updater` — exit 0, not skipped, 71 s, disposition `executed` (reason `fingerprint_uncertain`).
- `installer` — exit 0, not skipped, 40 s, disposition `executed` (reason `fingerprint_uncertain`).

## Timing

Observed 2026-12-22T16:18:11Z to 2026-12-22T16:26:55Z: 8m 44s total, 8m 20s attributed across 2 events, 24s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 4m 13s | 1 |
| builder-work | 4m 07s | 1 |

Slowest stage: builder-work / builder worktree build, 4m 07s, outcome success.
Slowest command: verification-gate / maintainer verification, 4m 13s, exit 0, bash (2 argv tokens).
