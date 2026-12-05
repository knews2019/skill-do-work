# Run work-2026-12-05-103058: UR-219 (core CLI fixes from the core-cli baseline) and UR-220 (cleanup Pass 5 never removes main)

Coordinated run (`do-work run`, coordinator shape at the maintainer's request: "use the main session as a coordinator, use background agents/workflows to actually run the queue, use worktrees with parallel agents up to capacity"). Per REQ: one plan-and-build agent in its own worktree, then one integrator; integrators run one at a time. Guides: `_dev/coordinated-runs/`.

REQ-808 (UR-219) is claimed and integrated by another session; it is not a member of this run. Run start `recover` refused `FINALIZATION-DISCOVERY-AMBIGUOUS` on that session's in-flight REQ-808 file; it was left untouched.

continuation_argv: `do-work-cli --format json advance UR-219 UR-220 --active-ceiling 6 --run-member REQ-809 --run-member REQ-810 --run-member REQ-811 --run-member REQ-812 --run-member REQ-813 --run-member REQ-814 --run-member REQ-815 --run-member REQ-816 --run-member REQ-817`

Pre-flight for REQ-810 and REQ-811 (Route B) recorded by the coordinator against the REQ-813 integrator's green gate at `7af5aff0` (exit 0, 163 s); the base gate at `b21dae95` was red twice on the pre-existing browser-lane timeout, repaired by the standalone test fix `d17009ca`.

Pre-flight for REQ-814 and REQ-817 (Route B) recorded by the coordinator against the REQ-809 integrator's green gate at `17dd008b` (exit 0, 171 s).

Integration order: REQ-813, REQ-809, REQ-810, REQ-812, REQ-811, REQ-817 (closes UR-220), REQ-815, REQ-814, REQ-816 (closes UR-219).

Base gate: run in `.git/work-run-work-2026-12-05-103058/drain-head` at `b21dae95` (no code change up to `010bab90`).

| Request | What it is | Plan-and-build | Operative name | Hand-back | Dispatch accepted (UTC) | Integrator | Takeover-to-finalization (min) | Full gates | Stall restarts | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| REQ-809 | frontmatter reader refuses a folded block value | Opus 5.5 | worktree-agent-REQ-809-frontmatter-reader-refuses-folded-scalar | REQ-809-handback.md | 2026-12-05T10:32:46Z | Opus 5.5 | 10 | 1 | 0 | done 0.335.43 (`029cbd4e`) |
| REQ-810 | `now` carries the instant in JSON output | Codex gpt-6.2-sol | worktree-agent-REQ-810-now-json-carries-the-instant | REQ-810-handback.md | 2026-12-05T10:32:46Z | Opus 5.5 | 10 | 1 | 0 | done 0.335.44 (`6ddda3c2`) |
| REQ-811 | audit-archive-timestamps report-only exits non-zero on an unrepairable value | Opus 5.5 | worktree-agent-REQ-811-audit-archive-timestamps-report-only-exits-nonzero | REQ-811-handback.md | 2026-12-05T10:32:47Z | Opus 5.5 | 13 | 1 | 0 | done 0.335.46 (`7d3775d6`) |
| REQ-812 | not-a-Git-repository finding names no placeholder command | Codex gpt-6.2-sol | worktree-agent-REQ-812-not-git-finding-names-no-placeholder | REQ-812-handback.md | 2026-12-05T10:32:47Z | Opus 5.5 | 14 | 1 | 0 | done 0.335.45 (`8dd20e80`) |
| REQ-813 | strict version reader rejects a plus or minus sign | Opus 5.5 | worktree-agent-REQ-813-version-reader-rejects-signs | REQ-813-handback.md | 2026-12-05T10:32:48Z | Opus 5.5 | 15 | 1 | 0 | done 0.335.42 (`e8563231`) |
| REQ-814 | capture-files refuses a REQ number an existing REQ or the retired list holds | Opus 5.5 | worktree-agent-REQ-814-capture-refuses-numbers-held-by-records | REQ-814-handback.md | 2026-12-05T10:53:30Z | Opus 5.5 | 23 | 2 | 0 | done 0.335.49 (`503d2ae8`); set the areas.md core-cli row to covered |
| REQ-815 | stage-exact-deletion checks the path before staging | Codex gpt-6.2-sol | worktree-agent-REQ-815-stage-exact-deletion-checks-before-staging | REQ-815-handback.md | 2026-12-05T10:53:30Z | Opus 5.5 | 20 | 2 | 0 | done 0.335.48 (`4a9309c0`) |
| REQ-816 | delete the unused upward root search and core REQ allocator | Gemini 4 Neon | worktree-agent-REQ-816-delete-unused-root-search-and-allocator | REQ-816-handback.md | 2026-12-05T10:53:30Z | | | | | built, waiting to integrate (second wave, base `b126b7c8`) |
| REQ-817 | cleanup Pass 5 never removes the worktree or deletes the branch named main | Opus 5.5 | worktree-agent-REQ-817-cleanup-pass-5-never-removes-main | REQ-817-handback.md | 2026-12-05T10:53:30Z | Opus 5.5 | 22 | 2 | 0 | done 0.335.47 (`6b5e5045`), closed UR-220 |
