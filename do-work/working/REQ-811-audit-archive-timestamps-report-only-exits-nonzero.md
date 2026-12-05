---
id: REQ-811
title: 'audit-archive-timestamps report-only run exits non-zero when a value cannot be repaired'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go, _dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh]
claimed_at: 2026-12-05T10:31:00Z
---
# Audit-archive-timestamps Report-only Run Exits Non-zero When a Value Cannot Be Repaired
## What
Without `--fix`, `audit-archive-timestamps` prints `FAILED to repair` for a stamp Git blame cannot source, yet exits 0 when no repair is planned (`internal/corehelpers/commands.go`, near lines 705-718). The same archive under `--fix` exits 1. Make the report-only run exit 1 in that case too.
## Requirements
- A report-only run (no `--fix`, no `--dry-run`) ends with outcome `findings` and exit 1 whenever any finding is an actionable timestamp refusal (`hasActionableTimestampRefusal`), even when no repair is planned. Its printed text stays the same.
- A clean archive still exits 0.
- A lock-in shell case in `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` runs the report-only audit on the blameless fixture and asserts a non-zero exit.
- When this REQ completes, update the Known gap line of the rule `### audit-archive-timestamps reports first and fixes on request` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
The shell case comment says report-only exits non-zero "so a caller can gate on findings". A caller that gates on the exit code today misses an unrepairable stamp. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** Run the report-only audit on the blameless fixture in `audit-archive-timestamps.sh`.
**Why RED now:** It prints `FAILED to repair` and exits 0.
**GREEN when:** It exits 1 with the same text, and a clean archive exits 0.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*
