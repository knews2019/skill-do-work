---
id: REQ-812
title: 'The not-a-Git-repository finding names no placeholder command'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings.go, skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings_test.go]
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:34:37Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:31:42Z
dispatch_at: 2026-12-05T10:32:47Z
builder_handback_at: 2026-12-05T11:18:12Z
---
# The Not-a-Git-repository Finding Names No Placeholder Command
## What
The Git transaction's `not_git_repository` finding gives the next command `do-work-cli --repo-root <git-repository> <command>` (`internal/gittransaction/transaction_findings.go`, near line 45). `<git-repository>` is a placeholder a caller cannot run. Remove it.
## Requirements
- The finding has an empty `next_argv` and its `automation_stop_reason` says in plain words to rerun with `--repo-root` set to the root of a Git repository. `verification_argv` stays `git rev-parse --show-toplevel`.
- `TestEveryRemediationNamesTheRunningCommandRatherThanAPlaceholder` (or a new test beside it) fails on any argv token, in any failure kind's finding, that is a `<…>` placeholder, not only the literal `<command>`.
- When this REQ completes, update the Known gap line of the rule `### Each failure becomes one complete finding` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
A caller follows `next_argv` literally, and the communication rules require commands with every value filled in. The program cannot know which repository the caller meant, so it must not guess one. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** Extend the placeholder test in `transaction_findings_test.go` to reject any `<…>` token.
**Why RED now:** The `not_git_repository` finding's next argv holds `<git-repository>`.
**GREEN when:** No finding's argv holds a placeholder, and the stop reason says what to do.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
**D-01:** The integrated probe will run TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders and TestEveryDeclaredFailureKindProducesACompleteFinding. The former checks both argv lists for bracketed placeholder tokens. The latter checks that FailureNotGit provides a manual next step in prose and retains its exact verification argv.
**D-02:** Update the existing cleanup assertion because it consumes the shared finding and previously expected the placeholder.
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
