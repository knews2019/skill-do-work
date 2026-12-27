---
id: REQ-928
title: 'Keep Dependent Changes Together in Each Commit'
status: completed
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  basis:
  - trivial short-circuit
  calculated_at: 2026-12-27T11:40:09Z
created_at: 2026-12-27T11:38:21Z
user_request: UR-262
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-mechanical
claimed_at: 2026-12-27T11:39:45Z
dispatch_at: 2026-12-27T11:40:31Z
operative_name: worktree-agent-REQ-928-keep-dependent-changes-together
builder_handback_at: 2026-12-27T11:41:05Z
integration_at: 2026-12-27T11:41:05Z
kb_status: skipped
review_at: 2026-12-27T11:49:29Z
commit: 5730d87f8a8d8fbd4770ab01746ad0f96a21d14f
completed_at: 2026-12-27T11:50:11Z
release_at: 2026-12-27T11:50:11Z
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
- [x] **[PLAN]:** Replace the conflicting size rules with one dependency rule. Check both cases and guide consistency.
- [x] **[APPLY]:** Replaced size rules with dependency grouping in the action and guide.
- [x] **[UNIFY]:** Checked both files against the merge diff and privacy rules. Builder reference check and whitespace check passed.
*Source: do-work capture-request: O2 as recommended.*

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/commit.md` (modified)
- `skills/do-work/docs/commit-guide.md` (modified)

**What was done:** Removed file-count limits and the conflicting tie-break. Keep working changes together, defer groups missing excluded dependencies before staging and report why with allowed metadata. Independent work continues.

## Qualification

Passed on ff820589daf8244c7520046f668bfc56974d42b0..5730d87f8a8d8fbd4770ab01746ad0f96a21d14f. Both listed files match the merge. Protected inventory and exact deletion checks remain intact.

## Testing

**Tests run:** bash _dev/tests/shipped-package-reference-contract.sh passed (initial inline probe failed to resolve the script path, explicit bash invocation passed). bash _dev/tests/maintainer-verify.sh passed in 196s at 5730d87f8 with Python 3.15.2 and GOFLAGS=-p=3. 398 board and 1171 CLI tests passed.

**Earlier attempts:** Two full runs exited 1 on the Kokoro concurrency timestamp check using system Python 3.9.6. bash _dev/tests/kokoro-install-behavior.sh passed alone (22 checks). With Python 3.15 the full run exited 1 on the 31.03s exact_commit_test.go duration. All 17 tests from that file passed alone in 20.12s. Reduced parallelism for the successful retry with all thresholds intact.

**Red-green validation:** Previously a six-file working group breached the limit and a missing addition left no explicit deferral rule. The reviewer committed six interdependent files together and ran version 1 from a fresh clone. With the last module excluded, only the independent README landed. The excluded module stayed unread and unstaged and the fresh clone ran version 0.

**Heavy verification plan:** staged-skills for both shipped paths.

## Review

**Approve.** Independent review checked the two modified files and both cases using disposable Git repositories, actual protected inventory and agent-directed staging. Fresh clones ran the expected versions. The separate inspect action groups its read-only display and cannot stage files.

## Lessons Learned

A local checkout can hide a missing dependency. Test the committed snapshot from a clean copy.

## Discovered Tasks

- [impact-negligible] The Kokoro test compares monotonic timestamps across processes. On this Mac Python 3.9 starts the clock near zero for each process, so the comparison can report overlap even when both runs are serialized. See _dev/tests/kokoro-install-behavior.mjs:589,676. → report only

## Heavy Verification Plan

- Base revision: `ff820589daf8244c7520046f668bfc56974d42b0`
- Target revision: `5730d87f8a8d8fbd4770ab01746ad0f96a21d14f`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — skills/do-work/actions/commit.md matched subtree skills, skills/do-work/docs/commit-guide.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `5730d87f8a8d8fbd4770ab01746ad0f96a21d14f`
- **Execution revision:** `5730d87f8a8d8fbd4770ab01746ad0f96a21d14f`
- `staged-skills` — exit 0, executed, 32s. All 101 prescribed shell script cases passed.

## Timing

Observed 2026-12-27T11:41:10Z to 2026-12-27T11:49:06Z: 7m 56s total, 6m 36s attributed across 4 events, 1m 20s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 6m 36s | 4 |

Slowest command: verification-gate / bash (2 argv tokens), 3m 16s, exit 0, bash (2 argv tokens).
