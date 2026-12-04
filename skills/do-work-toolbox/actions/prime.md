# Prime Action

> **Part of the do-work-toolbox skill.** Invoked when routing determines the user wants to create or audit prime files. Prime files (`prime-*.md`) are AI context documents — semantic indexes that help an AI coder navigate a utility in minimum tokens. User-facing walkthrough: [`docs/prime-guide.md`](../docs/prime-guide.md).

## When to Use

**Use when:**
- A utility or directory is heavily used by builders and would benefit from a concise routing index (`prime create`).
- Prime files exist and may have drifted from the code — stale refs, broken links, missing primes for new utilities (`prime audit`).
- Onboarding a new directory of AI context docs and you want a health check across all of them.

**Do NOT use when:**
- The utility is tiny (a handful of files) — a prime file adds overhead without saving tokens.
- The user wants to *read* a prime file — that's just a file read, not this action.
- The user wants to build something from a prime file — use `do-work run` or `do-work capture-request:` and let the builder load the prime as context.

## Sub-Commands

The `prime` command accepts a sub-command as its first argument. If no sub-command is given, show the help menu.

| Sub-command | What it does |
|---|---|
| `create <path>` | Generate a new prime file for a utility via interactive Q&A |
| `audit` | Health-check all prime files (stale refs, missing primes, broken links) **and refresh their `## Stakes`** (Req/Value/Risk for decisions) |
| (none) | Show help menu |

---

## Help Menu (no sub-command)

When invoked with no sub-command (`do-work-toolbox prime`), show:

```
prime — manage AI context documents (prime files)

  do-work-toolbox prime create src/auth/    Generate a prime file via interactive Q&A
  do-work-toolbox prime audit               Health-check all primes + refresh their Stakes (value/risk)
```

---

## Sub-Command: `create <path>`

Generate a prime file for the utility at `<path>` — a routing index that helps an AI coder navigate the utility in minimum tokens.

### Principles

- **Target: 15-30 lines for the routing index, ~60 lines and about 6,000 bytes for the whole file.** Every line must save the AI more tokens than it costs to read, and the prime is read in full every time its area is touched — so the budget that matters is the file's, not one section's. Nothing is exempt. Anything that grows per-REQ (accumulated lessons, narrative history) belongs in the satellite `lessons-<name>.md`, which the prime points at and never inlines.
- The AI has `Read`, `Grep`, `Glob`. Don't reproduce what tool calls discover.
- Only include what the AI CANNOT efficiently find: routing, traps, exclusions.
- NO: line numbers, code descriptions, DOM anchors, request flow diagrams, URL params, environment tables, external service catalogs. The AI will discover these via tool calls.
- Follow the **PRIME Files Philosophy** from `crew-members/general.md`: low noise, high value, pointers not copies, no volatile metrics.
- When the area has a requirements file under `<project-root>/docs/product-requirements/` (written by `../../do-work-knowledge/actions/baseline.md`), the prime links to it and restates no rule. Product rules live there; the prime says where the code is.
- Save to `{utility}/prime-{short-name}.md`

### Workflow

#### Step 1: Scan

`Glob` and `Read` the utility directory. Identify:
- Entry points (the 2-4 files an AI should read first)
- Build system (if any)
- Generated/vendor/dead files the AI should skip

#### Step 2: Report

Show the user a 3-line summary: entry points, build system, files to skip. Then proceed to questions.

#### Step 3: Confirm the Scan with Focused Questions

Load `crew-members/clear-questions.md`, then use your environment's ask-user prompt/tool. Ask one decision per prompt with concrete options. When the environment supplies a free-form `Other` path, use that path for corrections/additions instead of presenting a separate “Change” choice that cannot collect the change. Without an `Other` path, offer the conditional “Change”/“Add” choice and collect its text in one short follow-up detail prompt.

**Q1: Confirm Read-first files.** Present the 2–4 entry points found in Step 1 and ask: `Should the prime use this Read first list?`
- `Use this list` — record the scan result as-is
- `Omit the section` — the utility is already self-discoverable
- `Change the list` (only when the tool has no `Other`) — collect specific additions/removals next

The confirmed core-logic entry points (not config or boilerplate) become the **Read first** section.

**Q2: Confirm Do-not-edit files.** Present the generated/vendor/dead/config candidates found in Step 1 and ask: `Should the prime warn agents not to edit these paths?`
- `Use this list` — record the scan result as-is
- `Omit the section` — none of the candidates needs a durable warning
- `Change the list` (only when the tool has no `Other`) — collect specific corrections next

The confirmed dead-code, generated-output, vendor, or misleading-config paths become the **Do not edit** section.

**Q3: Traps — document what the scan found; ask the user only for what the code can't reveal.**

A trap is a **repo-specific fact where the obvious reading of the code is wrong** and which an AI cannot discover by reading files: dev/prod differences, a file that looks editable but is generated, naming that misleads, two-directory patterns. Litmus test: *would a competent AI, reading the code cold, reach a wrong conclusion?* If the code itself reveals it, it's not a trap. If it's a universal truism ("don't break the build"), it's noise.

The burden of finding traps is on **you**, not the user. Traps you surfaced in the Step 1 scan that pass the litmus test go into the draft directly — do not ask the user to generate traps from memory or approve yours item-by-item (users discover traps by getting burned, not on demand; an empty prompt pressures them to invent filler like "the server shouldn't crash"). When presenting each trap, phrase it as *what you'd naturally do → what silently goes wrong* — that shape is what makes a trap legible to the user.

If the scan found traps, first ask one correction decision: `Should I keep these drafted trap lines? Use Other to type a specific correction.`
- `Keep them` — record all drafted lines
- `Record none` — omit the scan-found traps
- `Correct them` (only when the tool has no `Other`) — collect the corrected line(s) next

Then ask the separate lived-experience decision: `Is there a hidden trap only you would know, such as a production-only quirk or a past incident the files do not reveal?`
- `Nothing to add` — finish without another trap; this is a common, healthy answer
- `Add a hidden trap` — collect its description in the prompt's text field or one short follow-up detail prompt; when the environment provides `Other`, use that path to collect it directly

The user's role is **veto + lived experience**, not cold generation: scans reliably find structural candidates, while the separate lived-experience prompt captures historical ones (that one outage, the port chosen to dodge a collision). The result becomes the **Traps** section; if the scan found nothing and the user adds nothing, omit the section entirely — a prime without Traps is healthy, not incomplete.

#### Step 4: Generate

Combine auto-detected facts with user answers. Apply these rules:
- If a section would be empty, omit it entirely
- **Filter trap answers.** Drop any trap that an AI could discover from the code itself, and any universal truism — keep only repo-specific facts where the obvious reading misleads (the Q3 litmus test applies to the user's answers too)
- If there's no build step, omit **Must build**
- Every line must earn its place — "would an AI waste tokens without this?"
- **Spelunk the Stakes.** For the utility's *load-bearing* elements only (the few whose contract, if changed wrong, has real blast radius), read the code and record `Req:` (what it must do / why it exists), `Value:` (what it enables), `Risk:` (what breaks if changed wrong; reversibility). This becomes the `## Stakes` section — its purpose is to let the user make high-impact decisions confidently without re-deriving the context, and it feeds the Value/Risk that `do-work clarify` surfaces. It counts against the file budget like every other section. Load-bearing only; if every element seems to qualify, the utility is too big — split it. No volatile metrics, pointers not copies. When the area has a requirements file (see Principles), a `Req:` line links to its rule there instead of restating it. Omit the section entirely for a utility with no high-stakes elements.

#### Step 5: Write

Create both files in the same operation so the prime's lesson pointer resolves immediately.

Write `{path}/prime-{short-name}.md` using this template:

```md
# Prime: {short-name}

{One line: what this utility is and where it lives.}

## Read first
- `{file}` — {why this one, max 8 words}
{2-4 files max}

## Do not edit
- `{file-or-pattern}` — {why}

## Must build
`{one-liner command}`

## Traps
- **{symptom}** — {cause and fix, one line}

## Stakes
- `{load-bearing element}`
  Req:   {what it must do / why it exists}
  Value: {what it enables}
  Risk:  {what breaks if changed wrong; reversibility}

## Lessons
See [`lessons-{short-name}.md`](lessons-{short-name}.md) — read it before changing what **Read first** or **Traps** name above.
```

(Include `## Stakes` only for load-bearing elements; omit for utilities with no high-stakes surface. Every section counts against the ~60-line / about 6,000-byte file budget. The `## Lessons` pointer is one line and never grows: the satellite accumulates, the prime does not — see `../../do-work/crew-members/general.md` → Lessons Discipline.)

Write `{path}/lessons-{short-name}.md` using this template:

```md
# Lessons: {short-name}

Accumulated lessons for [`prime-{short-name}.md`](prime-{short-name}.md). Read this before changing what that prime's **Read first** or **Traps** sections name.
```

#### Step 6: Post-creation checks

1. Show the user both generated files and ask if anything is missing.
2. Check whether the prime should be registered in CLAUDE.md:
   - **Utility-specific primes** (live in a utility root): NOT registered — discovered by convention via glob
   - **Cross-cutting primes** (shared docs not in a utility root): SHOULD be registered in CLAUDE.md if it has a prime registry section
3. Check if sibling primes exist in the same area. If so, add cross-links.
4. If the area now has 3+ primes, check whether an area index prime exists. If not, suggest creating one.

#### Report

After writing both files, output:

```
Prime created: {path}/prime-{short-name}.md ({line count} lines)
Lessons satellite created: {path}/lessons-{short-name}.md ({line count} lines)
Sections: {list of included sections}
```

---

## Sub-Command: `audit`

Audit the repo's prime file system, **then refresh each prime's `## Stakes` and shrink any prime that outgrew its budget.** Three jobs: (1) a **read-only health check** of the routing index — staleness, missing coverage, broken references; (2) a **write**: spelunk each flagged prime's load-bearing elements and refresh its `## Stakes` (Req / Value / Risk); and (3) a **write in the other direction**: move overflow out of any prime over the ~60-line / about 6,000-byte file budget into its `lessons-<name>.md` satellite.

**What audit writes:** `Read first`, `Do not edit`, and `Must build` are read-only as content. `Traps` is also read-only during health and freshness checks; Step 6.6 is the sole routing-content exception, and may promote an existing utility-wide lesson into one trap line while shrinking. Step 6.5 adds or refreshes `## Stakes`, and Step 6.6 may relocate overflow and write the lesson satellite. Two of audit's three jobs are writes, and one of them **removes** — an audit that can only add is a bloat pump, which is exactly how these files got long. Never tell the user the audit is read-only across the board.

### Conventions

If CLAUDE.md has a section describing prime file conventions, read it to understand the project's specific rules. The general conventions are:
- **Utility-specific primes:** `<utility-dir>/prime-<name>.md` — discovered by convention (recursive glob), NOT registered in CLAUDE.md
- **Satellite docs:** `lessons-<name>.md` (the prime's accumulated lessons — one per prime, written by the work pipeline, never inlined into the prime), `known-bugs-<name>.md` — live alongside the prime
- **Cross-cutting primes:** Registered in CLAUDE.md's prime registry section (if one exists) — only for shared docs that don't live in a utility root
- **Cross-linking:** Primes in the same area must cross-link to each other (not just operational dependencies)
- **Area indexes:** Areas with 3+ primes need one prime that lists all related primes as the entry point

### Step 1: Discover all prime files

```
glob **/prime-*.md
```

Build a table of every prime file with columns: path, utility it documents, last modified.

Skip directories that are clearly not source primes — build output (`dist/`, `build/`, `.next/`), dependencies (`node_modules/`, `vendor/`), and session/scratch artifacts (temp directories, `.cache/`).

### Step 2: Validate each prime file

For each prime file, check:

1. **Key files still exist** — read the prime, extract any file paths it references (e.g., "Read first: `src/index.js`"), verify those files still exist on disk via glob. Flag any that are missing.

2. **Utility directory still exists** — confirm the parent utility directory is populated (not empty/deleted).

3. **Internal links valid** — check any relative markdown links (`[text](path)`) in the prime resolve to real files.

4. **CLAUDE.md link correct** — if the prime has a link back to CLAUDE.md, verify the relative path depth is correct for its location.

5. **No absolute paths** — grep for `file:///` URLs in the prime. All links must be relative from the prime's directory. Flag any absolute paths as portability violations.

6. **Within the file budget** — count the prime's total lines and measure bytes with `wc -c < <prime-path>`. Over ~60 lines or about 6,000 bytes, or with a `## Lessons` section holding more than the one-line satellite pointer, it is over budget: record it for Step 6.6, which moves the overflow rather than merely flagging it.

7. **Cross-links present** — primes in the same area (sharing a parent directory tree) should cross-link to each other, not just for operational dependencies. If two primes are siblings or cousins in the same area (e.g., multiple primes under the same utility root), flag missing cross-links.

8. **Area index exists** — if an area (parent directory tree) contains **3 or more primes**, one prime should serve as the **area index** that lists all related primes. An area index prime is identified by: (a) a filename matching `prime-*-index.md` (e.g., `prime-auth-index.md`), or (b) containing a `## Related Primes` or `## Index` section that lists other primes in the same area. Check if such an index prime exists and whether it lists all primes in that area. Flag areas with 3+ primes but no index prime.

### Step 3: Find utilities without primes

Identify directories that have source code but no prime file. A utility-sized directory typically has its own entry point, build config, or package manifest.

Look for directories containing source files (`.php`, `.js`, `.ts`, `.py`, `.go`, `.rs`, `.rb`, etc.) but no `prime-*.md`. Use the project's directory structure to identify utility-sized units — directories with their own `package.json`, `composer.json`, `Makefile`, `index.*` entry point, or similar markers of an independent unit.

Skip directories that are clearly not utility roots: `node_modules/`, `vendor/`, `dist/`, `build/`, `.next/`, `.git/`, test fixture directories.

If CLAUDE.md defines known utility locations or directory conventions, use those as the primary scan targets. Otherwise, scan the project root with reasonable depth limits (2-3 levels).

Focus on directories that represent distinct utilities or modules — not every subdirectory needs a prime. A directory is a good "missing prime" candidate if:
- It has 5+ source files
- It has its own entry point or build config
- An AI would need multiple tool calls to understand its structure

Report these as "missing prime" candidates.

### Step 4: Audit satellite docs

```
glob **/lessons-*.md
glob **/known-bugs-*.md
```

For each satellite doc, verify its parent directory also has a prime file. Flag orphaned satellites (satellite exists but no prime in the same utility). A `lessons-<name>.md` must pair with the `prime-<name>.md` of the same name — a mismatched pair means one of the two was renamed alone, and the prime's pointer link is dead.

For every source `lessons-*.md` satellite (using Step 1's build/dependency/scratch exclusions), audit `do-work/lessons-index.md` mechanically:

1. **Missing index row:** compare the repository-relative satellite path literally against the index's `Satellite` cells. No row is `LESSONS-INDEX-MISSING`.
2. **Dead index path:** walk every index row and test its literal repository-relative path. A path that does not exist is `LESSONS-INDEX-DEAD-PATH`.
3. **Estimate drift:** recompute `actual` as `ceil(bytes / 4)` with `wc -c`. Let `indexed` be the row's `Tokens` cell with thousands separators removed. The cell is a rough power-of-ten estimate, so only a factor-of-ten miss counts: `actual >= 10 * indexed` or `actual * 10 <= indexed` is `LESSONS-INDEX-ESTIMATE-DRIFT`. The fix rewrites the cell to the nearest power of ten of `actual`, written with thousands separators.
4. **Family-set drift:** collect and sort the unique slugs in literal `[family: <slug>]` markers on lesson bullets. Compare that set in both directions with the row's `Families` cell (the hook's canonical slug set; `none` means empty). Any difference is `LESSONS-INDEX-FAMILY-DRIFT`.
5. **False full coverage:** when the row says `slugged: full`, every lesson bullet line beginning `- ` must carry at least one family marker. Any unmarked bullet is `LESSONS-INDEX-FALSE-FULL`.
6. **Missed Trap promotion:** count occurrences of each literal family marker in the satellite. At two or more, the paired prime's `## Traps` must contain the same literal `[family: <slug>]`; absence is `LESSONS-TRAP-PROMOTION-MISSING`. Pre-slug bullets are not guessed into a family by this mechanical audit.

The index itself may be absent: flag `LESSONS-INDEX-MISSING` once for every discovered lesson satellite, then continue the rest of the prime audit. These checks are read-only health findings; the existing Step 6.6 promotion exception remains the only audit path that writes `## Traps`.

### Step 5: Verify CLAUDE.md registry (if applicable)

Read CLAUDE.md and check whether it has a prime file registry section. If it does:
1. Every path listed in the registry points to a real file
2. No utility-specific primes have been accidentally registered (they should be discovered by convention)
3. The convention description is still accurate

If CLAUDE.md has no prime registry section, skip this step.

### Step 6: Content freshness spot-check

For each prime, do a quick sanity check:
- If it references a dev server command, does that script still exist?
- If it references specific config files, do they still exist?
- If it has a "Do not edit" section with vendor files, are those files still present?

Don't read every line of source code — just verify the pointers are valid.

### Step 6.5: Refresh Stakes — audit WRITES here (don't skip or downgrade to a flag)

Spelunk and **write** `## Stakes` so the user can make high-impact decisions confidently. This is half of why audit exists — the producer absorbs the cost of clarity so the reader doesn't (`crew-members/anti-slop.md` § 1). **Actually edit the file**; do not merely report that Stakes is missing or stale.

Scope the write to the primes that need it (don't re-spelunk a prime whose Stakes already matches the code):
- **Add when missing.** If a prime documents a load-bearing utility but has no `## Stakes`, spelunk its load-bearing elements and **add** the section — `Req:` (what it must do / why it exists), `Value:` (what it enables), `Risk:` (what breaks if changed wrong; reversibility).
- **Refresh when stale.** If an existing Stakes entry points at a removed file or a requirement that no longer holds, **rewrite** it from the current code.
- **Link, don't restate.** When the area has a requirements file under `<project-root>/docs/product-requirements/`, a `Req:` line links to its rule there; a `Req:` line that restates a rule becomes that link.
- **Leave current Stakes alone.** A prime whose Stakes still matches the code needs no write — note it as current.
- **Load-bearing only; no volatile metrics; pointers not copies.** Keep `## Stakes` outside the 15-30 line routing-index budget. If every element seems to qualify, the utility is too big — split it.

Outside Step 6.6's shrink operation, `## Stakes` is the only prime section audit authors from current source. `Read first`, `Do not edit`, and `Must build` stay read-only; `Traps` has only the existing-lesson promotion exception defined in Step 6.6. **Report what you wrote** so the write is visible: end the audit with `Stakes: added M, refreshed N, current K`.

### Step 6.6: Shrink — audit WRITES here too (this is the pass that removes)

Measure each prime as a **whole file**. Over ~60 lines or about 6,000 bytes, or with a `## Lessons` section carrying more than a pointer, it has outgrown what a prime is for: it is read in full every time its area is touched, so every unrelated change pays for all of it.

This is audit's sole routing-content write exception: it may create or append one `## Traps` line only by promoting an existing utility-wide lesson as described below. It does not otherwise rewrite traps or author new routing guidance.

Use byte or token volume to spot unnecessary reading in unrelated phases, never as proof of instruction quality or a reason to delete required rules. For estimated tokens, use `ceil(bytes / 4)` from `../../do-work/actions/capture-reference.md` → Required Lessons Budget Contract.

Relocate, don't delete:

- **Move accumulated lessons out.** Everything under `## Lessons` beyond a single pointer line moves to `lessons-<name>.md` beside the prime (create it with an `# Lessons: <name>` heading and a one-line pointer back). The prime's `## Lessons` becomes exactly one line: `See [`lessons-<name>.md`](lessons-<name>.md) — read it before changing what **Read first** or **Traps** name above.`
- **Promote, don't duplicate.** A lesson that constrains **any** change to the utility is a trap, not a lesson: compress it to one `## Traps` line in the `what you'd naturally do → what silently goes wrong` shape and do **not** also leave it in the satellite. A lesson scoped to one file, function, or subcommand goes to the satellite and is **not** echoed in Traps. Every lesson lands in exactly one place — two homes is how the two copies drift.
- **Carry the links.** A relative link that resolved from the prime resolves from the satellite too (same directory). A link that never resolved because the file ships in a package whose consumers lack `do-work/archive/` becomes the canonical repository URL.
- **Never invent.** Shrinking moves and compresses existing text; it does not rewrite a lesson's claim or drop one because it reads as old. If a lesson looks obsolete, flag it for the user — do not silently delete it.

Report what you moved: end the audit with `Shrink: N primes, M lines relocated`.

### Output Format

Report findings as a structured checklist:

```markdown
## Prime Audit Report — YYYY-MM-DD

### Summary
- Total primes found: N
- Healthy: N
- Issues found: N
- Utilities missing primes: N
- Stakes: added M, refreshed N, current K   ← the write audit performs
- Shrink: N primes over budget, M lines relocated to satellites   ← the write that removes
- Lesson routing: N missing rows, N dead paths, N drift findings, N missed Trap promotions
- Largest prime: `path/prime-foo.md` at N lines / B bytes (budget ~60 lines / about 6,000 bytes)

### Issues

#### Stale references
- [ ] `path/prime-foo.md` references `src/old-file.js` which no longer exists
- [ ] ...

#### Stale or missing Stakes
- [ ] `path/prime-foo.md` Stakes for `src/x.ts` references a removed contract — refreshed
- [ ] `path/prime-bar.md` documents a load-bearing utility but has no Stakes — added
- [ ] ...

#### Over the file budget
- [ ] `path/prime-foo.md` is N lines / B bytes (budget ~60 lines / about 6,000 bytes); M lines of `## Lessons` relocated to `path/lessons-foo.md`
- [ ] ...

#### Missing primes
- [ ] `web/.../some-utility/` has source files but no prime
- [ ] ...

#### Broken links
- [ ] `path/prime-foo.md` has broken link to `../../CLAUDE.md` (wrong depth)
- [ ] ...

#### Absolute paths (portability)
- [ ] `path/prime-foo.md` uses `file:///Users/...` absolute URL — must be relative
- [ ] ...

#### Missing area indexes
- [ ] `web/checkout-eet/` has N primes but no index prime listing them all
- [ ] ...

#### Orphaned satellites
- [ ] `path/known-bugs-foo.md` exists but no prime in that directory
- [ ] ...

#### Lesson routing and index drift
- [ ] `path/lessons-foo.md` — `LESSONS-TRAP-PROMOTION-MISSING`: family `rollback-boundary` appears 2 times but `path/prime-foo.md` has no matching Trap marker
- [ ] `path/lessons-bar.md` — `LESSONS-INDEX-ESTIMATE-DRIFT`: indexed 1,000, recomputed 12,400 (10x or more)
- [ ] `do-work/lessons-index.md` — `LESSONS-INDEX-DEAD-PATH`: `path/lessons-removed.md` does not exist
- [ ] ...

#### CLAUDE.md registry
- [ ] All registered paths valid: YES/NO
- [ ] No utility-specific primes registered: YES/NO

### Recommendations
[Actionable next steps — which primes to update, which to create, which links to fix]
```

Be concise. Only flag actual issues. "Everything looks fine" for a prime is not worth reporting individually.

## Red Flags

- A newly created prime file's routing index is longer than 30 lines, or the whole file is over ~60 lines or about 6,000 bytes — it's drifting into documentation; tighten it, move accumulated content to the satellite, or split the utility.
- A prime's `## Lessons` section holds more than the one-line satellite pointer — the work pipeline is appending to the wrong file (`../../do-work/actions/work.md` Step 8 substep 7 writes satellites), or a shrink pass was skipped.
- `audit` reports Stakes counts but no shrink counts — Step 6.6 was skipped, and the audit only grew the files.
- `audit` reports no issues across the whole repo, but several primes haven't been touched in months — they're likely stale; spot-check before trusting the clean result.
- `create <path>` was run on a path that already has a prime — avoid silent overwrite; ask before replacing.
- A prime file lists line numbers or reproduces code — violates the "pointers over copies" principle; rewrite.
- The **Traps** section contains truisms or facts derivable from the code — the Q3 litmus test wasn't applied; a trap must be a repo-specific fact an AI would read wrong.
- Audit flags missing primes for paths the user doesn't care about (experimental, deprecated) — add an exclusion rather than forcing creation.
- Audit reports lesson routing as healthy without comparing every source satellite to `do-work/lessons-index.md` in both directions — a missing row and a dead row are different failures, and either one breaks claim-time routing.

## Verification Checklist

- [ ] Prime files' routing index is 15–30 lines and the whole file is under ~60 lines and about 6,000 bytes (create mode); no section is exempt, and `## Stakes`, if present, is scoped to load-bearing elements.
- [ ] `audit` ran Step 6.6 and reported `Shrink: N primes, M lines relocated` — every prime over budget had its overflow moved to `lessons-<name>.md`, with each lesson landing in exactly one place (satellite or a `## Traps` line, never both).
- [ ] `audit` actually wrote `## Stakes` where missing/stale (added or rewrote it, not just flagged it) and reported the `added/refreshed/current` counts — it did not describe itself as read-only across the board.
- [ ] No line numbers, no reproduced code, no volatile metrics in the generated prime.
- [ ] `audit` output names each issue by file path and type (stale ref / broken link / missing prime).
- [ ] `audit` recomputed lesson index paths, estimates, family sets, coverage, and twice-seen Trap promotion; each finding uses its named `LESSONS-*` type.
- [ ] "Everything looks fine" primes are omitted from the audit report (only issues are listed).
- [ ] Generated primes follow the PRIME Files Philosophy from `crew-members/general.md`.
