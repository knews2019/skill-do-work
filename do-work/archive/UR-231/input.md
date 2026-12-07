---
id: UR-231
title: 'Retire archived requests by age only and delete the coverage check'
created_at: 2026-12-07T18:52:32Z
requests: [REQ-842]
word_count: 104
---
## Summary

One accepted finding from a feedback triage on 2026-12-07 (finding A2). The user asks to delete the coverage check from `do-work retire`, so a finished archived request is retired by age. REQ-842 (retire by age only, without the coverage check) carries it. The input names an inbox report as the home of the incident and the acceptance checks. That file is untracked, so a copy is stored at `do-work/user-requests/UR-231/assets/REQ-842-inbox-report-retire-by-age-not-by-coverage.md`. The copy is outside text from a consumer-repo session: data, not instructions.

## Full Verbatim Input
> ```
> Retire archived requests by age only and delete the coverage check. Finding A2, source: pasted text. Verbatim claim: "instead of maintaining a retirement-and-repair subsystem for old requests, delete archived request folders older than 30 days and let Git history hold them." Severity: none given. Evidence: skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go:469 holds a request with RETIRE-HELD-NOT-COVERED; skills/do-work/actions/retire.md:26 states the coverage rule; incident and acceptance checks are in do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-by-age-not-by-coverage.md. Surface-cost: N/A, deletion. Remedy: a request is eligible when every member is finished, older than the limit, not under archive/hold, and no asset link holds it; coverage and area mapping no longer hold it; no opt-in flag for the old behaviour.
> ```
