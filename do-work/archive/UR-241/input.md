---
id: UR-241
title: 'Retire reports success when its commit landed'
created_at: 2026-12-10T15:52:26Z
requests: [REQ-865]
word_count: 72
---
## Summary

The maintainer ran validate-feedback a second time on the upstream suggestion in `do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md` and added one item of their own (F5): report success when the retire commit landed. The four suggestion items C1 to C4 were already settled in UR-235 (retire commits only its own files and plans in seconds), so this capture holds F5 only.

Triage verdicts from this run: C1 Already done (REQ-852), C2 Push back (maintainer decision in UR-235), C3 Push back (REQ-853 cancelled by the maintainer), C4 deletion half Already done (REQ-854) and guard half Push back, F5 Accept.

## Full Verbatim Input
> ```
> do-work capture-request: F5 (source: user, validate-feedback on do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md) "report success when the retire commit landed". Evidence: retire_apply.go:91 reports committed_state_risk + RETIRE-TRANSACTION-FAILED and skips empty-folder cleanup whenever a post-commit check fails, though CommitSHA is known; retire_test.go:617 pins it. Remedy: CommitSHA set → outcome success, RETIRE-COMMITTED, empty folders removed, one warning finding with the post-commit reason and git revert <sha>; committed_state_risk only when the commit is unidentified; apply the same to cleanup_apply.go:184. Surface-cost: N/A.
> ```
