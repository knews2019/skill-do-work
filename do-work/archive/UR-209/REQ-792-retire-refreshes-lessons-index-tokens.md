---
id: REQ-792
title: '[impact-rule-change] Retire refreshes lessons-index tokens of satellites it rewrites'
status: completed
created_at: 2026-12-04T11:52:23Z
user_request: UR-209
related: [REQ-791, REQ-793]
batch: review-follow-ups-2026-12-04
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
write_set: [skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: true
maintenance: false
claimed_at: 2026-12-04T11:54:16Z
route: B
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-04T11:56:51Z
  basis:
    - Route B
    - 4-file write set
    - 2 subsystems involved
    - 6 acceptance criteria
dispatch_at: 2026-12-04T12:00:25Z
builder_handback_at: 2026-12-04T12:05:29Z
integration_at: 2026-12-04T12:05:41Z
review_at: 2026-12-04T12:16:11Z
heavy_verified_at: 2026-12-04T12:16:25Z
heavy_verified_revision: 4d15339f11f82a97e719d3a9f3719d67fa0c5e4b
kb_status: pending
commit: 4d15339f11f82a97e719d3a9f3719d67fa0c5e4b
completed_at: 2026-12-04T12:16:51Z
release_at: 2026-12-04T12:16:51Z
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
- **D-03 (DECIDE & STATE, pre-dispatch)** — The shared helper is `markdownlinks.RefreshLessonsIndexTokens(repositoryRoot string, rewrites []DocumentRewrite) (*DocumentRewrite, *RewriteRefusal)`: today's `lessonsIndexRefresh` renamed and exported, body and refusal strings unchanged, and `PlanMoveRewrites` calls it at the same point. Value: one copy of the `ceil(bytes / 4)` rule and the table parsing; lifecycle and publication output stay byte-identical. Risk: none; a rename inside one package plus one new caller.
- **D-04 (DECIDE & STATE, pre-dispatch)** — Retire maps any helper refusal (a matching row whose cells do not line up with the header, or an unreadable index) to the new finding code `RETIRE-LESSONS-INDEX-BLOCKED`, built with `retireRefusal`, with the helper's `Reason` as evidence and its `Paths` as `AffectedPaths`. Both `--dry-run` and `--commit` refuse, because the check runs in `buildRetirePlan`. Value: the refusal names retire and the file to fix; it never writes a wrong row. Risk: a new code a consumer has not seen; it is an error-severity refusal like every other `RETIRE-*` refusal.
- **D-05 (DECIDE & STATE, pre-dispatch)** — The dirty-path check needs no new code. The index rewrite joins `plan.documentPaths`, which `commitRetirePlan` already passes as transaction `TargetPaths` (`retire_apply.go:46`), and `gittransaction` refuses a dirty target before any mutation (`git_transaction.go:602-603`, `FailureDirtyTarget`), so retire reports `RETIRE-TRANSACTION-FAILED` naming `do-work/lessons-index.md` and changes nothing. This is the same treatment every other rewritten document gets today. The subtest `dirty-index-refuses` pins it. Value: no second dirt rule. Risk: the refusal arrives at `--commit`, not at `--dry-run`, exactly as for a dirty linking document today.
- **D-06 (DECIDE & STATE, pre-dispatch)** — The dry-run change list labels the index row `Kind: "refresh-lessons-tokens"` instead of `"rewrite-links"` (`retire_commands.go:121-123`, keyed on `markdownlinks.LessonsIndexPath`, as `requeststate/state_plan.go:465` already does for its detail). This adds `retire_commands.go` to the captured write set. Value: the plan says what retire will do to the index. Risk: one more file in scope; no reader parses the kind.
- **D-07 (DECIDE & STATE, pre-dispatch)** — The new test is `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite` in `internal/cleanup/retire_test.go`, with exactly these subtests: `refreshes-row-in-retire-commit`, `no-index-changes-nothing-else`, `no-tokens-header-leaves-index`, `no-row-leaves-index`, `mismatched-row-refuses`, `dirty-index-refuses`. The GREEN probe asserts a PASS line for the parent and each subtest. Value: the probe and the builder agree on names. Risk: none.


## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29486 tokens, `slugged: partial` — matches families `guard-on-one-entry-path` (the refresh runs on lifecycle moves but not on retire) and `alternate-writer-contract-drift` (retire is a second writer of satellite links).
- `_dev/primes/lessons-action-files.md` — 9155 tokens, `slugged: partial` — matches family `alternate-writer-contract-drift` by name only; the satellite governs action prose, not this Go change.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Rename and export the helper inside markdownlinks; feed retire's planned document rewrites to it after planChanges; put the index rewrite into documentRewrites/documentPaths so apply, transaction targets, differenceFrom and rollback cover it with no new code; map a helper refusal to RETIRE-LESSONS-INDEX-BLOCKED; label the dry-run entry by path. Tests first. (from the builder hand-back)
- [x] **[APPLY]:** Done as planned in two commits (RED ae738af9 tests only, then GREEN 357c8ddb source). No second dirt check, no retire-only token writer. (from the builder hand-back)
- [x] **[UNIFY]:** git diff --stat main...HEAD lists exactly the 4 Scope files (206 insertions, 7 deletions); git status clean; every hunk read; no debug output; the (bytes + 3) / 4 rule appears in no non-test Go file except move_rewrites.go; go vet and gofmt -l clean. (from the builder hand-back)

## Full Context

See `do-work/user-requests/UR-209/input.md` for complete verbatim input.

*Source: "Retire index tokens: Retire leaves lessons-index token counts stale when it rewrites a satellite link. Value: keeps the index honest."*

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome and the three main files are named, but the retire plan has its own rewrite map, plan-equality check, dry-run change list and transaction targets, and each needs a placement decision before the shared helper can feed it. Exploration settles those seams; no architectural planning is needed.

**Planning:** Not required

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Read at main `81116ef7` (VERSION 0.335.22). All paths below are under `skills/do-work/tools/do-work-cli/`.

**Required-lessons consult.** No `required_lessons` field; the index offers no entry that fits the 2000-token budget. The do-work-cli satellite (29486 tokens) and the action-files satellite (9155 tokens) are both `slugged: partial`, so neither can be narrowed to a family entry; both are recorded under the dropped heading. Read anyway, by family, from `lessons-do-work-cli.md`: `guard-on-one-entry-path` lines 9, 11 (REQ-772: "give the same answer as the other entry path" means call its helper; REQ-788: key the rule on the chokepoint every plan passes) and `alternate-writer-contract-drift` line 121 (REQ-489: sweep every alternate writer of a stored format). Archived REQ-785 Lessons Learned: declaring rewritten documents as transaction targets carried them into the commit with no extra code; REQ-788 Lessons Learned: lift the body unchanged behind the caller, keeping refusal strings byte-identical.

**The helper today.**
- `internal/markdownlinks/move_rewrites.go:102-148` — unexported `lessonsIndexRefresh(repositoryRoot, rewrites)`: no index file, no `Tokens` header or no row for a rewritten path returns `nil, nil`; a matching row whose cell count differs from the header returns a `RewriteRefusal` (line 138); otherwise returns one `DocumentRewrite{Path: LessonsIndexPath, ExpectedBytes, Bytes}`. Rows match on `cells[1]` with backticks trimmed, so the key is the repository-relative slash path.
- Its one caller is `PlanMoveRewrites` (line 85). `PlanMoveRewrites` callers: `internal/requeststate/state_plan.go:498` and `internal/publication/publication_manifest.go:232`. `state_plan.go:465` already labels the index rewrite by comparing with `markdownlinks.LessonsIndexPath`.

**Retire today.**
- `internal/cleanup/retire_plan.go:594-646` `planChanges` — builds the move map to `retired.md` anchors and calls `markdownlinks.RewriteTargets` per tracked Markdown file outside `do-work/` (line 637), storing `plan.documentRewrites[path] = updated` and appending to the sorted `plan.documentPaths`. No index refresh.
- `retire_plan.go:76-128` `buildRetirePlan` — calls `planChanges` last (line 124) and returns `*resultmodel.CommandFinding` refusals built by `retireRefusal(code, nextArgv, evidence...)` (line 130; sets no `AffectedPaths`, so set them on the returned finding).
- `internal/cleanup/retire_apply.go:46` — `targetPaths` = deletions + `retired.md` + `plan.documentPaths`; lines 80-87 write each document with `atomicfile.ReplaceExisting(plan.documentRewrites[path])`; lines 154-158 `differenceFrom` compares `documentPaths` and every `documentRewrites` value with a fresh plan built inside the transaction (line 56). Anything placed in `documentPaths`/`documentRewrites` therefore gets the plan-equality check, the rollback and the commit for free.
- `internal/cleanup/retire_commands.go:121-123` — dry-run change list labels every document `Kind: "rewrite-links"`.
- `internal/gittransaction/git_transaction.go:598-604` — a dirty target that was not opted in refuses with `FailureDirtyTarget` before the mutation callback.

**Tests and fixtures.**
- `internal/cleanup/retire_test.go`: `retireBaseFixture` (line 60, one eligible UR-001 with `REQ-001-x.md`), `runRetireCLI` (97), `retireFindingsFor`/`retireCodes` (112/126), `retireTreeBytes`/`requireSameTree` (146/172), `requireEmptyIndex` (188). `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks` (248) shows the link-rewrite assertions and the committed-paths check via `git show --no-renames --pretty=format: --name-only HEAD`. Shared helpers `cleanupRepository`, `writeCleanupFile`, `commitCleanupFixture` live in `internal/cleanup/cleanup_plan_test.go:228-250`.
- Index fixture shape to copy: `internal/requeststate/state_link_rewrite_test.go:40` (`lessonsIndexFixture`) — header `| Satellite | When it applies | Families | Tokens | Coverage |`.
- Lifecycle and publication proofs that must stay green: `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit`, `TestURClosureRefusesWhenALinkingDocumentIsDirty` (`internal/requeststate/state_link_rewrite_test.go`), `TestClarifyAnswerClosingURRewritesLinksToMovedRecords`, `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty` (`internal/publication/answer_test.go`).

**Concerns.** The sibling REQ-791 edits other files in `internal/cleanup/` (`cleanup_apply.go`, `cleanup_stale_runs.go`, its test); no shared file. REQ-793 edits `move_rewrites.go` line 97 (the dirty refusal string) after this REQ; this REQ must not touch that string.

*Generated by pre-dispatch agent (exploration done directly; the run forbids subagents)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modify) — rename and export lessonsIndexRefresh as RefreshLessonsIndexTokens, update its doc comment and the one call in PlanMoveRewrites; nothing else
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify) — after the link rewrites, call the shared helper on the planned document rewrites; add the index rewrite to the planned documents; map a helper refusal to RETIRE-LESSONS-INDEX-BLOCKED
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify) — label the index entry in the dry-run change list as a tokens refresh
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify) — new test TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite with six subtests

**Acceptance criteria (restated):**
1. After retire commits, the lessons-index row of each rewritten satellite has `Tokens` equal to `ceil(bytes / 4)` of the rewritten satellite, and the index change is in the retire commit.
2. One exported token-refresh helper in `internal/markdownlinks`, called by both PlanMoveRewrites and retire; no second copy of the rule or the table parsing.
3. The index rewrite goes through retire's plan-equality check and rollback (it is one of the planned document rewrites).
4. No index file, no `Tokens` header, or no row for a rewritten satellite: no index change.
5. A matching row whose cells do not line up with the header refuses retire with RETIRE-LESSONS-INDEX-BLOCKED, changing nothing.
6. Retire refuses when `do-work/lessons-index.md` is dirty and retire would rewrite it; lifecycle and publication behavior stay byte-identical (their existing tests stay green).

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `81116ef7` (main HEAD, the UR-209 claim commits); only the claimed working files, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-115416/REQ-792-preflight-probe.sh`: 9 existing tests, about 3s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (163s) at `dd364ee9` (REQ-790's merge, run by its integrator from the previous run's drain-head, stage reuse off). Since that merge only release files, lesson files and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified)

**What was done:** The unexported lessonsIndexRefresh is now the exported RefreshLessonsIndexTokens, with the same body and refusal strings, and PlanMoveRewrites calls it at the same point. Retire's buildRetirePlan calls a new method planLessonsIndexRefresh after planChanges. It passes the planned document rewrites to the shared helper, adds the index rewrite to the planned documents (so the plan check, transaction target, rollback and commit cover it), and maps a helper refusal to RETIRE-LESSONS-INDEX-BLOCKED with the helper's paths. The dry-run change list labels the index entry refresh-lessons-tokens. New test TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite has the six D-07 subtests.

## Decisions (from the builder hand-back)

- **D-08 (DECIDE & STATE)** — The retire refresh lives in a small method `(*retirePlan).planLessonsIndexRefresh()` in `retire_plan.go`, called from `buildRetirePlan` after `planChanges`, instead of inline in `buildRetirePlan`. Value: `buildRetirePlan` stays a flat list of steps, and the method's doc comment says why the index joins the planned documents. Risk: none; same file, same behavior, and the probe's `markdownlinks.RefreshLessonsIndexTokens(` check passes.
- **D-09 (DECIDE & STATE)** — The test passes only `Path` and `Bytes` to the helper (no `ExpectedBytes`), because retire's plan keeps rewritten bytes only and the helper reads nothing else. The helper's doc comment now states that only `Path` and `Bytes` are read, so a future change that starts reading `ExpectedBytes` sees the retire caller. Value: no new field on `retirePlan`. Risk: low; a future edit must honor the comment.
- **D-10 (DECIDE & STATE)** — `mismatched-row-refuses` asserts `AffectedPaths` equals exactly `[do-work/lessons-index.md]` and a non-zero exit, and checks HEAD, tree and index once after both runs (the dry-run cannot move them). Value: one tree check covers both modes. Risk: none.

## Discovered Tasks

*(from the builder hand-back)* none

*(integrator)*
- Cleanup's documentation-link rewrite (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` OperationRewriteLinks) rewrites lesson satellites without refreshing their lessons-index Tokens row; route it through the shared helper (D-11) (review F1 confirms it) -> report only

*(from the review, integrator-judged)*
- Review F2: make the RefreshLessonsIndexTokens doc comment in `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` true (it says every satellite-rewriting command calls the helper; cleanup does not yet), ideally in the F1 follow-up -> report only

## Qualification

**Gate records:** `advance --diff-range 9313114f..4d15339f` reached the qualify phase with both records satisfied: no debug artifacts, and no scope drift (the four touched files are exactly the four Scope files). The first scope-drift run refused SCOPE-DECLARED-NOT-TOUCHED on five Go identifiers and one finding code written in backticks in the Scope list; I removed those backticks only and changed no words.

**RED re-check (integrator):** I exported RED `ae738af9` and ran TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite. The package compiled. Three subtests failed (refreshes-row-in-retire-commit, mismatched-row-refuses, dirty-index-refuses) and three passed (the three no-change cases), exactly as the hand-back says.

**Requirement trace (diff `9313114f..4d15339f`, 4 files, 206 insertions, 7 deletions):**
- One exported helper, two callers, no copy: RefreshLessonsIndexTokens in `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` is the old body renamed. PlanMoveRewrites calls it at line 85, and planLessonsIndexRefresh in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` calls it at line 144. The `(len(...) + 3) / 4` rule exists once in production Go code. Met.
- Index change in the retire commit, through the plan check and rollback: the index rewrite joins documentRewrites and documentPaths, which retire_apply.go already uses for transaction targets, writes and differenceFrom. The fresh plan inside the transaction runs buildRetirePlan again, so it includes the same refresh. Met; subtest refreshes-row-in-retire-commit checks the Tokens value and the committed paths.
- No index, no Tokens header, no row: the helper returns nil and retire adds nothing. Met; three subtests.
- Mismatched row refuses with RETIRE-LESSONS-INDEX-BLOCKED before any change, in both dry-run and commit, because the check runs in buildRetirePlan. Met; subtest mismatched-row-refuses checks HEAD, tree and index.
- Dirty index refuses: the index is a transaction target, so the transaction refuses it as a dirty target (RETIRE-TRANSACTION-FAILED). Met; subtest dirty-index-refuses.
- Lifecycle and publication byte-identical: only the function name changed at the one call site; refusal strings untouched (line 97 unchanged). The gate runs the requeststate and publication suites.

**Scope comparison:** declared four files, touched the same four. No CHANGELOG or VERSION hunk on the branch.

**Entry-path note:** cleanup's documentation-link enrichment (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` line 49 plans it, `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` line 287 writes it) also rewrites tracked Markdown outside do-work/, which includes lesson satellites, and it does not refresh the index row. See D-11.

- **D-11 (DECIDE & STATE, integrator)** — The cleanup link-rewrite path is a real gap in the same rule, but it stays outside this REQ: the REQ's requirements and Scope name retire only, and cleanup rewrites per group at apply time from current bytes, so the fix needs its own plan placement. Recorded as a report-only discovered task. Value: this REQ ships as scoped. Risk: a cleanup run that moves a record linked from a satellite still leaves that row's Tokens stale until the follow-up lands.

<!-- D-XX counter: last used D-11. Next decision: D-12. -->

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `4d15339f11f82a97e719d3a9f3719d67fa0c5e4b`, run in the shared detached checkout with stage reuse off: exit 0, 185 s, first run. The 1-minute load was 3.02 before the start, and no other gate ran. Go per-file budget: the slowest do-work-cli file was a toolbox test at 22.43 s (limit 30 s), so no cleanup test file was over budget and the new test needs no heavy opt-in.
- GREEN probe `bash do-work/runs/work-2026-12-04-115416/REQ-792-probe.sh` (the parent test and six subtests, plus the shared-helper checks), run by `advance` with the gate input: the probe passed and the green-gate record holds the merge revision.

**Result:** ✓ All passing.

**Red-green validation (tdd: true):** I re-ran TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite from a clean export of the RED commit `ae738af9`. The package compiled.
- refreshes-row-in-retire-commit, mismatched-row-refuses, dirty-index-refuses: failed before (no index change in the plan or commit, no refusal, HEAD moved), pass after.
- no-index-changes-nothing-else, no-tokens-header-leaves-index, no-row-leaves-index: passed before and after. They pin that the fix keeps the no-change cases unchanged.

**New tests:** the six subtests above, in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`. The lifecycle and publication link-rewrite tests pass unchanged inside the gate.

**Heavy verification plan** (`9313114f2e87064b8cd1faf3776130a6ec2768b1..4d15339f11f82a97e719d3a9f3719d67fa0c5e4b`; no uncovered paths):
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: all four changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

## Review

**Overall: 98%** | 2026-12-04T12:16:11Z

Reviewer: Gemini 4 Neon (high), through a T3 delegate, standard review (Route B). Full report: `do-work/runs/work-2026-12-04-115416/REQ-792-review.md`.

| Dimension | Score |
| --- | --- |
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Approve. Checks (a) one helper, (b) entry-path sweep, (c) RETIRE-LESSONS-INDEX-BLOCKED before any change, (d) dirty index through the transaction, (e) plan-equality coverage, (f) the line-97 refusal string unchanged, and (g) anti-bloat all passed. Anti-bloat count: one unnamed production method (D-08), five test constants and helpers reused by all six subtests, no decorative tests, no new options or files.

**Important findings:**
- F1 (noncritical): cleanup's documentation-link rewrite (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` line 49, `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` line 287) rewrites lesson satellites without the token refresh. I had found the same gap (D-11) and verified it in the code; `cleanup_git_test.go` rewrites a lessons file through this path. — `impact-rule-change` → report only

**Minor findings:**
- F2 (noncritical): the RefreshLessonsIndexTokens doc comment says every satellite-rewriting command calls it, which is not yet true while F1 stands. Verified. Not fixed here: a comment-only change would need a re-merge and a new gate, and REQ-793 (link refusal names each caller's retry) edits the same file next. — `impact-negligible` → report only

**Integrator check of the review:** I verified F1 and F2 against the code at the merge. I rejected nothing. The reviewer's three suggested tests (index drift between plan and transaction, two satellites in one batch, live installed run) stay suggestions.
**Restatement sweep:** skipped (not the wave's last successful integration).

## Heavy Verification Plan

Base `9313114f2e87064b8cd1faf3776130a6ec2768b1`, target `4d15339f11f82a97e719d3a9f3719d67fa0c5e4b`, manifest `_dev/tests/heavy-lanes.json`, no uncovered paths.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: the four changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

## Heavy Verification Result

Target `4d15339f11f82a97e719d3a9f3719d67fa0c5e4b`, execution revision `4d15339f11f82a97e719d3a9f3719d67fa0c5e4b` (shared detached checkout, browser variable set, no skips). Verified at 2026-12-04T12:16:25Z.
- do-work-cli-integrations: executed, exit 0, 96 s.
- staged-skills: executed, exit 0, 46 s.
- updater: executed, exit 0, 75 s.
- installer: executed, exit 0, 34 s.

## Lessons Learned

**What worked:** Feeding retire's planned rewrites into the lifecycle path's helper and adding the result to retire's own planned documents gave the plan-equality check, the transaction target, the dirty refusal and the rollback with no new code. The six named subtests made the RED re-check and the probe agree on names.

**What didn't:** The helper's new doc comment claimed that every satellite-rewriting command calls it before anyone swept the writers. A grep of the low-level RewriteTargets callers found cleanup's documentation-link rewrite still bypasses it (D-11, review F1).

**Worth knowing:** To check coverage of a rule about a stored format, grep the callers of the lowest-level writer (here RewriteTargets), not the callers of the planner that already holds the rule.

## Orientation

do-work-cli: lessons-index Tokens refresh lives in one exported markdownlinks helper; lifecycle and publication reach it through PlanMoveRewrites, retire through its own plan; cleanup's link rewrite does not yet.

## Timing

Observed 2026-12-04T12:00:25Z to 2026-12-04T12:16:11Z: 15m 46s total, 21m 50s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 9m 02s | 1 |
| verification-gate | 7m 30s | 2 |
| builder-work | 5m 04s | 1 |
| handback-merge | 14s | 1 |

Slowest stage: review / code review, 9m 02s, outcome success.
