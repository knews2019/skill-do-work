---
id: REQ-784
title: 'Release guard judges every merge of a REQ, not only the last one'
status: claimed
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

## Full Context

See `do-work/user-requests/UR-205/input.md` for complete verbatim input.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28513 tokens, `slugged: partial`. Matches `guard-on-one-entry-path` and `declared-module-is-shipped` (both about this release guard).

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: F1 (the release guard refuses a REQ whose last merge adds only maintainer files), quoted in UR-205*
