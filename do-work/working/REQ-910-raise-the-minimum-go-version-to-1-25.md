---
id: REQ-910
title: 'Raise the minimum Go version of the CLI from 1.24 to 1.25'
status: claimed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [_dev/primes/lessons-releases.md]
claimed_at: 2026-12-26T19:51:18Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T19:51:19Z
  basis:
    - Route A
    - 30-file write set
    - 6 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:51:19Z
---
# Raise the minimum Go version of the CLI from 1.24 to 1.25
## What
The package `internal/rootedfs` copies file functions that Go has had since version 1.25. Raise the minimum version, use the functions of Go, and delete the copy.

## Why
The board already needs Go 1.26, so almost no computer gains from the copy. A computer with an older Go uses the ready-made program from GitHub. The user agreed on 2026-12-25.

## Detailed Requirements
- Set `go 1.25.0` in the `go.mod` of `do-work-cli` and the matching version check in `do-work-cli.sh`.
- Replace every call of `rootedfs` with the method of `os.Root` and delete the package.
- Three tests expect a refusal when a parent folder is swapped during a write: `TestDownloadAtomicParentSwapCannotOverwriteOutsideTarget`, `TestArchiveFetchParentSwapCannotRedirectRegularReplacement` and `TestPrivateCopyParentSwapCannotRedirectPublicationOrCleanup`. With the functions of Go the write succeeds and lands in the folder that was opened first, never outside. Change the tests to prove exactly that.
- Update the Go version in the README, in `docs/product-requirements/core-cli.md` and in the tests `do-work-cli-launcher-behavior.sh` and `session-start-hook-behavior.sh`.

## Red-Green Proof
**RED prompt/case:** `grep "^go " skills/do-work/tools/do-work-cli/go.mod` and `ls skills/do-work/tools/do-work-cli/internal/rootedfs`

**Why RED now:** They show `go 1.24.0` and the copied package.

**GREEN when:** They show `go 1.25.0` and no such folder. With a fake Go 1.24 the launcher uses the ready-made program, and without one it says which version it needs. `go vet ./...` and all tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The ready-made programs exist on GitHub for the pushed releases, the newest is v0.355.3 of 2026-12-24 (checked on 2026-12-25). Before the release, check that the release job still publishes them.
- The changelog entry names the new minimum version.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. Two reviewers made the change in a copy: it built, and only the three named tests failed. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T6, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "`rootedfs`, a copy of Go 1.25 functions | 243 | **Yes needed:** drops Go 1.24. Check first that the release binaries are published"
- **Verdict:** Accept
- **Evidence:** v0.360.0: `go.mod` says `go 1.24.0`, the board says `go 1.26`, and `internal/rootedfs` is still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-898 (smaller record code) uses `rootedfs.ReadFile` in new places, so search for all calls again. No queued request changes the Go version.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-910-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding T6 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
