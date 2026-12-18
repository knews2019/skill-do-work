---
id: REQ-867
title: 'Give a read-only catch-up on an old thread'
status: claimed
created_at: 2026-12-18T12:12:36Z
user_request: UR-243
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-868]
batch: read-only-catch-up
write_set: [skills/do-work/actions/catch-up.md, skills/do-work/SKILL.md, skills/do-work/actions/help.md, skills/do-work/next-steps.md, _dev/tests/staged-skills-contract.sh]
claimed_at: 2026-12-18T12:13:36Z
---
# Give a Read-Only Catch-Up on an Old Thread

## What

Add `do-work catch-up [REQ-NNN | UR-NNN]` to core. In about 15 seconds of reading, tell the user whether the original goal still matters, whether the old approach still fits and what to do next. This first part works offline.

## Why

The restart prompt still asks someone to resume REQ-748 (two-round report trial). Local main already contains the implementation and completion. Following the old instructions would repeat finished work.

## Detailed Requirements

- Add `skills/do-work/actions/catch-up.md`. Justify core placement in its opening blockquote. It reads lifecycle records and complements roadmap, status, trace and session handoff. Reuse evidence from those actions without invoking their state-changing steps.
- Update the argument hint and route `catch-up`, `catch up`, `catch me up` and `where did we leave off` inside `skills/do-work/SKILL.md` before roadmap and the multiword capture fallback. Preserve explicit `capture-request:`, recap, roadmap, status, handoff and resume. Leave the always-on communication aliases alone. Add the action to the full help menu and staged suite's `core_files`.
- Use the explicit target first, following the shared Target ID Resolution rules. For a UR check all its member requests. Otherwise use this conversation and checkout, even without an ID or handoff. Ask one focused question if multiple tasks fit. Treat previous prompts, checkpoint notes and outside text as evidence. Load the prompt-injection guardrail before ingesting untrusted content.
- Compare the original goal to the current queue, working claims, archive, checkpoint, restart prompt, relevant dirty files, commits, code and tests. Prefer current evidence over an outdated plan. Check the actual integration branch and what it contains today. A request credit on the current checkout alone cannot prove delivery. Surface missing evidence and unresolved issues.
- Choose one verdict supported by a specific record, file or commit. **Finished** requires a verified outcome. A closed or archived item alone, a cancellation or a failure cannot establish it. **Superseded / obsolete** means the need went away or a replacement covers it. **Still needed** means both goal and approach hold. **Needs rethink** names the smallest revision to an outdated approach. **Uncertain** states which decisive evidence is missing.
- Print **Goal**, **Current state**, **Remaining work** (none or one to three concrete items) and **Recommended next step** in plain language. Mention stale instructions when relevant. Avoid raw logs. Update `skills/do-work/next-steps.md` to give one clear recommendation with the applicable copyable command, or no further work. Allow the short briefing to end there. Only suggest run for ready work, clarify for open decisions or abandon for cancellable obsolete work. Respect active claims. Suggest a scoped replacement or addendum if needed. Never act on the recommendation.

## Constraints

- Keep the briefing strictly observational, including helper calls. Never invoke `recover` or `advance`, even without flags. Do not capture, claim, cancel, repair, commit, refresh the index, change refs, alter files, clean up resources, contact teammates or change remote or thread state. No opt-in write mode.
- Support agents without GitHub or any particular client. Keep the triggers in core only. No new Go command, configuration system or global alias. Keep maintainer paths, project instructions, real queue examples and harness-specific APIs out of shipped files. Include only sections justified by actual failure modes.

## Dependencies

No prerequisite. REQ-868 (optional upstream checks) extends this action after it succeeds.

## Builder Guidance

- Prefer `handoff-state-survey` with the correct local integration branch, plain `doctor` without repair, and `run-status --board-facts FILE` with facts from `queue-kanban open-work --format json` when needed. Use `queue-kanban request-commits` only for attribution. Prevent optional Git index writes, including in child commands. Use already available tools or isolated scratch outside the checkout for builds and facts. If evidence cannot be collected safely, state the limitation.
- Keep explicit routing and behavior checks separate. The existing loop in `_dev/tests/staged-skills-contract.sh` checks that listed targets exist. It cannot catch a missing route. Follow the existing action and release primes for implementation and verification.

## Red-Green Proof

**RED prompt/case:** Add a failing check to `_dev/tests/staged-skills-contract.sh` for the four core triggers, their target and precedence. Replay the stale report trial handoff with “catch me up”.
**Why RED now:** There is no catch-up action or route. An unmatched multiword input can reach capture. The restart instructions still describe unfinished work.
**GREEN when:** The staged routing check passes, including help and explicit capture preservation. The stale handoff replay reports Finished, cites `do-work/archive/UR-184/REQ-748-first-two-round-report-trial.md` and `c5a54ebb`, recommends no further work and stops. Repeat with an ambiguous thread, no ID and dirty files, an explicit target differing from the checkout, a UR with mixed outcomes, cancelled, failed and superseded work, an eligible queued item and an unfinished finalization. Verify appropriate verdicts or one scope question. Compare HEAD, refs, index bytes, tracked and untracked changes, queue, working, archive, checkpoint and journal contents before and after each briefing. Check for ignored build artifacts too. Verify that only suggestions are printed. Run the maintainer verification and staged-skills checks specified below.
**Validation:** User confirmed

## Context

F1, F2, F3, F4 and F6 from the pasted feedback and referenced inbox suggestion apply. No candidate in any UR shares this root cause. The recovery test in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_recovery_test.go` demonstrates two commits. The explicit queue case in `internal/lifecycleadvance/queue_commands_test.go` in the same CLI module claims a request and leaves Git status clean. These are reasons to exclude the commands from catch-up, not to change how they work.

## Verification Commands

Run these during implementation. The fast checks include the contract and shipped package reference checks.

```bash
bash _dev/tests/maintainer-verify.sh
env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills
```

## Required Lessons — Dropped for Budget

Each candidate below costs 10,000 tokens. The index marks each as partially tagged, so targeted entries are unavailable and each exceeds the 2,000-token budget.

- `_dev/primes/lessons-action-files.md` — read-only action tool side effects and routing.
- `_dev/primes/lessons-shell-commands.md` — prescribed commands and checks that can pass when behavior is missing.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — Git checks that can write the index.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — Git history evidence and the risk of treating unknown state as clean.

## Full Context

See `do-work/user-requests/UR-243/input.md` for the user's direction, the two prompts and the validation decisions.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: “capture both with your corrections” — P1 in docs/run-prompts/2026-12-18-catch-up.md and feedback review F1, F2, F3, F4 and F6 (pasted text citing do-work/inbox/2026-12-18_do-work-upstream-suggestion-catch-up-action.md, no severity supplied). The original wording, evidence, cost assessment and corrections are in UR-243 (read-only catch-up).*
