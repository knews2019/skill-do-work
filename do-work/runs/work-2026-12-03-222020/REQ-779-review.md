## Review: REQ-779

**Approve** — The new Rule baseline paragraph meets every requirement, stays silent without a baseline folder, and needs no fixes.
Route A | `85f4fc8e..34ee5bd7` (`34ee5bd7`)

### What's built
- `skills/do-work/actions/work-review-reference.md:76` adds one **Rule baseline.** paragraph to the Lessons-Capture Phase, right before the knowledge-base handoff.
- When `<project-root>/docs/product-requirements/` exists and a REQ changed a rule in force, the closing agent edits that rule in its one home there. Projects without that folder skip the step silently.

### Decisions / risks for you
- None. D-01 (carrying a late rule edit into finalization with the lesson paths) is verified and should stay.

### Named Checks

1. **Silent fallback and relative link resolution — Pass.**
   The first sentence of `skills/do-work/actions/work-review-reference.md:76` states: "Skip this step silently when the project has no `<project-root>/docs/product-requirements/` folder." This matches the answered open question in REQ-779 (editing a changed rule's baseline home at close). From `skills/do-work/actions/`, the link `../../do-work-knowledge/actions/baseline.md` resolves to `skills/do-work-knowledge/actions/baseline.md`. That file exists and defines both the one-home rule (`skills/do-work-knowledge/actions/baseline.md:5`, `:70`, `:81`) and the `areas.md` map (`skills/do-work-knowledge/actions/baseline.md:25-53`). Running `bash _dev/tests/shipped-package-reference-contract.sh` passed in both source and install layouts.

2. **D-01 finalization clause — Pass (Keep).**
   `skills/do-work/actions/work-finalization-reference.md:14` tells the closing agent to finish deferred lesson writes and include their exact paths in the manifest. Line 15 passes each extra path via `--extra-path` to `finalize --auto-manifest`. In `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:58-60` and `:190`, `--extra-path` merges into `manifest.CommitPaths`, and `finalization_apply.go:136` commits those exact paths. Nothing else picks up a rule edit made in Step 7.5 after the builder's merge commit. Keep D-01's clause because dropping it would leave late rule edits uncommitted.

3. **Restatement sweep — Pass.**
   Checked every named caller plus all of `skills/` and `_dev/primes/`:
   - `skills/do-work/actions/work.md:108-110`: one-line pointer to `work-review-reference.md`. Lists no steps.
   - `skills/do-work/actions/kb-lessons-handoff.md:3`, `:55`, `:159`: names the phase only as caller. Lists no steps.
   - `skills/do-work/actions/review-work.md:317`, `:332`, `:334`: standalone-only items deferring their own step to the orchestrated phase. Does not list the phase's steps.
   - `skills/do-work/actions/work-reference.md:217`, `:252`, `:568`, `:788`: schema comments and step-specific helper sections only. Lists no phase steps.
   - `skills/do-work/docs/standing-preferences.md:11` and `skills/do-work/docs/work-guide.md:56`: mention `## Lessons Learned` only. List no phase steps.
   No file has a stale list of Lessons-Capture Phase steps.

4. **Anti-bloat — Pass (0 items).**
   `git diff --stat 85f4fc8e..34ee5bd7` shows 1 file changed (`skills/do-work/actions/work-review-reference.md`, +2/-0 lines). Count of unnamed additions: 0 helpers, 0 options or flags, 0 extra files, 0 decorative tests.

5. **Requirements, constraints, and clarity — Pass.**
   Every Detailed Requirement and Constraint of REQ-779 and UR-202 (retiring finished requests behind a product-requirements baseline), section C5, is present in `skills/do-work/actions/work-review-reference.md:76`:
   - Silent skip when `<project-root>/docs/product-requirements/` is absent.
   - Edit a changed rule in its one home under `<project-root>/docs/product-requirements/` (found through `areas.md`) in the same commit as the change.
   - Report a missing feature-area requirements file in the hand-back and write none.
   - Route a rule edit made after the implementation commit into finalization with the lesson paths.
   - Keep lessons files restricted to debugging and implementation experience, never rules in force.
   - No new step number and no new apparatus. Callers still cite the phase by name.
   The wording is direct and unambiguous for a closing agent in both serial and worktree dispatch modes.

### Findings

**Important:**
None.

**Minor:**
None.

**Nit:**
None.

### Requirements Checklist

- [x] Adds the rule-baseline close step to `### Step 7.5: Lessons-Capture Phase` — delivered (`skills/do-work/actions/work-review-reference.md:76`)
- [x] Skips silently when `<project-root>/docs/product-requirements/` is absent — delivered
- [x] Edits a changed rule in its one home under `<project-root>/docs/product-requirements/` in the same commit — delivered
- [x] Reports a missing feature-area requirements file in the hand-back without creating one — delivered
- [x] States that lessons files carry debugging and implementation experience only, never a rule in force — delivered
- [x] Adds no new apparatus and no new step number — delivered

### Acceptance Testing

**Result: Pass**
- Stages covered: Implementation and Integration.
- `git diff 85f4fc8e..34ee5bd7` verified exact 2-line addition in `skills/do-work/actions/work-review-reference.md:76-77` matching REQ-779 and the builder hand-back (`do-work/runs/work-2026-12-03-222020/REQ-779-handback.md`).
- `bash _dev/tests/shipped-package-reference-contract.sh` passed (exit 0).
- `uv run python _dev/tests/instruction-reading-volume.py` passed (exit 0, all original non-checklist procedure lines accounted for).
- Verified `skills/do-work-knowledge/actions/baseline.md` and `skills/do-work/tools/do-work-cli/internal/finalization/` directly.
- Self-validation pass: checked whether standalone `review-work.md` or `work-implementation-reference.md` needed changes (neither did, per D-02 and REQ scope) and confirmed the finalizer accepts arbitrary repo-relative `--extra-path` targets under `supplied_commit`. No blind-spot findings.

### Suggested Additional Testing

- Live acceptance: unassessed. Close one rule-changing REQ in a project with `<project-root>/docs/product-requirements/areas.md` and confirm the closing agent updates the area file (or reports it missing) and includes a late edit via `--extra-path`.

### Scores (on the record — not the headline)

**Overall: 100%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | Every requirement, constraint, and UR-202 C5 item delivered |
| Code Quality | 100% | Clear, concise prose matching prime-action-files conventions |
| Test Adequacy | N/A | Route A prose change (`tdd: false`); contract checks pass |
| Scope | 100% | 1 file touched (+2/-0), 0 bloat, decisions documented |
| Risk | None | Silent fallback when baseline folder is absent |
| Acceptance | Pass | Implementation and Integration verified |

### Follow-ups created
- None

## Review

**Overall: 100%** | 2026-12-04T01:09:08Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None
**Acceptance:** Pass — Implementation and Integration verified (diff, shipped-package reference contract, reading-volume check, finalizer extra-path handling, restatement sweep)
**Restatement sweep:** nothing redefined
**Suggested testing:** 1 item
**Follow-ups created:** None

*Reviewed by review-work action*
