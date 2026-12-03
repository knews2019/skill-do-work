# Builder brief for REQ-781 — list and sweep stale run directories

Build REQ-781 in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-781-cleanup-lists-and-sweeps-stale-run-directories`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-781-cleanup-lists-and-sweeps-stale-run-directories`. The coordinator creates it from main HEAD immediately before dispatch.
- Read the current REQ from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-781-cleanup-lists-and-sweeps-stale-run-directories.md`. Follow its Detailed Requirements, Constraints, Red-Green Proof, Exploration, Scope and D-01–D-07. The verbatim source is C8 in `do-work/user-requests/UR-202/input.md`.
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-781-handback.md`.
- Before and after any command expected to run for more than a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-781-progress.log`.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. `_dev/primes/prime-action-files.md`, `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and the relevant CLI scoped command contract in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`.
3. The REQ's Exploration pointers and the archived `## Lessons Learned` sections for REQ-409 and REQ-432. These cover exact rooted inventory and guard order. For the dropped CLI satellite, use a targeted read of the `time-is-not-authorization` and `ignored-path-is-expendable` lesson bullets.

## Build and prove

**Commit 1 — RED, tests only.** Use the existing cleanup fixtures and the registered command for the user-facing proof. Set file and directory mtimes after writing the fixture. The four top-level tests have exact names. Start with assertions that compile on main, then add precise mutation-boundary subcases when the implementation exposes the needed seam.

- `TestCleanupReportsStaleRunsWithoutDeleting` — old runs A and C name archived stopped REQs, C has `Status: consumed  # note`, B names a queued REQ, and D names an archived stopped REQ with a real structural checkpoint claim. Check the paths, byte counts and eligibility reasons for A/C, held reasons for B/D, successful report-only exit, and on-disk preservation in a dry run and a normal call. Prove a one-way queue or working backlink also protects a run.
- `TestCleanupSweepsStaleRunsOnlyWithExplicitConsent` — repeat with `--sweep-stale-runs`, verify A/C gone and B/D intact, including a manifest and files in nested directories. Dry-run plus flag lists candidates without deleting. Exercise the clean tracked path and refusal of a mixed group, and verify `--commit` plus flag is refused.
- `TestCleanupRevalidatesStaleRunsBeforeDeletion` — use controlled mutations between plan and apply, such as a late checkpoint claim, a changed existing file or a new nested entry. The affected directory stays intact and a separate eligible run can still be swept. Exercise the failure where the filesystem inventory cannot be read safely. Use portable fixtures that still prove refusal under a privileged test runner.
- `TestCleanupKeepsPass4OutputWithoutStaleRuns` — pin existing Pass 4 output and exact-consumed behavior in the absence of stale candidates. Include controls for a recent nested edit, missing or REQ-less manifest, and unresolved ID. This compatibility control may already pass on RED.

Record the failing test output. The report test on base must fail for missing stale results. A compile error or an unknown test name does not prove RED.

**Commit 2 — GREEN, implementation and prose.** Add Pass 4's stale path inside `internal/cleanup`. Use the existing contained manifest read, typed request identities, checkpoint projection and stopped-status predicate. Evaluate age using an injectable clock and metadata from a rooted inventory. Sum regular-file logical sizes, including hidden files. Keep the existing exact-consumed status path and its reporting intact.

A stale candidate report is informational. Use the existing result model, with the run path in affected paths and the byte count and reason in evidence. Preserve success when the stale report is the only finding. Start deletion only for explicitly opted-in groups. Carry the exact run root and planned inventory into apply, including directory entries. A final check must rerun the same predicate on fresh inputs and detect newly tracked, replaced, added or missing paths. Preserve the existing clean-tracked transaction and wholly untracked non-rollback boundary. A refused group must leave its files in place and preserve independent results. Label partial scratch deletion truthfully if removal fails after a mutation.

Update Pass 4, its invocation and reporting/checklist restatements in `skills/do-work/actions/cleanup.md`, the linked cleanup guide and the one affected CLI scoped contract. Scope lists the owned files. Report additional paths only if the requirements need them. Leave work-item and deliverables behavior intact.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/cleanup/... ./internal/repositorymodel/...`, `go vet ./internal/cleanup/... ./internal/repositorymodel/...` and `gofmt -l` on the changed Go files. Rerun a 30-second per-file budget failure once under load and record both runs.
2. From the worktree root, run `bash _dev/tests/action-shell-blocks.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check`. Run the GREEN probe below with the worktree as the current directory and record its elapsed time and PASS lines.
3. Review the branch diff and the exact file list. Up to three builders share this run. The repository gate `_dev/tests/maintainer-verify.sh` belongs to the integrator.

Commit by exact path with a subject starting `[REQ-781]`. End both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Leave `VERSION`, changelogs, every other `do-work/` path and `/Users/t2/.claude/` outside your edits. Keep the branch local and hand the integrator the tip. Use the next available D-number for any open choice and continue unattended.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each change and its reason, or `none`.
- `## Red-green evidence` — RED failures and GREEN passes for the named tests and the probe.
- `## Verification` — commands, results, elapsed times and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the branch diff checks.
- `## Decisions` — D-08 onward, with DECIDE & STATE or ESCALATE and Value and Risk for escalations.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a short “What changes for an installed copy” paragraph.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

- REQ-777 may modify `internal/repositorymodel/repository_model.go` for the allocator. Keep REQ-781's edits in run-manifest and discovery evidence. Check both edits after integration. The retired-ID work may later supply new terminal evidence, while this REQ holds IDs missing from the current repository model.
- REQ-780 later edits `skills/do-work/actions/cleanup.md` to route work-item deletion to retire. Preserve both the route and Pass 4's scratch policy in their shared action sentences.
- The integrator chooses the patch version and writes the release files. Pre-flight passed nine named tests at `48498f1a` in 1.63 s. The GREEN probe intentionally fails at base because the four named tests have yet to be added.
- Pre-flight probe — `do-work/runs/work-2026-12-03-222020/REQ-781-preflight-probe.sh`.
- GREEN probe — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-781-probe.sh` for `-- --probe-file`.
