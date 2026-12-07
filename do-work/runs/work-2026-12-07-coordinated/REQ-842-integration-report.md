# REQ-842 integration report

REQ-842 shipped locally as patch `0.341.2` in `ca7da1fba983c479d86047bf4ba17ce5e751713a`. Retirement eligibility for old, finished archived groups and standalone requests now omits coverage and mapping. Canonical finalization reached `cleanup_complete` and closed UR-231 by archiving its request, input, and asset. The release mirrors match. [Archived REQ](../../archive/UR-231/REQ-842-retire-by-age-without-coverage-check.md)

First pre-merge `ac4b531e817c10836b7b480815e673ba80fd7f6d`. Verified merge `79d00558635b5270538a5d8ba33a87ded3b32f32`. The merge patch exactly matches Gemini's reviewed builder tip `80673d6232fff84c16211f896c22cfbf6a069d68`. Review approved at 98%. Three minor findings remain report-only (stale baseline parser guidance, a stale test comment, and a removed package-rationale sentence). The builder reported no discovered tasks.

The full gate passed in 121s, the three RED failures reproduced, and the pinned focused probe passed in 1.38s. All six heavy lanes executed and passed at the merge. JavaScript 6s, browser 47s, CLI integrations 97s, staged skills 35s, updater 76s, installer 41s. Post-finalization contracts passed at the release commit. [Verification logs](/private/tmp/do-work-coordinated-20261207/integrate-REQ-842)

Six events were folded into the archive across planning, preflight, merge, review, and verification. The handback had already landed before integration, so no builder-wait event was added.

Removed the clean merged builder checkout and branch without force. This report is untracked for the coordinator. The other ROOT dirt at handback was the shared baseline and REQ-850's active files.

```text
 M do-work/working/REQ-850-delete-parallel-modes-from-actions-docs-and-guides.md
 M do-work/working/baseline.json
?? do-work/runs/work-2026-12-07-coordinated/REQ-842-integration-report.md
?? do-work/runs/work-2026-12-07-coordinated/REQ-850-handback.md
?? do-work/runs/work-2026-12-07-coordinated/REQ-850-preflight-probe.sh
?? do-work/runs/work-2026-12-07-coordinated/REQ-850-probe.sh
```
