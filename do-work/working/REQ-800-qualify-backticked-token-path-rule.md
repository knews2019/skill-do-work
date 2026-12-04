---
id: REQ-800
title: '[impact-rule-change] The qualify and scope-drift checks read a backticked token as a path only when it looks like one'
status: claimed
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
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-04T15:28:14Z
  basis:
    - Route B
    - 3-file write set
    - 4 acceptance criteria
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

<!-- D-XX counter: last used D-04. Next decision: D-05. -->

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
