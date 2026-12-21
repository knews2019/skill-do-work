---
id: REQ-870
title: 'Generate voice narration for ai-report'
status: completed
route: C
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go, skills/do-work-toolbox/actions/ai-report.md, skills/do-work-toolbox/actions/ai-report-reference.md, skills/do-work-toolbox/actions/ai-report-gallery-generate-reference.md, skills/do-work-toolbox/docs/ai-report-kit/skeleton.html, skills/do-work-toolbox/docs/ai-report-kit/presentation.js, skills/do-work-toolbox/docs/ai-report-guide.md, skills/do-work-toolbox/docs/ai-report-second-opinion-prompt.md, docs/product-requirements/ai-reports.md]
estimate:
  p50_active_minutes: 55
  confidence: medium
  calculated_at: 2026-12-21T19:08:35Z
  basis:
    - Route C
    - 9-file write set
    - 2 new files
    - 2 subsystems involved
    - 4 acceptance criteria
    - browser evidence
    - cross-route regression gates
    - full-suite verification
created_at: 2026-12-21T18:54:41Z
user_request: UR-245
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
claimed_at: 2026-12-21T19:08:15Z
planning_at: 2026-12-21T19:09:15Z
dispatch_at: 2026-12-21T19:11:24Z
builder_handback_at: 2026-12-21T19:20:08Z
integration_at: 2026-12-21T19:20:27Z
review_at: 2026-12-21T19:26:05Z
remediation_at: 2026-12-21T19:28:12Z
commit: acc572635f91fd6ae3e4a008c85c8242802202df
kb_status: pending
re_review_at: 2026-12-21T19:35:06Z
heavy_verified_at: 2026-12-21T19:42:50Z
heavy_verified_revision: acc572635f91fd6ae3e4a008c85c8242802202df
completed_at: 2026-12-21T19:42:54Z
release_at: 2026-12-21T19:42:54Z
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
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens) covers publication, process ownership and alternate writers. Its family coverage is partial.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Share one local renderer across report writers, publish only fresh MP3s and verify portable playback and text-only fallback.
- [x] **[APPLY]:** Added the CLI renderer, page-specific publishing, kit controls, author instructions and tests in scope.
- [x] **[UNIFY]:** Verified the diff and the files below. Go formatting, vet, JavaScript syntax, reference checks and diff hygiene passed. No debug artifacts.

*Source: ai-report should also have voice generated*

---

## Triage

**Route: C** - Complex

**Reasoning:** Narration connects report authoring, a local speech renderer and portable HTML playback. All report writers must handle missing audio.

## Plan

1. Add `generate-report-narration` to the Go toolbox commands. Resolve local Kokoro, pass reviewed stdin with fixed Heart/1.25/MP3 arguments, check exit and `outputPath`, `speechSpeed`, `durationSeconds`. Publish a fresh bundle asset exclusively. Return its relative `changes[].path` or explain the skip in `findings[]`.
2. Connect the report action, reference, gallery writer and user guide before render checks and digest creation. Include a labeled responsive player and download only on success. Keep alternate pages within their publication boundaries and avoid stale narration.
3. Exercise discovery, stdin, failures, invalid output and collisions with a fake renderer. Check moved-bundle playback and download with real Kokoro, then verify the text-only fallback, Go checks and repository gates.

*Generated by Plan agent*

## Exploration

The toolbox registers handlers in `commands.go` and checks the exact set in `commands_test.go`. Use the launcher-only `ai-report-*` convention, existing owned-process runner and `rootedPublishInOwnedDirectory` for exclusive publication. Revisions and briefs share Step 6. Gallery generation pins the bundle before review. Both second-opinion modes share `secondOpinionPublication`, where the launcher can turn editor-written narration into a page-specific asset without giving the editor more permissions. The judge checks links, so separately play the MP3 and check the kit's deck shortcuts.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go` (modify) — register ai-report-narrate
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go` (modify) — verify the registered command
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (new) — render and publish reviewed narration
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` (new) — exercise Kokoro and report publication
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go` (modify) — reuse owned subprocess execution
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go` (modify) — narrate alternate pages at publication
- `skills/do-work-toolbox/actions/ai-report.md` (modify) — run narration before judgment and report the outcome
- `skills/do-work-toolbox/actions/ai-report-reference.md` (modify) — define voice authoring and fallback
- `skills/do-work-toolbox/actions/ai-report-gallery-generate-reference.md` (modify) — generate audio before sealing the candidate
- `skills/do-work-toolbox/docs/ai-report-kit/skeleton.html` (modify) — offer accessible player and download
- `skills/do-work-toolbox/docs/ai-report-kit/presentation.js` (modify) — protect player keyboard controls
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify) — explain listening and local setup
- `skills/do-work-toolbox/docs/ai-report-second-opinion-prompt.md` (modify) — request a fresh narration script for each rewritten story
- `docs/product-requirements/ai-reports.md` (modify) — record the listening and fallback contract

**Files I will NOT touch:** Existing reports, installed Kokoro, private renderer scripts, unrelated tools and inbox files.

**Acceptance criteria (restated from REQ):**
- [x] Pass reviewed plain speech to local Kokoro with Heart at 1.25× and publish valid output only.
- [x] Play and download from the moved bundle without autoplay, remote resources or a second speed adjustment.
- [x] Keep text usable and explain missing or failed narration without stale links.
- [x] Give each newly generated story its own narration and document setup.

## Pre-Flight

**Git:** The four existing untracked inbox suggestions are unrelated and excluded.
**Tests baseline:** The focused toolbox tests passed. The ordinary full repository gate runs after integration.
**Dependencies:** Go, Node 22 and kokoro-say were available. The separate FFmpeg executable was present but could not load a library. A local probe returned a 6.15 second MP3 at 1.25×.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (new)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go` (modified)
- `skills/do-work-toolbox/actions/ai-report.md` (modified)
- `skills/do-work-toolbox/actions/ai-report-reference.md` (modified)
- `skills/do-work-toolbox/actions/ai-report-gallery-generate-reference.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-kit/skeleton.html` (modified)
- `skills/do-work-toolbox/docs/ai-report-kit/presentation.js` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-second-opinion-prompt.md` (modified)
- `docs/product-requirements/ai-reports.md` (modified)

**What was done:** The report writer feeds a short, reviewed script to the local Kokoro renderer. Each new story can carry its own MP3, player and download link. Failed renders leave the page readable and report a skip. Integrated `5008abea..acc57263` across both merges.

The final merge also removes the suggested retry commands from skip warnings. Each backend’s text summary now reports the recording or skip reason from its own structured result. Tests cover both output modes.

**File review:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go` — register ai-report-narrate.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go` — verify the registered command.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` — render and publish reviewed narration.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go` — exercise Kokoro and report publication.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go` — reuse owned subprocess execution.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go` — narrate alternate pages at publication.
- `skills/do-work-toolbox/actions/ai-report.md` — run narration before judgment and report the outcome.
- `skills/do-work-toolbox/actions/ai-report-reference.md` — define voice authoring and fallback.
- `skills/do-work-toolbox/actions/ai-report-gallery-generate-reference.md` — generate audio before sealing the candidate.
- `skills/do-work-toolbox/docs/ai-report-kit/skeleton.html` — offer accessible player and download.
- `skills/do-work-toolbox/docs/ai-report-kit/presentation.js` — protect player keyboard controls.
- `skills/do-work-toolbox/docs/ai-report-guide.md` — explain listening and local setup.
- `skills/do-work-toolbox/docs/ai-report-second-opinion-prompt.md` — request a fresh narration script for each rewritten story.
- `docs/product-requirements/ai-reports.md` — record the listening and fallback contract.

## Decisions

- **D-01 (DECIDE & STATE)** The helper limits synthesis to ten minutes so a stalled local renderer cannot indefinitely hold up the report. It checks JSON and the MP3 header after any ID3 tag. Kokoro owns decoding.
- **D-02 (DECIDE & STATE)** Each verified alternate uses its own staging identifier in a prefixed filename. A missing or ambiguous script skips synthesis. This keeps the original story and earlier alternates playable without linking stale audio.

- **D-03 (DECIDE & STATE)** Used the launcher-only `ai-report-narrate` naming convention and a bundle-root `narration.mp3`. This uses the existing directory and works after moving it.
- **D-04 (DECIDE & STATE)** Open the MP3 separately if a local browser ignores the download attribute. Chrome otherwise navigated away from the report. The link still downloads directly over HTTP.

## Qualification

The qualification and scope checks passed for `5008abea..7b40c9e4` and again for the cumulative `5008abea..acc57263`. All 14 files matched scope. Both static reference warnings are false positives. The toolbox registry calls `handleAIReportNarrate`, the shared second-opinion publisher calls `publishReportNarration`, and the Go runner discovers and executes the new tests by name. The action and gallery writer consume the current result before attaching the player's relative links. The alternate text report reads only the changes and warnings for its own backend.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` with `GOFLAGS=-p=2` at `acc57263`, plus `go test -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands -count=1 -run 'Test(HandlersRegisterCanonicalToolboxCommands|ReportNarration|AIReportNarrat|ReportImagePublishes|SecondOpinionSessionPrepare)'` and the real narration checks below.

**Result:** Passed. The deciding full run took 384 s (385 s including the timing wrapper, exit 0). Contract checks passed. The board module ran 447 tests in 35 s and the CLI ran 1,214 in 290 s. Both ran uncached. The slowest CLI file finished in 25.86 s under the unchanged 30 s limit. The focused probe passed in 3.874 s. All three advance records were satisfied. The separate 14.78 s feature example also passed the render check and played offline from a new directory.

**Repository gate diagnostics on the first attempt** (`7b40c9e4`)

- `bash _dev/tests/maintainer-verify.sh` exited 1 in 216 s. All three diagnostics were accumulated per-file times above the 30 s limit. The queue module passed 447 tests in 24 s. The CLI module ran 1,214 tests in 136 s.
- Isolated runs used `bash _dev/tests/run-go-tests-with-budget.sh skills/do-work/tools/do-work-cli ./internal/<package> [-short] -run '^(<test names from the file>)$'`. The 27 tests from lifecycleadvance/run_scope_capacity_test.go took 31.19 s alone (exit 1, 40.54 s in the gate). With -short, the 17 tests from gittransaction/exact_commit_test.go took 30.66 s alone (exit 1, 33.07 s in the gate) and the 21 from finalization/finalization_req499_test.go took 25.19 s alone (exit 0, 32.19 s in the gate). Two failed in isolation, so no additional full run on the superseded revision. Independent review required a new merge and a fresh gate.

**Red-green validation**

- Before implementation the primary command was unknown, the registration and publication tests failed, and alternate writers left a script or copied controls in the page. After implementation all four new `TestReportNarration…` cases and the updated exact registry test passed.
- The uncached toolbox package passed in 99.800 s. The initial race run failed with a truncated diagnostic. The full uncached race rerun passed in 75.277 s, leaving the initial cause undetermined. Go vet, Windows vet, gofmt, Node syntax, shipped reference and diff checks passed.
- The additional review assertions failed on bare retry suggestions and missing narration output in text mode before remediation. The corrected writer reports each page’s audio or skip reason and leaves the retry commands empty.
- Exercised the report kit and CLI in a temporary repository with a reviewed account of REQ-869. The fixture covered the published commands and kit directly. Local Kokoro produced a 17.26 s Heart MP3 at 1.25×. The Mac’s standalone FFmpeg tools lacked libx265.216, so afconvert independently decoded the audio and Chrome played it. No change to the installed renderer.
- Moved the folder to a path containing a space. Verified no autoplay, native play/pause and seek without deck navigation, normal playback speed, relative sources, no network requests and no horizontal overflow in light and dark themes at 320, 390 and 1440 px. Chrome opened the local MP3 in a separate tab for Save As. The HTTP download matched byte for byte. All four render captures passed.
- Missing and failing (exit 22) renderers left readable pages and emitted the skip warning. A verified second opinion published a distinct 5.99 s recording, passed the render check and preserved the original recording byte for byte.
- After the fix, an extra Go test overlay with two simulated publishers and one excluded backend passed in 1.56 s. Only the first summary line showed an MP3. Only the second had a skip reason. The excluded backend had neither.

**Heavy verification plan**
- Range: `5008abeae3d60fa806f7cb2b1ff4fbfdd0de64b0..acc572635f91fd6ae3e4a008c85c8242802202df`
  - `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` for changes in `skills/do-work/tools/do-work-cli`
  - `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` for changes in `skills`
  - `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` for changes in `skills/do-work/tools/do-work-cli`
  - `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` for changes in `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Review

**Overall: 78%** | 2026-12-21T19:25:12Z

| Dimension | Score |
|-----------|-------|
| Requirements | 75% |
| Code Quality | 87% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Partial |

**Important findings** on `7b40c9e4`

- The skip warning advertised bare retry commands. The primary one returned TOOLBOX-USAGE and exit 2. A second-opinion retry could start a new page for the latest report. Clear both suggested commands — impact-user-visible → report only
- The second-opinion text summary omitted narration outcomes. A successfully published page could silently skip narration. Show each page’s recording path or skip reason — impact-user-visible → report only

**Minor findings:** None
**Acceptance:** Partial. The independent reviewer confirmed the retry problem and traced the omitted text to ExactTextOutput. The browser and synthesis checks passed.
**Restatement sweep:** Redefined report assets, player markup, gallery generation order and second-opinion output. No stale documentation found.
**Suggested testing:** 2 items. Verify empty recovery arrays and compare the narration outcomes of text and JSON for each alternate.
**Follow-ups created:** None (2 findings report only)

Both defects block approval and enter the same remediation attempt.

*Reviewed by review-work action*

## Remediation

Attempt one (`7b40c9e4`) produced the audio but the generic recovery commands could not reproduce a skip and the backend text renderer hid the outcome. Both errors reproduced in tests. Attempt two (`acc57263`) cleared both suggestions on the narration warning and showed only each backend’s own MP3 or skip evidence. The updated narration and second-opinion tests passed in 59.131 s. The same 14 files passed qualification over the cumulative range.

### Independent fix check

**Overall: 98%** | 2026-12-21T19:29:30Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None
**Minor findings:** None
**Acceptance:** Pass. The independent reviewer reproduced a primary skip with matching text and JSON reasons, empty retry arrays and exit 1. The alternate summary now reports each backend’s own recording or warning. Both original findings are resolved.
**Restatement sweep:** Checked report assets, player markup, gallery generation order and second-opinion output. No stale restatements.
**Suggested testing:** One mixed batch. The additional Go overlay test passed after the review.
**Follow-ups created:** None (0 findings report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked**
- Send reviewed speech through stdin. Use the same publication code for each writer and test the rendered MP3 after moving the folder.

**What didn't**
- In Chrome, a local download link opened the MP3 over the report. Opening it separately preserves the reader’s place and lets them use Save As.
- A custom text summary hid skip warnings that were present in JSON. Test both representations, including multi-page output.

**Worth knowing**
- Focused audio controls must receive Space and arrow keys before deck navigation. Check the slide and playhead together.

## Orientation

[MAP CHANGED] AI reports now have a local speech path through the toolbox CLI. Each new story can travel with its own recording. Readers can listen offline or save the MP3, and a missing renderer leaves a readable report with an explicit skip notice. The action, shell, release and CLI prime links still resolve.

## Heavy Verification Plan

- **Base revision:** `5008abeae3d60fa806f7cb2b1ff4fbfdd0de64b0`
- **Target revision:** `acc572635f91fd6ae3e4a008c85c8242802202df`
- **Lanes:**
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `skills/do-work-toolbox/actions/ai-report-gallery-generate-reference.md matched subtree skills`, `skills/do-work-toolbox/actions/ai-report-reference.md matched subtree skills`, `skills/do-work-toolbox/actions/ai-report.md matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-guide.md matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-kit/presentation.js matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-kit/skeleton.html matched subtree skills`, `skills/do-work-toolbox/docs/ai-report-second-opinion-prompt.md matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go matched subtree skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `acc572635f91fd6ae3e4a008c85c8242802202df`
- **Execution revision:** `acc572635f91fd6ae3e4a008c85c8242802202df`
- `do-work-cli-integrations` — exit 0, not skipped, 265 s, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 47 s, disposition `executed` (reason `fingerprint_uncertain`).
- `updater` — exit 0, not skipped, 85 s, disposition `executed` (reason `fingerprint_uncertain`).
- `installer` — exit 0, not skipped, 53 s, disposition `executed` (reason `fingerprint_uncertain`).

## Timing

Observed 2026-12-21T19:11:24Z to 2026-12-21T19:34:49Z: 23m 25s total, 20m 21s attributed across 4 events, 3m 04s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 10m 20s | 2 |
| verification-gate | 10m 01s | 2 |

Slowest stage: builder-work / builder worktree build, 8m 44s, outcome success.
Slowest command: verification-gate / maintainer verification, 6m 25s, exit 0, bash (2 argv tokens).
