# Review: REQ-794

**Approve** — REQ-794 (rough token counts; neutral link-refusal retry) deletes the refresh and retry plumbing cleanly across all 18 Scope files; 1 stale line sits outside Scope.
Route B | `826d5b7d` (`373080a7..826d5b7d`, 18 files, +87/-422, net -335)

## Checks (a)–(h)
- **(a) Deletion — PASS.** `git grep` over `skills/`: 0 live hits for `RefreshLessonsIndexTokens` (`lessons-do-work-cli.md:13` history), `RetryCommand`, `RETIRE-LESSONS-INDEX-BLOCKED` (`CHANGELOG.md:35`), `refresh-lessons-tokens` (`CHANGELOG.md:34`), `LessonsIndexPath`, or `commandName` on `PlanMoveRewrites` (`move_rewrites.go:43`).
- **(b) Readers — PASS.** `prime.md:253,362` strips commas and flags `LESSONS-INDEX-ESTIMATE-DRIFT` only at 10x (D-02). `capture-reference.md:73,77-78` keeps budget 2000 (D-03), calls bare cost a rough power of ten, and keeps `path#family-slug` measured as `ceil(bytes / 4)` (D-04). Live `wc -c` of all 7 satellites matches `do-work/lessons-index.md:7-13`; selection is unchanged.
- **(c) Refresh prose — FAIL (outside Scope).** Required greps (`refresh.*token`, `tokens = `, `(bytes+3)`, `ceil(bytes`, `wc -c`) pass in Scope; wider `lessons-index` grep hits F1.
- **(d) Neutral sentence & pin — PASS.** `move_rewrites.go:85` holds exact D-13 text once in Go. `finalization_closure_links_test.go:242-262` pins 1 `LINK-REWRITE-BLOCKED` line, 1 line with `"commit or restore"` + `"finalize again"` (`finalization_commands.go:351`), and 0 `"transition"` lines.
- **(e) Entry paths — PASS.** `go build ./...` passes. Both `PlanMoveRewrites` callers match: `state_plan.go:494` (lifecycle/UR closure, `advance`, `recover`, `finalization_prepare.go:158`, `finalization_apply.go:284`, `already_green.go:255`) and `publication_manifest.go:232` (`answer`, `defer-gate`, `capture-files`, `release`). `RewriteTargets` callers (`retire_plan.go:637`, `cleanup_git.go:49`, `cleanup_apply.go:324`) and Go code have 0 `lessons-index` hits; `move_rewrites.go:47` excludes `do-work/**`.
- **(f) Anti-bloat — PASS.** Net -335 lines in the 18 Scope files; 0 unrequested files, options, helpers, or decorative tests (2 smaller helpers replace 4 index helpers in `finalization_closure_links_test.go`).
- **(g) Go vet & test — PASS.** `go vet` and `go test -count=1` pass on all 5 packages (`markdownlinks` 0.67s, `cleanup` 41.16s, `requeststate` 11.79s, `publication` 27.67s, `finalization` 75.80s).
- **(h) Restatement sweep (UR-210, rough tokens/neutral retry) — 1 finding (F1).** `work-finalization-reference.md`, `retire.md`, `review-work.md:329`, both identical `general.md` copies, `capture-reference.md`, `prime.md`, `prime-releases.md`, and all 7 `lessons-*.md` headers agree; old retry phrases have 0 live hits (`CHANGELOG.md:13-17` history; `finalization_closure_links_test.go:250` is finalize's outer-hint error text). REQ-793's (caller-named retry) bullet (`lessons-do-work-cli.md:14`, `guard-on-one-entry-path`) still gives the reversed advice; kept as history (D-12) for REQ-794's lesson to supersede.

## Findings & Unassessed
- **Important (F1):** `skills/do-work-knowledge/actions/baseline.md:81` refreshes a satellite's index row because a removed bullet changes its size — impact-rule-change → report only
- **Unassessed:** Deployment (consumer install/update); Live acceptance (`prime audit` on a 10x-drifted satellite).

## Review

**Overall: 99%** | 2026-12-04T14:04:57Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- `skills/do-work-knowledge/actions/baseline.md:81` still instructs agents to refresh a satellite's `do-work/lessons-index.md` row because a removed bullet can change its size, contradicting the audit-only `Tokens` rule — impact-rule-change → report only

**Minor findings:** None
**Acceptance:** Pass — Implementation and integration stages exercised (`go build ./...`, `go vet`, `go test -count=1` on all 5 Go packages, grep/diff audits, and live satellite `wc -c` checks); deployment and live acceptance unassessed.
**Restatement sweep:** redefined lessons-index `Tokens` semantics (rough power-of-ten estimate, audit-only refresh) and `LINK-REWRITE-BLOCKED` retry wording (neutral sentence naming no command); 1 stale restatement found at `skills/do-work-knowledge/actions/baseline.md:81` (outside Scope)
**Suggested testing:** 2 items
**Follow-ups created:** None (1 finding report only)
**Verdict:** Approve

*Reviewed by review-work action*
