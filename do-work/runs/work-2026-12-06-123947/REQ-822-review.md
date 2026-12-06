Approve REQ-822 at integration merge `43736577`. Each retired work item retains its own status beside its original path. The historical table distinguishes all six cancellations and both items completed with issues.

## Entry paths and evidence

- The CLI's default retire preview, explicit dry run and commit all use the same plan. The only production caller of `FormatRetiredRequestLine` passes the archived member's original status. Commit writes and rereads the planned bytes. The separate UR formatter and per-ID link targets are unchanged. The next batch appends to existing bytes.
- CLI repository discovery and retire's post-write check use the same parser. The third field and preceding batch heading still supply the path and commit to `show`. Disk records still take precedence. CLI dependency checks, cleanup, capture and repair reservations consume ID membership. The board's allocator and board loader use its matching ID prefix, and the generated board receives the same sets of numbers.
- Compared every row with the pre-merge table and the source blob at `e504db45`. All 78 statuses matched (70 completed, 6 cancelled, 2 completed-with-issues). Removing just the inserted field restored every previous byte, including the 30 UR lines and all anchors. Invoked text-mode `show` for retired REQ-454 and UR-014 and live REQ-822. All three returned the expected source bytes.
- Compared REQ-821's entire exceptional-member dry-run test body against its merge at `c37346e4`. It is byte-identical. REQ-822 adds one requested completed/cancelled end-to-end regression. All seven files matched Scope. Added helpers, options, files and decorative tests each count zero.
- Checked the core CLI baseline, formatter comments, paired board and CLI fixtures, legacy lookup test and retire action against the changed line format. Functional suites and the integration gate belong to the integrator's Testing record.

## Review

**Overall: 100%** | 2026-12-06T13:21:04Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None  
**Minor findings:** None  
**Acceptance:** Pass — all backfilled outcomes matched their historical frontmatter, and local CLI reads of retired REQ, retired UR and live REQ returned exact source bytes.  
**Restatement sweep:** redefined the retired REQ lookup line's fourth field and optional following What sentence.  
**Suggested testing:** 0 items  
**Follow-ups created:** None

*Reviewed by review-work action*
