---
id: REQ-853
title: 'Retire reference scan reads each text file once'
status: cancelled
created_at: 2026-12-08T09:46:13Z
user_request: UR-235
domain: backend
prime_files: []
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-852, REQ-854]
batch: retire-busy-checkout
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go]
completed_at: 2026-12-08T09:51:21Z
---
# Retire Reference Scan Reads Each Text File Once
## What
`scanRetireReferences` searches every tracked non-Markdown file outside `do-work/` once per archived candidate and once per member name, binary files included. On a consumer repo with 493 archived UR folders and 11,356 such files, `retire --dry-run` took 296 seconds, and `--commit` pays it twice. Make the scan one pass per text file so a plan takes seconds, with the same eligible ids, holds and code-reference warnings.
## Detailed Requirements
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go:539-552`: replace the per-candidate regex and per-member `bytes.Contains` loop with one pass per file that finds candidate tokens (archive folder paths and member basenames) and looks them up in a map.
- Skip binary files for the code-reference search (same test as `git grep -I`).
- Match code references only for candidates that have no hold yet: `planResult` (`retire_commands.go:87-97`) reports nothing but holds for a held candidate, and those holds are set by `evaluateRetireCandidate` before the scan. The Markdown hold check (`holdLinkedCandidate`) still runs for every candidate.
- Keep the exact match rules: the folder pattern `boundary(?:[^0-9]|$)` (so `UR-5` does not match `UR-50`) and the full member basename. A broad token may pick a candidate, but the exact rule confirms it, so warnings do not change.
- Keep the second plan build inside the commit transaction: it is the recheck before the first delete, and it becomes cheap.
## Red-Green Proof
**RED prompt/case:** A benchmark fixture with about 500 candidates and about 2,000 tracked files, some naming candidate folders or member files, one binary file, and one `UR-5`/`UR-50` near-miss.
**Why RED now:** Planning cost grows as files × candidates × members; the measured real repo took 296 seconds.
**GREEN when:** The fixture plans in under about five seconds, and its eligible ids, holds and `RETIRE-WARN-CODE-REFERENCE` findings match the current implementation's output for the same fixture.
**Validation:** Inferred during capture (from the suggestion's acceptance check).
## Constraints
- Unchanged: retire eligibility, the lookup-line format, `show`, the plan-then-ask flow, link rewriting, rollback on failure, and the refusal when a rewritten document is dirty.
- No split of `buildRetirePlan` into a record read and a scan (UR-235 (retire commits only its own files and plans in seconds) resolved C2 as no work).
- Out of scope: advisories for plain-text archive-path mentions inside Markdown files.
## Dependencies
None. Related to REQ-852 (retire and exact-path commits take only their own files) and REQ-854 (delete the uncalled highest-retired-number helpers), with no ordering.
## Builder Guidance
Numbers are approximate. A single Go pass with one regex plus a map is the expected shape; shelling out to `git grep` is acceptable if it is simpler and keeps the exact match rules.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000; matched family `regexp-word-boundary-underscore`; the satellite is `slugged: partial`, so only the bare form is legal and it exceeds the 2,000 budget.
## Full Context
See `do-work/user-requests/UR-235/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Finding C3, source: do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md — "scan only for candidates that have no hold, skip binary files, and read each file once, collecting `do-work/archive/UR-<n>` and `REQ-<n>-` tokens into a map lookup. `--commit` should not build the full plan twice." Severity: none given. The last sentence was not accepted: the second build is the recheck and stays.*

## Cancelled

- **When:** 2026-12-08T09:51:21Z
- **Why:** speed only, retire runs rarely; revisit if the preview blocks real work
- **Decided by:** user, via `do-work abandon`
