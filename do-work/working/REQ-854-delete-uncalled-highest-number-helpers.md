---
id: REQ-854
title: '[impact-negligible] Delete the uncalled highest-retired-number helpers'
status: claimed
created_at: 2026-12-08T09:46:13Z
user_request: UR-235
domain: backend
prime_files: []
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
related: [REQ-852, REQ-853]
batch: retire-busy-checkout
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go, skills/do-work-board/tools/queue-kanban/retired_records.go]
claimed_at: 2026-12-08T11:58:51Z
---
# Delete the Uncalled Highest-Retired-Number Helpers
## What
Three helpers have no caller outside tests: `HighestRequestNumber` and `HighestUserRequestNumber` in `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go:203-219`, and `HighestUserRequestNumber` in `skills/do-work-board/tools/queue-kanban/retired_records.go:79-87`. Delete them and their tests. Keep the board's `HighestRequestNumber`, which `skills/do-work-board/tools/queue-kanban/allocate.go:60` calls.
## Red-Green Proof
**RED prompt/case:** `grep -rn "HighestUserRequestNumber\|HighestRequestNumber" --include=*.go skills | grep -v _test.go`
**Why RED now:** It lists three definitions with no caller.
**GREEN when:** The only remaining match outside tests is the board's `HighestRequestNumber` definition and its call in `allocate.go`; `go test ./...` passes in both modules.
**Validation:** Inferred during capture.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Finding C4, source: do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md — "make the UR allocation start above `HighestUserRequestNumber`" and "(`HighestUserRequestNumber`): defined, never called." Severity: none given. Pushed back: no code allocates UR numbers, so the helpers are deleted instead of called; the capture-files UR guard was skipped by maintainer choice.*
