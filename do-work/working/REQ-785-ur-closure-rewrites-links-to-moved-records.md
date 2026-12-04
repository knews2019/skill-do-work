---
id: REQ-785
title: 'Closing a UR rewrites links to the moved records in the same commit'
status: claimed
created_at: 2026-12-04T09:01:00Z
user_request: UR-205
related: [REQ-784, REQ-786]
batch: ur-202-run-followups
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-04T09:13:10Z
---
# Closing a UR Rewrites Links to the Moved Records in the Same Commit

## What

When a lifecycle transition moves a tracked record (closing a UR moves its archived REQs and `input.md` into `do-work/archive/UR-NNN/`), every link to the old path in tracked Markdown outside `do-work/` must be rewritten in the same commit, or the transition must refuse. Today the move leaves those links dead, so lesson links broke at two UR closures in one run and were fixed by hand after the release had shipped.

## Context

- Verified in code: the closure move is `closureMoves` in `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go`, planned by the `complete` and `cancel` transitions when `projectedURClosed` is true. Finalization applies it through `requeststate.ApplyPlan` (`internal/finalization/finalization_apply.go`). No step in that path reads or rewrites links.
- Evidence 1: closing UR-201 moved REQ-773's archive and broke its link in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. Fixed by hand in `a9c03529` (`[REQ-774] fix lesson link`), with `do-work/lessons-index.md` tokens refreshed. Source: `do-work/runs/work-2026-12-03-222020/REQ-774-integration-report.md`.
- Evidence 2: closing UR-202 (finalization commit `1cee5ef5`, release 0.335.15) broke 5 links, for REQ-775, 776, 777, 778 and 781, in `_dev/primes/lessons-action-files.md`, `_dev/primes/lessons-kanban-board.md` and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. Fixed by hand in `7b8c388b`, which changed the shipped `lessons-do-work-cli.md` after its release. Source: `REQ-780-integration-report.md` in the same run folder.
- Two link forms broke. Shipped satellites under `skills/` use canonical blob URLs such as `https://github.com/knews2019/skill-do-work/blob/main/do-work/archive/REQ-773-….md#lessons-learned` (the shipped-package reference contract requires that form). Maintainer satellites under `_dev/primes/` use relative links such as `../../do-work/archive/REQ-775-….md#lessons-learned`.
- Existing rewriter: `rewriteMarkdownTargets` in `internal/cleanup/cleanup_git.go`, used by `cleanup` (`EnrichDocumentationLinks`) and by `retire` (REQ-776, the retire command). It resolves relative targets only, so it would miss the blob-URL form. It lives in package `cleanup`, which imports `requeststate`, so `requeststate` cannot call it without moving it to a lower shared package.
- This is the recurring lesson family `canonical-link-outlives-its-target` in `_dev/primes/lessons-releases.md`. Its 0.303.1 entry already says closing a UR is a link-breaking event. Earlier repairs REQ-567 (repairing shipped lesson links to archived UR paths) and REQ-602 (repointing lesson satellite links) fixed links and added checks, but did not stop the break at closure.
- Impact: the maintainer noticed it twice in one run, and a released lessons file shipped with a broken link.

## Detailed Requirements

- When a lifecycle transition moves a tracked file, every link to that file's old path in a tracked Markdown file outside `do-work/` is rewritten to the new path in the same commit as the move. Closing a UR is today's instance; key the rule on "the transition moves a file", not on UR closure alone.
- Both link forms are rewritten: relative links, and first-party canonical blob URLs of this repository (`https://github.com/<repository slug>/blob/main/<path>`). A `#fragment` on the link is kept.
- When the rewrite cannot be done safely (for example a document is dirty or unreadable), the transition refuses with a typed finding and changes nothing. It never ships the move with a broken link.
- When a rewritten file is a lesson satellite with a row in `do-work/lessons-index.md`, that row's `tokens` value stays `ceil(bytes / 4)` in the same commit.
- A link rewrite made by the transition is bookkeeping. It never counts as the REQ's shipped change for the release guard (`RELEASE-WITHOUT-SHIPPED-CHANGE`).
- One rewriter: reuse cleanup's `rewriteMarkdownTargets` (moved to a package both callers can import) and extend it for the blob-URL form, rather than writing a second copy. Cleanup and retire then gain the blob-URL form too.

## Red-Green Proof

**RED prompt/case:** In a test repository, an archived `do-work/archive/REQ-0NN-x.md` belongs to an open UR whose last REQ is being completed. A tracked `_dev/primes/lessons-x.md` links it relatively, and a tracked `skills/x/lessons-x.md` links it by blob URL. Complete the last REQ so the UR closes.
**Why RED now:** the record moves to `do-work/archive/UR-0NN/REQ-0NN-x.md` and both links still name the flat path.
**GREEN when:** the same commit that moves the record rewrites both links to the new path with their fragments kept, and the index tokens of a rewritten satellite match its bytes. A control where a linking document is dirty refuses the transition and leaves every file unchanged.
**Validation:** Inferred during capture

## Constraints

- Do not edit archived record bodies. Only tracked Markdown outside `do-work/` is rewritten, which is the scope cleanup's rewriter already uses.
- Fix by sharing the one rewriter, not by adding a copy that happens to agree.

## Dependencies

None. REQ-784 (release guard judges every merge of a REQ) also touches finalization, but neither needs the other.

## Builder Guidance

- Decision recorded at capture (D-2): rewrite rather than refuse as the normal outcome, because the rewrite is mechanical and the refusal alone would leave the integrator with the same hand fix. Refusal is the safe outcome only when the rewrite cannot be done.
- The builder decides where the shared rewriter lives and how the finalization commit picks up the rewritten paths.
- The existing check that reads maintainer satellite links (`_dev/tests/audit-lockins.sh`, REQ-602 block) and the blob-URL check (`_dev/tests/shipped-package-reference-contract.sh`) should stay green without hand edits after a UR closes.

## Full Context

See `do-work/user-requests/UR-205/input.md` for complete verbatim input.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28513 tokens, `slugged: partial`. Matches the requeststate and cleanup packages this REQ changes.
- `_dev/primes/lessons-shell-commands.md` — 9341 tokens, `slugged: partial`. Matches `moved-prose-loses-its-anchor`.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: F2 (closing a UR broke lesson links twice, fixed by hand each time), quoted in UR-205*
