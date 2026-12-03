# REQ-770 integration report (queue-mode advance: targeted runs end on done, a folded gate repair from another UR joins, repairs are claimed first, estimate totals follow the selected list)

- **Release:** 0.335.3 (patch), "A Targeted Run Ends on Done, a Gate Repair From Another UR Joins, and a Repair Is Claimed First". Committed by the finalization commit `[REQ-770] complete: … (0.335.3)`.
- **Archive:** `do-work/archive/UR-199/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md`. REQ-770 closed UR-199, so REQ-769 moved from the flat archive into `do-work/archive/UR-199/` as well. Its lesson link was repointed to that path.
- **Merges:** pre `c3abb81e`. The first merge was `93f5fc0c`. A review fix (`aedb1b9a`, two prose sentences) was re-merged at `2eb40df6`, which is the recorded implementation commit.
- **Coordinator addendum (D-09 → D-10):** `TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember` was committed on the builder branch (`7466a35c`) before the first merge. It fails with the `gate_deferred` filter removed and passes with it. It was added to `REQ-770-probe.sh`, so the probe now checks 5 tests.
- **Review:** Gemini 4 Neon, 96%, Approve. All four Review Evidence reproductions map to a new test. The Restatement Sweep over `717822e4..93f5fc0c` found two true stale restatements, both fixed in `aedb1b9a` (D-11):
  - `work-reference.md` *Continuation and reporting* said only `--fan-out` runs replay their continuation.
  - `work-exploration-reference.md` (the ordinary-parent deferral step) had no *Run scope* pointer. This file was added to Scope.
  - REQ-769's cleanup restatements were all still true.
- **Gate:** green at both merges: 159 s at load 3.50, and 150 s at load 4.67. The green record is at `2eb40df6`.
- **Heavy lanes at `2eb40df6`:** all executed and exit 0, none skipped. Times: do-work-cli-integrations 77 s, staged-skills 36 s, updater 71 s, installer 32 s, queue-kanban-javascript 9 s, queue-kanban-browser 78 s. The two Kanban board lanes ran only because the cumulative range contains a `do-work/runs/` artifact commit, which makes lane coverage "uncertain".
- **Timing events:** handback-merge, verification-gate ×3 (two gates and the heavy drain), and review. They were folded into `## Timing`. Builder-work was skipped because the coordinator had already recorded it.
- **Lesson:** an `assertion-passes-when-feature-is-dead` bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, placed beside its family. The index row is now 26970 tokens.
- **Report-only:** the reviewer suggested one more committed test: a targeted serial `UR-` run whose only member is deferred behind another UR's repair. The builder covered this case with a scratch test that was deleted.
- **Left dirty:** nothing under ROOT.
