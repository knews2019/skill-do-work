---
id: REQ-870
title: 'Generate voice narration for ai-report'
status: claimed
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
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
- [ ] Pass reviewed plain speech to local Kokoro with Heart at 1.25× and publish valid output only.
- [ ] Play and download from the moved bundle without autoplay, remote resources or a second speed adjustment.
- [ ] Keep text usable and explain missing or failed narration without stale links.
- [ ] Give each newly generated story its own narration and document setup.

## Pre-Flight

**Git:** The four existing untracked inbox suggestions are unrelated and excluded.
**Tests baseline:** The focused toolbox tests passed. The ordinary full repository gate runs after integration.
**Dependencies:** Go, Node 22, FFmpeg and kokoro-say available. A local probe returned a 6.15 second MP3 at 1.25×.

## Dispatch

Work in /Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-870-ai-report-voice-narration on worktree-agent-REQ-870-ai-report-voice-narration. Builder owns only the six Go files under internal/toolboxcommands above. The orchestrator owns the disjoint writer/kit/documentation files and all queue state. Do not touch do-work/ at the checkout root or any other tree except your handback. Commit only your own Go files with a [REQ-870] prefix. Hand back the manifest, tests, lessons, decisions and discoveries to /Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-21-190954/REQ-870-handback.md.
