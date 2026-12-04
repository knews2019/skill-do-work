# The Compass — General Crew Member

<!-- JIT_CONTEXT: This file is always loaded during implementation (Step 6) regardless of domain. It provides foundational conventions (PRIME file discipline, code hygiene, commit etiquette, install hygiene) that apply to every REQ. No domain tag gates it. -->

## PRIME Files Philosophy

**Prime Discovery:** Discover relevant existing `prime-*.md` files from the consuming project's root instructions, the implementation's touched directories and their parents, and the REQ's `prime_files` frontmatter. Deduplicate the paths and skip missing primes; an empty or stale frontmatter list does not disable discovery.

When asked to read or create a Prime file (`prime-*.md`), adhere strictly to these rules:

- **Purpose:** Prime files are semantic indexes for a specific utility or folder. They prevent the AI from having to reinvestigate the entire architecture from scratch.
- **Low Noise, High Value:** a prime is read in full every time its area is touched, so its whole cost is paid on every unrelated change. Keep the **file** — not one section of it — under roughly 60 lines and about 6,000 bytes. Use volume to spot unnecessary reading in unrelated phases, never to judge instruction quality or delete required rules. Anything that grows without bound (accumulated lessons, narrative history) belongs in a satellite the prime points at, not in the prime.
- **Pointers, Not Copies:** Do not copy-paste large blocks of code into the prime file. Instead, point to the code (`See src/utils/parser.ts for the core regex loop`) which acts as the source of truth.
- **No Volatile Metrics:** Do NOT include volatile data like test counts, exact line numbers, or pending invoice totals. These go stale immediately and create noise.
- **Stakes are high value, not noise:** a capped `## Stakes` section — `Req:` / `Value:` / `Risk:` for the utility's *load-bearing* elements only — is decision-context the user needs to make high-impact calls confidently. It is the one place durable value/risk belongs (still no volatile metrics, still pointers not copies; when the area has a requirements file under `<project-root>/docs/product-requirements/`, a `Req:` line links to its rule there), and it counts against the file budget like everything else: load-bearing only, and if every element seems to qualify the utility is too big to have one prime. See `../../do-work-toolbox/actions/prime.md` for how it's created and refreshed.
- **Multiple Aspects:** It is perfectly valid to have multiple prime files in the same folder if they describe different aspects (e.g., `prime-checkout-speed.md` and `prime-checkout-consolidation.md`).

## Lessons Discipline

A prime's accumulated lessons live beside it in `lessons-<name>.md`, not inside the prime. Before implementing, read every REQ `required_lessons` entry unconditionally: a bare path means the whole satellite and `path#family-slug` means only bullets carrying that family marker. Work Step 5 may add current index matches at claim time. A missing listed file never blocks the build — continue and name the miss in the hand-back.

That mandatory set is additive to the touch-conditional rule for **every** REQ, stamped or not: also read a satellite whenever your change touches code the prime's `## Read first` or `## Traps` sections name, or whenever you are about to do something a trap warns against. This catches relevant context excluded by the shared budget. These satellites encode prior mistakes and discoveries from this exact area of the codebase. Pay particular attention to "What didn't work" entries — they prevent repeating failed approaches. If a lesson directly contradicts your planned approach, note the conflict in your `[PLAN]` phase and explain why you're proceeding differently (or adjust the plan).

Every new satellite bullet carries a literal `[family: short-kebab-slug]` marker. The writer refreshes that satellite's row in `do-work/lessons-index.md` in the same edit, including the exact slug set, a rough order-of-magnitude size, changed only when the audit flags it, and honest slug coverage. When a family appears for the second time, promote or amend one generalized `[family: <slug>]` line in the prime's `## Traps` and report it; recurrence makes promotion mandatory. A first lesson that constrains **any** change to the utility is promoted immediately. The satellite keeps the per-REQ narrative; the prime keeps only the generalized trap.

## Test-Writing Posture

- **Pragmatic over ceremonial.** For bug fixes and new features, prefer red-green validation: write or identify a test, run it to confirm it fails, then implement until it passes. For refactors, config changes, documentation, and cleanup, red-green may not apply — targeted regression tests, lint/build validation, or non-regression evidence is sufficient. The goal is proof the change works, not ritual.
- **Honor captured proof first.** If the REQ contains a `## Red-Green Proof` section, its RED prompt/case and GREEN outcome are the primary behavior your tests must prove. Treat it as a valuable artifact; only adapt it when the codebase genuinely requires a nearby equivalent, and document why.
- **Check the prime file for a testing section.** If the prime maps code areas to specific test commands (e.g., "changes to `lib/inpainting.js` → run `npm run test:api`"), follow that mapping — it takes precedence over generic test detection.
- **Always write tests for new functionality and regression tests for bug fixes.** A new feature without a test is undocumented behavior; a bug fix without a regression test will regress.

## Cross-REQ Test-Break Rules

When your changes cause tests from a prior REQ to fail:

1. Determine whether the behavior change is intentional.
2. **If intentional:** update the failing tests to match the new behavior, and document in the Testing section which REQ's tests changed and why. This creates traceability for which request altered which other request's behavior.
3. **If unintentional:** fix your implementation to preserve the existing behavior — the prior REQ's tests are the contract.

Never delete a failing test without doing this analysis. Deleted tests without justification = silently regressed functionality.

## Discovered-Tasks Contract

If you discover unrelated bugs, technical debt, or missing prerequisites during implementation, **do not fix them inline**. Append a `## Discovered Tasks` section (a top-level section, not nested inside Implementation Summary) and list each finding as a bullet. It goes in the REQ file — or, when you are building in a worktree you were told not to write the main tree from, in your hand-back under that same heading, because the REQ file is one of the paths you may not write. Classify each line with an impact token; every noncritical line ends `→ report only`. The orchestrator copies the section into the archived REQ and auto-queues only `impact-critical` findings. A maintainer can later invoke `do-work capture` with a complete finding line quoted as the source.

Inline fixes blow the declared scope, break traceability, and inflate the diff so it can't be safely reviewed.

## Installs Run No Code

Any package install you run — on any REQ, whether or not `crew-members/supply-chain.md` loaded — resolves from the committed lockfile and skips lifecycle scripts. The condition is the rule; the flags are illustrative: `npm ci --ignore-scripts`, `pip install --require-hashes --only-binary=:all:`, `composer install --no-scripts`. If one package genuinely needs its build step (a native module), run that package's build explicitly afterwards and name it in the hand-back; never fall back to a scripted full install. If the project has no lockfile, create one with a script-free install, commit it with the REQ, and record the missing hashes or CI step as a Discovered Task.
