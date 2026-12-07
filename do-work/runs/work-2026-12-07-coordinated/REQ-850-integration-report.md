# REQ-850 integration report

REQ-850 shipped locally as patch `0.341.3` in commit `61a487b02663c49e4639dc0c3a7ae8087dbfb3a7`. Canonical finalization reached `cleanup_complete` with no blocked paths. Release mirrors match. UR-234 remains open and REQ-851 is still queued for the CLI flag removal. [Archived REQ](../../archive/REQ-850-delete-parallel-modes-from-actions-docs-and-guides.md)

First pre-merge `ec1b3491c4b1ab0b5bc4b83fe9e560bd4a4c0f2b`. Sole no-ff merge and tested revision `761b8b8b48c07d588b666ca5f68f93bee1c3db1b`. Scope, write set, and diff matched all 52 paths. The old-reference deletion advisory came from Git detecting the rename. The merge retained REQ-842’s retirement changes and matched the exact edits at Gemini’s reviewed builder tip `274f46df8f75831bd6a17fb3232855da2eb10edd`. Gemini approved at 98%. The Step 4 to Step 6 heading gap in session handoff is report-only. No discovered tasks or follow-ups. [Independent review](REQ-850-review.md)

The pinned full gate passed in 119s, including 448 board and 1,173 CLI tests. The first run and its isolated setgid test failed under a scratch directory that inherited group `wheel`. The isolated test and full gate passed after setting the scratch group to `staff`. The CLI recorded and consumed exact-revision green evidence, and the focused probe passed both documentation contracts. All six heavy lanes executed at the merge and passed. JavaScript 5s, Chrome browser 43s, CLI integrations 82s, staged skills 31s, updater 69s, installer 34s. Post-finalization contracts passed. [Verification logs](/private/tmp/do-work-coordinated-20261207/integrate-REQ-850)

Six timing events were folded into the archive. The existing hand-back took the late-receipt path, preserving the original dispatch stamp without a builder-work event for the wait.

Removed the clean merged builder checkout and branch without force. Both detached gate checkouts remain registered. The generated checkpoint has an extra blank line at EOF flagged by `git diff --check`. The implementation diff passed that check.

Remaining ROOT dirt:

```text
 M do-work/working/baseline.json
?? do-work/runs/work-2026-12-07-coordinated/REQ-850-integration-report.md
```
