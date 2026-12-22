---
id: REQ-873
title: 'Addendum: keep AI report narration matched to the current page'
status: claimed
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: go ahead and capture it upstream*
