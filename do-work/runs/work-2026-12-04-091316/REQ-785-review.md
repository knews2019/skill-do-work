## Review: REQ-785

**Approve** — REQ-785 (rewriting links to moved records on lifecycle transitions) ships clean, passes all four packages and live UR-205 dry-run, with 4 important and 3 minor report-only findings.
Route B | `41b75a3b` (`b41f5b01..41b75a3b`)

### What's built & immediate risk
- Stdlib leaf `internal/markdownlinks` scans, resolves, and rewrites relative and first-party `origin` GitHub blob URLs (keeping form and `#fragment`). Wired `requeststate`, `cleanup`, and `retire`; lifecycle rewrites refresh `do-work/lessons-index.md` `Tokens`; `cleanup.md` and `retire.md` updated.
- **Immediate risk on REQ-785 finalization (F2):** `lessons-do-work-cli.md` links REQ-784 (release guard) and REQ-786 (retire append test). Editing `lessons-index.md` or `lessons-do-work-cli.md` in Step 8.4 before `finalize --auto-manifest` triggers `LINK-REWRITE-BLOCKED` even under `supplied_commit`. Commit maintainer lessons after finalization.

### Checks (a)–(i)
- **(a) Entry-path sweep:** `git grep -n "func rewriteMarkdownTargets\|func .*RewriteTargets"` hits only `internal/markdownlinks/markdown_links.go:99` (+ test, dated HTML report). `requeststate` movers (`claim`, `recover-claim`, `complete`, `fail`, `cancel`/abandon) hit `planLinkRewrites` (`state_plan.go:96,532`) -> `RewriteTargets`. `cleanup` Passes 0–3 hit `EnrichDocumentationLinks` (`cleanup_git.go:49`) and `OperationRewriteLinks` (`cleanup_apply.go:287`). `retire` shares one predicate: `retireMarkdownReferences` (`retire_plan.go:559`) calls `ScanLinks`; `planChanges` (`retire_plan.go:637`) calls `RewriteTargets`. **Gap (F1):** `publication/answer.go` (`clarify`/stakeholder UR closure) and `defer_gate.go` move `do-work/` files via `MutationMove` (create+remove) without `markdownlinks`.
- **(b) D-12 cost:** 844 tracked Markdown files outside `do-work/`. Three read-only runs of `do-work-cli.sh --repo-root ROOT --format json complete REQ-785 ... --dry-run` (UR-205 closure + rewrites): `real 0.50s / 1.50s / 0.77s` (`user+sys 0.21–0.29s`). Acceptable.
- **(c) D-11 / D-08:** Typed at `state_plan.go:504-565` (`LINK-REWRITE-BLOCKED` on dirty/unreadable docs or malformed index row; non-git skip via `rev-parse --is-inside-work-tree`). Dirty doc tested; D-08 covered implicitly by non-git plan tests; unreadable/malformed refusals untested (M1); D-11 also hits `supplied_commit` Step 8.4 (F2).
- **(d) Lifecycle rewrite vs release payload:** `finalization_prepare.go:116-200` has no overlap check. Cannot fire today (`CHANGELOG.md` links only `docs/changelog/`). Scratchpad reproduction fails mid-transaction (`FINALIZATION-RELEASE-CONFLICT` + `FINALIZATION-ROLLBACK-INCOMPLETE`) (F3).
- **(e) Origin blob slug:** `BlobPrefixFromOrigin` (`markdown_links.go:134-155`) parses https and `git@github.com:` `origin`; missing/non-GitHub origin returns `""` and rewrites relative links only (`TestBlobPrefixFromOriginRemote`, `TestRewriteTargetsRepointsRelativeAndBlobLinks`).
- **(f) Release guard:** `TestReleaseGuardIgnoresClosureLinkRewrites` passes (`primary_commit`). Scratchpad test confirms `supplied_commit` + REQ-784 `earlier_merge_hashes` still refuses `RELEASE-WITHOUT-SHIPPED-CHANGE`.
- **(g) RED really failed:** Archived `b2b2fe6c` in scratchpad: `markdownlinks` failed compile (`undefined: RewriteTargets/BlobPrefixFromOrigin`); `cleanup` failed (`blob-URL link operation missing`); `requeststate` failed (omitted docs/index; dirty control returned `STATE-APPLIED`); `finalization` failed (`commit_paths` omitted rewritten doc/satellite). GREEN `3467f6f1` passes all 7.
- **(h) Anti-bloat:** 13 files (12 Scope + 1-sentence `retire.md`, D-10). Added: 1 leaf package (4 funcs, 3 types, 2 consts), 1 struct + 1 field in `requeststate`, 2 helpers in `state_plan.go`, 0 CLI flags, 7 named tests, 0 decorative tests.
- **(i) Restatement Sweep (UR-205 wave end: REQ-784 release guard, REQ-786 retire append test, REQ-785):** REQ-784/REQ-786 recorded no sweep elements; swept all three topics across `skills/` and `_dev/primes/`. Zero stale prose for REQ-784/REQ-786; `retire.md:38`, `work-finalization-reference.md:15`, `work-reference.md:730` are current. Stale sentences (report only):
  1. `_dev/primes/prime-releases.md:13` -> `- [family: canonical-link-outlives-its-target] Moving a linked file outside a lifecycle transition (e.g. changelog archives, or non-origin links) breaks canonical links -> sweep in the same change; lifecycle moves (complete, cancel, cleanup, retire) rewrite relative and first-party blob URLs automatically, and a valid prefix still does not prove target existence.`
  2. `_dev/primes/lessons-releases.md:9` -> replace last two sentences with: `Since REQ-785, lifecycle moves (complete, cancel, cleanup, retire) rewrite relative and first-party blob URLs in tracked Markdown outside do-work/ (and refresh do-work/lessons-index.md tokens) in the same commit, or refuse LINK-REWRITE-BLOCKED; manual sweeps remain needed only for non-lifecycle moves or non-origin links.`
  3. `skills/do-work/actions/cleanup.md:195` -> replace `(any relative spelling of it)` with `(any relative spelling or this repository's own GitHub blob URL)`.
  4. `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:193,199` -> add `internal/markdownlinks/` to Package routing and note link rewrites on `internal/requeststate/`.

### Acceptance & Suggested Testing
All 6 REQ criteria delivered (noting F1). `go test -count=1`: `markdownlinks` 0.45s, `requeststate` 9.38s, `cleanup` 39.24s, `finalization` 67.38s (PASS). Scratchpad mutations (disable blob prefix, skip index refresh, skip dirty check) all caught; `retire` blob-URL rewrite/hold, unreadable-doc refusal, and `supplied_commit` + `earlier_merge_hashes` pass.
- **Suggested testing (2):** (1) Live acceptance (unassessed): after UR-205 closes, verify `lessons-do-work-cli.md` links to REQ-784/REQ-786 point to `archive/UR-205/` and `shipped-package-reference-contract.sh` passes; (2) add shipped tests for M1.

## Review

**Overall: 93%** | 2026-12-04T10:01:30Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 88% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- **F1** (`internal/publication/answer.go:400,417-423,947-997`; `defer_gate.go:200`, Important): `answer` UR closure and `defer-gate` move `do-work/` files via `MutationMove` without `markdownlinks`; scenario: doc links `user-requests/UR-NNN/input.md` or working REQ, leaving a dead link — impact-user-visible -> report only
- **F2** (`internal/requeststate/state_plan.go:545-565`; `finalization_prepare.go:119`, Important): dirty-doc `LINK-REWRITE-BLOCKED` blocks `supplied_commit` Step 8.4 `--extra-path` edits to `lessons-index.md`/satellites, and prepare drops `Refusal.Paths`; scenario: finalizing a closing REQ with a Step 8.4 lesson refuses without naming the dirty file — impact-user-visible -> report only
- **F3** (`internal/finalization/finalization_prepare.go:116-200`; `finalization_apply.go:80,227-240`, Important): prepare allows lifecycle/release target overlap (cannot fire today); scenario: release-owned doc linking a moved record fails mid-transaction (`FINALIZATION-RELEASE-CONFLICT` + `FINALIZATION-ROLLBACK-INCOMPLETE`) — impact-user-visible -> report only
- **F4** (`_dev/primes/prime-releases.md:13`; `_dev/primes/lessons-releases.md:9`, Important): Restatement Sweep — both prescribe manual canonical-link sweeps on every UR closure; scenario: agents act on pre-REQ-785 behavior — impact-rule-change -> report only

**Minor findings:**
- **M1** (`state_link_rewrite_test.go`, `retire_test.go`, `finalization_closure_links_test.go`, Minor): no shipped tests for unreadable-doc refusal (`state_plan.go:529`), malformed index row (`state_plan.go:605`), `retire` blob-URL rewrite/hold (`retire_plan.go:559,637`), or `supplied_commit` + `earlier_merge_hashes`; scenario: regressions pass `go test` — impact-negligible -> report only
- **M2** (`skills/do-work/actions/cleanup.md:195`, Minor): Restatement Sweep — bullet 2 still says `(any relative spelling of it)`; scenario: reader skips first-party blob URLs — impact-user-visible -> report only
- **M3** (`skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:193,199`, Minor): Restatement Sweep — Package routing omits `internal/markdownlinks/`; scenario: builder checks `internal/cleanup/` first — impact-negligible -> report only

**Acceptance:** Pass — Implementation & Integration verified (4 packages green, live UR-205 dry-run over 844 files in 0.50–1.50s, RED `b2b2fe6c` and 3 mutations confirmed); Deployment/Live unassessed.
**Restatement sweep:** redefined lifecycle/cleanup/retire link-rewrite scope (relative + first-party `origin` blob URLs) and automatic UR-closure link rewriting; unread for the sweep: REQ-784, REQ-786 (wave topics swept directly).
**Suggested testing:** 2 items
**Follow-ups created:** None (7 findings report only)

*Reviewed by review-work action*
