---
id: REQ-782
title: 'claim holds a gate-deferred parent behind its repair, and the board reads hidden edits by the cleanup rule'
status: completed
created_at: 2026-12-03T22:20:00Z
user_request: UR-203
related: [REQ-771, REQ-772]
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-kanban-board.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/worktree_dirty_parity_test.go, skills/do-work-board/tools/queue-kanban/verify.go, skills/do-work-board/tools/queue-kanban/verify_test.go]
claimed_at: 2026-12-03T23:00:48Z
dispatch_at: 2026-12-03T23:10:30Z
builder_handback_at: 2026-12-03T23:17:14Z
route: B
estimate:
  p50_active_minutes: 30
  confidence: medium
  basis:
  - Route B
  - 7-file write set
  - 1 new files
  - 2 subsystems involved
  - 6 acceptance criteria
  calculated_at: 2026-12-03T23:03:29Z
integration_at: 2026-12-04T01:14:59Z
review_at: 2026-12-04T01:30:51Z
commit: 9ccc9ef5d389fc0f76edf4f5befcb97b036907b5
heavy_verified_at: 2026-12-04T01:36:01Z
heavy_verified_revision: c366ea2c76fd5695138f9b8dd92df36ce4a9d8cd
kb_status: pending
completed_at: 2026-12-04T01:37:30Z
release_at: 2026-12-04T01:37:30Z
---
# Claim Holds a Gate-Deferred Parent Behind Its Repair, and the Board Reads Hidden Edits by the Cleanup Rule

## What

Two entry points still carry their own copy of a rule that UR-200 (simplifying queue-mode advance and cleanup) made shared. Make each one use the shared rule, so the copy disappears:

1. The standalone `claim` command lets `--provenance explicit-req` claim a `gate_deferred` parent whose repair is not done. `do-work run` selection already holds such a parent (REQ-771 (one scope rule for queue-mode advance), D-08: `dependenciesBinding := !explicit || gate_deferred`).
2. The Kanban board's dirt check (`worktreeHasUncommittedWork` in `skills/do-work-board/tools/queue-kanban/verify.go`) reads only `git status --porcelain`. It misses skip-worktree and assume-unchanged files, so the board can call a builder checkout clean while cleanup Pass 5 asks for consent (REQ-772 (cleanup decides hidden edits by index flag)).

## Detailed Requirements

- `claim` with `--provenance explicit-req` on a `gate_deferred` parent with an unmet dependency refuses with `CLAIM-DEPENDENCY-FAILED`, the same as a default claim. An explicit claim of a parent that is not gate-deferred keeps today's bypass (REQ-770 D-07 still holds).
- `claim` and selection decide "does this claim bind dependencies?" with one shared expression or function, not two copies.
- The board's dirt answer for a linked worktree matches cleanup's flag rule: a present or deleted file flagged assume-unchanged (`h`) or skip-worktree (`S`) counts as uncommitted work. A missing skip-worktree entry in a sparse checkout is not dirt.
- The board and the CLI are separate Go modules, so the board cannot import `internal/cleanup`. The builder picks how the board gets the one rule (for example calling the CLI, or a shared package both modules can import) and records the choice as a decision. A second hand-written copy of the flag rule needs a written reason and a test that fails when the two copies disagree.

## Constraints

- Fix by removing the copied rule, not by adding a third copy that happens to agree.
- Findings of the same family at other sites stay report only. This request closes the two named entry points and nothing wider. Review stays bounded to these two entry points.
- Keep `worktreeHasUncommittedWork`'s contract: an unanswered probe returns an error, never "clean".
- The board's owned worktree links stay not-dirt.
- Follow `_dev/primes/prime-kanban-board.md` for board versioning and build outputs.

## Red-Green Proof

- RED: a fixture REQ with `gate_deferred` and an unmet `depends_on` on its repair. `claim REQ-X --provenance explicit-req` succeeds today. GREEN: it refuses with `CLAIM-DEPENDENCY-FAILED`, and the REQ stays in `do-work/queue/`.
- RED: a linked builder worktree with `git update-index --assume-unchanged a.txt` and an edit to `a.txt`. The board's verify report calls the worktree clean today. GREEN: the report names the worktree as holding uncommitted work.
- Control: an explicit claim of a non-deferred parent with an unmet dependency still succeeds.
- Validation: Inferred during capture.

## Prior Implementation

- REQ-771 (one scope rule for queue-mode advance), archived at `do-work/archive/UR-200/`, release 0.335.4. Its D-08 made selection hold an explicitly named gate-deferred parent. Its Discovered Tasks recorded the `claim` gap as report only.
- REQ-772 (cleanup decides hidden edits by index flag), archived at `do-work/archive/UR-200/`, release 0.335.5. It added `cleanup.WorktreeDirtyPaths` (`internal/cleanup/worktree_lifecycle.go`) and shared it with the handoff survey. Its Discovered Tasks recorded the board's `verify.go` reader as report only.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (27553 tokens, `slugged: partial`): matches `guard-on-one-entry-path`, `cross-module-fact-handoff` and `canonical-worktree-cleanup`. The partial satellite is ineligible for a targeted frontmatter entry.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (9045 tokens, `slugged: partial`): matches `paired-predicate-drift` and `unknown-reads-as-clean`. The partial satellite is ineligible for a targeted frontmatter entry.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Reproduce the deferred claim through the registered handler. Exercise both worktree readers with the same real Git flag matrix and inject an index-read failure into board verify. Move the dependency predicate to the typed request record and consult index flags before the board returns clean. (from the builder hand-back)
- [x] **[APPLY]:** Commit the three test paths after observing RED (`1bdc16db`), then commit the four production paths after the focused probe passes (`83f736d9`). (from the builder hand-back)
- [x] **[UNIFY]:** Reviewed each of the seven changed files against `96acfe95..83f736d9`: 7 files, 317 insertions, 7 deletions; the file list matched Scope exactly; both commits carry the trailer; dependency checks keep their existing findings; flag reads use `--no-optional-locks`; no debug output or generated files. (from the builder hand-back)

*Source: the maintainer chose "One combined request" for the two report-only leftovers of UR-200; see UR-203.*

## Triage

**Route: B** - Medium

**Reasoning:** Both regressions have clear acceptance criteria. The shared claim predicate and the board's module boundary need exploration before the builder can make the targeted changes.

**Planning:** Not required

## Decisions

- **D-01** (DECIDE & STATE) Put `DependenciesBinding(explicit bool) bool` on the existing typed `requestmodel.RequestRecord`. Both validators already consume that record. Move REQ-771's `!explicit || record.GateDeferredValue == "true"` into the method and keep each caller's provenance comparison and findings local.
- **D-02** (DECIDE & STATE) Use a board twin of the flag predicate pinned by a byte-identical Git fixture matrix in both modules, following REQ-777. Cleanup owns the rule. The board's standalone binary supports arbitrary consumer repositories and can run without an installed CLI launcher. A CLI subprocess would add a runtime and version dependency, and a shared import would change how the separately shipped Go modules build. The parity probe requires both modules to pass the same fixtures and rejects differing fixture bytes.
- **D-03** (DECIDE & STATE) Follow cleanup's exact split: present `h`, `S` or `s` is dirt even when unchanged, missing `h` is dirt, and missing `S` or `s` is a sparse gap. Match the Git tag case and use `Lstat`. Keep the existing status/owned-link path and only consult flags before answering clean. A failed index read returns an error naming the read and checkout.
- **D-04** (DECIDE & STATE) Fix the GREEN probe names now: `TestClaimExplicitGateDeferredParentWaitsForRepair`, `TestWorktreeDirtyPathsMatchesHiddenFlagFixture`, `TestVerifyMatchesHiddenFlagFixture` and `TestVerifyReportsUnreadableWorktreeIndexFlags`.

(from the builder hand-back) No open builder decisions beyond D-01 to D-04 above.

Integrator decisions:
- D-05 (DECIDE & STATE): the builder-work timing span is not recorded. The builder handed back at 2026-12-03T23:17:14Z and `record-timing-event` ends a span when it is called, so a call at integration (2026-12-04T01:14Z) would log about two hours of wait as builder work.
- D-06 (DECIDE & STATE): the merge did not conflict with REQ-778's `verify.go` edit, so no hand resolution was needed. The CLI packages `cleanup`, `requestmodel`, `nextselection` and `requeststate` were rerun on the combined revision `9ccc9ef5` (exit 0, 23 s); the board package runs in the repository gate.
- D-07 (DECIDE & STATE, review finding M2 accepted): the requirement asks for "a test that fails when the two copies disagree", and the byte comparison of the two fixture blocks ran only in the run probe, which the gate never runs. Without it, editing one reader together with its own fixture would pass every test. The integrator added one condition-keyed check to `_dev/tests/contracts/core-checks.sh` on the builder branch (`06e4ce7d`): every `// <name>-fixture:begin` block in a Go file under `skills/` must appear in at least two files, once per file, byte-identical. It covers this REQ's `hidden-flag-fixture` and REQ-777's `retired-grammar-fixture` and `retired-id-fixture`. Mutation-checked: a one-row edit, a deleted twin and a missing end marker each fail it. Re-merged as `c366ea2c` with the same pre `1733b838`.
- D-09 (DECIDE & STATE): not recorded as timing events: the first gate at `9ccc9ef5` (2026-12-04T01:16:55Z, 162 s) and the Gemini review (01:17Z to about 01:24Z), because neither was recorded in the call that ended it. Recorded: the hand-back merge, the first heavy drain, the re-gate and the heavy re-drain, each in its ending call.
- D-10 (DECIDE & STATE): the recorded implementation commit is the first merge `9ccc9ef5`, not the re-merge `c366ea2c`. Finalization with `c366ea2c` was refused with `RELEASE-WITHOUT-SHIPPED-CHANGE`: the release guard diffs only `<hash>^1..<hash>`, and the re-merge adds only `_dev/tests/contracts/core-checks.sh` on top of the first merge. `9ccc9ef5` carries every shipped change of this REQ, and the archived `commit:` must equal the supplied hash. The D-07 contract check is in `c366ea2c`, the revision the re-gate and the heavy lanes verified (`heavy_verified_revision`).
- D-08 (DECIDE & STATE): the delta (32 lines of contract shell written by the integrator) is not sent to a second delegate reviewer; the guide allows one reviewer and the T3 rules say small review fixes take no new delegate. The re-gate, the mutation checks above and the re-drained heavy lanes are its evidence.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Read against main `07599cda`.

- `skills/do-work/tools/do-work-cli/internal/requeststate/state_commands.go:17–39` registers the command and leads to its planner. `internal/requeststate/state_plan.go:116–138` gates on provenance alone, so a deferred explicit claim skips graph validation. `internal/nextselection/next_selection.go:245–248,285–305` evaluates REQ-771 D-08 before the existing dependency exclusion switch. Both already operate on `internal/requestmodel/request_model.go:34,83,328`'s normalized `RequestRecord`. Move the binding predicate there and retain both diagnostic paths.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go:517–574` owns the worktree reader. `WorktreeDirtyPaths` filters owned links and wraps the status plus `ls-files -v -z` decision that the handoff survey already calls. The board's `skills/do-work-board/tools/queue-kanban/verify.go:1097–1146` can answer clean after status alone. Its classifier at `verify.go:1231–1239` already propagates an unanswered read and selects the uncommitted-work category when dirty.
- Test seams are `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go:65` for the established explicit control, `internal/requeststate/state_apply_test.go:21–39` for the claim command fixture, `internal/lifecycleadvance/run_scope_capacity_test.go:1246` for the existing selection hold, and `internal/cleanup/worktree_lifecycle_test.go:21–76,290–345` for real linked fixtures. Board `verify_test.go:862,936,1074` demonstrates dirty, clean and unanswered finished-worktree outcomes.
- The board prime documents direct binary use against arbitrary consumer roots at `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md:27`. Both modules build independently. D-02 preserves this contract and the board's counted write surfaces.
- Consulted the lessons index. Read the relevant bullets manually from both dropped satellites. The primary lessons are to share the claim predicate at the typed record, pin the portable board's rule against the canonical reader, and distinguish an unanswered worktree probe from a clean one. Read the archived Lessons Learned for REQ-505, REQ-658, REQ-693, REQ-771 and REQ-772. The claim test exercises the real handler, the Scope uses backticked paths, and the board test reaches the finished merged worktree classification with real Git flags.

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modify) — own the dependency binding predicate.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modify) — replace the selector's inline predicate.
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modify) — use the same predicate before claim dependency validation.
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go` (modify) — exercise the explicit deferred claim refusal and controls.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_dirty_parity_test.go` (new) — run the shared Git fixture against the canonical reader.
- `skills/do-work-board/tools/queue-kanban/verify.go` (modify) — consult hidden flags before returning clean.
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modify) — pin board reporting, shared flag fixtures and unreadable index results.
- `_dev/tests/contracts/core-checks.sh` (modify, added at integration by D-07) — fail the gate when twin fixture blocks differ or lose their twin.

**Files I will NOT touch:** Cleanup production code, board allocator and rendering files, dependency graph, and release files.

**Acceptance criteria (restated from REQ):**

- [ ] An explicit claim of a deferred parent held by an unmet repair returns `CLAIM-DEPENDENCY-FAILED` and leaves the parent queued.
- [ ] The default claim remains gated. Explicit non-deferred claims retain the bypass, and a deferred parent becomes claimable after its repair is satisfied.
- [ ] Selection and claim read one typed dependency-binding predicate.
- [ ] The board reports flagged hidden edits and deletions as uncommitted work, with the cleanup sparse-gap control.
- [ ] Owned links on their own stay clean. An unreadable probe stays unknown and is never offered as mechanically fixable.
- [ ] The focused parity probe checks byte-identical fixtures and requires both actual readers to pass them.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `3c16a3f6` (main HEAD; includes the REQ-777 merge `57c4ac71`, which its integrator is gating now); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-782-preflight-probe.sh`: ten existing claim, cleanup and board tests); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (164s) at `792bc570` (REQ-775's final merge), from the detached checkout `.git/work-run-2026-12-03-222020/drain-head` (stage reuse off). HEAD moved after that gate by REQ-775's finalization, run records and REQ-777's merge; REQ-777's integrator gates that revision itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_dirty_parity_test.go` (added)
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified)
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modified)
- `_dev/tests/contracts/core-checks.sh` (modified, integrator fix for review finding M2, D-07)

**What was done:** `RequestRecord.DependenciesBinding(explicit)` (`request_model.go:97`) now holds REQ-771's rule `!explicit || gate_deferred`. Selection (`next_selection.go:282`) and claim (`state_plan.go:130`) both call it, and the inline copy in selection is gone. An explicit `claim` of a gate-deferred parent with an unmet repair now refuses with `CLAIM-DEPENDENCY-FAILED`. The board's `worktreeHasUncommittedWork` (`verify.go:1136`) reads `git ls-files -v -z` after porcelain status: a present or missing `h` entry and a present `S`/`s` entry are dirt, a missing `S`/`s` entry is a sparse gap, and a failed index read returns an error, so verify reports the worktree as state unknown and not fixable. The board copy is a second hand-written copy of cleanup's flag rule (D-02); a byte-identical 9-row Git fixture block in both modules' tests pins the two copies together, and the run probe compares the blocks.

Builder: GPT-6.2 Sol (high), T3 delegate. Commits `1bdc16db` (RED) and `83f736d9` (GREEN), merged as `9ccc9ef5` (pre `1733b838`) with no conflict. Integrator fix `06e4ce7d` (D-07) re-merged as `c366ea2c`; cumulative range `1733b838..c366ea2c`.

## Discovered Tasks

None (from the builder hand-back).

Integrator: the release guard (`finalization_release_guard.go` `implementationPathsForRelease`) reads only the supplied commit's first-parent diff, so a REQ re-merged with a maintainer-only fix after a first merge with shipped changes is refused as "maintainer-only" (D-10) → report only.

## Qualification

**Gate records:** `advance --diff-range 1733b838..9ccc9ef5` → `qualify` and `scope-drift` satisfied, no findings (no debug artifacts). `git diff --stat 1733b838..9ccc9ef5`: the seven Scope files, 317 insertions, 7 deletions. No `do-work/`, `CHANGELOG.md` or `VERSION` hunks.

**Requirement trace (read against the merged files):**
- Explicit claim of a gate-deferred parent with an unmet repair refuses: `state_plan.go:130` now asks `target.TypedRecord.DependenciesBinding(provenance == explicit-req)`, which is true for a deferred parent, so the existing graph check returns `CLAIM-DEPENDENCY-FAILED`. `TestClaimExplicitGateDeferredParentWaitsForRepair` drives the registered `claim` handler and checks the refusal, unchanged queued bytes, no working file and an unchanged checkpoint.
- The explicit non-deferred bypass holds (REQ-770 D-07): row "explicit ordinary parent" claims. Rows "default deferred parent" (refused) and "explicit deferred parent after repair" (claims) are the other controls.
- One shared rule: `DependenciesBinding` (`request_model.go:97`) is the only place `!explicit || GateDeferredValue == "true"` appears; `next_selection.go:282` calls it and its inline copy is deleted. The other `GateDeferredValue` reads (`next_targets.go:136,194`, `queue_commands.go:495`) find repairs and expand targets; they do not decide binding.
- Board flag rule matches cleanup: `verify.go:1136-1155` and `worktree_lifecycle.go:557-573` give the same answer for every tag (any `h` dirt; `S`/`s` dirt unless `Lstat` says not exist). The board only needs yes/no, so it returns at the first dirty entry. A failed `ls-files` returns an error, which the existing classifier reports as `worktree-present-state-unknown`, never fixable (`TestVerifyReportsUnreadableWorktreeIndexFlags`).
- Second copy has a written reason and a disagreement test: D-02 gives the reason. The 9-row fixture block is byte-identical in `worktree_dirty_parity_test.go` and `verify_test.go`, each module runs it against its real reader, and the run probe fails when the blocks differ.
- Constraints: owned links stay not-dirt (row "owned-link-only"); the unanswered-probe contract holds; the board's write-surface count is unchanged (verify only reads, with `--no-optional-locks`); no build outputs committed.

**Scope:** declared write set = touched set (7 files, 1 new) for `1733b838..9ccc9ef5`. The re-merge range `1733b838..c366ea2c` adds `_dev/tests/contracts/core-checks.sh` (+32), the integrator's fix for review finding M2 (D-07), now listed in Scope; the commits that landed on main between the merges (`899b36e7`, `3901cc9a`) touch only `do-work/`. `advance --diff-range` on the new range was refused with `ADVANCE-GATE-INPUT-IRRELEVANT` because the REQ had reached the review phase.

## Testing

**Tests run:**
- Repository gate at the merge `9ccc9ef5d389fc0f76edf4f5befcb97b036907b5`: `bash _dev/tests/maintainer-verify.sh` through `helpers/gate.sh` in the shared detached checkout, exit 0, 162 s, 1-minute load 4.17 at start, first run.
- Green record and probe: `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-782-probe.sh` → `green-gate`, `scope-drift` and `run-blocked-check` satisfied, `BLOCKED-PROBE-SUCCEEDED`. The probe compares the two `hidden-flag-fixture` blocks byte for byte and requires PASS lines for the four named tests with no skips.
- Combined revision (REQ-773 and REQ-781 changed `internal/cleanup/` before this merge): `go test -count=1 ./internal/cleanup/... ./internal/requestmodel/... ./internal/nextselection/... ./internal/requeststate/...` in the CLI module, exit 0, 23 s.

- Re-gate after the integrator fix (D-07) at the re-merge `c366ea2c76fd5695138f9b8dd92df36ce4a9d8cd`: same command, exit 0, 159 s, load 4.06 at start, first run; `core-checks.sh` (with the twin-fixture check) passed in 4 s. Green record written with `record-green-gate --gate-exit-status 0 -- bash _dev/tests/maintainer-verify.sh` (the REQ was past the test-gate phase). The new check was mutation-checked by hand: a one-row fixture edit, a deleted twin file and a missing end marker each made it fail.

**Result:** pass.

**Red-green validation (tdd: true; from the builder hand-back, RED commit `1bdc16db`, GREEN `83f736d9`):**
- `TestClaimExplicitGateDeferredParentWaitsForRepair`: before, `claim outcome = success ... want CLAIM-DEPENDENCY-FAILED` (the parent moved to `working/`, the checkpoint gained the claim); after, pass. Its three control rows passed both times.
- `TestVerifyMatchesHiddenFlagFixture`: before, the five dirty rows reported `merged-worktree-leftover [fixable]`; after, all nine rows pass.
- `TestVerifyReportsUnreadableWorktreeIndexFlags`: before, `got 0 worktree-present-state-unknown findings, want 1`; after, pass.
- `TestWorktreeDirtyPathsMatchesHiddenFlagFixture`: passed before and after (it pins the canonical cleanup reader the board now matches).

**New or updated tests:** the four tests above; `runGitInFixture` in `verify_test.go` now returns its output for the fixture checks; the twin-fixture check in `_dev/tests/contracts/core-checks.sh` (D-07).

**Heavy verification plan:** range `1733b838cb0d1740b1925abc5ceb3fa33fd4d235..9ccc9ef5d389fc0f76edf4f5befcb97b036907b5`, four lanes, no uncovered paths: `queue-kanban-javascript`, `queue-kanban-browser` (board paths `verify.go`, `verify_test.go` matched subtree `skills/do-work-board/tools/queue-kanban`), `do-work-cli-integrations` (the five CLI paths matched subtree `skills/do-work/tools/do-work-cli`), `staged-skills` (all paths matched subtree `skills`). Each runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`. After the re-merge, the plan for `1733b838..c366ea2c` is uncertain (`do-work/.req-reservations/REQ-783`, written by another session's capture `3901cc9a`, is uncovered), so it selects all six lanes: the four above plus `updater` and `installer` (reason: coverage is uncertain). All six are drained at the re-merge (see Heavy Verification).

## Review

**Overall: 96%** | 2026-12-04T01:30:51Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 95% |
| Test Adequacy | 94% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- M1 `skills/do-work/actions/work-selection-reference.md:69`, `skills/do-work/actions/run-simple-reqs.md:84` (the reviewer also named `work-selection-reference.md:76`, `work-reference.md:429` and `docs/work-guide.md:122`; those lines do not hold the sentence, so only the first two are confirmed): "an explicitly named REQ bypasses `depends_on`" omits the gate-deferred exception that `work-reference.md:336` states. Already wrong since REQ-771 (one scope rule for queue-mode advance) changed selection; this REQ's Constraints keep same-family sites out — `impact-user-visible` → report only
- M2 the byte comparison of the two `hidden-flag-fixture` blocks ran only in the run probe — `impact-rule-change` → **fixed** by the integrator (D-07): `_dev/tests/contracts/core-checks.sh` now fails the gate on any differing or lone `// <name>-fixture` block, re-merged as `c366ea2c`

**Nit findings (zero score weight):**
- N1 `skills/do-work-board/tools/queue-kanban/verify.go:1098` doc comment and `prime-do-kanban.md:34` describe the dirt check by `git status` only and do not mention the index-flag read — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration verified (CLI packages and board `TestVerify*` pass; fixture blocks byte-identical; the named checks (a) one binding rule on every claim entry path, (b) flag parity and unknown-never-clean, (d) anti-bloat 0 undeclared files or options all pass).
**Restatement sweep:** M1 is the only restatement found (pre-existing, report only).
**Suggested testing:** 2 items (live acceptance after release; the permanent fixture comparison, done by D-07)
**Follow-ups created:** None

*Reviewed by review-work action (reviewer: Gemini 4 Neon, high, T3 delegate; report `do-work/runs/work-2026-12-03-222020/REQ-782-review.md`). Integrator checks: (a) confirmed with `grep` (one `DependenciesBinding`, other `GateDeferredValue` reads only find repairs); M1 line references checked and two rejected as wrong lines; M2 accepted and fixed (D-07); the D-07 delta was checked by the integrator, not a second delegate (D-08). Anti-bloat: 1 unnamed test helper (`finishedVerifyWorktree`, 2 callers), 0 production helpers, 0 options.*

## Heavy Verification Plan

- Base: `1733b838cb0d1740b1925abc5ceb3fa33fd4d235`
- Target: `c366ea2c76fd5695138f9b8dd92df36ce4a9d8cd` (the plan is uncertain: `do-work/.req-reservations/REQ-783`, from another session's capture in the range, is uncovered, so every lane is selected)
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — board paths matched subtree `skills/do-work-board/tools/queue-kanban`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — board paths matched subtree `skills/do-work-board/tools/queue-kanban`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — CLI paths matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — all `skills/` paths matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — coverage is uncertain
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — coverage is uncertain

## Heavy Verification Result

- Target: `c366ea2c76fd5695138f9b8dd92df36ce4a9d8cd`; execution revision `c366ea2c76fd5695138f9b8dd92df36ce4a9d8cd` (shared detached checkout, `helpers/heavy.sh`, browser variable set).
- `queue-kanban-javascript`: executed, exit 0, 7 s
- `queue-kanban-browser`: executed, exit 0, 78 s
- `do-work-cli-integrations`: executed, exit 0, 75 s
- `staged-skills`: executed, exit 0, 31 s
- `updater`: executed, exit 0, 75 s
- `installer`: executed, exit 0, 32 s
- No `HEAVY-RUN-LANE-SKIPPED`. The first four lanes also passed at the first merge `9ccc9ef5` (7, 84, 98, 37 s).

## Lessons Learned

**What worked:** Driving the real `claim` handler and real Git index flags (not a stubbed status string) made both RED failures show the user-visible symptom: the parent moved to `working/`, and the board offered a dirty worktree as fixable. The nine-row fixture gave both modules one table of expected answers.

**What didn't:** The byte comparison of the twin fixtures lived only in the run probe, so after the run nothing would have caught one module's fixture and reader changing together. The review caught it (M2), and D-07 moved the comparison into the gate as a condition-keyed check that also covers REQ-777's twin fixtures.

**Worth knowing:** A run probe is not a permanent test. When a requirement says "a test that fails when X", check that the gate runs it. A `// <name>-fixture:begin` block in a Go file under `skills/` is now a contract: it needs a byte-identical twin in another file.

## Orientation

Claim and run selection now share one dependency-binding rule on the typed request record, and the board's `verify` reads Git index flags by cleanup's rule, kept in step by twin fixtures that `core-checks.sh` compares.

## Timing

Observed 2026-12-03T23:01:40Z to 2026-12-04T01:35:35Z: 2h 33m 55s total, 13m 55s attributed across 5 events, 2h 20m 00s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 11m 47s | 3 |
| planning | 1m 49s | 1 |
| handback-merge | 19s | 1 |

Slowest stage: verification-gate / heavy re-drain at re-merge, 5m 09s, outcome success.
