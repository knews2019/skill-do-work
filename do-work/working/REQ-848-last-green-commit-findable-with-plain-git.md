---
id: REQ-848
title: 'The last green commit becomes findable with plain git'
status: claimed
created_at: 2026-12-07T19:12:00Z
user_request: UR-232
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
related: [REQ-843, REQ-844, REQ-845, REQ-846, REQ-847]
batch: test-gate-cost
depends_on: [REQ-843, REQ-844]
write_set: [skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go, skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence_test.go]
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-07T19:49:32Z
  basis:
    - Route A
    - 3-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-07T19:49:20Z
route: A
---
# The Last Green Commit Becomes Findable With Plain Git

## What

When do-work writes a green gate record, the commit that passed becomes findable with plain `git` commands, without the do-work CLI. Bisect can then use it as the known-good commit, and a project's own deploy script can opt in to deploying from it.

## Why

The user's words: "then we will know exactly at which point in the Git history our code was stable. So at any point that it breaks, it will also help the AI coder ... a git bisect to find out what broke it because it will already have the proof for it." And: "the deploy script could do a branch on that commit that was tested and switched to it and we could deploy from there for example. But at the moment make that opt-in".

Today the tested commit is already stored, but in a private file inside `.git` that `git log`, `git tag` and `git branch` cannot see, so Claude Code or Codex never find it.

## Detailed Requirements

The accepted remedy from Finding 3 of the 2026-12-07 validate-feedback triage, verbatim:

> When a green gate record is written, the tested commit becomes findable with plain `git` and no do-work CLI. Worktrees share it because they share the record. It only moves when a newer green record is written.

Finding provenance (Finding 3, source: pasted text — the user's own feedback in this session):

- **Verbatim claim:** "The reason why I want to record the commit SHA of the test that run against the source code with the commit SHA is because then we will know exactly at which point in the git history ... our code was stable."
- **Original severity:** none given.
- **Evidence:** The green record already stores the exact tested commit (`recorded_revision`, `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go:33`). REQ-833 (the final gate stays bound to the commit it tested) makes it write from the checkout where the gate ran. But each gate command has only one record, and each new green run overwrites it. The record is a private JSON file at `.git/do-work-green-gates/<hash>.json` (`gate_evidence.go:21`). `git log`, `git tag` and `git branch` cannot see it.
- **Surface-cost:** N/A. It moves one pointer when a record is written, with no new store and no new guard.
- **User's added constraint, verbatim:** "depends on follow-up request 1 (pre-flight stops writing a green record for an untested commit)".

### Capturer's notes, not the user's words

- **Mechanism proposed in the session:** a local lightweight git tag named `do-work-last-green`, moved by `RecordGreenGate` (around `gate_evidence.go:44`) after the record is published. A tag was chosen over a branch because nobody commits onto a tag by mistake. The user proceeded after this proposal without objecting. The builder may choose another plain-git pointer if it finds a concrete reason, and records it in `## Decisions`.
- A run that is not green never moves the pointer, so it always names the last known-good commit. A later red run does not remove it.
- The pointer stays local: do-work never pushes it. A moved tag on a shared remote does not update in other clones by itself.
- Example uses, for the user's own scripts and not built here: `git bisect start HEAD do-work-last-green`, and an opt-in deploy that runs `git worktree add --detach ../deploy-tested do-work-last-green` and deploys from there.
- **Why `depends_on` also lists REQ-844 (delete the unused background gate runner):** that runner records whatever HEAD is when its run ends, not the commit it tested. While it exists it could move this pointer to an untested commit — the same harm as the pre-flight shortcut REQ-843 (an ordinary request does not run the full gate before building) removes. This edge is the capturer's judgment from the user's stated reason for the REQ-843 dependency.

## Constraints

- No history of every tested commit: the user left out "per-commit record storage" when REQ-833 was captured (UR-227). One moving pointer is not that.
- No deploy logic inside do-work, and nothing in do-work blocks a deploy. The user: "make that opt-in meaning I just want to deploy the code ... not block me". The opt-in lives in the project's own deploy script.
- No written bisect rules: agents already know `git bisect`; they lack only the good commit.
- No file watcher or background test runner (pushed back in the same triage; REQ-844 deletes the existing one).
- No stored record changes format, so no migration is needed.
- Batch-wide, not wanted in any request of this batch: a test scheduler, a machine-wide lock or a lock daemon; a receipt for every tested commit; a separate integration branch or batch merges; a rule that every commit under `do-work/` is safe for tests.

## Dependencies

`depends_on: [REQ-843, REQ-844]`. REQ-843 removes the pre-flight instruction that writes a green record for an untested commit (the user's stated dependency). REQ-844 removes the runner that records the wrong commit (see Capturer's notes).

## Open Questions

- [~] Which green records move the pointer?
  Recommended: every record `record-green-gate` writes, because shipped flows record only the canonical repository gate argv (`skills/do-work/actions/work-reference.md` → **Late attribution**, `work-exploration-reference.md` → **Pre-Build Evidence Judgment**).
  Also: move it only for an argv the builder can identify as the canonical repository gate, if a shipped flow is found that records a narrower command.
  → Deferred to builder: confirm the caller set at build time and record the choice in `## Decisions`.

## Red-Green Proof

**RED prompt/case:** a Go test in `internal/gateevidence` on a temporary Git repository: record a green gate at commit A, then run `git rev-parse do-work-last-green`.
**Why RED now:** no plain-git pointer exists; the tested commit lives only in `.git/do-work-green-gates/<hash>.json`.
**GREEN when:** the pointer resolves to A; after a new commit B with no green record it still resolves to A; after a green record at B it resolves to B; a record written from a linked worktree is visible from the main checkout. Each assertion names the real failure it pins (a bisect or opt-in deploy trusting the wrong commit).
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens, over the 2,000 budget; `slugged: partial`, so no targeted entry is allowed. Matched because this request changes the do-work-cli gate-evidence writer (families such as `identity-versus-location`, `existence-is-not-identity`).

## Full Context

See `do-work/user-requests/UR-232/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: Finding 3 of the 2026-12-07 validate-feedback triage ("Record the commit SHA the tests ran against, so we know where the code was stable"), plus "depends on follow-up request 1 (pre-flight stops writing a green record for an untested commit)".*
