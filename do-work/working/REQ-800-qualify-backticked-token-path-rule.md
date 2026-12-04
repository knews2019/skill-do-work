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
impact: impact-rule-change
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go, skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go]
related: [REQ-798, REQ-799]
batch: retrospective-yagni-fixes
claimed_at: 2026-12-04T15:25:07Z
dispatch_at: 2026-12-04T15:25:27Z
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: (3) the qualify check treats a backticked token as a path only if it has a slash or file extension*
