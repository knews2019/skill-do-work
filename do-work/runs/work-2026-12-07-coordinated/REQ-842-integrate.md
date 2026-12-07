# REQ-842 integration brief

Prepared while the build runs. Dispatch only after its complete handback exists; coordinator supplies completed branch tip and current siblings in the actual task.

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-coordinated
Run id: work-2026-12-07-coordinated
Request: do-work/working/REQ-842-retire-by-age-without-coverage-check.md
User request: UR-231; only currently unresolved member, so finalization should close its UR. Verify through canonical planner.
Handback: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-coordinated/REQ-842-handback.md
Operative branch: t3/retire-by-age-without-coverage-check
Builder worktree: /Users/t2/.t3/worktrees/skill-do-work2/t3-5cc4c03b-dfabb570ee860db6
Builder model: gpt-6.2-sol
Accepted dispatch instant: 2026-12-07T20:29:56Z
Route: C; inspect final request and handback if its justified route changes.
Release: patch, with canonical mirrors and manifest; no push.
Scratch: /tmp/do-work-coordinated-20261207/integrate-REQ-842
Lessons satellite: skills/do-work/tools/do-work-cli/lessons-do-work-cli.md if a real applicable lesson exists; no invented lesson.
Trailer: Co-authored-by: Do-Work Agent <do-work@local>

Read integration-notes.md in RUN and follow ROOT/_dev/coordinated-runs/INTEGRATOR-GUIDE.md. Do not select or claim another request. Exactly one integrator operates in ROOT. Sibling builders may finish isolated work and write their own records; never stage or mutate sibling files, nor shared baseline except through required canonical command. Main coordinator will not mutate ROOT during integration.

Review focus: Verify both grouped and standalone retirement without an area map, all other retirement holds, knowledge docs and deletion of obsolete codes. Retirement remains plan-then-ask with explicit --commit.

Read the full handback and verify its commits and red/green evidence. Resolve actual shared-file seams within the merge. Save literal first pre and latest merge. Independent review can use one new delegated reviewer if the dispatch explicitly reserves a slot; never start implementation subagents. No simulated full-gate success. Heavy plan field is selected_lanes. Use existing dedicated gate checkout. Follow typed findings through canonical finalization, archive and clean only this builder checkout/branch without force. Report any remaining dirt precisely.
