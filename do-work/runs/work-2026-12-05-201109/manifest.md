# Run work-2026-12-05-201109: UR-222 (delete the two rules that caused new defects, from the code review of 2c32a47f..351dd84b)

Coordinated run (`do-work run`, coordinator shape as the maintainer asked in run work-2026-12-05-103058: the main session coordinates; one plan-and-build agent in its own worktree, then one integrator). Guides: `_dev/coordinated-runs/`.

continuation_argv: `do-work-cli --format json advance UR-222 --active-ceiling 1 --run-member REQ-820`

Gate evidence for pre-flight: the REQ-818 integrator's green repository gate at `1e6f36f7` (exit 0, 139 s). Since then only release files, one lessons file and `do-work/` records changed.

| Request | What it is | Plan-and-build | Operative name | Hand-back | Dispatch accepted (UTC) | Integrator | Takeover-to-finalization (min) | Full gates | Stall restarts | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| REQ-820 | delete the folded-value refusal and the leading-zero quoting rule | Codex gpt-6.2-sol | worktree-agent-REQ-820-delete-folded-refusal-and-leading-zero-quoting | REQ-820-handback.md | 2026-12-05T20:11:21Z | Opus 5.5 | 10 | 1 | 0 | done 0.335.53 (`8f87d8a6`), closed UR-222 |
