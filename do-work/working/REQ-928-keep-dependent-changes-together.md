---
id: REQ-928
title: 'Keep Dependent Changes Together in Each Commit'
status: claimed
created_at: 2026-12-27T11:38:21Z
user_request: UR-262
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-mechanical
claimed_at: 2026-12-27T11:39:45Z
---
# Keep Dependent Changes Together in Each Commit
## What
Remove the one-to-five-file limit on unassociated changes in do-work commit. Keep commits small where practical, keeping all parts needed for a working change together. If a required file is excluded, defer its dependent group, explain why using permitted metadata, and continue with independent safe work.

## Context
O2 applies to the suite itself. No queued request shares this cause. Align the overview and grouping rule in skills/do-work/actions/commit.md with skills/do-work/docs/commit-guide.md. Preserve all privacy, staging and deletion protections. No special upgrade detection or Sentence Aligner housekeeping.

## Why
Pasted feedback F5, severity unspecified: “Committing the rest of the suite folder without those 31 new files would have saved a broken, uncompilable helper tool into Git history.”
At b448fd470, bkb_init.go:24 embeds all:scaffold and commands.go:39 references the new usage audit handler. A local build can see files absent from a saved version. The cap at commit.md:36,97 conflicts with keeping a change complete. Surface-cost earned by this replay. Replace the limit without adding machinery.

## Red-Green Proof
**RED prompt/case:** Group an unassociated change requiring six mutually dependent files. Repeat with one required addition quarantined and an independent safe edit available.
**Why RED now:** The cap forces a split and the grouping rule leaves excluded dependencies unresolved.
**GREEN when:** All six land together in the first case. In the second, only the independent edit lands, the dependent change is reported as deferred and the excluded file stays unread and unstaged.
**Validation:** User confirmed

## Required Lessons — Dropped for Budget
- _dev/primes/lessons-action-files.md (10,000 tokens) governs the action and its repeated grouping instructions. Partial tagging prevents targeted inclusion within 2,000 tokens.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: O2 as recommended.*
