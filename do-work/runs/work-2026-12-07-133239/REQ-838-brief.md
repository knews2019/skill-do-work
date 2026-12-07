# REQ-838 plan and build

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
Run: work-2026-12-07-133239
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239
REQ: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-838-keep-task-records-eligible-for-finalization.md
UR: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/user-requests/UR-229/input.md
Model: gpt-6.2-sol high
Route A: concrete bug/change with named code and acceptance; direct implementation, no plan/exploration/pre-flight blocks. Estimate through canonical advance.

Read PLAN-AND-BUILD-GUIDE.md and applicable work.md sections. Tool-provisioned worktree and branch are operative: discover pwd/git branch, never create a checkout. This overrides guide's assumed worktree-agent path/name. Read current REQ from absolute ROOT, never a stale worktree copy. Implement only in your supplied worktree. Record assigned REQ metadata only in ROOT as guide allows; never stage or commit main checkout. Never edit release files or do-work paths in builder worktree. No main integration begins until both builders return.

Handback: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-838-handback.md
Progress: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-838-progress.log
Private scratch: /tmp/work-2026-12-07-133239/REQ-838
Commit trailer: Co-authored-by: Codex <noreply@openai.com>

Members: REQ-838 credential-related record finalization (CLI inventory/finalization/docs), REQ-840 retired Calendar count (board frontend/tests). No dependencies or expected shared production files. Run policy absent.

RED tests-only failing commit, then GREEN commit. Follow all acceptance requirements, primes, P-A-U, existing focused harnesses. No full repository gate, no releases, no push, no subagents. Return all handback headings from PREDISPATCH including P-A-U, decisions, discovered tasks, exact file manifest, integration seams, lesson reads, proposed changelog. Create a focused GREEN probe using fixed test names, under30sec, asserting executed passes rather than skipped. Do not introduce needless tests that mirror code.
