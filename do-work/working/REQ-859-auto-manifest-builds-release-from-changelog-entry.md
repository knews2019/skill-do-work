---
id: REQ-859
title: 'finalize --auto-manifest builds the release part from a changelog-entry file'
status: claimed
created_at: 2026-12-08T10:52:39Z
user_request: UR-237
domain: backend
prime_files: [_dev/primes/prime-releases.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
required_lessons: [_dev/primes/lessons-releases.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-858, REQ-860]
batch: retro-fixes-2026-12-08
claimed_at: 2026-12-08T11:58:56Z
---
# finalize --auto-manifest Builds the Release Part From a Changelog-Entry File

## What

Let the CLI build a release's payloads (VERSION bump, every mirror, the changelog insertion, checksums) from one changelog-entry file, so a release no longer needs a hand-built release-manifest JSON.

## Prior Implementation

REQ-801 (coordinated runs finalize with `finalize --auto-manifest`) made auto-manifest fill the finalization half and recorded: "Auto-manifest does not cover release payloads. It takes `--release-manifest <path>` only, and no CLI command builds a release manifest." The payloads came from `_dev/coordinated-runs/helpers/prep-payloads.py`, which REQ-850 (removing the parallel run instructions, commit `274f46df`) deleted with that folder. Read the current code, not this summary.

## Detailed Requirements

The user chose this from the UR-236 run retrospective on 2026-12-08:

> Release payload tooling

and picked its shape:

> CLI builds it (Recommended): finalize --auto-manifest takes a changelog-entry file and builds the release part itself. Value: the CLI already discovers mirrors and validates, so nothing is hardcoded. Risk: a medium Go change in the release path.

Evidence from the UR-236 run: all three releases (0.342.4 to 0.342.6) used `prep-payloads.py` copied out of a stale checkout. That script hardcodes the mirror list (`skills/do-work/VERSION`, `skills/do-work/actions/version.md`, `skills/do-work/CHANGELOG.md`) and the changelog insertion anchor (the last archive bullet line), so it breaks when either changes.

### Capturer's notes, not the user's words

- Code: `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (flags at about `:42-45`), release planning and mirror discovery in `internal/publication/release.go`, eligibility in `internal/finalization/finalization_release_guard.go`.
- A possible shape: `--changelog-entry <file>` whose heading `## X.Y.Z — Title (date)` names the new version; the CLI reads the live VERSION, refuses a version that is not the next patch or minor, finds mirrors and the insertion point itself, and writes the payload files beside the emitted manifest. The builder decides the exact flags and records them in `## Decisions`.
- Keep `--release-manifest` working: a hand-built manifest stays valid (`actions/work-finalization-reference.md` Step 8 item 5).
- Update the prose that tells the orchestrator to author release payloads: `actions/work-finalization-reference.md` Step 8 item 5, `actions/work-reference.md` → **Changelog Entry Procedure (Step 9)**, and `_dev/primes/prime-releases.md` if it names the procedure.

## Red-Green Proof

**RED prompt/case:** A Go test in `internal/finalization/` calls `finalize --auto-manifest REQ-NNN --transition complete --terminal-status completed … --changelog-entry <entry.md> --emit <out>` on a fixture repository with VERSION, its mirrors and a CHANGELOG.
**Why RED now:** The flag does not exist, so the command refuses with a usage finding.
**GREEN when:** The emitted manifest carries a release part whose targets and changelogs cover VERSION, every mirror and both changelogs with correct old/new payload checksums, and finalizing with it settles `cleanup_complete`; a wrong version in the heading is refused with a typed finding.
**Validation:** Inferred during capture.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-237/input.md` for complete verbatim input.
