Reviewer: gpt-6.3-astra, effort medium. VERDICT: REQUEST-CHANGES.
BLOCKING, all three checked in the code and accepted by the coordinator:
- F1 (impact-user-visible) `cleanup_plan.go:391`: a foreign folder alone makes `cleanup` and `cleanup --dry-run` end with exit 1. The automatic cleanup at the end of a run and `just do-work-cleanup` read that as a failure, every time. Report it after the outcome is set, as the stale runs do.
- F2 (impact-user-visible) `cleanup_git.go:24`: the link repair can still rewrite a Markdown file inside the foreign folder, although the action says that every file stays untouched.
- F3 (impact-user-visible) `cleanup_plan.go:384`: in a repository whose own folder is named `do-work`, cleanup reports the root as foreign and does not look further.
NOT BLOCKING: `worktree-isolation-reference.md:51` still says that Pass 3a would move a builder's queue.
Everything else met: four notes kept in the repository and out of the archive, no shipped text points to them, the `archive/user-requests` repair is intact. RISK: Medium. ACCEPTANCE: Fail, because of F1 to F3.
