# REQ-850 integration brief

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-coordinated
Run id: work-2026-12-07-coordinated
Request: do-work/working/REQ-850-delete-parallel-modes-from-actions-docs-and-guides.md
UR: UR-234, not closed by this request; REQ-851 still pending.
Branch: t3/delete-parallel-doc-instructions
Worktree: /Users/t2/.t3/worktrees/skill-do-work2/t3-670649b4-8f856a739a879b72
Builder tip: 274f46df8f75831bd6a17fb3232855da2eb10edd
Builder model: gpt-6.2-sol high
Dispatch instant: 2026-12-07T21:03:15Z
Handback: RUN/REQ-850-handback.md
Route: C, maintenance true, tdd false
Scratch: /tmp/do-work-coordinated-20261207/integrate-REQ-850
Release: patch using canonical finalization transaction; current version 0.341.2, re-read before payload.
Trailer: Co-authored-by: Do-Work Agent <do-work@local>

Read ROOT/_dev/coordinated-runs/INTEGRATOR-GUIDE.md BEFORE merging, and RUN/integration-notes.md plus dependent-preparation.md. After the merge those guides/helpers are intentionally deleted. Follow the retained work implementation/testing/review/finalization references and tools/do-work-cli.sh directly. Do not copy or restore removed guides/helpers into tracked files. Ordinary temporary payload generation is fine; release mutations belong to canonical transaction.

Prior completed requests: REQ-849 (0.341.1), REQ-842 (0.341.2 final ca7da1fba983c479d86047bf4ba17ce5e751713a). No builders remain active; REQ-850 independent reviewer is running read-only on the builder checkout, writing only /tmp/do-work-coordinated-20261207/REQ-850-independent-review.md. Do not alter/delete the builder checkout until reviewer finishes. Coordinator pauses ROOT mutations during integration. Do not claim REQ-851.

Read the current independent report when available, copy it to RUN/REQ-850-review.md for archive, verify findings yourself and verify merge delta matches reviewed patch. No duplicate reviewer unless substantive fixes change the patch. If report is not ready after other required work, report that dependency to coordinator; no polling loops. Existing reviewer task identity is recorded in coordinator conversation.

Merge is explicit no-ff, with first pre and latest merge literals. Keep REQ-842 retirement changes in docs/product-requirements/work-pipeline.md. Builder preview found these hunks disjoint. Qualify against all declared paths. Match actual changes to scope and prove serial restart, original stamps and accepted-attempt timing survive. Preserve late receipt timing: handback already exists, so do not record waiting gap as builder work.

Gate checkout already exists at ROOT/.git/work-run-work-2026-12-07-coordinated/drain-head. Check out exact merge there, run bash _dev/tests/maintainer-verify.sh with real exit status, then only on success call record-green-gate in that same checkout with exact argv. Use external staff-owned realpath scratch TMPDIR and DO_WORK_TEST_DURATION_LOG, no tracked log dirt. Hold full-gate.lock while full gate runs and release only after descendants exit. Follow isolated failure retry policy.

Plan heavy with canonical plan-heavy-verification --base-revision PRE --target-revision MERGE, read heavy_verification.selected_lanes. Run canonical run-heavy-verification in pinned gate checkout using _dev/tests/heavy-lanes.json and one --lane per selected id. Set QUEUE_KANBAN_BROWSER to /Applications/Google Chrome.app/Contents/MacOS/Google Chrome. All selected lanes must execute or legitimately reuse matching evidence, never skip. Record exact execution and tested revisions. Consume full gate evidence via advance with implementation hash and focused probe. Use canonical auto-manifest and advance for final release/archive.

One releaser, no push, no force cleanup, never touch old or current gate worktrees. Clean only this merged builder checkout/branch once reviewer has finished. Finish with integration-report.md including exact release/merge/finalization, review disposition, gates, cleanup and remaining dirt. Lesson satellite _dev/primes/lessons-action-files.md only if real new lesson is warranted.
