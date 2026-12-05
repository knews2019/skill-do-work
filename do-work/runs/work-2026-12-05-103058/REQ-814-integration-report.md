Released 0.335.49 — REQ-814 (capture-files refuses a REQ number an existing REQ or the retired list holds).

- Archive: do-work/archive/REQ-814-capture-refuses-numbers-held-by-records.md (flat; UR-219 stays open for REQ-816).
- Pre 22a161b1 (run artifacts). Merges: 42a4beec (builder tip 7fdb3549), then 7e4e843b (review fix 8bbb6397). Finalization commit 503d2ae8, first try, phase cleanup_complete, no blocked paths.
- RED 4b989454 re-run by the integrator: 3 refusal tests fail with Refusal nil; the addendum/fold test passes by design (D-08).
- Gate: exit 0, 154 s at 42a4beec; exit 0, 150 s at 7e4e843b (load under 5, recorded with record-green-gate). Probe green both times.
- Review: Gemini 4 Neon (high) via delegate_task, 93% Approve. F1 fixed: core-cli.md has no Known gap line left, so this REQ's own last requirement applied and the integrator set the core-cli row of docs/product-requirements/areas.md to covered (D-09). The brief expected REQ-816 to do that, but REQ-816's hand-back leaves areas.md untouched. REQ-816's integrator will find the row already covered. F2 -> report only (see below).
- Heavy lanes (classifier-selected, all executed, none skipped), at 7e4e843b: do-work-cli-integrations 88 s, staged-skills 33 s, updater 72 s, installer 32 s. All four also passed at 42a4beec (79/33/72/31 s).
- Timing events: builder-work, handback-merge, verification-gate x4 (two gates, two heavy drains), review, finalization (finalization event recorded after the commit).
- Worktree removed and branch worktree-agent-REQ-814-... deleted via `worktree cleanup REQ-814`. contract-regressions.sh passed.
- Lesson: none added to a satellite (the F1 slip is integration practice and is recorded in the REQ's Lessons Learned only).
- Left dirty under ROOT (not mine): do-work/working/REQ-816-delete-unused-root-search-and-allocator.md, do-work/working/baseline.json, RUN/REQ-816-handback.md, RUN/REQ-816-probe.sh. This report is untracked for the coordinator.
- Report-only discovered task (F2): `defer-gate` create (internal/publication/defer_gate.go:151) refuses a held repair id only by exact id in RequestsByID. Another digit width or a filename-only hold passes, but the core-cli rule "Any spelling of a number blocks a new capture or repair" covers repairs too. Fix shape: reuse heldRequestPaths plus one test.
