# Run work-2026-12-05-122726: UR-219, core-cli baseline fixes

Status: complete (2026-12-05; REQ-808 only, the other UR-219 REQs belong to run work-2026-12-05-103058)

Serial loop (`do-work run`, no arguments). The main session claims one REQ at a time and builds it itself in a worktree (Route A). Member: REQ-808 only. REQ-809 to REQ-816 (the rest of UR-219) were claimed at 10:31 by the coordinated run `work-2026-12-05-103058` in another session, so this loop stops after REQ-808.

| Request | What it is | Builder | Operative name | Status |
| --- | --- | --- | --- | --- |
| REQ-808 | frontmatter set writes canonical names and safely quoted values | main session (Opus 5.5) | worktree-agent-REQ-808-frontmatter-set-writes-canonical-quoted-values | done, release below; review 95% (Gemini 4 Neon), no re-merge |
