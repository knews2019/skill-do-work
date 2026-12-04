# Run work-2026-12-05-003500: UR-218, kanban-board baseline fixes

Status: in progress

Serial loop (`do-work run`, no arguments). The main session claims one REQ at a time and builds it itself in a worktree (Route A). Members: REQ-806 (live board cache hit rebuilds Recently done and future-stamp flags) and REQ-807 (Testing API counts tester-name and feedback limits in characters).

| Request | What it is | Builder | Operative name | Status |
| --- | --- | --- | --- | --- |
| REQ-806 | live cache hit rebuilds time-based fields | main session (Opus 5.5) | worktree-agent-REQ-806-live-cache-hit-rebuilds-time-fields | done, 0.335.39; review 80% (Gemini 4 Neon), one review-fix re-merge; staged-skills red fixed by 00727316 |
