---
id: REQ-873
title: 'Addendum: keep AI report narration matched to the current page'
status: completed
commit: 4e2f6ae518612c6d85657304b9ef7a5fd5386f68
heavy_verified_revision: 4e2f6ae518612c6d85657304b9ef7a5fd5386f68
kb_status: pending
route: C
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge_test.go, skills/do-work-toolbox/actions/ai-report.md, skills/do-work-toolbox/actions/ai-report-reference.md, skills/do-work-toolbox/docs/ai-report-kit/skeleton.html, skills/do-work-toolbox/docs/ai-report-guide.md]
estimate:
  p50_active_minutes: 65
  confidence: medium
  basis:
    - Route C
    - 10-file write set
    - 1 new files
    - 2 subsystems involved
    - 6 acceptance criteria
    - browser evidence
    - async lifecycle behavior
    - cross-route regression gates
    - full-suite verification
  calculated_at: 2026-12-22T14:27:18Z
created_at: 2026-12-22T14:09:00Z
user_request: UR-248
addendum_to: REQ-870
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
claimed_at: 2026-12-22T14:27:10Z
planning_at: 2026-12-22T14:29:29Z
dispatch_at: 2026-12-22T14:30:37Z
builder_handback_at: 2026-12-22T14:36:47Z
integration_at: 2026-12-22T14:36:55Z
review_at: 2026-12-22T14:39:28Z
heavy_verified_at: 2026-12-22T14:51:06Z
completed_at: 2026-12-22T14:51:23Z
release_at: 2026-12-22T14:51:23Z
---
# Addendum: Keep AI Report Narration Matched to the Current Page

## What

Make the report publisher responsible for narration controls on every new page. Readers should get exactly one player and download for that page’s recording, or a readable page with neither control and a clear reason for the skip.

## Prior Implementation

REQ-870 (voice narration for AI reports) shipped in 0.348.0, implementation `acc57263`, release `327b8255`. The Go helper in `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` already runs Kokoro and copies its MP3. Primary reports rely on the writer adding a block from the template. In `report_second_opinion.go`, the publisher removes copied players by matching exact comments. The browser check in `report_judge.go` tests link availability but can pass an unplayable file.

## Requirements

- Give the AI responsibility for the spoken text. Use one publisher rule for controls on primary pages, revisions, gallery candidates and second opinions. Prevent inherited players and downloads from surviving even when their comments are reformatted or missing. Preserve the original page’s recording.
- On success, the single labeled player and download must reference the same fresh, relative MP3. Preserve offline playback, no autoplay and normal playback speed.
- If narration is absent, fails or proves unplayable, preserve the text, omit the narration controls and report why. Use the existing browser check to verify actual playback when available. A successful file request alone cannot establish that a recording plays.
- Keep the existing Kokoro voice, speed and renderer. No new framework, dependency, decoder, installer, configuration or orphan-file cleanup.

## Red-Green Proof

**RED prompt/case:** In a second opinion, copy the prior player and download with the spaces removed from the surrounding HTML comments. Repeat with no markers. Try success and a missing renderer. Also give the browser check a served four-byte MP3 header with no playable frames.

**Why RED now:** The 0.348.0 review reproduced two players after successful synthesis and the original player after an audio skip. Both pages passed the judge. A four-byte file also passed while FFmpeg rejected it.

**GREEN when:** Add permanent regression tests for these three outcomes.

1. Fresh generation yields one player and one matching download. The existing browser check confirms the playhead advances on request and rejects a truncated MP3. Retain the offline smoke test after moving the bundle.
2. A rewrite with inherited controls and changed or missing comments plays only the new recording. The original recording is unchanged.
3. Missing or failing synthesis leaves readable text with zero narration controls or stale links and an explicit skip reason, including on a rewrite.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens) covers publication and alternate writers. Partial family coverage.
- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers alternate report writers and output rules. Partial family coverage.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens) covers prescribed report commands. Partial family coverage.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]** Centralize player replacement and confirm playback through the browser judge.
- [x] **[APPLY]** The Go publisher removes inherited narration, checks fresh audio and writes one matching player and download. The kit reserves a slot. The browser verifies that playback advances. Tests cover standalone pages, both rewrite paths, moved bundles, abnormal playback and the text-only fallback.
- [x] **[UNIFY]** Checked the diff, formatting, Go vet and tests. Verified the files listed below against the scope and found no debug output.

*Source: go ahead and capture it upstream*

## Triage

**Route: C** - Complex

**Reasoning:** A primary report, a rewrite and the browser judge must agree on which audio belongs to the page and whether it plays. Keep the existing renderer.

## Plan

1. Reproduce inherited players with compact or absent markers, missing and failed speech, a four-byte MP3 and playback after a move.
2. Centralize player replacement and text-only skips in the Go publisher. Keep original recordings, unrelated links, existing Kokoro settings and guarded writes. Leave the template an inert slot.
3. Reuse the browser judge to check a matching relative pair, label, speed, manual start and actual playhead advance. Run focused and repository gates.

*Generated by Plan agent*

## Exploration

The primary handler also serves revision and gallery. Native and session rewrites meet in secondOpinionPublication before backlink validation. Reuse visible HTML offsets and the gallery attribute parser to preserve examples, prose and other links. Guard index replacement against edits during rendering. The first wide/light judge pass supports awaited browser code. Use the existing heavy-only browser tests and isolate renderer fixtures from local browser discovery.

*Generated by Explore agent*

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (modify) Own controls, success and skip publication.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go` (modify) Use the shared rule before backlink checks and for newly named audio.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go` (modify) Check control pairing and actual playback.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` (modify) Cover primary, session and native publication and skips.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge_test.go` (modify) Exercise a moved report and a truncated recording in the browser.
- `skills/do-work-toolbox/actions/ai-report.md` (modify) Align creation and judging.
- `skills/do-work-toolbox/actions/ai-report-reference.md` (modify) Guide authors to supply speech alone.
- `skills/do-work-toolbox/docs/ai-report-kit/skeleton.html` (modify) Reserve a spot for the player.
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify) Explain playback checks and skips.

**Files I will NOT touch:** Published reports, original audio, installer, renderer, dependency files and unrelated writers.

**Acceptance criteria (restated from REQ):**

- [x] One publisher for primary reports, revisions, gallery candidates and both second-opinion flows.
- [x] Remove inherited controls with changed or absent markers. Keep original recordings.
- [x] Exactly one labeled player and matching relative download on success, manual start at normal speed and working offline playback.
- [x] Missing, failed and detected unplayable audio leave readable text, no stale controls and an explicit reason.
- [x] The browser must observe advancement and reject a served four-byte header.
- [x] Retain Kokoro, voice and speed. No new dependencies, configuration or orphan cleanup.

## Pre-Flight

At 0af7671e only queue records and the focused baseline had pending edits. The focused Go baseline launched and passed. Repository gate and preflight evidence were satisfied. The implementation uses the existing Go toolchain and browser.

## Decisions

D-01 — Use the existing browser protocol to simulate Play on a muted player, both before publication and during the judge. Preserve the renderer’s decoding check when Chromium is unavailable. Leave any occupied MP3 untouched and remove its controls from a new page.

## Implementation Summary

**Files changed:**
- `skills/do-work-toolbox/actions/ai-report-reference.md` (modified)
- `skills/do-work-toolbox/actions/ai-report.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-kit/skeleton.html` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go` (modified)

**What was done:** The Go publisher removes inherited narration, checks fresh audio and writes one matching player and download. The kit reserves a slot. The browser verifies that playback advances. Tests cover standalone pages, both rewrite paths, moved bundles, abnormal playback and the text-only fallback.

## Qualification

The first comparison saw the two path variables literally in Scope and its write set. Expanding those directories to the repository paths resolved the mismatch. All nine declared files match the diff. Qualification passed.

The correction at 4e2f6ae5 keeps linked MP3 evidence and literal examples. It matches downloads to copied player sources even before the player or without a download attribute. Both gates passed on the entire corrected range.

## Testing

**Tests run:** Go vet, focused publication and browser tests and the CLI with local Kokoro and Chrome. Used disposable bundles for all recordings.

**Red-green validation:**
- The old publisher failed eight rewrite cases with compact or absent markers and success, missing renderer, renderer failure or absent speech. The original judge accepted a served four-byte header, duplicated or mismatched controls, autoplay and a resolved play promise without movement. All now pass their expected outcomes.
- The REQ-870 primary test now expects index.html to gain the player on success and lose its controls on an occupied-target skip. The existing MP3 stays byte-identical. An edit during synthesis also survives.
- Independent review found an unrelated interview download lost, a quoted example edited and a matching stale link retained without its download attribute. TestReportNarrationPreservesEvidenceAndExamples failed all four cases before the correction.
- With DO_WORK_HEAVY_TESTS=1 the corrected focused browser and publication suite passed in 16.18 seconds, including opening a moved bundle offline via file URL. The judge rejects bad output and the publisher falls back to readable text.
- Kokoro rendered a 2.62-second recording using af_heart and speed 1.25. An actual moved revision kept its source interview and lost the stale link. The HTTP judge passed all four views.
- Stopped the superseded verification at 73652ca5 with exit 130 to verify the corrected merge.

**Result:** The corrected merge 4e2f6ae5 passed bash _dev/tests/maintainer-verify.sh with GOFLAGS=-p=2 in 248 seconds (exit 0). Contracts, 447 board and 1,223 CLI tests passed within file limits. The focused run was green.

**Heavy verification plan:**
- Range: `3446c23915902eaeab24b6dff52312c15e86aa9e..4e2f6ae518612c6d85657304b9ef7a5fd5386f68`
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` for skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` for skills/do-work-toolbox/actions/ai-report-reference.md matched subtree skills
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` for skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go matched subtree skills/do-work/tools/do-work-cli
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` for skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go matched subtree skills/do-work/tools/do-work-cli

## Review

**Initial verdict:** Changes required at 73652ca5. The original cleaner treated every MP3 download as narration, missed some copied links and changed a quoted example. All nine paths matched scope.

**Remediation:** Match the publisher's asset names and the source of a copied player. Read entire HTML tags so examples inside quoted attributes survive. The judge uses the same link selection. Independent recheck approved 4e2f6ae5. All 17 focused tests passed, including moved offline playback. Four separate CLI runs preserved the interview, quoted example and recording bytes. Both moved successful bundles passed the HTTP judge. No remaining blockers.

## Lessons Learned

**What worked:** The same playback probe tests the proposed controls and the rendered report. A simulated reader gesture starts the muted test without changing the report's autoplay behavior.

**What didn't:** Relying on exact markers left inherited controls on rewrites. Looking only for an MP3 extension and the download attribute removed source material.

**Worth knowing:** A fulfilled play promise can leave currentTime unchanged. Exercise a stalled player separately from a corrupt file.

## Orientation

Supply the reviewed speech to the report publisher. A new page gets a labeled player and a matching relative download when the recording succeeds. A failed or missing recording leaves readable text with the reason in the command result.

## Heavy Verification Plan

- **Base revision:** `3446c23915902eaeab24b6dff52312c15e86aa9e`
- **Target revision:** `4e2f6ae518612c6d85657304b9ef7a5fd5386f68`
- **Lanes:**
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `skills/do-work-toolbox/actions/ai-report-reference.md matched subtree skills`, `skills/do-work-toolbox/actions/ai-report.md matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-guide.md matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-kit/skeleton.html matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge_test.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `4e2f6ae518612c6d85657304b9ef7a5fd5386f68`
- **Execution revision:** `4e2f6ae518612c6d85657304b9ef7a5fd5386f68`
- `do-work-cli-integrations` — exit 0, not skipped, 205 s, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed` (reason `fingerprint_uncertain`).
- `updater` — exit 0, not skipped, 72 s, disposition `executed` (reason `fingerprint_uncertain`).
- `installer` — exit 0, not skipped, 40 s, disposition `executed` (reason `fingerprint_uncertain`).

## Timing

Observed 2026-12-22T14:30:37Z to 2026-12-22T14:43:54Z: 13m 17s total, 11m 23s attributed across 3 events, 1m 54s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 6m 10s | 1 |
| verification-gate | 5m 13s | 2 |

Slowest stage: builder-work / builder worktree build, 6m 10s, outcome success.
Slowest command: verification-gate / maintainer verification, 4m 08s, exit 0, bash (2 argv tokens).
