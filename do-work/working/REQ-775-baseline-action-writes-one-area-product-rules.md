---
id: REQ-775
title: 'Baseline action writes one feature area''s product rules'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-776, REQ-777, REQ-778, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
domain: general
prime_files: [_dev/primes/prime-action-files.md]
write_set: [skills/do-work-knowledge/actions/baseline.md, skills/do-work-knowledge/SKILL.md, skills/do-work-knowledge/actions/help.md, skills/do-work/actions/help.md, skills/do-work-toolbox/actions/prime.md, _dev/tests/staged-skills-contract.sh]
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
- `skills/do-work-knowledge/actions/baseline.md` (create) — the `baseline <area>` and `baseline areas` action.
- `skills/do-work-knowledge/SKILL.md` (modify) — argument-hint, description and routing row.
- `skills/do-work-knowledge/actions/help.md` (modify) — menu line.
- `skills/do-work/actions/help.md` (modify) — suite list of knowledge actions.
- `skills/do-work-toolbox/actions/prime.md` (modify) — a prime whose area has a requirements file points to it instead of restating rules.
- `_dev/tests/staged-skills-contract.sh` (modify) — register the new action file and its route.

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
