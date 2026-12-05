# Run work-2026-12-05-173116: UR-221 (follow-ups from run work-2026-12-05-103058)

Coordinated run (`do-work run`, coordinator shape as the maintainer asked in the previous run: the main session coordinates; one plan-and-build agent per REQ in its own worktree, then one integrator per REQ, integrators one at a time). Guides: `_dev/coordinated-runs/`.

continuation_argv: `do-work-cli --format json advance UR-221 --active-ceiling 2 --run-member REQ-818 --run-member REQ-819`

Gate evidence for pre-flight: the REQ-816 integrator's green repository gate at `79ebd4c1` (exit 0, 188 s). Since then only release files, one lessons file and `do-work/` records changed. Builders do not record pre-flight; the coordinator records it at a gap.

| Request | What it is | Plan-and-build | Operative name | Hand-back | Dispatch accepted (UTC) | Integrator | Takeover-to-finalization (min) | Full gates | Stall restarts | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| REQ-818 | browser probes check for a browser before they build their page | Opus 5.5 | worktree-agent-REQ-818-browser-probes-check-browser-first | REQ-818-handback.md | 2026-12-05T17:31:19Z | Opus 5.5 | 8 | 1 | 0 | done 0.335.52 (`7ee10fc1`), closed UR-221 |
| REQ-819 | defer-gate refuses a repair id held at any digit width; unused reservation snapshot deleted | Codex gpt-6.2-sol | worktree-agent-REQ-819-defer-gate-held-ids-and-dead-reservation-snapshot | REQ-819-handback.md | 2026-12-05T17:31:19Z | Opus 5.5 | 17 | 1 | 0 | done 0.335.51 (`b6881b7c`) |
