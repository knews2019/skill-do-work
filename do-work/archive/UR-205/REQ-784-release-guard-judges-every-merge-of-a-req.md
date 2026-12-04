---
id: REQ-784
title: 'Release guard judges every merge of a REQ, not only the last one'
status: completed
created_at: 2026-12-04T09:01:00Z
user_request: UR-205
related: [REQ-785, REQ-786]
batch: ur-202-run-followups
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-04T09:13:09Z
write_set: [skills/do-work/tools/do-work-cli/internal/finalization/finalization_types.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go, skills/do-work/actions/work-reference.md, skills/do-work/actions/work-finalization-reference.md]
route: B
estimate:
  p50_active_minutes: 25
  confidence: medium
  basis:
  - Route B
  - 8-file write set
  - 2 subsystems involved
  - 6 acceptance criteria
  calculated_at: 2026-12-04T09:16:20Z
dispatch_at: 2026-12-04T09:19:44Z
builder_handback_at: 2026-12-04T09:37:24Z
integration_at: 2026-12-04T09:37:37Z
review_at: 2026-12-04T09:47:50Z
heavy_verified_at: 2026-12-04T09:48:06Z
heavy_verified_revision: 42198437504a590e3124e89f1dc855e85d71bd63
kb_status: pending
commit: 42198437504a590e3124e89f1dc855e85d71bd63
completed_at: 2026-12-04T09:48:41Z
release_at: 2026-12-04T09:48:41Z
---
# Release Guard Judges Every Merge of a REQ, Not Only the Last One

## What

When a REQ reaches main through more than one merge, finalizing it with its last merge and a release manifest must succeed whenever any of the REQ's own merges changed a shipped path. Today the release guard reads only the supplied commit's first-parent diff, so a last merge that adds only maintainer files is refused with `RELEASE-WITHOUT-SHIPPED-CHANGE`, even though an earlier merge of the same REQ shipped code.

## Context

- Verified in code: `releaseShippedChangeError` in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go` asks `implementationPathsForRelease` for the changed paths. Under `supplied_commit` provenance that function runs `git diff-tree <hash>^1 <hash>`, which is the last merge's own first-parent diff and nothing earlier.
- The `Manifest` struct (`internal/finalization/finalization_types.go`) carries only `implementation_hash`. Finalization has no record of the REQ's earlier merges or of the base it started from.
- Evidence: REQ-782 (claim and the board use the shared rules), decision D-10 in `do-work/archive/UR-203/REQ-782-claim-and-board-use-shared-rules.md`, and `do-work/runs/work-2026-12-03-222020/REQ-782-integration-report.md`. The first merge `9ccc9ef5` (base `1733b838`) carried every shipped change. The re-merge `c366ea2c` added only `_dev/tests/contracts/core-checks.sh`. Finalizing with `c366ea2c` was refused, so the integrator recorded `commit: 9ccc9ef5` while the heavy lanes verified `c366ea2c` (`heavy_verified_revision`). The archived `commit:` and the verified revision now differ only because of this guard.
- Two commits from other work (`899b36e7`, `3901cc9a`, both `do-work/` only) landed on main between the two merges. A plain `1733b838..c366ea2c` diff would include them.
- Impact: the integrator hit this refusal in a real run and had to hand-pick an older commit, so it is noticed in real use.

## Detailed Requirements

- When a REQ's implementation spans more than one merge, the release guard counts the changes of every merge that belongs to this REQ, from the base recorded at its first merge up to the supplied last merge.
- The release is allowed when any of those merges changes a path under a shipped root (other than release metadata), by the same shipped-root rule the guard uses today.
- The release is still refused with `RELEASE-WITHOUT-SHIPPED-CHANGE` when none of the REQ's merges changes a shipped path.
- Commits that belong to other work and landed on main between the REQ's merges never count toward this REQ's shipped change. A maintainer-only REQ must not pass the guard because someone else's shipped commit sits inside its range.
- The archived `commit:` can then be the last merge, the same revision the heavy lanes verified.
- A REQ with a single merge, and `primary_commit` provenance, behave exactly as today.

## Red-Green Proof

**RED prompt/case:** In a test repository that declares a versioned module in `suite/modules.tsv`: merge 1 of a REQ changes a file under the module source; an unrelated commit then lands on main; merge 2 of the same REQ changes only a file under `_dev/`. Finalize with `implementation_hash` = merge 2 and a release manifest.
**Why RED now:** the guard diffs only `merge2^1..merge2`, sees only the `_dev/` file, and refuses with `RELEASE-WITHOUT-SHIPPED-CHANGE`.
**GREEN when:** the same finalization passes the guard. Controls in the same test: a REQ whose merges all change only maintainer files is still refused; a maintainer-only REQ whose range contains another work's shipped commit is still refused; a single-merge REQ gives today's result.
**Validation:** Inferred during capture

## Constraints

- Key the rule on the condition (the REQ's own merges), never on a list of known file names or a REQ id.
- Keep one release guard. Do not add a second guard path that answers the same question differently.

## Dependencies

None. REQ-785 (closing a UR rewrites links to moved records) also touches finalization, but neither needs the other.

## Builder Guidance

- Decision recorded at capture (D-1): the guard judges the union of the REQ's own merges, not the plain range `<pre>..<last merge>`. The plain range was the first idea in the finding, but it counts other work's commits that land between the merges, which is the exact maintainer-only release the guard exists to stop (lesson family `guard-on-one-entry-path`, 0.305.17 to .23). If the builder finds that intervening commits cannot reach the range in practice, the plain range is acceptable with that reason written in the REQ.
- The builder chooses how finalization learns the REQ's earlier merges, for example a manifest field naming the base recorded at the first merge, or the earlier merge hashes. Refuse an input that is not an ancestor of the supplied hash on its first-parent line.
- If a manifest field is added, document it where the finalization manifest is described for integrators.
- Existing pins live in `internal/finalization/finalization_release_guard_test.go`.

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and the code area is known (`internal/finalization/`), but how finalization learns the REQ's earlier merges is an open design choice that touches the manifest, its validation, the auto-manifest flags and the integrator docs. One subsystem, no architecture change, so exploration without a separate plan.

**Planning:** Not required

## Decisions

- D-01 (DECIDE & STATE): finalization learns the earlier merges from a new optional manifest field `earlier_merge_hashes` (a list of commit hashes), not from a base commit. A base alone cannot tell the REQ's merges apart from other work that landed between them (here `899b36e7` and `3901cc9a`), so a base would bring back the plain-range problem capture's D-1 rejected. Value: the guard counts exactly the commits the integrator names, so other work in the range never counts. Risk: the integrator must list the earlier merges; leaving one out gives today's refusal, which is safe and reversible.
- D-02 (DECIDE & STATE): the guard reads each listed merge exactly as it reads the supplied hash today, by its own first-parent diff, and allows the release when any of those diffs (or the supplied hash's diff) changes a shipped path. The release-metadata check for `package.json` / `Cargo.toml` / `pyproject.toml` compares that path across the same commit that changed it (`commit^1` against `commit`). Value: one guard, one shipped-root rule, the same per-commit reading the existing pins cover. Risk: none beyond today's per-commit rule.
- D-03 (DECIDE & STATE): the manifest validator refuses `earlier_merge_hashes` unless every entry is 7 to 40 lowercase hex, resolves to a commit, is a different commit from `implementation_hash`, appears once, and lies on the first-parent line of `implementation_hash` (`git rev-list --first-parent <implementation_hash>` contains it). The field is refused under `primary_commit` provenance. Value: a commit from a merged side branch, or a commit that is not an ancestor, cannot be smuggled in; the builder guidance asked for this check. Risk: an integrator who merged a REQ twice by some other topology must finalize as today.
- D-04 (DECIDE & STATE): no check that a listed merge "belongs" to the REQ by its commit subject. The `[REQ-NNN]` subject prefix is a prose rule, and the standing ruling is no stamp code. The integrator's judgment names the merges; the first-parent check bounds the input. Value: no new parsing contract. Risk: an integrator could list another REQ's shipped merge; that is a judged-input error of the same kind as naming the wrong `implementation_hash` today.
- D-05 (DECIDE & STATE): `finalize --auto-manifest` gains a repeatable `--earlier-merge-hash <hash>` flag (one hash per flag, like `--extra-path`) that fills the field. Without it the field is reachable only by hand-built manifests, and integrators use `--auto-manifest`. Value: the fix is usable on the path integrators actually take. Risk: one more flag on a command that already has eleven.
- D-06 (DECIDE & STATE): the `RELEASE-WITHOUT-SHIPPED-CHANGE` message gains one clause telling an integrator whose REQ landed in more than one merge to name the earlier merges in `earlier_merge_hashes`. The refusal is where the REQ-782 integrator hit the problem. Value: the next integrator finds the field from the refusal. Risk: a longer message; no test matches the full text.
- D-07 (DECIDE & STATE): the integrator-facing documentation is `skills/do-work/actions/work-reference.md` (Commit & Metadata-Commit Procedure, the authoritative manifest description) plus the flag list in `skills/do-work/actions/work-finalization-reference.md` step 5. No other doc names the manifest fields.
- D-08 (DECIDE & STATE): the RED commit may add only the `EarlierMergeHashes` field declaration to `Manifest` (no behavior), so the new tests compile and fail on assertions rather than on a build error (lesson from REQ-625: take RED against a compiling stub).
- D-09 (DECIDE & STATE): new test names are fixed for the probe: `TestReleaseGuardCountsEveryListedMergeOfTheRequest` and `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine` in `finalization_release_guard_test.go`, and `TestFinalizeAutoManifestEmitsEarlierMergeHashes` in `finalization_auto_manifest_test.go`.

(D-10 to D-12 from the builder hand-back)

- D-10 (DECIDE & STATE): the guard passes each listed merge to the existing readers as a single-commit copy of the manifest (`implementation_hash` = that merge, no list), instead of adding a commit parameter to the release-metadata reader. The brief allowed "the commit, or an equivalent shape". Value: zero change to the two readers and to the existing exact-paths pin; the release-metadata check compares each path across the commit that changed it, by construction. Risk: none found; the copy carries the same provenance, so `primary_commit` takes today's path untouched.
- D-11 (DECIDE & STATE): the D-06 clause is pinned by the refused subtests of the new guard test (they assert the refusal contains `earlier_merge_hashes`). Value: the clause cannot be dropped silently. Risk: none; no other test matches the full refusal text.
- D-12 (DECIDE & STATE): the brief says the auto-manifest validation runs "through the same prepareManifestJournal core". In the code the field is validated by validateManifest, which both the manifest reader (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go`) and the auto-manifest handler (its existing call after the dry planner) already run; prepareManifestJournal does not call it. No second check was added either way. Value: one validator for both entry paths. Risk: none.

- D-13 (DECIDE & STATE, integrator): removed backticks around the field name, the flag and two Go type names in Scope and the Implementation Summary, because the qualify and scope-drift classifiers read backticked words as paths. Value: the gate passes without changing any claim. Risk: none.

<!-- D-XX counter: last used D-13. Next decision: D-14. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

**Required-lessons consult:** read `_dev/primes/lessons-releases.md` in full (both families: `canonical-link-outlives-its-target`, `manifest-ownership-vs-edit-content`). Consulted `do-work/lessons-index.md`: the only further matching row is `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (28513 tokens, `slugged: partial`, so it can only be taken bare and is over the 2000-token budget); its drop stays recorded below. Its two matching families were read by targeted grep anyway: `guard-on-one-entry-path` (0.305.31: a check on the payload is not a check on the cause; REQ-772: give the same answer as the other entry path by calling its helper) and `declared-module-is-shipped` (0.305.60: every declared module source is shipped). `_dev/primes/lessons-shell-commands.md` also carries `guard-on-one-entry-path` but its trigger is shipped shell, not Go; not selected. Archived REQs on the same files: REQ-617 (exact Git paths: whitespace is path identity, pin exact bytes), REQ-638 (call the base reader once), REQ-625 (RED against a compiling stub; probes name only the REQ's tests; backtick only real paths in Scope), REQ-658 (auto-manifest validates through the same `prepareManifestJournal` core; `--emit` stays required).

**Key code at main HEAD (`f692b31f`), all under `skills/do-work/tools/do-work-cli/internal/finalization/`:**

- `finalization_release_guard.go:28-71` `releaseShippedChangeError`: computes the shipped roots once (lines 29-48), then calls `implementationPathsForRelease` (line 50) and returns nil on the first path under a root, skipping release-metadata-only manifests (lines 54-68). The refusal text is line 70.
- `finalization_release_guard.go:78-119` `implementationPathsForRelease`: `primary_commit` reads pending changes filtered by `commit_paths` (79-100); `supplied_commit` runs `git diff-tree <hash>^1 <hash>` (101-107), or the root diff for an initial commit. This is the one place that reads only the last merge.
- `finalization_release_guard.go:123-150` `implementationIsReleaseMetadataOnly`: under `supplied_commit` it compares `ImplementationHash^1` with `ImplementationHash` (lines 132-138). For a path changed by an earlier merge it must compare that merge's own parent and tree, so it needs the commit as a parameter (D-02).
- `finalization_types.go:32-49` `Manifest`: `ImplementationHash` at line 46. The new field goes beside it as `EarlierMergeHashes []string` with JSON key `earlier_merge_hashes,omitempty` (omitempty keeps every existing manifest and journal byte-identical). Manifests decode with `DisallowUnknownFields` (`finalization_journal.go:32`, `:172`), so the field must exist before any manifest can carry it.
- `finalization_journal.go:46` `validateManifest`; the provenance switch is lines 75-89 (`primary_commit` forbids `implementation_hash` at 77-79; `supplied_commit` checks shape and calls `validateSuppliedCommit` at 81-86). `validateSuppliedCommit` (269-277) checks the hash resolves and is an ancestor of HEAD. The D-03 checks for `earlier_merge_hashes` belong in this switch.
- `finalization_prepare.go:154` is the only caller of `releaseShippedChangeError` (runs only when `release_manifest_path` is set).
- `finalization_auto_manifest.go:22-35` options struct, `:37-63` `parseAutoManifestArguments` (single-value map plus the repeatable `--extra-path` special case, which is the pattern for `--earlier-merge-hash`), `:76-99` `judgedInputProblem`, `:174-179` builds the `Manifest`.
- Tests: `finalization_release_guard_test.go:22` `commitTouching` (writes files and commits on the current branch), `:135` `TestReleaseGuardReadsAMergeByItsFirstParent` (the branch-and-merge fixture shape to copy). `finalization_auto_manifest_test.go:18` `autoManifestFixture`, `:37` `runAutoManifest`, `:69` the emit test to model on. Helpers `newFinalizationRepository` and `runFinalizationGit` are in `finalization_commands_test.go:251`, `:260`.
- Docs for integrators: `skills/do-work/actions/work-reference.md:730` (Commit & Metadata-Commit Procedure, names provenance and the auto-manifest inputs) and `skills/do-work/actions/work-finalization-reference.md:15` (the auto-manifest flag list).

**Real-world shape (REQ-782):** `git log --first-parent --format=%h c366ea2c -4` gives `c366ea2c 3901cc9a 899b36e7 9ccc9ef5`, so the first merge is on the last merge's first-parent line and the two intervening commits are other work. Listing `9ccc9ef5` and diffing each listed merge by its first parent counts REQ-782's shipped files and never `899b36e7` / `3901cc9a`.

**Seam with REQ-785 (link rewrites on lifecycle moves):** a transition's link rewrite is written by finalization itself, after the merges, into the finalization commit. Under `supplied_commit` the guard reads only committed merge diffs, so those rewrites never reach it; under `primary_commit` this REQ changes nothing. REQ-785 owns keeping its rewrites out of the `primary_commit` reading.

**Concerns:** none blocking. `finalization_release_guard.go` has no other caller of `implementationPathsForRelease` than the guard and `TestReleaseGuardPreservesExactSuppliedCommitPaths` (line 114), which calls it with a single-hash manifest and expects exactly one path; keep that call valid.

*Generated by pre-dispatch agent (exploration done inline; no subagent per the run guide)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_types.go` (modify) — add EarlierMergeHashes to Manifest
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go` (modify) — judge each listed merge and the supplied hash by its own first-parent diff; per-commit metadata check; refusal names the new field
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go` (modify) — validate the new field (shape, resolves, distinct, on the first-parent line of the supplied hash, refused under primary provenance)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modify) — repeatable earlier-merge-hash flag fills the field
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go` (modify) — guard and validation tests
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modify) — auto-manifest emits the field
- `skills/do-work/actions/work-reference.md` (modify) — document the field in the Commit & Metadata-Commit Procedure
- `skills/do-work/actions/work-finalization-reference.md` (modify) — add the flag to the step 5 flag list

**Files I will NOT touch:** `finalization_prepare.go` (the call site stays as is), `finalization_apply.go` and `internal/requeststate/` (the archived `commit:` is already the supplied hash; REQ-785 edits `finalization_apply.go`), `internal/releaseownership/` (the shipped-root rule is unchanged), `CHANGELOG.md`, `VERSION` and every `do-work/` path (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] When a REQ's implementation spans more than one merge, the release guard counts the changes of every merge that belongs to this REQ, up to the supplied last merge.
- [ ] The release is allowed when any of those merges changes a path under a shipped root (other than release metadata), by the same shipped-root rule as today.
- [ ] The release is still refused with `RELEASE-WITHOUT-SHIPPED-CHANGE` when none of the REQ's merges changes a shipped path.
- [ ] Commits from other work that landed on main between the REQ's merges never count; a maintainer-only REQ with another work's shipped commit inside its range is still refused.
- [ ] The archived `commit:` can be the last merge, the revision the heavy lanes verified.
- [ ] A single-merge REQ and `primary_commit` provenance behave exactly as today; an earlier merge that is not on the first-parent line of the supplied hash is refused.

## Full Context

See `do-work/user-requests/UR-205/input.md` for complete verbatim input.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28513 tokens, `slugged: partial`. Matches `guard-on-one-entry-path` and `declared-module-is-shipped` (both about this release guard).

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Give finalization the REQ's earlier merges as an explicit manifest list (D-01), read each by its first-parent diff through the existing single-commit reader (D-02), bound the list in the manifest validator (D-03), expose it on --auto-manifest (D-05), name it in the refusal (D-06), document it (D-07). (from the builder hand-back)
- [x] **[APPLY]:** RED commit aebae4e4 with three tests plus the bare manifest field; GREEN commit 7a042b7c with the four Go files and two docs. The guard reuses the two existing single-commit readers unchanged by handing them a single-commit manifest per listed merge (D-10). (from the builder hand-back)
- [x] **[UNIFY]:** Builder: git diff --stat main...HEAD lists exactly the eight Scope files (8 files, +256/-27); worktree status empty; git diff --check clean; go vet and gofmt clean; no debug output, no new dependencies. Integrator: re-read the full diff 7c9755f2..42198437, same eight files, no CHANGELOG or VERSION hunk. (from the builder hand-back, integrator re-check)

*Source: F1 (the release guard refuses a REQ whose last merge adds only maintainer files), quoted in UR-205*

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `f692b31f` (main HEAD, the UR-205 claim commit); only the three claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-091316/REQ-784-preflight-probe.sh`: 12 existing release-guard and finalization tests, 6.9s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (183s) at `f692b31f`, run by the coordinator from `.git/work-run-2026-12-04-091316/drain-head`, stage reuse off
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_types.go` (modified) — the manifest gains the optional list earlier_merge_hashes (omitempty, so existing manifests and journals keep their bytes)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go` (modified) — the guard splits a supplied_commit manifest into one single-commit manifest per listed earlier merge plus the supplied hash and reads each by its own first-parent diff with the unchanged readers; the refusal text adds a clause naming earlier_merge_hashes
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go` (modified) — the manifest validator refuses the field under primary_commit and, under supplied_commit, refuses an entry that is not 7-40 lowercase hex, does not resolve, is the supplied hash itself, repeats, or is not on the supplied hash's first-parent line
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified) — repeatable --earlier-merge-hash flag fills the field
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go` (modified) — added a merge-a-branch fixture helper, the four-case guard test and the six-case validation test
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified) — added the auto-manifest emission test
- `skills/do-work/actions/work-reference.md` (modified) — Commit & Metadata-Commit Procedure names the field and the per-merge reading
- `skills/do-work/actions/work-finalization-reference.md` (modified) — step 5 flag list names --earlier-merge-hash

**What was done:** A REQ that reached main in more than one merge can now finalize with its last merge and a release: the integrator lists the REQ's earlier merges in earlier_merge_hashes, and the release guard reads each listed merge by its own first-parent diff, so other work that landed between the merges never counts. A single-merge manifest and primary_commit take the old path unchanged.

Merged at `42198437` (range `7c9755f2..42198437`) from branch `worktree-agent-REQ-784-release-guard-judges-every-merge-of-a-req`, builder tip `7a042b7c` (RED `aebae4e4`).

## Discovered Tasks

(from the builder hand-back)

none

## Qualification

**Gate records:** `advance REQ-784 --diff-range 7c9755f2..42198437` reports `qualify` satisfied and `scope-drift` satisfied. The first call refused (`QUALIFY-CLAIMED-PATH-MISSING`, `SCOPE-DECLARED-NOT-TOUCHED`, `SCOPE-UNDECLARED-TOUCH`) because the classifier read backticked identifiers (the field name, the flag and two Go type names) in Scope and the Implementation Summary as paths; I removed those backticks in those two sections and changed nothing else (D-13).

**Requirement trace against the diff at `42198437`:**
- Every merge of the REQ counts: the guard in `finalization_release_guard.go` loops over the listed earlier merges, oldest first, then the supplied hash, and reads each by its own first-parent diff with the unchanged path reader. Pinned by the subtest shipped-first-merge-then-maintainer-only.
- Same shipped-root rule: the roots are computed once before the loop, and the metadata-only check runs per judged commit (D-02, D-10).
- Still refused when no merge ships: subtest all-merges-maintainer-only; the refusal keeps its code word and adds a clause naming earlier_merge_hashes (D-06, D-11).
- Other work never counts: only listed hashes are read, never a range; subtest other-work-shipped-between-merges puts a shipped commit between the merges and stays refused.
- Archived commit can be the last merge: the manifest still records the supplied hash; the field only widens what the guard reads.
- Single merge and primary_commit unchanged: with no list the guard gets the manifest itself (subtest single-merge-unchanged); the field is omitempty and primary_commit refuses it in `finalization_journal.go`. Off-line, unresolved, self, duplicate (short vs full form) and non-hex entries are refused by six validation subtests, each message naming the field.
- RED proof: I checked out RED `aebae4e4` in the builder worktree and ran the three new tests: all three failed (4 + 6 subtests plus the auto-manifest flag), then returned the worktree to `7a042b7c`, status clean.

**Scope:** declared the eight write-set files; touched exactly those eight (+256/-27). No debug output, no CHANGELOG or VERSION hunks. One fixture helper in the test file, named in the hand-back.

*Qualified by integrator*

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `42198437` in the detached drain-head checkout (stage reuse off, 1-minute load 3.17 at start); then `advance REQ-784 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-04-091316/REQ-784-probe.sh`
**Result:** ✓ Gate exit 0 in 187 s, first run, no retry. The probe asserts PASS for the three new tests; `advance` recorded the green gate (`green-gate` satisfied).

**Red-green validation:** *(tdd: true)*
- TestReleaseGuardCountsEveryListedMergeOfTheRequest: ✗ at RED `aebae4e4` (re-run by the integrator in the builder worktree: all four subtests failed; shipped-first-merge-then-maintainer-only was refused with RELEASE-WITHOUT-SHIPPED-CHANGE, the three refused cases lacked the field clause) → ✓ at `42198437`
- TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine: ✗ at RED (all six refusal subtests accepted the input) → ✓
- TestFinalizeAutoManifestEmitsEarlierMergeHashes: ✗ at RED (unknown finalize option for the new flag) → ✓

**New tests added:**
- TestReleaseGuardCountsEveryListedMergeOfTheRequest and TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine, with the fixture helper mergeBranchTouching, in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go`
- TestFinalizeAutoManifestEmitsEarlierMergeHashes in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go`

**Heavy verification plan:**
- Range: `7c9755f269f15c56f6ed29344cb6e59e07789ad2..42198437504a590e3124e89f1dc855e85d71bd63`
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the six finalization Go files matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — all eight changed files matched subtree `skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the six finalization Go files matched subtree `skills/do-work/tools/do-work-cli`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the six finalization Go files matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action (integrator)*

## Review

**Overall: 96%** | 2026-12-04T09:47:50Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Reviewer:** Gemini 4 Neon (thought level high) through a T3 delegate, read-only; full report at `do-work/runs/work-2026-12-04-091316/REQ-784-review.md`. Verdict Approve.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- M1 (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:193-202`): the auto-manifest handler runs the dry planner, and with it the release guard, before the manifest validator. An invalid earlier hash together with a release manifest therefore refuses with a release-guard code (UNVERIFIABLE or WITHOUT-SHIPPED-CHANGE) instead of FINALIZATION-AUTO-INPUT naming the field. Integrator check: confirmed in the code; it fails closed, because the validator still refuses before the emit and the manifest reader validates again before any guard run in `finalize --manifest`. The order predates this REQ. — impact-user-visible → report only
- M2 (`finalization_auto_manifest_test.go:169-190`, `finalization_release_guard_test.go:359-378`): the auto-manifest test passes one flag in a repo without a declared module and no round-trip; the validation test has no valid-hex-but-unresolved subtest and no earlier-merge release-metadata subtest. The reviewer covered all three with overlay tests that passed. — impact-negligible → report only

**Acceptance:** Pass — the reviewer ran the finalization package (ok, 66.9 s); a plain-range mutation overlay made the other-work-shipped-between-merges subtest fail (`expected RELEASE-WITHOUT-SHIPPED-CHANGE, got <nil>`), so that control is a real pin; an end-to-end overlay ran `finalize --auto-manifest` with two earlier hashes into `finalize --manifest` in a guarded repo and archived the last merge as `commit:`.
**Entry-path sweep:** one caller of the release guard (`finalization_prepare.go:154`); three callers of the manifest validator (manifest file reader, journal reader, auto-manifest handler); one validation path (builder D-12 confirmed by reviewer and integrator); a journal written before this field decodes under DisallowUnknownFields because the field is omitempty and absent.
**Anti-bloat:** 8/8 Scope files; 2 production helpers, 1 flag, 1 field, 1 test helper, 3 named tests; nothing the REQ did not name.
**Docs sweep:** the two doc edits sit where integrators read the manifest shape; no other file under `skills/` restates the one-commit rule.
**Integrator verification of the review:** I read the auto-manifest handler order for M1 and re-ran the RED commit myself (Qualification). Nothing rejected.
**Restatement sweep:** not run (not the wave's last integration)
**Suggested testing:** 2 items — the M2 subtests, and a real two-merge REQ finalized end to end → report only
**Follow-ups created:** None

*Reviewed by review-work action (Gemini reviewer), recorded by integrator*

## Heavy Verification Plan

- Base: `7c9755f269f15c56f6ed29344cb6e59e07789ad2`
- Target: `42198437504a590e3124e89f1dc855e85d71bd63`
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the six finalization Go files matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — all eight changed files matched subtree `skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the six finalization Go files matched subtree `skills/do-work/tools/do-work-cli`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the six finalization Go files matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `42198437504a590e3124e89f1dc855e85d71bd63`; execution revision `42198437504a590e3124e89f1dc855e85d71bd63` (detached drain-head checkout, `QUEUE_KANBAN_BROWSER` set by `heavy.sh`)
- do-work-cli-integrations: executed, exit 0, 120 s
- staged-skills: executed, exit 0, 53 s
- updater: executed, exit 0, 72 s
- installer: executed, exit 0, 36 s
- No lane skipped; no findings.

## Lessons Learned

**What worked:** Naming the REQ's own merges, instead of a base commit or a range, kept the guard to one reading rule: each listed merge goes through the same single-commit reader, so the existing pins still cover it (D-01, D-10). The reviewer's plain-range mutation overlay proved the other-work control subtest fails without the fix.

**What didn't:** The qualify and scope-drift classifiers again read backticked identifiers (a field name, a flag, Go type names) in Scope and the Implementation Summary as paths (D-13). The pre-dispatch Scope line should write identifiers without backticks.

**Worth knowing:** A guard that reads one commit judges one merge, and a REQ can land in several; a `<base>..<last>` range would credit other work between the merges. The auto-manifest handler runs the dry planner (and the release guard) before the manifest validator, so a bad judged input can surface as a guard refusal there (review M1, fails closed). Bullet added to `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` under `guard-on-one-entry-path`.

## Orientation

`internal/finalization/finalization_release_guard.go`: under supplied_commit the release guard reads the supplied hash and each hash in the manifest's earlier-merges list, each by its own first-parent diff; `finalization_journal.go` validates that list against the supplied hash's first-parent line.

## Timing

Observed 2026-12-04T09:14:17Z to 2026-12-04T09:48:10Z: 33m 53s total, 40m 29s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 17m 40s | 1 |
| review | 9m 46s | 1 |
| verification-gate | 9m 03s | 2 |
| planning | 2m 58s | 1 |
| exploration-preflight | 41s | 1 |
| handback-merge | 21s | 1 |

Slowest stage: builder-work / builder worktree build, 17m 40s, outcome success.
