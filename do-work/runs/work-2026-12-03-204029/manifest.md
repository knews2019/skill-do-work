# Run work-2026-12-03-204029: UR-200, simplify queue-mode advance and cleanup after the review of 0.335.2 and 0.335.3

Serial targeted run (`do-work run UR-200`). The main session orchestrates and integrates; each REQ is built by one agent in its own worktree.

continuation_argv: `do-work-cli --format json advance UR-200 --dispatch-bound 1 --run-member REQ-771 --run-member REQ-772` (saved at the first claim; REQ-771 removes `--dispatch-bound`, so after it lands the replay drops that token)

| Request | What it is | Builder | Operative name | Hand-back | Dispatch accepted (UTC) | Status |
| --- | --- | --- | --- | --- | --- | --- |
| REQ-771 | queue-mode advance: one scope rule, repair first, one fold rule, dead branches out | Opus 5.5 | worktree-agent-REQ-771-queue-advance-one-scope-rule-repair-first-fold-simplify | REQ-771-handback.md | 2026-12-03T20:46:30Z | handed back, integrating |
| REQ-772 | cleanup: hidden edits by index flag, flat dependencies, shared dirt check | | | | | queued |
