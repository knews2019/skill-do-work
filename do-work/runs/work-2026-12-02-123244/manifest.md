# UR-196 run: repair the 0.334.0 fan-out run scope change

Serial run, one REQ at a time, no fan-out and no coordinator (REQ-765 forbids both: its first finding is a defect in that mode). The orchestrator session is the builder, on the worktree rung, and a separate agent reviews.

Continuation after the first claim: `do-work-cli --format json advance UR-196 --dispatch-bound 1 --frozen-member REQ-765 do-work/working/REQ-765-fix-four-defects-in-fan-out-run-scope-code.md ur-expanded true --frozen-member REQ-766 do-work/queue/REQ-766-exit-summary-rows-and-periodic-check-test.md ur-expanded false`

| Request | What it is | Builder | Hand-back | Dispatch accepted (UTC) | Status |
| --- | --- | --- | --- | --- | --- |
| REQ-765 | Fix the four defects in the fan-out run scope code | orchestrator session, worktree rung | REQ-765-handback.md | 2026-12-02T12:38:33Z | completed in release 0.334.1; merges 93ad56fd and 80b3b13c; review 78% then 93% (REQ-765-review.md); gate exit 0 at both merges; four heavy lanes passed |
| REQ-766 | Exit-summary rows and the periodic-check test | orchestrator session, worktree rung | REQ-766-handback.md | 2026-12-02T13:17:31Z | completed in release 0.334.2; merges ab71d636, e8e53b1a and 81200b68; review 89%, then 93%, then 94% (REQ-766-review.md); gate exit 0 at all three merges; four heavy lanes passed |
