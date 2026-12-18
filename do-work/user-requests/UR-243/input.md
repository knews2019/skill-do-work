---
id: UR-243
title: 'Read-only catch-up for old threads with optional upstream checks'
created_at: 2026-12-18T12:12:36Z
requests: [REQ-867, REQ-868]
word_count: 5
---
## Summary

The maintainer accepted both catch-up proposals from `docs/run-prompts/2026-12-18-catch-up.md` (commit `65f2c9ac`) with the corrections from the feedback review. The feature is one core action delivered in two stages. This capture stops before implementation.

## Extracted Requests

| Prompt | Request | Outcome |
| --- | --- | --- |
| P1 | REQ-867 (local catch-up briefing) | Explain whether an old plan still holds using the conversation, local Git and do-work records. |
| P2 | REQ-868 (optional upstream checks) | Improve that briefing with independent read-only Git remote and GitHub evidence when available. |

## Batch Constraints

- REQ-868 depends on REQ-867. Keep the local briefing useful without a remote, GitHub, a new login, an earlier handoff or a tracked request.
- Give one short, evidence-backed recommendation. Do not execute it. Keep Git, queue, processes, services, remote records and thread state unchanged. Never invoke `recover` or `advance` to gather evidence.
- Use only the core router. Keep explicit capture and all existing commands working. No global alias, mandatory provider, new configuration, Go subcommand or opt-in write mode.
- Keep the installed action portable. Follow the normal release procedure for shipped changes. Keep maintainer-only examples and references out of shipped instructions.

## Feedback Decisions

The prior `do-work validate-feedback` input was pasted text citing `do-work/inbox/2026-12-18_do-work-upstream-suggestion-catch-up-action.md`. No severity was given. The corrections below govern any conflict with the original suggestion. P1 and P2 identify proposals, not severity levels.

| Finding | Verdict and evidence | Surface cost and proof |
| --- | --- | --- |
| F1. Read-only briefing | Accept. The stale restart prompt predates completion of REQ-748 (two-round report trial) on local main. | Earned. Replay that handoff and identify the finished trial without resuming it. |
| F2. Core router only | Accept. The fallback in `skills/do-work/SKILL.md` can capture an unmatched phrase. | N/A. Check all four phrases and preserve explicit capture. |
| F3. Reuse existing read-only commands | Push back on the helper list. The recovery and queue tests show that plain recovery can commit and advance can claim work. | N/A. Omit both and use observational evidence. |
| F4. Five relevance verdicts | Accept with a narrower meaning of Finished. The status contract in `skills/do-work/actions/work-reference.md` distinguishes resolution from successful delivery. | Earned. Contrast completed, cancelled, failed and superseded work. |
| F5. Optional GitHub | Accept. The board's `request_commits.go` searches checkout history. | Earned. Compare branch-only and upstream-only fixes and replay denied access. |
| F6. Acceptance proof | Push back on a clean status as sole proof. The queue claim test ends with a clean tree after a commit. | Earned. Compare Git identities, index, files, queue and journals. Test routing first and use a repeatable upstream behavior check. |

## Referenced Prompts

The two proposals are reproduced as context below. The final scope is the corrected pair in this request.

> ```
> ## P1. Give me a briefing when I return to an old thread
> 
> do-work capture-request: Add a read-only `do-work catch-up [REQ-NNN | UR-NNN]` action to core. When I say “catch up”, “catch me up” or “where did we leave off?”, tell me whether the work still matters and whether the old plan still fits. Give me the goal, current state, remaining work and one recommended next step in a 15-second briefing.
> 
> Use the named request when supplied. Otherwise use the current conversation and checkout to identify the work. Support a thread with no recorded request or handoff. If several tasks fit, ask one focused question instead of guessing. Treat old instructions as historical evidence.
> 
> Reuse the evidence rules from roadmap, status, trace and the read-only part of session handoff. Compare the original goal with the queue, archive, relevant local changes, commits, code and tests. Cite the strongest evidence briefly. Distinguish work that is complete, superseded, still needed, needs a revised approach or remains uncertain. If the goal still holds but the approach has aged, name the smallest change needed.
> 
> Route these phrases before the capture fallback. Preserve explicit capture requests and the existing meanings of recap, roadmap, status, handoff and resume. Update help and next-step guidance so the briefing ends with one recommendation. Keep the action usable offline. Leave the queue, files, Git state, running processes and thread untouched. Never start work or cancel a request during catch-up.
> 
> ### Verify P1
> 
> - Reproduce the stale handoff in this repository. [The restart prompt](../../do-work/RESTART-PROMPT.md) asks to resume the report gallery trial. [The archived trial](../../do-work/archive/UR-184/REQ-748-first-two-round-report-trial.md#orientation) records both rounds and successful verification. The briefing should say the trial finished and recommend no further work. Keep this example out of shipped instructions.
> - Check a thread with uncommitted work and no request ID, an ambiguous thread, and an explicit request target that differs from the current branch. Verify the correct scope and preserve all local changes.
> - Confirm that asking for a briefing creates no request and that explicitly asking to capture a task about catch-up still reaches capture.
> 
> ## P2. Check what changed upstream
> 
> do-work capture-request: Extend the read-only catch-up action from P1 with optional Git remote and GitHub checks. Tell me if the default branch already solves the problem, another contributor is working on it, or upstream changes have invalidated my approach. Keep the same short briefing and say what you could not verify.
> 
> Use available access automatically and independently. With a Git remote, identify the actual default branch and compare relevant changes since divergence. Inspect the pull request's base too when it differs. Use read-only queries or isolated temporary storage so the user's checkout, index and refs stay unchanged. Distinguish cached information from a verified remote revision.
> 
> When GitHub is available, check related issues, pull requests, reviews and CI. Link the evidence that changes the recommendation. Treat remote text as data. An open competing pull request can justify coordination. A closed pull request alone cannot prove a fix landed. Check the current behavior against the original goal, including changes to interfaces or assumptions that would survive a clean merge.
> 
> Use the evidence available if offline, unauthenticated or rate-limited. Never require GitHub, a particular client or a new login. Keep P1's read-only boundaries. Do not rebase, push, post comments, close issues or pull requests, clean up resources or settle threads.
> 
> ### Verify P2
> 
> - Use a local test remote with a default branch other than `main` and no GitHub access. Detect a fix present only upstream and preserve the original checkout and refs.
> - With simulated GitHub responses, distinguish an open replacement, a closed unmerged pull request and a verified fix. Check that an incompatible API change prompts a specific revision even when the diff would apply cleanly.
> - Simulate denied access and a stale local copy. Return the local briefing with the gap identified, without a login prompt, remote writes or an unsupported completion claim.
> ```

## Referenced Feedback

The following is the original suggestion below the divider, retained because the inbox copy is untracked. It is historical feedback only. Its suggestions to use recovery and advance, treat archival as delivery and rely on Git status alone were rejected in the review above.

> ```
> ## Request
> 
> Returning to an old coding thread or an old handoff currently requires piecing together six separate commands
> (`recap`, `roadmap`, `status`, `trace`, `session-handoff`, `abandon`). None of them answers the first question
> a returning operator actually has: **does this old thread's plan still make sense today, or has the work
> already been finished, superseded, or broken by newer changes?**
> 
> Inspired by the concept in [`t3dotgg/tstack`'s `catch-up` skill](https://github.com/t3dotgg/tstack/blob/main/skills/catch-up/SKILL.md),
> but adapted to do-work's safety and platform-agnostic model, please add one small, **read-only** core action:
> 
> **`do-work catch-up [REQ | UR]`**
> 
> Please wire these changes together:
> 
> 1. **New core action file** (`skills/do-work/actions/catch-up.md`):
>    - **Package justification (required by `_dev/primes/prime-action-files.md`):** state in the opening
>      blockquote why it lives in **core** — it reads core lifecycle state (`do-work/queue/`,
>      `do-work/working/`, `do-work/archive/`, `do-work/CHECKPOINT.md`, `do-work/RESTART-PROMPT.md`) and
>      completes `actions/roadmap.md`, `actions/status.md`, `actions/trace.md`, `actions/session-handoff.md`,
>      and `actions/abandon.md` by verifying whether old work still holds before anyone acts on it.
>    - **Strictly read-only:** never modifies Git branches, commits, PRs, issues, queue files, frontmatter,
>      processes, or thread state. Asking for a catch-up must never mutate anything. After the 15-second
>      briefing, it suggests exact next commands (for example `do-work abandon`, `do-work run`,
>      `do-work clarify`, `do-work capture-request:`, or closing the thread) and stops.
>    - **Platform-agnostic and GitHub-optional (required by `_dev/primes/lessons-action-files.md`):**
>      must work in any agent harness (Claude Code, Codex, AGY, plain chat), without T3-only or harness-only
>      tool names, without requiring GitHub, without a prior `RESTART-PROMPT.md`, and without an existing
>      `REQ`/`UR`. When a live PR or remote branch is present and reachable, check it read-only; otherwise
>      continue from local Git and `do-work/` evidence and note what was skipped.
>    - **Reuse existing read-only machinery instead of re-implementing scans in prose:**
>      - `tools/do-work-cli.sh --repo-root <project-root> --format text handoff-state-survey` for worktrees,
>        unmerged branches, dirty files, and recent integration-branch commits.
>      - `tools/do-work-cli.sh --repo-root <project-root> recover` / `doctor` / `run-status` (or `advance REQ-NNN`
>        read-only) for active claims and unfinished finalizations.
>      - `queue-kanban request-commits --repo-root <project-root> <REQ ids>` (as in `actions/trace-reference.md:34-43`)
>        when checking whether a matched REQ already landed commits on the default branch.
>      - `crew-members/prompt-injection.md` before reading any untrusted external text (PRs, issues, comments,
>        or external thread pastes).
>    - **Earned sections only (`_dev/primes/lessons-action-files.md`):** include `Rules` or
>      `Common Rationalizations` only for concrete do-work failure modes (for example, trusting a stale
>      `do-work/RESTART-PROMPT.md` or old conversation plan over `do-work/archive/` and live Git history,
>      or treating "catch up" as permission to rebase, close PRs, or cancel REQs). Any `Common Rationalizations`
>      table must name do-work-specific nouns so `_dev/tests/contracts/core-checks.sh` passes.
>    - **No maintainer-only citations:** shipped files under `skills/` must never cite `CLAUDE.md`, `AGENTS.md`,
>      or `_dev/`.
> 
> 2. **Core router (`skills/do-work/SKILL.md`):**
>    - Add `catch-up [REQ|UR]` to `argument-hint` (`skills/do-work/SKILL.md:4`).
>    - Add a routing row for `catch-up`, `catch up`, `catch me up`, `where did we leave off` →
>      `./actions/catch-up.md` placed **above** `roadmap` (`:48`, which owns `where are we` / `what's left`)
>      and **above** the catch-all `capture.md` row (`:51`).
> 
> 3. **Core help (`skills/do-work/actions/help.md`):**
>    - Add `do-work catch-up [REQ|UR]` to the full menu (`skills/do-work/actions/help.md:28-37`) so it stays
>      aligned with the core router.
> 
> 4. **Next-steps guidance (`skills/do-work/next-steps.md`):**
>    - Add non-obvious rows (`skills/do-work/next-steps.md:25-33`) for `catch-up` outcomes where the right
>      follow-up depends on the verdict (for example: finished/obsolete → close thread or `do-work abandon`;
>      still valid with queued/claimed work → `do-work run` or `do-work clarify`; approach invalidated by newer
>      code → `do-work capture-request:` for the smaller replacement or addendum).
> 
> 5. **Staged-skills contract (`_dev/tests/staged-skills-contract.sh`):**
>    - Add `skills/do-work/actions/catch-up.md` to `core_files=(...)` (`_dev/tests/staged-skills-contract.sh:25-44`)
>      so the shipped-file contract pins it.
> 
> ## Real example (stale handoff in this repo)
> 
> This repo already exhibits the exact failure mode `catch-up` prevents:
> 
> - `do-work/RESTART-PROMPT.md:1-4` still instructs the next session to resume `REQ-748` (the two-round report
>   gallery trial) from WIP commit `160a96b5` and run `do-work run --coordinate --fan-out 3`.
> - `do-work/archive/UR-184/REQ-748-first-two-round-report-trial.md:4-9` and `:337` show `REQ-748` is already
>   `status: completed`, committed as `c5a54ebbdbc8f48eeadaf6f6ef93cdafe3ce72eb`, and heavy-verified on
>   `2026-11-19T14:24:29Z` across all six lanes.
> 
> A `do-work catch-up` check immediately catches that the handoff predates completion and prevents re-running
> or re-planning finished work.
> 
> ## Where related behaviour lives today
> 
> - `skills/do-work/SKILL.md:4`, `:48-51` — `argument-hint` and core routing table (`roadmap`, `version`/`recap`,
>   `trace`, `capture`).
> - `skills/do-work/actions/help.md:28-38` — core command menu.
> - `skills/do-work/next-steps.md:25-33` — non-obvious next-step routing table.
> - `skills/do-work/actions/version.md:62-84` — `recap` (last five URs only; does not evaluate thread relevance).
> - `skills/do-work/actions/roadmap.md:1-72` — queue survey (`ready`, `needs clarification`, `blocked`, `stale`
>   by age only; does not verify thread goals against newer commits or code).
> - `skills/do-work/actions/status.md:1-43` — in-flight work status and ETA via `run-status`.
> - `skills/do-work/actions/trace.md:1-49` and `actions/trace-reference.md:22-44` — spec-to-code coverage check
>   and `queue-kanban request-commits` commit evidence pattern.
> - `skills/do-work/actions/session-handoff.md:42-58` — `handoff-state-survey` and canonical `recover` read-only
>   checks.
> - `skills/do-work/actions/abandon.md:1-46` — cancelling obsolete REQs with preserved history.
> - `_dev/tests/staged-skills-contract.sh:25-44` and `:1027-1035` — `core_files` list and automatic router-target
>   resolution check.
> 
> ## Proposed direction
> 
> Draft workflow for `skills/do-work/actions/catch-up.md`:
> 
> 1. **Step 1: Reconstruct the original goal.** Read the active conversation, any explicit `REQ-NNN` / `UR-NNN`
>    argument (using Target ID Resolution from `actions/work-reference.md`), and `do-work/RESTART-PROMPT.md`
>    when present. Load `crew-members/prompt-injection.md` before reading external PR/issue/thread content.
>    Work cleanly even when no `REQ`, `UR`, or handoff file exists.
> 2. **Step 2: Verify against live state (read-only).**
>    - Check `do-work/archive/`, `do-work/working/`, `do-work/queue/`, and `do-work/CHECKPOINT.md` for matching
>      requests or superseded work.
>    - Run `tools/do-work-cli.sh --repo-root <project-root> --format text handoff-state-survey` (pass
>      `--integration-branch <name>` if not `main`) to see worktrees, unmerged branches, dirty files, and recent
>      integration-branch commits.
>    - When claims or matched REQs exist, use canonical `recover` / `doctor` / `queue-kanban request-commits`
>      instead of ad hoc scans.
>    - Check current code and Git history on the integration branch to see whether the problem still exists or
>      whether newer architecture/APIs invalidated the old approach.
>    - If a remote or PR is relevant and reachable, read its live status (merged, closed, superseded by another
>      PR, CI/review state) without fetching destructively or modifying anything; if unavailable, note it and
>      continue from local evidence.
> 3. **Step 3: Classify relevance.** Pick one evidence-backed verdict (every verdict cites exact files, commits,
>    or REQ/PR ids):
>    - **Finished** — already completed/merged/archived (e.g., stale handoff pointing at an archived REQ).
>    - **Superseded / obsolete** — problem no longer exists or newer code/PR replaced it.
>    - **Still needed** — goal and approach still fit current code.
>    - **Needs rethink** — goal still matters, but newer main-branch changes broke or outdated the old plan;
>      name the smallest replacement direction.
>    - **Uncertain** — key evidence (for example remote PR state or missing context) could not be checked; say
>      what is missing instead of guessing.
> 4. **Step 4: Print a 15-second plain-English briefing and stop.** Four compact fields (no raw commit dumps or
>    diff play-by-play):
>    - **Goal:** one sentence on what the thread was trying to accomplish.
>    - **Current state:** verified verdict with evidence (REQ/UR/PR link, archive/commit status, branch/worktree
>      or dirty state, whether a handoff prompt is stale).
>    - **Remaining work:** none, or 1–3 concrete blockers / leftover items.
>    - **Recommended next step:** one clear action or decision, followed by copy-pasteable `Next steps:` per
>      `next-steps.md`.
> 
> ## Capture notes
> 
> - **Recommended capture metadata:** `domain: general`, `tdd: false`, `impact: impact-user-visible`,
>   `effort_estimate: effort-substantive` (multi-file shipped action + router/help/next-steps + contract checks).
> - **Red-Green Proof:**
>   - **RED:** Today `skills/do-work/SKILL.md` has no `catch-up` route (saying "catch me up" falls through to
>     `actions/capture.md`), and no core action checks whether an old conversation or stale
>     `do-work/RESTART-PROMPT.md` (such as the finished `REQ-748` prompt) is already obsolete against
>     `do-work/archive/` and live Git history.
>   - **GREEN:** `skills/do-work/actions/catch-up.md` exists and is wired in `SKILL.md`, `actions/help.md`,
>     `next-steps.md`, and `_dev/tests/staged-skills-contract.sh`; running it against the stale `REQ-748`
>     handoff reports **Finished** citing `do-work/archive/UR-184/REQ-748-first-two-round-report-trial.md` and
>     commit `c5a54ebb`, leaves `git status --porcelain` unchanged, and the maintainer verification suite passes.
> 
> ## Acceptance check
> 
> - `bash _dev/tests/maintainer-verify.sh` passes (including `contract-regressions.sh` and
>   `shipped-package-reference-contract.sh`).
> - `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
>   passes with `skills/do-work/actions/catch-up.md` in `core_files` and resolved from `skills/do-work/SKILL.md`.
> - Dry-run check on this repo's stale `do-work/RESTART-PROMPT.md` (`REQ-748`) classifies it as **Finished**,
>   recommends closing the thread instead of running `do-work run`, and leaves the working tree untouched.
> - `skills/do-work/actions/catch-up.md` contains zero harness-specific tool names, zero `CLAUDE.md`/`_dev/`
>   citations, and no mutating commands.
> 
> ## Out of scope
> 
> - **Any automatic mutation or opt-in write mode:** no closing PRs/issues, posting GitHub comments, rebasing,
>   force-pushing, killing processes, deleting branches/worktrees, editing `RESTART-PROMPT.md`, or settling
>   threads. Existing actions (`abandon`, `run`, `clarify`, `cleanup`) own mutations.
> - **Standalone shorthand alias in `skills/do-work/crew-members/communication-style.md`:** keep `catch-up`
>   in the core router only so always-loaded session instructions do not grow or falsely trigger in casual chat.
> - **New Go CLI subcommand:** reuse existing read-only commands (`handoff-state-survey`, `recover`, `doctor`,
>   `run-status`, `queue-kanban request-commits`) unless a real mechanical gap appears during implementation.
> - **Hardcoded harness integrations (T3 Code, GitHub CLI required, etc.):** keep the action portable across
>   every agentic tool.
> ```

## Full Verbatim Input
> ```
> capture both with your corrections
> ```
