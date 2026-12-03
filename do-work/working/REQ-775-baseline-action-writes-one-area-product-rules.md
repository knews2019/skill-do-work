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
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
claimed_at: 2026-12-03T22:20:23Z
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
