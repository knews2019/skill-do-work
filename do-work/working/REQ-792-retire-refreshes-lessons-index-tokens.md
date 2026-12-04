---
id: REQ-792
title: '[impact-rule-change] Retire refreshes lessons-index tokens of satellites it rewrites'
status: claimed
created_at: 2026-12-04T11:52:23Z
user_request: UR-209
related: [REQ-791, REQ-793]
batch: review-follow-ups-2026-12-04
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
write_set: [skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: true
maintenance: false
claimed_at: 2026-12-04T11:54:16Z
---
# Retire Refreshes Lessons-Index Tokens of Satellites It Rewrites

## What

When `retire` rewrites a link inside a lesson satellite, it must also refresh that satellite's `Tokens` cell in `do-work/lessons-index.md`, in the same commit. Key it on the condition: any command that rewrites a lesson satellite refreshes its index row, through one token-refresh helper shared with the lifecycle path.

## Why

Today the index stays stale after a retire. Capture's lesson budget (2000 tokens per REQ) reads the `Tokens` cell, so a stale count can route the wrong lessons. Verified in code on 2026-12-04:

- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go`: `PlanMoveRewrites` rewrites links and then calls the unexported `lessonsIndexRefresh`, which sets each rewritten satellite's `Tokens` cell to `ceil(bytes / 4)`. Its callers are `internal/requeststate/state_plan.go` (lifecycle moves) and `internal/publication/publication_manifest.go` (clarify and the defer gate).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (around line 637) calls `markdownlinks.RewriteTargets` directly, stores the result in `plan.documentRewrites`, and never touches the lessons index.

## Detailed Requirements

- Export one token-refresh helper from `internal/markdownlinks` (the body of today's `lessonsIndexRefresh`). `PlanMoveRewrites` and retire both call it. No second copy of the `ceil(bytes / 4)` rule or the table parsing.
- Retire adds the lessons-index rewrite to its own planned document rewrites, so the index change lands in the retire commit and goes through retire's existing plan-equality check before mutation (`retire_apply.go` around line 155) and its rollback.
- No index file, no `Tokens` header, or no row for a rewritten satellite: no index change (same as the lifecycle path).
- A matching row whose cells do not line up with the header refuses retire with a retire finding code, the same way the lifecycle path refuses, instead of writing a wrong row.
- Retire's dirty-path check covers `do-work/lessons-index.md` when retire will rewrite it.
- Lifecycle and publication behavior stay byte-identical.

## Constraints

- One helper, shared. Do not grow a retire-only token writer.
- Leave the refusal wording in `PlanMoveRewrites` to REQ-793 (link refusal names each caller's retry). This REQ only moves the token-refresh code.

## Builder Guidance

`effort-mechanical`: three known files. The judgment left to you is the retire finding code name for a mismatched row and whether the dirty check needs a new path. Record both as decisions.

## Red-Green Proof

**RED prompt/case:** A fixture repo with a lesson satellite that links to an archived UR record `retire` will remove, and a `do-work/lessons-index.md` row for that satellite with its correct `Tokens` value. Run `retire --commit`.
**Why RED now:** Retire rewrites the satellite's link (longer or shorter bytes) and leaves the `Tokens` cell at the old value.
**GREEN when:** After `retire --commit`, the row's `Tokens` equals `ceil(bytes / 4)` of the rewritten satellite, and the index change is in the same commit. A fixture with no index or no row changes nothing else. Proven by a new Go test in `internal/cleanup/retire_test.go`; the `internal/requeststate` link-rewrite tests stay green.
**Validation:** Inferred during capture

## Prior Implementation

REQ-785 (UR closure rewrites links to moved records), archived at `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md`. Its builder decision D-04 limited the token refresh to lifecycle moves and recorded "a retire run that rewrites a satellite still leaves its tokens stale" as a report-only finding. REQ-788 (clarify and defer gate rewrite links to moved records) later moved the planner into `internal/markdownlinks/move_rewrites.go` as `PlanMoveRewrites`.

## Decisions

- **D-01 (DECIDE & STATE, capture)** — `impact-rule-change`: the fix makes one rule hold for every satellite-rewriting command. Value: the board filter finds it as a rule change. Risk: none.
- **D-02 (DECIDE & STATE, capture)** — This REQ runs before REQ-793. Both edit `internal/markdownlinks/move_rewrites.go`; the capturing coordinator asked for a `depends_on` edge where two REQs edit the same files, and this one moves code that REQ-793's wording change sits next to. Value: no merge conflict between parallel builders. Risk: REQ-793 waits for this REQ.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29486 tokens, `slugged: partial` — matches families `guard-on-one-entry-path` (the refresh runs on lifecycle moves but not on retire) and `alternate-writer-contract-drift` (retire is a second writer of satellite links).

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-209/input.md` for complete verbatim input.

*Source: "Retire index tokens: Retire leaves lessons-index token counts stale when it rewrites a satellite link. Value: keeps the index honest."*
