---
id: REQ-775
title: 'Baseline action writes one feature area''s product rules'
status: completed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-776, REQ-777, REQ-778, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
domain: general
prime_files: [_dev/primes/prime-action-files.md]
write_set: [skills/do-work-knowledge/actions/baseline.md, skills/do-work-knowledge/SKILL.md, skills/do-work-knowledge/actions/help.md, skills/do-work/actions/help.md, skills/do-work-toolbox/actions/prime.md, _dev/tests/staged-skills-contract.sh, skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go, skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas_test.go, skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go, skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go, README.md, skills/do-work/SKILL.md, skills/do-work-toolbox/SKILL.md, skills/do-work/crew-members/general.md, skills/do-work-toolbox/crew-members/general.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-03T22:20:49Z
  basis:
    - Route B
    - 4-file write set
    - 2 subsystems involved
    - 3 acceptance criteria
claimed_at: 2026-12-03T22:20:23Z
route: B
dispatch_at: 2026-12-03T22:26:19Z
builder_handback_at: 2026-12-03T22:33:56Z
integration_at: 2026-12-03T22:35:03Z
review_at: 2026-12-03T23:06:49Z
heavy_verified_at: 2026-12-03T23:06:49Z
heavy_verified_revision: 792bc57030ea1c1d9d9c1bc45600b5c6611cd9c5
kb_status: pending
commit: 792bc57030ea1c1d9d9c1bc45600b5c6611cd9c5
completed_at: 2026-12-03T23:07:23Z
release_at: 2026-12-03T23:07:23Z
---
# Baseline Action Writes One Feature Area's Product Rules

## What

Add a `baseline <area>` action to `do-work-knowledge`. Each run writes the product rules in force for one feature area into `docs/product-requirements/`, and turns that area's prime into a pointer to those rules.

## Why

The suite has no home for the rules a product must follow. `skills/do-work-toolbox/actions/prime.md:3` defines a prime as a routing index per utility. Step 7.5 sends close-time lessons to `lessons-*.md` satellites (`skills/do-work/actions/work-review-reference.md:66-68`). `docs/decisions/` holds decisions, not rules in force. So on a long-lived project the only record of a rule is the REQ that introduced it. The consumer owner asked to "keep an up-to-date product requirement definition based on which we could rebuild the system". REQ-776 (retire command) also gates on this action's area map.

## Detailed Requirements

- New action file under `skills/do-work-knowledge/actions/`, routed from that skill's `SKILL.md`. One feature area per run. The action text says to pilot on one area before the rest.
- A baseline is the one current description of what the product must do. It lives in `docs/product-requirements/`, one file per feature area, in plain words. Each rule has exactly one home.
- A rule entry holds the rule in the present tense, the reason, and the proof: a named test or a manual check that can be repeated.
- Write the rules top-down from the current code, the tests and the area's prime. Read the area's archived REQs only for decisions, exceptions and rejected alternatives. Never summarise old REQs with a model to produce rules.
- When intent and behaviour disagree, record a pending question for the owner. Never resolve the disagreement silently, and never assume the code or the test is right.
- In the commit that writes an area's rules, remove the old copies of those rules from the matching prime and lessons file, and leave a one-line pointer under each moved heading. A prime becomes a short pointer: where the code is, plus links to the rules.
- `docs/product-requirements/areas.md` is the area map. It lists every feature area with its requirements file, its prime, the prime names that archived REQs used for it, and a state: `covered` or `not covered`.
- `baseline areas` builds the first draft of the area map from the code folders and from the `prime_files` and `domain` values of all REQs, and lists the areas that have no prime.
- Create a prime only for a whole feature area, never for one request. Coverage is judged per feature area, never request by request.

## Constraints

- No model-written summary per old REQ (batch constraint).
- No change to the REQ template or to what a new REQ records.
- `baseline check` and `baseline rebuild-drill` are out of scope: the triage pushed them back until a first area exists.

## Dependencies

None. REQ-776 (retire command) and REQ-779 (rule edit at REQ close) depend on this REQ.

## Builder Guidance

Decide whether `baseline areas` is a deterministic CLI step or an action step; drafting the map from frontmatter values is mechanical, judging areas is not. Keep the action short; judgment stays in prose, exact sequences go in a script. The area map format is what REQ-776 reads for its coverage gate, so state its exact line shape in the action.

## Red-Green Proof

**RED prompt/case:** In a fixture project with one feature area, a prime holding two rules, and two archived REQs, ask for `do-work-knowledge baseline <area>`.
**Why RED now:** No baseline action exists; routing finds nothing.
**GREEN when:** `docs/product-requirements/<area>.md` holds each rule once with reason and proof; a grep for each rule's sentence finds the requirements file and nothing in the prime or lessons file; `areas.md` lists the area as `covered`.
**Validation:** Inferred during capture

## Finding Provenance

Finding 1, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C1, new action `baseline`** (`skills/do-work-knowledge/actions/`, new file): write the product rules for one feature area per run into `docs/product-requirements/`, and turn that area's prime into a pointer."
- **Original severity:** none given.
- **Evidence:** `skills/do-work-toolbox/actions/prime.md:3` (prime is a routing index); `skills/do-work/actions/work-review-reference.md:66-68` (lessons go to satellites); `skills/do-work-knowledge/actions/` has no baseline action.
- **Surface-cost:** N/A (adds a capability, not a defense).
- **Verdict:** Discuss; user answered Accept on 2026-12-03.
- **Remedy:** a `baseline <area>` knowledge action that writes one area's rules and the area map, piloted on one area.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` (bare only) — matches "adding an action file".

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Builder: one action file in the house shape, an exact area-map table, a deterministic tally for `baseline areas`, registration in the router, both menus and the staged contract lists, one sentence in `prime.md`.
- [x] **[APPLY]:** Builder: as planned, plus the declared `baseline-areas` command (D-01).
- [x] **[UNIFY]:** Builder: `git diff --stat 718efa9d..2bfc293b` (10 files, 308 lines) reviewed file by file; contract regressions, shipped-reference contract, instruction-reading volume, `go test`/`go vet`/`gofmt` on `knowledgecommands` and `git diff --check` all clean; Red-Green Proof walked by hand on a fixture.

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C1 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear (one new knowledge action, an area-map format, and a prime-to-pointer rule), but where it plugs into `do-work-knowledge` routing and how existing knowledge actions are shaped needs discovery.

**Planning:** Not required

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

- **Routing to register the action:** `skills/do-work-knowledge/SKILL.md:4` (argument-hint), `:9` (package description), `:13-21` (routing table); `skills/do-work-knowledge/actions/help.md:8-18` (menu); `skills/do-work/actions/help.md:42` (suite list of knowledge actions).
- **Test enumerations:** `_dev/tests/staged-skills-contract.sh:137-150` (`knowledge_files` lists each action file) and `:353-358` (`sibling_route_contracts`, e.g. `'do-work-knowledge|bkb'`). `_dev/tests/contract-regressions.sh` enforces router budgets.
- **Closest shape:** `skills/do-work-knowledge/actions/memory.md` (161 lines): `> **Part of the do-work-knowledge skill.**` blockquote, Philosophy, sub-command sections, CLI delegation, Red Flags. `setup-memory.md` (90) and `memory-value.md` (102) are the short end.
- **Action-file rules** (`_dev/primes/prime-action-files.md`): justify the action in its description, update SKILL.md/help/next-step surfaces, follow the template in `_dev/primes/lessons-action-files.md#template`, cross-package links use the literal relative path, never cite `CLAUDE.md` from shipped files, descriptions are triggers.
- **Deterministic home if needed:** `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go:16-31` lists knowledge CLI commands; actions call them as `do-work-cli --format json <cmd> ...` (`skills/do-work-knowledge/actions/interview.md:77`).
- **Prime definition:** `skills/do-work-toolbox/actions/prime.md:3` (routing index), size cap about 60 lines (`:216`, `:291`), `## Lessons` holds a single satellite pointer line (`:299`), "pointers not copies" (`:52`). No convention yet points a prime at a rules file.
- **Guides:** knowledge guides live in `skills/do-work-knowledge/docs/` (bkb, dream, interview, prompts); memory has none, so a guide is optional.
- **Concern:** a consumer project's areas, primes and archive are unknown to the suite, so the action must work from whatever `prime_files` values the archive holds, including names whose prime no longer exists.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work-knowledge/actions/baseline.md` (create) — the baseline area and baseline areas action.
- `skills/do-work-knowledge/SKILL.md` (modify) — argument-hint, description and routing row.
- `skills/do-work-knowledge/actions/help.md` (modify) — menu line.
- `skills/do-work/actions/help.md` (modify) — suite list of knowledge actions.
- `skills/do-work-toolbox/actions/prime.md` (modify) — a prime whose area has a requirements file points to it instead of restating rules.
- `_dev/tests/staged-skills-contract.sh` (modify) — register the new action file and its route.
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go` (create, added at hand-back: D-01) — the baseline-areas tally.
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas_test.go` (create, added at hand-back: D-01) — its tests.
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go` (modify, added at hand-back: D-01) — register the handler.
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go` (modify, added at hand-back: D-01) — registration count.
- `README.md` (modify, added at review: M3) — knowledge package list names the baseline.
- `skills/do-work/SKILL.md` (modify, added at review: M3) — knowledge package list names the baseline.
- `skills/do-work-toolbox/SKILL.md` (modify, added at review: M3) — knowledge package list names the baseline.
- `skills/do-work/crew-members/general.md` (modify, added at review: D-09) — the Stakes bullet says a Req line links to the requirements file.
- `skills/do-work-toolbox/crew-members/general.md` (modify, added at review: D-09) — the same clause in the toolbox copy.

**Acceptance criteria (restated from REQ):**
- [ ] `do-work-knowledge baseline <area>` routes to a new action that writes one area's rules to `docs/product-requirements/<area>.md`, each rule once, in the present tense, with reason and proof.
- [ ] Rules are written top-down from code, tests and the area's prime; archived REQs are read only for decisions, exceptions and rejected alternatives; no model summary of old REQs.
- [ ] An intent-versus-behaviour disagreement becomes a pending question for the owner, never a silent resolution.
- [ ] The commit that writes an area's rules removes their old copies from the prime and lessons file and leaves a one-line pointer under each moved heading.
- [ ] `docs/product-requirements/areas.md` lists each area with its requirements file, prime, archived prime names and `covered`/`not covered`, in an exact line shape REQ-776 can read; `baseline areas` drafts it and lists areas without a prime.
- [ ] A prime is created only for a whole feature area; coverage is judged per area; the action says to pilot on one area first.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `718efa9d`; only the claimed working file, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-775-preflight-probe.sh`: contract regressions and the shipped package reference contract, 21s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (152s) at `718efa9d`, from the detached checkout `.git/work-run-2026-12-03-222020/drain-head` (stage reuse off)
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Decisions

- **D-01** (from the builder hand-back, DECIDE & STATE) `baseline areas` uses a deterministic `do-work-cli baseline-areas` command, not prose plus shell. Grouping values into areas stays as judgment in the action. The archive mixes three quoting forms of `prime_files`, the tally must test file existence, a shell version passed the 5-line limit, and the typed repository model already parses these fields. The four `knowledgecommands` files join `## Scope` and `write_set`.
- **D-02** (from the builder hand-back, DECIDE & STATE) An area with an open pending question stays `not covered`. The retire command gates on `covered`, and retiring the REQs that hold the evidence for an open disagreement would remove what the owner needs to answer it.
- **D-03** (from the builder hand-back, DECIDE & STATE) Pending questions live under `## Pending questions` in the area's requirements file, and the owner is asked through `crew-members/clear-questions.md` when present. No queue item is created, because the REQ forbids queue or template changes and the question belongs beside the rule it blocks.
- **D-04** (from the builder hand-back, DECIDE & STATE) A prime name appears in at most one row, and a REQ with no `prime_files` value maps to no area. This keeps the mapping rule unambiguous for REQ-776 (retire command), which must hold such a REQ's UR.
- **D-05** (from the builder hand-back, DECIDE & STATE) `baseline-areas` counts a domain only when the field is written; the typed record's `general` default would inflate the tally.
- **D-06** (from the builder hand-back, DECIDE & STATE) No Just recipe and no `command-line-guide.md` entry for the command: both live outside the write set, and the action calls the launcher directly as `dream.md` does.
- **D-07** (from the builder hand-back, DECIDE & STATE) A rule with no proof yet is written with `Proof: none yet`, never with an invented test name.

- **D-08** (orchestrator, from review finding I1) `areas.md` gains a second table, `| Request | Area |`, which may have no rows and whose `Area` must name an area row. A REQ is mapped only when every one of its `prime_files` values matches a row, or when the request table assigns it; otherwise REQ-776 (retire command) holds its UR. Reason: with one table, a REQ with no prime or with an unrowed prime had no way to be mapped at all, so the retire command could never retire it.
- **D-09** (orchestrator, from review finding I2) When an area has a requirements file, a prime's Stakes `Req:` line links to its rule instead of restating it; `Value:` and `Risk:` stay because work hand-backs and `clarify` read them. Applied in `baseline.md` step 7, `prime.md` (create Step 4 and audit Step 6.5) and both `crew-members/general.md` copies. Reason: a restated `Req:` line is a second home for the rule, which the one-home rule forbids.
- **D-10** (from the builder hand-back addendum, DECIDE & STATE; accepted by the coordinator) A prime that serves many areas, such as a shell-conventions prime, stays out of every area row; its REQs are assigned in the `| Request | Area |` table. Reason: this stops cross-cutting primes from becoming fake feature areas and keeps D-04 (one row per prime name) unambiguous.
- **D-11** (from the builder hand-back addendum, DECIDE & STATE) Each `BASELINE-PRIME-PRESENT`/`BASELINE-PRIME-MISSING` finding carries the sorted ids of the REQs that name it in `affected_ids`, so step 5 can list the REQs with an unrowed value without a shell scan. Cost: longer JSON on a large archive.

- **D-12** (integrator) The staged-skills heavy lane at `48498f1a` went red: its runtime-reference check read the area map's example cell `docs/product-requirements/checkout.md` (`baseline.md:32`) as a path inside the knowledge package, which has its own `docs/`. I added `docs/product-requirements/` to that check's consumer-docs prefixes in `_dev/tests/staged-skills-contract.sh`, beside `docs/kb/` and `docs/decisions/`, with a comment. Rejected: rewriting the example as `<project-root>/docs/...`, because the map's cells are repo-relative by contract and REQ-776 (retire command) compares them byte for byte with `prime_files` values, so the example must show the real cell form.
- **D-13** (integrator, from the review re-check) Fixed re-check findings F1 to F3 in the same builder-branch commit (`0655689a`) because each is one sentence or a few lines and F1 and F2 feed the retire command's safety. F1: the mapping rule now needs at least one `prime_files` value before "every one matches a row", so an empty list no longer maps vacuously. F2: `baseline <area>` step 4 reads the REQs the mapping rule maps to the area through either table. F3: `baseline-areas` counts a prime name listed twice in one REQ once; the first test's fixture gives REQ-002 a duplicate name, and removing the dedupe makes that test fail (`REQ-001,REQ-002,REQ-002`, 3 REQs). F4 (prime create Step 5 template placeholder) stays report only: Step 4 states the link rule two screens earlier.
- **D-14** (integrator) No lifecycle timing event was recorded. `record-timing-event` ends every span at the moment it is called and has no end-time option, so every span recorded after the fact would be overstated. The builder-work event was skipped as the brief says. The measured walls are in `## Testing` and `## Heavy Verification Result`.

<!-- D-XX counter: last used D-14. Next decision: D-15. -->

## Implementation Summary

**Files changed:**
- `skills/do-work-knowledge/actions/baseline.md` (created)
- `skills/do-work-knowledge/SKILL.md` (modified)
- `skills/do-work-knowledge/actions/help.md` (modified)
- `skills/do-work/actions/help.md` (modified)
- `skills/do-work-toolbox/actions/prime.md` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go` (created)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas_test.go` (created)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go` (modified)
- `README.md` (modified, review fix M3)
- `skills/do-work/SKILL.md` (modified, review fix M3)
- `skills/do-work-toolbox/SKILL.md` (modified, review fix M3)
- `skills/do-work/crew-members/general.md` (modified, review fix D-09)
- `skills/do-work-toolbox/crew-members/general.md` (modified, review fix D-09)

**What was done:** A new `do-work-knowledge baseline` action (93 lines) writes one feature area's rules into `<project-root>/docs/product-requirements/<area>.md`: one home per rule, each with the rule, its reason and its proof, written top-down from code, tests and the prime, with archived REQs read only for decisions, exceptions and rejected alternatives. A disagreement between intent and behaviour becomes a pending question in the requirements file and keeps the area `not covered` (D-02, D-03). The same commit turns the prime and lessons copies into one-line pointers and refreshes the satellite's `lessons-index.md` row. `areas.md` has one exact table (`| Area | Requirements | Prime | Archived prime names | State |`) and a stated mapping rule for REQ-776 (D-04). `baseline areas` drafts the map from a new `do-work-cli baseline-areas` tally of every REQ's `prime_files` and written `domain` values, which also reports prime names whose file is missing (D-01, D-05). The action is routed from the knowledge router, both help menus and the staged contract lists; `prime.md` says a prime links to its area's requirements file and restates no rule.

**Review fixes (builder commit `3abd598e`, merged as `48498f1a`):** `areas.md` gains the `| Request | Area |` table, the mapping rule is rewritten (D-08), and a new parse contract says how both tables are read (M1). A Stakes `Req:` line links to its rule when the area has a requirements file, in `baseline.md`, `prime.md` and both `general.md` copies (D-09). `baseline areas` lets a cross-cutting prime stay out of every row (D-10) and lists the REQs to assign, using REQ ids now carried on each prime finding (D-11). The test fixture adds an unreadable REQ and a directory named like a prime (M2). The `README.md` and both `SKILL.md` package lists name the baseline (M3). The duplicate `## Rules` section is gone (N1).

**Integration fixes (integrator commit `0655689a` on the builder branch, merged as `792bc570`):** the staged-skills contract accepts `docs/product-requirements/` as a consumer path (D-12); the mapping rule needs at least one `prime_files` value, step 4 reads REQs mapped through either table, and `baseline-areas` counts a duplicated prime name once per REQ (D-13).

## Qualification

**Gate records:** `advance REQ-775 --diff-range b077f8ed..003f354e` returned qualify and scope-drift `success` (after the Scope bullets stopped backticking command names, which scope-drift read as paths).

**Requirement trace against `git diff b077f8ed..003f354e -- . ':!do-work/'` (10 project files):**
- **Routing:** `skills/do-work-knowledge/SKILL.md` (argument-hint, description, routing row `baseline` → `./actions/baseline.md`), both help menus, and the staged contract's `knowledge_files` and `sibling_route_contracts`.
- **Rules file:** `baseline.md` writes `<project-root>/docs/product-requirements/<area>.md`, one home per rule, each with rule, reason and proof (`Proof: none yet` when none exists, D-07); top-down from code, tests and prime; archived REQs only for decisions, exceptions and rejected alternatives; no model summary.
- **Disagreements:** a pending question in the requirements file keeps the area `not covered` (D-02, D-03).
- **Move in one commit:** the prime and lessons copies become one-line pointers, and the satellite's `lessons-index.md` row is refreshed in the same commit.
- **Area map:** exact header `| Area | Requirements | Prime | Archived prime names | State |`, state `covered`/`not covered`, mapping rule for REQ-776 (D-04); `baseline areas` drafts it from the `baseline-areas` tally, which also lists REQs without a prime and prime names whose file is missing (D-01, D-05).
- **Whole areas only:** a prime only for a whole feature area, coverage per area, pilot on one area first.
- **Prime:** `prime.md` says a prime links to its area's requirements file and restates no rule.

**Scope:** declared 10 files after D-01; touched the same 10. No `VERSION`, `CHANGELOG`, lessons or `do-work/` path. No debug output in the added lines (qualify reports none).

**Re-run after the review fixes (integrator, cumulative range `b077f8ed..48498f1a`):** `advance` refuses a second qualify pass once `## Qualification` exists, so I ran the gates directly: `do-work-cli qualify --request-path <REQ> --diff-range b077f8ed..48498f1a` returned `success` with no findings, and `do-work-cli scope-drift --request-path <REQ>` returned `success`. `git diff --stat b077f8ed..48498f1a -- . ':!do-work/'` shows 15 project files (337 insertions, 13 deletions): the 10 above plus the 5 added at review (`README.md`, both `SKILL.md` package lists, both `crew-members/general.md` copies), all now in `## Scope` and `write_set`. Trace of the fixes: I1 → the `| Request | Area |` table and the rewritten mapping rule in `baseline.md` (D-08); I2 → the Stakes `Req:` link clause in `baseline.md` step 7, `prime.md` create Step 4 and audit Step 6.5, and both `general.md` copies (D-09); M1 → the **Parse contract** paragraph; M2 → the unreadable REQ and the directory named like a prime in the first test's fixture; M3 → the three package lists; N1 → `## Rules` deleted and the duplicate Red Flag replaced. Still no `VERSION`, `CHANGELOG`, lessons or `do-work/` path, and no debug output in the added lines.

**Re-run after the integration fixes (range `b077f8ed..792bc570`):** `qualify --diff-range b077f8ed..792bc570` and `scope-drift` both returned `success`. The diff is still the same 15 project files (346 insertions, 13 deletions); `0655689a` touched only files already in `## Scope` (`_dev/tests/staged-skills-contract.sh`, `baseline.md`, `baseline_areas.go`, `baseline_areas_test.go`).

## Testing

**Tests run:** `bash do-work/runs/work-2026-12-03-222020/helpers/gate.sh <merge> <log>` (runs `bash _dev/tests/maintainer-verify.sh` with stage reuse off in the detached checkout `.git/work-run-2026-12-03-222020/drain-head`), then `advance REQ-775 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-775-probe.sh` (green-gate recorded, focused probe `BLOCKED-PROBE-SUCCEEDED` in under 2 s).
**Result:** ✓ All passing at the final merge `792bc570`: gate exit 0 in 164 s (load 2.20); probe green (3 named Go tests plus the shipped package reference contract).

**Earlier gate runs:** `003f354e` (coordinator) exit 0 in 170 s; `48498f1a` exit 0 in 146 s (load 4.75). The staged-skills heavy lane at `48498f1a` exited 1 (D-12); after the fix all six lanes are green at `792bc570`.

**Red-green validation:** `tdd: false`; the builder walked the Red-Green Proof by hand on a fixture (hand-back `## Red-green evidence`: no route and no action file at `718efa9d`, `UNKNOWN-COMMAND` for `baseline-areas`; GREEN rules file, pointers and `covered` row after). Integrator check for D-13 F3: with the per-REQ dedupe removed, `TestBaselineAreasTalliesPrimeNamesDomainsAndUnprimedRequests` fails (`docs/prime-auth.md|REQ-001,REQ-002,REQ-002`, 3 REQs); with it, the test passes.

**New tests added:**
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas_test.go`: `TestBaselineAreasTalliesPrimeNamesDomainsAndUnprimedRequests` (quoting forms, missing names, written-domain-only, unreadable REQ, directory named like a prime, duplicate name in one REQ), `TestBaselineAreasTreatsEscapingPrimeNameAsMissingAndRefusesArguments`.
- The M2 unreadable-REQ case joined the first test's fixture rather than a new test, so the probe's test list did not change.

**Existing tests updated (cross-REQ impact):**
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go`: knowledge handler registration count 18 → 19 (new `baseline-areas`).
- `_dev/tests/staged-skills-contract.sh`: `knowledge_files` and `sibling_route_contracts` list the new action; the runtime-reference check accepts `docs/product-requirements/` (D-12).

**Heavy verification plan:**
- Range: `b077f8edfa594ddef0309269313aa4c2f206abee..792bc57030ea1c1d9d9c1bc45600b5c6611cd9c5` (coverage uncertain for this run's helper and probe files, so all six lanes are selected)
- queue-kanban-javascript, queue-kanban-browser, do-work-cli-integrations, staged-skills, updater, installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>` — coverage is uncertain for `do-work/runs/work-2026-12-03-222020/` helper, probe and progress files

**Timing:** no timing event recorded (D-14); the builder-work event was skipped as the integrator brief says, because the hand-back landed at 22:33:56Z and recording it later would charge the builder with the wait.

*Verified by work action*

## Review

**Overall: 96%** (re-check) | 2026-12-03T23:06:49Z

**First review** (independent Claude reviewer, range `b077f8ed..003f354e`, report `do-work/runs/work-2026-12-03-222020/REQ-775-review.md`): 88%, Approve. Findings and resolution, all fixed by the builder in `3abd598e` and verified at `48498f1a`:
- I1 (no map home for REQs without a prime, partial mapping undefined) → D-08: `| Request | Area |` table and rewritten mapping rule.
- I2 (prime create/audit and both `general.md` copies would restate moved rules in Stakes `Req:`) → D-09: `Req:` links to the rule when a requirements file exists.
- M1 (parse details unstated) → **Parse contract** paragraph.
- M2 (unreadable-REQ and `IsRegular` branches untested) → both pinned in the first test's fixture.
- M3 (stale package lists) → `README.md` and both `SKILL.md` lists name the baseline.
- N1 (`## Rules` and a Red Flag restated the steps) → deleted and replaced.

**Re-check** (Gemini 4 Neon via delegate, range `003f354e..48498f1a`, report `do-work/runs/work-2026-12-03-222020/REQ-775-review-recheck.md`): 96%, Approve. I1, I2, M1, M2, M3 and N1 all resolved with file:line evidence; restatement sweep over `skills/` and `README.md` for the Stakes `Req:` rule found both `general.md` copies identical and no reader that restates `Req:` (`clarify`, `work-reference.md`, `work-selection-reference.md` read `Value:`/`Risk:` only). Anti-bloat: 0 unrequested helpers, options, files or decorative tests. I verified each new finding against the code:
- F1 `baseline.md` mapping rule vacuously true for empty `prime_files` — confirmed, fixed (D-13).
- F2 `baseline <area>` step 4 skipped request-table REQs — confirmed, fixed (D-13).
- F3 duplicate prime name in one REQ double-counted — confirmed (`decodeFlowList` keeps duplicates), fixed with a failing-first fixture line (D-13).
- F4 `prime.md` Step 5 template placeholder omits the link form — impact-negligible → report only.

**Integrator finding outside the reviews:** the staged-skills heavy lane went red on the area map example (D-12), fixed in `0655689a`; gate and all six heavy lanes green at `792bc570`. The `0655689a` delta (4 files, 16 insertions, 7 deletions) was checked by me against F1-F3 and the red lane, not re-reviewed by a third reviewer.

**Verdict:** Pass — Approve

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `b077f8edfa594ddef0309269313aa4c2f206abee`
- Target: `792bc57030ea1c1d9d9c1bc45600b5c6611cd9c5`
- queue-kanban-javascript: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — coverage uncertain for this run's helper, probe and progress files
- queue-kanban-browser: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — same reason
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — same reason
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — same reason
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — same reason
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — same reason

## Heavy Verification Result

- Target: `792bc57030ea1c1d9d9c1bc45600b5c6611cd9c5`; execution revision `792bc57030ea1c1d9d9c1bc45600b5c6611cd9c5` (detached checkout `.git/work-run-2026-12-03-222020/drain-head`, `QUEUE_KANBAN_BROWSER` set)
- queue-kanban-javascript: executed, exit 0, 7 s
- queue-kanban-browser: executed, exit 0, 76 s
- do-work-cli-integrations: executed, exit 0, 72 s
- staged-skills: executed, exit 0, 33 s
- updater: executed, exit 0, 69 s
- installer: executed, exit 0, 30 s
- Earlier drain at `48498f1a`: staged-skills exited 1 (D-12); the other five were green.

## Lessons Learned

**What worked:** A fixture walk of the Red-Green Proof found a real gap (the lessons-index row after a bullet moves) and an ambiguity in the parse contract (split before strip) that no test would have caught.

**What didn't:** The builder's checks (`contract-regressions.sh`, `shipped-package-reference-contract.sh`) passed, but the staged-skills heavy lane runs a second runtime-reference check with its own consumer-path allow list, so a consumer path the builder could not prefix with `<project-root>/` (a cell of an exact table format) went red only at the heavy drain.

**Worth knowing:** A shipped table format whose cells are repo-relative paths cannot use the `<project-root>/` prefix; such a consumer folder needs a line in `staged-skills-contract.sh`'s consumer-docs prefixes, and only `--heavy-lane staged-skills` proves it.

## Orientation

Knowledge package: `skills/do-work-knowledge/actions/baseline.md` owns the product-requirements baseline and the `areas.md` two-table format; its deterministic half is `do-work-cli baseline-areas` in `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go`. [MAP CHANGED]
