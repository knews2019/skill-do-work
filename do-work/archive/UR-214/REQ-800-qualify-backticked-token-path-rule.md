---
id: REQ-800
title: '[impact-rule-change] The qualify and scope-drift checks read a backticked token as a path only when it looks like one'
status: completed
created_at: 2026-12-04T15:22:53Z
user_request: UR-214
domain: backend
prime_files: [_dev/primes/prime-releases.md]
tdd: true
maintenance: false
route: B
impact: impact-rule-change
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go, skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go, skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go]
related: [REQ-798, REQ-799]
batch: retrospective-yagni-fixes
claimed_at: 2026-12-04T15:25:07Z
dispatch_at: 2026-12-04T15:25:27Z
builder_handback_at: 2026-12-04T15:50:43Z
integration_at: 2026-12-04T15:51:00Z
kb_status: pending
heavy_verified_at: 2026-12-04T16:01:02Z
heavy_verified_revision: 9e99861dfa382e27b544e938935604667c268a39
review_at: 2026-12-04T16:00:24Z
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-04T15:28:14Z
  basis:
    - Route B
    - 3-file write set
    - 4 acceptance criteria
commit: 9e99861dfa382e27b544e938935604667c268a39
completed_at: 2026-12-04T16:01:44Z
release_at: 2026-12-04T16:01:44Z
---
# The Qualify and Scope-Drift Checks Read a Backticked Token as a Path Only When It Looks Like One
## What
The qualify and scope-drift checks read every backticked token on a `- ` bullet line in `## Scope` ("Files I will touch") and `## Implementation Summary` as a file path. A Go identifier, flag or field name in backticks then becomes a "claimed path missing" or "undeclared touch" finding. Change the condition once: a backticked token counts as a path only when it contains `/` or has a file extension.

## Why
Coordinator context: at least four integrators were refused for Go identifiers in backticks. The run guides carry a workaround note instead of a fix (`do-work/runs/work-2026-12-04-145905/INTEGRATOR-GUIDE.md:81`: "keep Go identifiers, flags and field names out of backticks there (three integrators hit this last run)"; `PREDISPATCH-GUIDE.md:18`). A prose habit that every builder must remember is the condition the maintainer wants replaced by one check.

## Detailed Requirements
- One predicate, used by every extractor below, decides whether a backticked token is a path: it contains `/`, or it has a file extension.
- The extractors in `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (verified at capture, main at 0.335.28):
  - `backtickedPathsOnLine` (`:747-759`), used by `scopeDeclaredPaths` (`:711-745`) for the `## Scope` "Files I will touch" list; read by `scope-drift` (`handleScopeDrift`, `:142`, `:151`).
  - `allBacktickedPaths` (`:787-808`), the `## Implementation Summary` reader for `scope-drift` (`:152`), `qualify` (`:289`) and the prior-implementation inventory (`internal/corehelpers/inventory.go:312`).
  - `qualificationSummaryEntries` (`:511-540`), which pairs each Summary path with its `(new|modified|deleted)` verb for `qualify` (`:323`). This is where the refusals come from: `QUALIFY-CLAIMED-PATH-MISSING` (error) for a token that is not on disk, and `QUALIFY-PATH-NOT-IN-DIFF` (warning) (`:343-347`); `scope-drift` raises `SCOPE-UNDECLARED-TOUCH` (error) and `SCOPE-DECLARED-NOT-TOUCHED` (warning) (`:182`, `:185`).
- A line whose backticked tokens are all non-paths reads as having no path. The existing "no backticked paths" results (`:166`, `:291-295`) then apply unchanged.
- The unmatched-backtick refusals stay as they are.
- Tests in `corehelpers/checks_test.go`: a Summary bullet such as ``- `internal/x/y.go` (modified): adds `renderThing` and the `--dry-run` flag`` yields one path, and `qualify` raises no `QUALIFY-CLAIMED-PATH-MISSING` for `renderThing` or `--dry-run`; the same for a Scope bullet under `scope-drift`.

## Constraints
- One condition in one function, not a list of identifier shapes to exclude (`_dev/primes/prime-shell-commands.md` § Closed Enumerations Go Stale).
- Net smaller: if a parser becomes redundant, delete it rather than keep two.
- Unchanged: section headings read, the `- ` bullet requirement, the verb parsing, finding codes and severities.

## Dependencies
None. Related to REQ-799 (one shared coordinator guide folder): once this ships, the backtick trap note in the coordinator guides is stale. Delete it from `_dev/coordinated-runs/` if REQ-799 has already landed; otherwise REQ-799 leaves it out.

## Open Questions
- [~] What counts as a "file extension", and what about root files with neither a slash nor an extension?
  Recommended: a final `.suffix` of 1 to 5 lowercase letters or digits counts (`.go`, `.md`, `.json`, `.sh`); and a token that names an existing file in the repository also counts. Two cases decide this. First, Go selector expressions in backticks such as `os.Lstat` or `card.Preview` would count as paths under a naive `path.Ext` test (".Lstat"), and a version such as `0.335.28` would too (".28"). Second, the repository's own release paths `VERSION` and `justfile` have no slash and no extension; the run guides tell builders to list `VERSION` in Scope when the release classifier asks (`PREDISPATCH-GUIDE.md:18`), and the literal rule would make scope-drift and qualify ignore it silently.
  Also: the literal rule only (slash or `path.Ext` non-empty), accepting that `VERSION` and `justfile` drop out of both checks and selector expressions still count; or slash-or-extension plus a fixed root-file allow-list (rejected at capture: a closed list goes stale).
  → deferred to builder: pick a definition, record it as a decision, and pin `VERSION`, `os.Lstat` and `0.335.28` in a test.

## Builder Guidance
- `firstBacktickedPaths` (`checks.go:761-786`) has no production caller: only `checks_test.go:14` and `:35` call it, and production reads Scope through `scopeDeclaredPaths`. Its two tests (`TestScopeParserUsesOnlyFirstBacktickedPath`, `TestScopeDriftReadsAnnotatedScopeAndEverySummaryPath`) therefore pin a parser no command uses. Delete it and repoint or delete those tests if nothing else needs it; record what you did.
- `qualify` is also reached through `advance`'s gates (`internal/lifecycleadvance/evidence_gates.go:72`, `:80` compose `scope-drift`), so the fix applies to the work loop with no change there.
- No shipped prose states the old behaviour: the Scope template (`skills/do-work/actions/work-reference.md:482-500`) and Implementation Summary template (`:514`) only show backticked paths. The two refusal texts that say "backtick every path" (`checks.go:156`, `:166`) stay true.
- Shipped Go change, so a normal suite version bump and changelog entry per `_dev/primes/prime-releases.md`.

## Capture Decisions
- **Qualify code location:** `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (extractors above); tests in `checks_test.go`.
- **The "file extension" definition is left to the builder** with a recommendation (Open Questions), because the literal reading would count `os.Lstat` as a path and stop checking `VERSION`.
- **Classification:** `domain: backend` (Go). `tdd: true`: `checks_test.go` can fail first on the Summary bullet case. `impact-rule-change`: it changes a checker's predicate that every REQ's qualification runs through. `effort-substantive`: four extractors, a definition choice and tests. No `priority:`: the input ranks no timing.

## Red-Green Proof
**RED prompt/case:** a `checks_test.go` case whose `## Implementation Summary` holds ``- `skills/x/y.go` (modified): adds `renderThing` `` with `skills/x/y.go` present and changed; run `go test ./internal/corehelpers/ -run Qualif` from `skills/do-work/tools/do-work-cli`.
**Why RED now:** `qualificationSummaryEntries` returns `renderThing` as a path, and `qualify` reports `QUALIFY-CLAIMED-PATH-MISSING` for it.
**GREEN when:** only `skills/x/y.go` is returned, `qualify` raises no finding for `renderThing`, the matching `scope-drift` case raises no `SCOPE-UNDECLARED-TOUCH`, and the chosen definition's test pins `VERSION`, `os.Lstat` and `0.335.28`.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing condition-based classifiers"; relevant families `closed-enumeration-for-a-condition` and `paired-predicate-drift` (four extractors must share one predicate).

## Full Context
See `do-work/user-requests/UR-214/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** One predicate (D-01) applied in the one line splitter; the Summary readers call the splitter (D-02); the unused first-token reader goes (D-03); tests through the qualify and scope-drift handlers (D-04).
- [x] **[APPLY]:** RED d0e0fc88, GREEN fe350cd4 on worktree-agent-REQ-800-qualify-backticked-token-path-rule; only the three Scope files changed.
- [x] **[UNIFY]:** `git diff --stat e725151d fe350cd4`: 3 files, 117+/71-. checks.go read in full around the readers (net 14 lines smaller, error texts unchanged); inventory.go one call; checks_test.go two new tests, two removed. gofmt and go vet clean; no debug output.
*Source: (3) the qualify check treats a backticked token as a path only if it has a slash or file extension*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** The change is one predicate in one Go file (`checks.go`) plus its tests. The REQ names every reader and line, and the only open choice (what counts as a file extension, and what to do with root files that have none) is settled below as a decision. No design across packages.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE, plan)** — The path rule. A backticked token is a path when any one of these holds: (1) it contains `/`; (2) its last dot suffix starts with a lowercase ASCII letter and holds only lowercase letters and digits (regexp `\.[a-z][a-z0-9]*$`); (3) it names an existing non-directory entry at the repository root. Accepted: `skills/x/y.go`, `CHANGELOG.md`, `go.mod`, `.gitattributes`, `VERSION` and `justfile` (rule 3, when present). Rejected: `RetryCommand`, `renderThing`, `RefreshLessonsIndexTokens`, `RETIRE-LESSONS-INDEX-BLOCKED`, `--dry-run`, `os.Lstat`, `path.Match`, `sync.Once` (suffix starts uppercase), `x.Run()` (parentheses), `0.335.28` (suffix starts with a digit). Value: every no-slash path the archive's Scope and Summary bullets use (`CHANGELOG.md`, `README.md`, `VERSION`, `justfile`, `.gitattributes`, `.gitignore`) keeps counting, and the identifier shapes that caused refusals drop. Risk: a lowercase selector such as `entry.path` still reads as a path (the old behavior, now rarer); an extensionless root file that does not exist yet (claimed new or deleted) is not checked. Rejected alternatives: the literal `path.Ext` rule counts `os.Lstat` and `0.335.28` and drops `VERSION`; a root-file allow-list is a closed list that goes stale.
- **D-02 (DECIDE & STATE, plan)** — One predicate, `backtickedTokenIsPath(repositoryRoot, token)`, applied in the one line splitter `backtickedPathsOnLine`. `allBacktickedPaths` and `qualificationSummaryEntries` stop carrying their own copies of the split loop and call that splitter, so all four readers share one predicate and one unmatched-backtick check. The three readers gain a `repositoryRoot` parameter (callers in `checks.go` and `inventory.go:312` already hold it). Error texts stay byte-identical.
- **D-03 (DECIDE & STATE, plan)** — `firstBacktickedPaths` has no production caller; it is deleted with its two tests (`TestScopeParserUsesOnlyFirstBacktickedPath`, `TestScopeDriftReadsAnnotatedScopeAndEverySummaryPath`). Their prose tokens (`flex-wrap`, `prose-token`) are covered by the new tests through the production readers.
- **D-04 (DECIDE & STATE, plan; amended at build)** — New test names (fixed for the probe): `TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile` (the D-01 accept and reject table run through qualify, including the REQ's mixed bullet with `renderThing` and `--dry-run`; pins `VERSION`, `os.Lstat`, `0.335.28`; each accepted row is accepted by exactly one rule) and `TestScopeDriftIgnoresBacktickedIdentifiersInScope` (REQ-792's archived Scope bullets, whose five Go identifiers and one finding code made the first scope-drift run refuse: no finding). The plan's third test, a separate qualify mixed-bullet case, was folded into the table test at build, because the table test already runs qualify on that bullet.

- **D-05 (DECIDE & STATE, integration)** — The finalization package's own Implementation Summary reader (legacy ownership proof for archived REQs with no commit field) keeps its split loop. It is not one of the four readers the REQ names, it raises no qualify or scope finding, and an extra prose token in its list only fails to match a dirty path. Value: no change outside the reviewed write set. Risk: a second loop that splits on backticks exists; it decides ownership, not path-ness.

- **D-06 (DECIDE & STATE, integration)** — The review's two root-file findings stay report only. On a case-insensitive disk a backticked lowercase version matches the root VERSION file, and a root link to a folder reads as a file. Value: no extra code for words that need an exact match against one of two extensionless root files. Risk: on macOS such a word yields a scope or qualify finding that Linux would not raise; the author sees it and drops the backticks.
- **D-07 (DECIDE & STATE, integration)** — Brief point 4 and the Restatement Sweep: the two sentences that said every backticked token is read as a path were deleted from `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (step 6) and `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (section 4), keeping the "backtick every path" trap. The same edit fixed REQ-799's two one-line nits: step 3 now gives the full helper path, and step 9 names the worktrees folder (ROOT plus "-worktrees", the folder the worktree command uses). Committed in the finalization commit. Value: the shared guides now match the shipped rule. Risk: none; maintainer prose only.

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Checked at main HEAD `447e6519`. Paths are under `skills/do-work/tools/do-work-cli/internal/corehelpers/` unless they start at the repository root.

**Required lessons consult.** `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` was dropped for budget at capture; its two named families were read. `closed-enumeration-for-a-condition` (REQ-771, REQ-709): state the condition once (D-01 rule), no list of identifier shapes or root names, and pin each caller, since a narrowed predicate changes every caller (scope-drift, qualify, inventory association). `paired-predicate-drift` (REQ-791): one test must fail per rule of the predicate when that rule is disabled; the D-04 table test holds a case that only rule 1, only rule 2 and only rule 3 accept. `git log` on `checks.go`: REQ-684 (the two "no paths" evidence texts) is the last reader change; its tests stay green unchanged.

**Code.**
- `checks.go:142-200` scope-drift: reads Scope at `:151` and Summary at `:152`; the "no backticked paths" refusal at `:166` and the findings at `:182`, `:185` are unchanged.
- `checks.go:289-295` qualify's "lists no backticked file paths" check reads `allBacktickedPaths`; `checks.go:323` reads `qualificationSummaryEntries`; findings at `:343-347`.
- `checks.go:509-540` `qualificationSummaryEntries` has its own split loop (copy 1).
- `checks.go:711-745` `scopeDeclaredPaths` calls `backtickedPathsOnLine` (`:747-759`) for the header rest and each bullet.
- `checks.go:761-786` `firstBacktickedPaths`: no production caller (D-03).
- `checks.go:787-808` `allBacktickedPaths` has its own split loop (copy 2).
- `inventory.go:312` association reads `allBacktickedPaths` with `repositoryRoot` in scope (`inventory.go:295` walk).
- `checks_test.go:12-43` the three parser tests; `checks_test.go:149-180` the REQ-684 qualify tests; `checks_test.go:182` `writeQualificationRequest` builds a Summary from path names.

**Archive evidence.** `do-work/archive/UR-209/REQ-792-retire-refreshes-lessons-index-tokens.md:202` records the refusal: "The first scope-drift run refused SCOPE-DECLARED-NOT-TOUCHED on five Go identifiers and one finding code written in backticks in the Scope list". The pre-removal Scope bullets are in commit `9313114f`; D-04's scope-drift test uses its first bullet. `do-work/archive/UR-209/REQ-791-stale-run-sweep-deletes-mixed-runs.md:209` records one more Go identifier removed from Scope.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modify) — one path predicate used by the one line splitter; the Summary readers call that splitter; the unused first-token reader is deleted
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go` (modify) — three new tests named in D-04; the two tests of the deleted reader are removed
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modify) — passes the repository root to the Summary reader

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go` (reaches the fix through scope-drift and qualify), `skills/do-work/actions/work-reference.md` (its templates show only paths), the run guides under `do-work/runs/` and `_dev/coordinated-runs/` (REQ-799 owns the backtick trap note), `VERSION` and changelogs (integrator).

**Acceptance criteria (restated from REQ):**
- [ ] One predicate decides path-ness for all readers; Scope and Summary bullets with Go identifiers, flags and versions yield only their real paths.
- [ ] qualify raises no QUALIFY-CLAIMED-PATH-MISSING for a backticked identifier or flag; scope-drift raises no SCOPE-UNDECLARED-TOUCH or SCOPE-DECLARED-NOT-TOUCHED for one.
- [ ] The rule test pins `VERSION` (accepted when present), `os.Lstat` and `0.335.28` (rejected); unmatched-backtick refusals and their texts are unchanged.
- [ ] `go test ./internal/corehelpers/ ./internal/lifecycleadvance/` passes, and the diff is net smaller in `checks.go`.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `447e6519` (main HEAD, the UR-213 and UR-214 claim commits); only the claimed working files, `do-work/working/baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-145905/REQ-800-preflight-probe.sh`: 7 existing corehelpers tests, about 1s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (202s) at `166aaa2e` (REQ-796's merge, run by its integrator). Since that merge only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`), one board lesson and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (plan-and-build agent)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)

**What was done:** The qualify and scope-drift checks now read a backticked token on a Scope or Implementation Summary bullet as a path only when it contains a slash, ends in a lowercase-led file extension, or names an existing non-directory entry at the repository root (D-01). One predicate sits in the one line splitter, and the two Summary readers call that splitter instead of their own split loops, so all readers share one rule and one unmatched-backtick check (D-02). The three readers take the repository root, and the inventory association passes it. The first-token reader had no production caller and was deleted with its two tests (D-03). One table test runs the accept and reject rows through qualify, and one test runs REQ-792's archived Scope bullets through scope-drift (D-04). The checks file is 14 lines smaller, and every error text is unchanged. Builder commits d0e0fc88 (RED) and fe350cd4 (GREEN), merged as 9e99861d.

## Discovered Tasks

*(from the builder hand-back)*

- The backtick trap note in the coordinator guides is stale once this ships. `_dev/coordinated-runs/` did not exist on the builder's base, so the builder left it alone. REQ-799 has since landed, so the integrator deletes the two sentences at finalization (brief point 4) → handled at integration.

## Qualification

Passed. The merge range 66dbb44b..9e99861d holds 3 files, 117 insertions and 71 deletions, all under `skills/do-work/tools/do-work-cli/internal/corehelpers/`. This matches the hand-back file manifest and the Scope list exactly.

**Gate records:** the qualify gate and the scope-drift gate both reported satisfied with no findings on the first call (advance with the merge range). No debug output and no P-A-U finding.

**Requirement trace (against the diff and the merged files):**
- One predicate for every reader: backtickedTokenIsPath in checks.go is called only from the line splitter; the scope reader, the Summary reader and the qualify entry reader all call that splitter. A repository-wide search finds no other split loop in corehelpers.
- A line whose tokens are all prose yields no path, so the existing "no backticked paths" results apply unchanged (the splitter returns an empty list and the callers' checks are untouched).
- The unmatched-backtick refusals keep their exact texts (the callers still map the splitter error to the same messages).
- Tests: the table test runs the REQ's mixed bullet (one path, one function name, one flag) and pins VERSION as accepted and the selector, the version number and a flag as rejected; the scope-drift test runs REQ-792's archived bullets. Both named tests pass in the GREEN probe.
- Net smaller: checks.go is 36 insertions and 50 deletions.
- Unchanged: headings read, the bullet prefix rule, the verb parsing, finding codes and severities.

**Scope comparison (Route B):** declared 3 files, touched the same 3 files. The scope-drift gate agrees. Out of scope and found during qualification: the finalization package has its own Summary reader for legacy ownership proof. It is not one of the four readers the REQ names, it raises no finding, and a prose token in its list can never match a dirty path, so it stays as it is (D-05).

## Testing

**Tests run:** repository gate `bash _dev/tests/maintainer-verify.sh` at merge 9e99861d in the detached run checkout (stage reuse off), exit 0, 204 s, first run, 1-minute load 3.13 at start. Slowest test file per Go module: do-work-cli run_scope_capacity_test.go 26.49 s, queue-kanban strict_behavior_regression_test.go 28.18 s; none over the 30 s budget. The REQ probe `do-work/runs/work-2026-12-04-145905/REQ-800-probe.sh` passed through advance (exit 0), which recorded the green gate.
**Result:** pass.
**Red-green validation (tdd: true):** from the hand-back, checked at the merge. RED commit d0e0fc88 holds only the test file: the table test failed with 10 "was read as a path" lines (a function name, a flag, a selector, a version number, a call, a finding code, an absent root name and a root folder among them), and the scope-drift test failed with SCOPE-DECLARED-NOT-TOUCHED on REQ-792's identifiers. GREEN commit fe350cd4 and the merge pass both tests. The builder also disabled each of the three rules in turn and saw the table test fail on that rule's row.
**New/updated tests:** TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile and TestScopeDriftIgnoresBacktickedIdentifiersInScope (new, in checks_test.go); the two tests of the deleted first-token reader were removed; one existing association test now passes a root.
**Heavy verification plan:** range 66dbb44bb70b401440ddefa51a5680fe7a0722f4..9e99861dfa382e27b544e938935604667c268a39; four lanes selected, each with argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`: do-work-cli-integrations, updater and installer (the three files match subtree skills/do-work/tools/do-work-cli), staged-skills (they match subtree skills).

## Review

**Overall: 96%** | 2026-12-04T16:00:24Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 90% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

Reviewer: Gemini 4 Neon (high thought level), one Route B standard review through delegate_task; full report in `do-work/runs/work-2026-12-04-145905/REQ-800-review.md`. Checks (a) to (f), the entry-path sweep (qualify, scope-drift, the shell shims, the advance evidence gates, associate-files and protected inventory reach the predicate with the command's repository root; finalization, doctor and repair validation keep their own readers and raise no path finding) and anti-bloat (0 unrequested helpers, options, files or tests) passed. The integrator verified each finding against the code.

**Important findings:**
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` and `_dev/coordinated-runs/PREDISPATCH-GUIDE.md`: each still says every backticked token is read as a path. Verified. Fixed at finalization by the integrator (D-07), so the Restatement Sweep ends clean — impact-rule-change → fixed in the finalization commit

**Minor findings:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go`: the root-file test uses the file system's own name matching, so on a case-insensitive disk (the macOS default) a lowercase prose word such as version matches the root VERSION file. Verified on this machine. Only two root files lack an extension, so the hit needs that exact word in backticks — impact-user-visible → report only (D-06)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go`: the root-file test does not follow a symbolic link, so a root link to a folder (such as node_modules in a builder worktree) reads as a file — impact-user-visible → report only (D-06)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go`: a backticked shell command that holds a slash or ends in an extension still reads as a path; unchanged from before this REQ — impact-negligible → report only
- (Nit) `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go`: a second Summary reader splits on backticks for legacy recovery; it only matches against dirty paths (D-05) — impact-negligible → report only

**Acceptance:** Pass — Implementation and Integration verified (all 30 Go packages, the probe, the core-checks contract, and a scan of 775 archived REQs that found 0 real paths dropped); Deployment and Live acceptance unassessed.
**Restatement sweep:** UR-214 wave end (REQ-798 "fix none" default, REQ-799 shared coordinator folder, REQ-800 path rule). 0 stale sentences in skills/ and _dev/primes/; 2 stale sentences in _dev/coordinated-runs/, deleted at finalization (D-07).
**Follow-ups created:** none (every finding report only or fixed at finalization)
**Verdict:** Approve

*Reviewed by review-work action (Gemini reviewer, integrator-verified)*

## Heavy Verification Plan

Base 66dbb44bb70b401440ddefa51a5680fe7a0722f4, target 9e99861dfa382e27b544e938935604667c268a39.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the three changed files match subtree skills/do-work/tools/do-work-cli
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the three changed files match subtree skills
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the three changed files match subtree skills/do-work/tools/do-work-cli
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the three changed files match subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target 9e99861dfa382e27b544e938935604667c268a39, execution revision 9e99861dfa382e27b544e938935604667c268a39, no lane skipped.
- do-work-cli-integrations: executed, exit 0, 99 s
- staged-skills: executed, exit 0, 32 s
- updater: executed, exit 0, 71 s
- installer: executed, exit 0, 30 s

## Lessons Learned

**What worked:** testing each rule of the predicate with a row only that rule accepts, then disabling each rule once, proved all three rules matter. Running the archive's real Scope and Summary bullets through the rule (the reviewer scanned 775 records) showed no real path drops.
**What didn't:** the plain "slash or extension" rule from the REQ would have counted Go selectors and version numbers as paths and dropped VERSION and justfile; the capture had to leave the definition open.
**Worth knowing:** an "exists at the repository root" test inherits the disk's name matching, so on macOS a lowercase word can match an uppercase root file (D-06). The finalization package keeps its own Summary reader for legacy recovery (D-05).

## Orientation

The qualify and scope-drift checks in the do-work CLI's core helpers read Scope and Implementation Summary paths through one line splitter and one path rule; the advance evidence gates and the inventory association reach the same rule.

## Timing

Observed 2026-12-04T15:25:27Z to 2026-12-04T16:01:02Z: 35m 35s total, 52m 01s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 30m 09s | 2 |
| review | 9m 24s | 1 |
| verification-gate | 8m 56s | 2 |
| planning | 3m 16s | 1 |
| handback-merge | 16s | 1 |

Slowest stage: builder-work / builder worktree build, 25m 16s, outcome success.
