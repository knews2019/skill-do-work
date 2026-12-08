---
id: REQ-859
title: 'finalize --auto-manifest builds the release part from a changelog-entry file'
status: completed-with-issues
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
write_set: [skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go, skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go, skills/do-work/actions/work-finalization-reference.md, skills/do-work/actions/work-reference.md, _dev/tests/instruction-reading-volume.py]
route: B
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-08T12:01:49Z
  basis:
    - Route B
    - 8-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
dispatch_at: 2026-12-08T12:05:05Z
builder_handback_at: 2026-12-08T12:14:38Z
integration_at: 2026-12-08T12:14:38Z
review_at: 2026-12-08T12:21:33Z
remediation_at: 2026-12-08T12:27:44Z
re_review_at: 2026-12-08T12:31:35Z
commit: 0874ffc4be8da2cbf42f7ca2935ff4bc5c6bd47b
heavy_verified_at: 2026-12-08T12:51:37Z
heavy_verified_revision: aeea6e8402b05ce1ba0505e1b91150463bbb173c
completed_at: 2026-12-08T12:56:06Z
release_at: 2026-12-08T12:56:06Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-237/input.md` for complete verbatim input.

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and the request names the files, but the builder chooses the flag shape and must reuse the release planner's mirror discovery, so the existing patterns need exploration first.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Key files and patterns (paths under the CLI module are relative to its internal folder):

- **Auto-manifest command:** finalization/finalization_auto_manifest.go. Single-value flags sit in one map (lines 41-46) that already holds the release-manifest and emit flags; unknown flags are refused. The release-manifest value is copied to the manifest's release path and sets the release time (lines 192-196). The command never opens the release file. A dry run of the journal preparation (line 203) returns the planner's required commit paths.
- **Where the release file is read:** finalization/finalization_prepare.go builds the release plan only when a release-manifest path is set (line 215) and reads the release from that file (adoption at lines 389-452, which checks each payload checksum). So a release built in memory must be written to a file beside the emitted manifest.
- **Release types:** publication/publication_types.go holds the top-level manifest with operation release, the payload file type (source path and checksum), the version target, the changelog target (insertion anchor, entry key, entry title) and the release manifest (maintainer flag, old and new version, project-owned targets, required mirrors, targets, changelogs).
- **Planner:** publication/release.go. The exported plan builder validates version order, each target and each changelog (anchor must occur exactly once in the old bytes; entry key and title must be absent before and unique after) and refuses undeclared mirrors.
- **Mirror discovery:** publication/release_mirrors.go finds every tracked VERSION file, version.md current-version line and changelog copy still on the old version. Every function there is unexported, so reuse from the finalization package needs an exported wrapper.
- **Guard:** finalization/finalization_release_guard.go refuses a release with no shipped change. During the auto-manifest dry run with primary-commit provenance its allowlist holds only the extra paths.
- **Test fixtures:** finalization/finalization_auto_manifest_test.go has the emit-then-finalize test that reaches cleanup complete; its seed helper (in finalization_req499_test.go) builds a repository with only root VERSION and CHANGELOG. publication/release_mirrors_test.go builds a fixture with root and skills VERSION files, version.md, the module table and two changelogs. finalization_release_guard_test.go has a maintainer-suite seed.
- **This repository's release files:** root and skills VERSION files and the version.md line all read 0.342.6; the two changelogs are byte-identical; a new entry goes above the newest entry heading, at line 13.
- **Prose to update:** actions/work-finalization-reference.md Step 8 items 4 and 5 and Step 9; actions/work-reference.md, Changelog Entry Procedure and Commit and Metadata-Commit Procedure. The primes folder does not name the procedure. No CLI help text lists the auto-manifest flags.

Concern: the prime for the CLI does not mention finalize, so the builder reads the code and the lessons file entries about emit.

*Generated by Explore agent (claude-haiku-5-5), condensed by the coordinator*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modify) — new changelog-entry flag and release building
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modify) — the captured test pair
- `skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go` (modify) — exported mirror discovery for reuse
- `skills/do-work/actions/work-finalization-reference.md` (modify) — Step 8 wording
- `skills/do-work/actions/work-reference.md` (modify) — changelog and commit procedure wording
- `_dev/tests/instruction-reading-volume.py` (modify) — allows the old Step 8 line it pinned (added at hand-back, decision D-06)

**Files I will NOT touch:** the release guard, the finalizer's apply and journal code, the root and skills changelogs and version files (the coordinator owns the release), any other package of the CLI.

**Acceptance criteria (restated from REQ):**
- [ ] The auto-manifest command accepts one changelog-entry file and emits a manifest whose release part covers VERSION, every mirror and both changelogs with correct old and new payload checksums
- [ ] Finalizing with that emitted manifest settles cleanup complete
- [ ] A wrong version in the entry heading is refused with a typed finding
- [ ] The release-manifest flag still works with a hand-built manifest
- [ ] The prose that tells the orchestrator how to author release payloads names the new path

## Pre-Flight

**Git:** ✓ Main checkout clean outside `do-work/` at `6ea17c7b` (the REQ-860 merge)
**Tests baseline:** ✓ The focused probe (auto-manifest and release-mirror tests) passed before the build; no matching green gate record, so the full gate runs after the build
**Dependencies:** ✓ None added

*Checked by work action*

## Decisions

- **D-06 (scope, DECIDE & STATE, recorded by the coordinator from the hand-back):** the builder edited one file outside the declared list, the instruction-volume test, because it replays old action text and pinned the exact old wording of Step 8 item 4. The request requires that prose change, so the declaration was too narrow. Scope and the write set now include the file. The builder's other decisions (D-01 to D-08: flag name, refusal codes, patch or minor only, output folder beside the emit file, ownership classification) are in the hand-back.

## Implementation Summary

**Files changed:**
- `_dev/tests/instruction-reading-volume.py` (modified)
- `skills/do-work/actions/work-finalization-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go` (modified)

**What was done:** The auto-manifest command takes a changelog-entry file. It reads the live version, refuses a heading version that is not the next patch or minor, finds every version mirror and changelog copy through an exported wrapper around the planner's own discovery, writes old and new payload files and a release manifest into a folder beside the emit file, and points the emitted manifest at it. Both release flags together are refused, and a refusal removes the folder. Step 8 of the finalization reference and two procedures in the work reference now name the entry file as the normal path. Builder commit 54704bfe, merged in 3855b322 (range c58c4df3..3855b322). Built by claude-sonnet-5-5.

**Fix round 1 (2026-12-08, after the blind reviews):** fix commit `f414ab2e`, re-merged as `0874ffc4`. The merge range is now `c58c4df3..0874ffc4` (first pre kept). Each run now builds its payloads in a fresh folder `<emit>.release-<random>` and removes only that folder on refusal; a missing emit folder is refused, not created. A changelog entry on a fail transition is refused. An entry file with two release headings is refused, and the insertion anchor skips fenced code blocks. Ownership comes from the declared maintainer roots, not from the path spelling. The prose names the cases that need the hand-built manifest.

## Qualification

- **Mechanical gate:** `advance --diff-range c58c4df3..3855b322` returned `qualify` and `scope-drift` satisfied with no findings, after the Scope list gained the instruction-volume test (decision D-06).
- **Judgment:** I read the prose hunks in full and the Go diff by function. The command reuses the planner's mirror discovery through one exported wrapper instead of a second rule copy, writes its payloads beside the emit file, and removes them on refusal. The prose names the entry file as the normal path and keeps the hand-built manifest for a major bump or a lockfile payload.
- **Requirement trace:** release part built from one entry file: done. Wrong heading version refused with a typed finding: done (builder D-02). Release-manifest flag kept, both flags together refused: done. Prose in the finalization reference and the work reference updated; the releases prime only links the procedure and needed no edit (builder D-08).
- **Fix round 1 re-qualification:** the fix changes five files, all inside the declared Scope (`git diff --stat 3855b322..0874ffc4 -- skills _dev`). The mechanical qualify phase had already passed and `advance` no longer accepts a diff range at the test-gate phase, so the scope check for the fix is this manual comparison.

## Testing

- **Focused tests:** the probe `do-work/runs/work-2026-12-08-115857/REQ-859-probe.sh` (auto-manifest tests with the new changelog-entry cases, release-mirror tests, the two prose contracts) exited 0 when `advance` ran it at the test gate, on the tree that holds the fix round.
- **Repository gate:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 173 seconds at `aeea6e84`, a tip that contains the fix re-merge `0874ffc4`. It ran in the detached drain-head checkout; `advance` matched the saved record as `tested_implementation_match`. First gate run for this request, so gate passed on first try: yes.
- **Builder's focused tests:** not green on the first try in the first build; green on the first try in the fix round.

## Review

**Overall: 60%** | 2026-12-08T12:55:45Z

| Dimension | Score |
|-----------|-------|
| Requirements | 62% |
| Code Quality | 55% |
| Test Adequacy | 78% |
| Scope | 93% |
| Risk | Critical |
| Acceptance | Partial |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**

- F1 Refused builds can destroy existing payloads and leave an unusable manifest — impact-critical → coordinator-owned follow-up
- F2 The new flag can publish on a failure transition — impact-critical → coordinator-owned follow-up
- F3 The builder can insert an unchecked release or place the entry inside a code block — impact-critical → coordinator-owned follow-up
- F4 Consumer workspace files are classified as maintainer mirrors — impact-rule-change → report only
- F5 Generated payloads can stop recovery discovery — impact-user-visible → report only

**Minor findings:** F6 Line endings and mirror whitespace change — impact-user-visible → report only. F7 The procedure omits routing for unsupported entry-file cases — impact-user-visible → report only

**Acceptance:** Partial — local implementation and integration passed the named GREEN proof, with material failures reproduced in the built CLI.

**Restatement sweep:** redefined release payload authorship and `--auto-manifest` input and emission behavior. The stale or incomplete instructions are in `work-reference.md:725–733` and `work-finalization-reference.md:15`. The release prime already points to the procedure. The allow-list and historical changelogs describe baseline behavior.

**Suggested testing:** 3 items. Add regressions for F1–F5. Deployment unassessed, run the focused proof from the packaged CLI. Live acceptance unassessed, finalize a representative suite release in a disposable maintainer checkout.

**Follow-ups created:** None (caller-owned evidence-only review).

*Reviewed by review-work action*

**Second blind review (`claude-opus-5-5`, `do-work/runs/work-2026-12-08-115857/REQ-859-review-opus.md`):** APPROVE, 86%. It saw three of Sol's findings (second heading, release on a fail transition, ownership by path spelling) and rated them minor.

**Fix round and fix check:** fix commit `f414ab2e` addressed F1 to F4 and the prose of F7. Sol's check of only that fix (`do-work/runs/work-2026-12-08-115857/REQ-859-recheck-sol.md`): F1, F2 and F4 fixed; F3 partly fixed. Remaining finding: the fence scan toggles on any line that starts with three backticks or tildes, so a `~~~` line inside a backtick fence, a shorter closing run, a closing marker followed by text, or a fence indented by four spaces can still put the entry inside a code block or hide a second release heading (`finalization_auto_manifest.go:271`) — impact-user-visible → report only. Also: the prose does not say that the `--emit` folder must already exist — impact-user-visible → report only.

## Heavy Verification Plan

- **Base revision:** `c58c4df3aca740af52b338db09d8dc70543187a1`
- **Target revision:** `0874ffc4be8da2cbf42f7ca2935ff4bc5c6bd47b`
- **Lanes held for the drain at queue exhaustion:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: _dev/tests/instruction-reading-volume.py matched subtree _dev/tests
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: _dev/tests/instruction-reading-volume.py matched subtree _dev/tests
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: _dev/tests/instruction-reading-volume.py matched subtree _dev/tests; skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go matched subtree skills/do-work/tools/do-work-cli (and more)
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: _dev/tests/instruction-reading-volume.py matched subtree _dev/tests; skills/do-work/actions/work-finalization-reference.md matched subtree skills; skills/do-work/actions/work-reference.md matched subtree skills (and more)
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: _dev/tests/instruction-reading-volume.py matched subtree _dev/tests; skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go matched subtree skills/do-work/tools/do-work-cli (and more)
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: _dev/tests/instruction-reading-volume.py matched subtree _dev/tests; skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go matched subtree skills/do-work/tools/do-work-cli (and more)

## Heavy Verification Result

- **Target revision:** `0874ffc4be8da2cbf42f7ca2935ff4bc5c6bd47b`
- **Execution revision:** `aeea6e8402b05ce1ba0505e1b91150463bbb173c` (one drain for the whole run, in the detached drain-head checkout, 2026-12-08T12:51Z)
- `queue-kanban-javascript`: exit 0, 8 s, executed, not skipped
- `queue-kanban-browser`: exit 0, 68 s, executed, not skipped
- `do-work-cli-integrations`: exit 0, 118 s, executed, not skipped
- `staged-skills`: exit 0, 46 s, executed, not skipped
- `updater`: exit 0, 91 s, executed, not skipped
- `installer`: exit 0, 50 s, executed, not skipped

## Remediation

- **Attempt 1 (first build, merge `3855b322`):** the blind reviews found four real defects (a refused run deleted earlier payloads; a release on a fail transition; only the first heading checked and a fenced heading taken as anchor; ownership by path spelling).
- **Attempt 2 (the one fix round, commit `f414ab2e`, merge `0874ffc4`):** three defects fixed and confirmed by Sol. The fence scan is only partly fixed (unusual fences), impact-user-visible, report only.
- **Coordinator decision (DECIDE & STATE, 2026-12-08):** the run prompt says a new must-fix after the fix round holds the request, and I first held it with an open question. The run's stop condition requires an empty queue and forbids waiting for an answer, and the skill's own rule for a request that still fails after one remediation is `completed-with-issues` with only critical findings queued. I follow the skill's rule. The remaining finding is not critical, this repository's changelog cannot hit it, and the new flag produced releases 0.342.7 and 0.342.8 in this run without a problem. The maintainer can capture the fence finding with `do-work capture` if it deserves queue work. Open choice the maintainer may still want: remove the fence handling and refuse such changelogs instead.

## Lessons Learned

**What worked:** Reusing the release planner's own mirror discovery through one exported wrapper, so the builder and the planner cannot disagree about which files are mirrors. A fresh output folder per run removed the whole class of "a refusal deletes an earlier result".
**What didn't:** The first build deleted its output folder before validation and decided ownership from the path spelling. Adding code-block awareness to the heading scan opened a Markdown-parsing surface that one fix round could not close.
**Worth knowing:** `--emit` must point to an existing folder outside the repository. The entry file must hold exactly one release heading, and its title must not repeat in the body or in older changelog text. A reviewer that reproduces failures against the built CLI found what two approving reviews rated minor.

## Orientation

Now a release is built from one changelog entry file: `finalize --auto-manifest --changelog-entry` writes the version bump, every mirror, the changelog insertion and the checksums. It lives in the CLI's finalization package and in Step 8 and the Changelog Entry Procedure of the work action (`_dev/primes/prime-releases.md`).

## Timing

Observed 2026-12-08T12:05:05Z to 2026-12-08T12:14:38Z: 9m 33s total, 9m 33s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 9m 33s | 1 |

Slowest stage: builder-work / builder worktree build, 9m 33s, outcome success.
