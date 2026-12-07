# Integration preparation

Only one integrator operates in ROOT at a time; all builder checks remain isolated. Root coordinator suspends mutations during integration. Integrator must not touch sibling request records or probes, even if dirty.

Read each landed handback, actual prepared T3 branch/path, and own claimed request. Do not infer branch names from conventional worktree-agent names. Pre-merge queue guard, explicit no-ff merge, literal pre/merge endpoints, then qualification and verification at pinned merge. Leave the old detached work-2026-12-07-133239 checkout alone.

The current run gate checkout is .git/work-run-work-2026-12-07-coordinated/drain-head. It is only for verification, never an agent build checkout. Plan heavy lanes from JSON heavy_verification.selected_lanes (the guide mistakenly calls it lanes). Run selected lanes; no full gate before implementation. Retry isolated failed check before a second full gate. No simulated or dirty green records.

REQ-850 deletes coordinated guides/helpers by design. Its integrator must read those procedures before merging and thereafter use retained work/finalization references and canonical CLI directly; do not restore obsolete guides or ship copies. REQ-851 removes parallel flags. Continue user-authorized external coordination, selecting serially with advance --continuous after flag removal and treating live unfinished claims as occupied work. Do not invoke deleted flags.

Review is a new delegated task, using a different model family where available. Integrator may request exactly one reviewer if capacity is reserved; otherwise coordinator schedules it. No nested builds. No pushes. Finalization must use canonical manifest and transaction, include actual release mirrors, archive records, clean merged builder checkout without force, and report exact remaining dirt.
