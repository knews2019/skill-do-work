---
id: REQ-789
title: 'A closing finalization names every dirty linking document and accepts the ones it commits'
status: claimed
created_at: 2026-12-04T10:30:02Z
user_request: UR-207
related: [REQ-788]
batch: req-785-link-rewrite-gaps
depends_on: [REQ-788]
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
required_lessons: [_dev/primes/lessons-releases.md#canonical-link-outlives-its-target]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go]
claimed_at: 2026-12-04T11:01:59Z
---
# A Closing Finalization Names Every Dirty Linking Document and Accepts the Ones It Commits

## What
When a closing finalization must rewrite a linking document (or `do-work/lessons-index.md`) that has uncommitted changes, prepare refuses and its error drops the paths. Two fixes: the refusal names each dirty path as a typed finding with `affected_paths`, and a dirty document that the manifest already lists in `commit_paths` is accepted instead of refused.

## Context
Verified at capture against `main` at `e34cd856`:

- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go:545-563`: the link-rewrite planner refuses `LINK-REWRITE-BLOCKED` and passes the blocked paths into the refusal. Dirt is accepted only when `StateOptions.AcceptedPreimageDigests` proves the bytes; today only apply (resume) sets it (`finalization_apply.go:271`).
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go:117-119`: prepare turns the refusal into `fmt.Errorf("lifecycle plan refused: %s: %s", Code, Reason)`, so `Refusal.Paths` is lost.
- Callers surface that string with no paths: `finalization_commands.go:43,58` (`FINALIZATION-PREPARE`) and `finalization_auto_manifest.go:195,209` (`FINALIZATION-PREPARE-REFUSED`; `autoManifestRefusal` already accepts paths but gets none).
- The shipped Step 9 contract (`skills/do-work/actions/work-finalization-reference.md:15`, `skills/do-work/actions/work-reference.md:730`) routes lesson paths through `--extra-path` into finalization and says there is no free-form Git fallback. REQ-785's integrator hit this refusal on its own lesson edit and worked around it with a plain commit after finalization (decision D-14), which that contract does not allow.

## Detailed Requirements
- A refused lifecycle plan in prepare becomes a typed finding whose `affected_paths` lists every path in the refusal, and whose code or evidence keeps the inner code (`LINK-REWRITE-BLOCKED`). This applies to every request-state refusal prepare forwards, not only the link-rewrite one: key it on "the refusal carries paths".
- The finding's next action names the resolving step: commit or restore each named path, then run finalize again.
- A dirty document that needs the rewrite and is listed in the manifest's `commit_paths` (for example through `--extra-path`) is accepted. Prepare proves its current bytes by digest, reusing `AcceptedPreimageDigests`; do not add a new option or flag. The finalization commit then carries the caller's edit plus the rewrite.
- A dirty document that is not in `commit_paths` still refuses, with its path named.

## Constraints
- Depends on REQ-788 (clarify answers and the defer gate rewrite links to the records they move), which moves the shared link-rewrite planner this REQ feeds.
- Standalone `complete` and `cancel` calls have no `commit_paths`; their refusal is unchanged.

## Red-Green Proof
**RED prompt/case:** In a temporary repository, close a UR through `finalize --auto-manifest` while `do-work/lessons-index.md` (whose satellite links a record the closure moves) has an uncommitted edit, once with the index passed as `--extra-path` and once without.
**Why RED now:** both runs refuse with a message that names no path.
**GREEN when:** a new test in `internal/finalization/finalization_closure_links_test.go` shows the `--extra-path` run finalizing with one commit that holds the lesson edit and the token refresh, and the run without it refusing with `affected_paths` naming `do-work/lessons-index.md`.
**Validation:** Inferred during capture

## Builder Guidance
- Capture decision (refusal narrowed, not only made explicit): the coordinator's guidance leaned to keeping the refusal and only naming paths. Capture narrows it for paths in `commit_paths`, for four reasons. (1) The quoted finding names the in-`commit_paths` refusal as the defect. (2) Finalization commits every `commit_paths` entry from the working tree anyway, so the caller already vouches for those bytes; the rewrite adds no new trust. (3) The bytes are not unproven: prepare digests them, the journal records them as preimages, and apply rechecks expected bytes before writing. (4) Keeping the refusal forces the plain after-finalization commit that the Step 9 contract forbids. Risk: a caller that lists a path it does not own gets that path rewritten and committed, which is the same risk `commit_paths` already carries. To keep the old behavior instead, drop the acceptance requirement; the path-naming requirement stands alone.
- Capture decision (ordering): chained after REQ-788 at the coordinator's explicit request for REQs that touch the same files.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28933 tokens, `slugged: partial` so it cannot be narrowed — matched families `opaque-evidence-projection` (a projection that drops structured evidence, here the refusal paths) and `guard-on-one-entry-path`.

## Full Context
See `do-work/user-requests/UR-207/input.md` for complete verbatim input. Source evidence: `do-work/runs/work-2026-12-04-091316/REQ-785-review.md` (F2) and `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md` (`## Review` F2, `## Lessons Learned`).

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F2: a dirty document in `commit_paths` refuses a closing finalization, and prepare's error drops the paths.*
