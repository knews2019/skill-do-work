# Baseline Action

> **Part of the do-work-knowledge skill.** Writes the product rules in force for one feature area into `<project-root>/docs/product-requirements/<area>.md`, turns that area's prime into a pointer to them, and keeps the area map `<project-root>/docs/product-requirements/areas.md`. Invoked by `do-work-knowledge baseline <area>` or `baseline areas`. It sits in the knowledge package beside `actions/bkb.md` because both keep retained knowledge; this one keeps the single current statement of what the product must do, so nobody has to rebuild it from old REQs.

A baseline is the one current description of what the product must do. It lives in `<project-root>/docs/product-requirements/`, one file per feature area, in plain words. Each rule has exactly one home.

## When to Use

**Use when:**
- The user wants an up-to-date product requirement definition, or asks which rules one part of the product follows.
- Old archived REQs are the only record of a rule and the user wants that rule stated once.
- A project starts a baseline: run `baseline areas` first to draft the area map.

**Do NOT use when:**
- The text is debugging or implementation experience: it stays in the prime's `lessons-<name>.md` satellite.
- The user wants a prime created or audited as a routing index: `../../do-work-toolbox/actions/prime.md`.
- A rule must change in the code: capture it with `../../do-work/actions/capture.md`; this action records rules, it never changes behaviour.

## Input

`$ARGUMENTS` is `areas` or `<area>`, where `<area>` is a kebab-case row name in the area map. Bare `baseline` prints both forms and the map's `not covered` rows, then stops.

## The Area Map

`<project-root>/docs/product-requirements/areas.md` holds two Markdown tables. Prose may sit around them. Other suite tools parse both tables, so keep their shape exact.

The area table has this header row and one row per feature area:

```markdown
| Area | Requirements | Prime | Archived prime names | State |
| --- | --- | --- | --- | --- |
| checkout | `docs/product-requirements/checkout.md` | `src/checkout/prime-checkout.md` | `src/checkout/prime-checkout.md`, `src/cart/prime-cart.md` | covered |
| billing | none | none | `billing/prime-invoices.md` | not covered |
```

- **Area:** a kebab-case area name.
- **Requirements:** the backticked repo-relative path of the area's requirements file, or `none`.
- **Prime:** the backticked repo-relative path of the area's prime, or `none`.
- **Archived prime names:** comma-separated backticked `prime_files` values that archived REQs used for this area, including names whose file no longer exists, or `none`.
- **State:** exactly `covered` or `not covered`. `covered` means the requirements file exists, holds every rule of the area, and has no open pending question.

The request table assigns the REQs that the area table cannot map. It has this header row and one row per REQ id, and may have no rows; `Area` must name a row of the area table:

```markdown
| Request | Area |
| --- | --- |
| REQ-042 | checkout |
```

**Parse contract.** A table starts at its exact header row, matched after trimming the padding in each cell, and ends at the first line that does not start with `|`. Each cell is compared after trimming spaces and stripping one pair of backticks; values then match byte for byte. `none` is a literal, not a path. Split an `Archived prime names` cell on commas first, then trim and strip each item.

**Mapping rule:** a REQ maps to every area whose `Prime` or `Archived prime names` contains one of its `prime_files` values, plus the area its id is assigned in the request table. A REQ is mapped only when it has at least one `prime_files` value and every one of them matches a row, or when the request table assigns it. Otherwise it is unmapped, and the retire command holds its UR. A prime name appears in at most one row.

## Steps

### `baseline areas`

1. Run the installed core launcher once with `--repo-root <project-root> --format json baseline-areas`. It reads the `prime_files` and `domain` values of every REQ in `do-work/queue/`, `do-work/working/` and `do-work/archive/`. Each `BASELINE-PRIME-PRESENT` or `BASELINE-PRIME-MISSING` finding is one prime name with its REQ counts and ids. `BASELINE-DOMAIN` counts one domain value, `BASELINE-REQ-WITHOUT-PRIME` lists the REQs that name no prime, and `BASELINE-REQ-UNREADABLE` names a REQ left out of the tally. If the launcher is missing or the command fails, stop with its finding. Never rebuild the tally from a shell scan.
2. List the code folders and the primes on disk with `git ls-files`.
3. Group the folders and prime names into feature areas. A feature area is a part of the product that its owner would name and that one requirements file can describe. Domain values such as `backend` are hints, not areas. Put each prime name, present or missing, into the one row of the area it describes; a missing name goes under `Archived prime names`. A prime that serves many areas, such as a shell-conventions prime, stays out of every row.
4. If `areas.md` already exists, add new rows, names and request rows only. Never drop a row or a name, and never change an existing `Requirements` or `State` cell here.
5. Write `areas.md` with `not covered` on every new row. Report the rows and the areas whose `Prime` is `none`. Then list for the owner the REQs to assign in the request table: those that name no prime, and those with a `prime_files` value that no row names (the ids on each unrowed name's finding). Do not create primes in this step.

### `baseline <area>`

1. **Pilot first.** When no row is `covered` yet, this run is the pilot. Choose one small, well-tested area, finish it, and have the owner review the result before any second area starts. Never write several areas in one run.
2. Read the area's row. With no `areas.md` or no row for the area, run `baseline areas` first. The area's requirements file is the file its `Requirements` cell names; when the cell says `none`, the file is `<project-root>/docs/product-requirements/<area>.md`, and step 8 records that path in the cell.
3. Read the sources top-down: the area's current code, its tests, its prime and lessons satellite, and its requirements file when one exists. The rules come from these.
4. Read the area's archived REQs (those the mapping rule maps to this area, through either table) only for decisions, exceptions and rejected alternatives. Never summarise an old REQ into a rule: a REQ is its builder's claim, and a summary copies old mistakes into the baseline.
5. Write each rule once in `<project-root>/docs/product-requirements/<area>.md`, in this shape:

   ```markdown
   ### <Short rule name>
   - **Rule:** <what the product does, present tense>
   - **Reason:** <why the product does it>
   - **Proof:** <a named test, or a manual check someone can repeat: steps and expected result>
   ```

   Group rules under `##` topic headings. A rule that two areas share lives in one file, and the other file links to it. When no proof exists yet, write `Proof: none yet` and never invent a test name.
6. **Disagreement means a question.** When the code, a test, the prime or a recorded decision disagree about what the product must do, do not pick one, and do not assume the code or the test is right. Record the disagreement under `## Pending questions` in the requirements file: both readings, the evidence for each, and who must answer. Ask the owner with `crew-members/clear-questions.md` when a person is present; otherwise leave the question there. The rule enters the file only after the owner answers.
7. **Move, never copy.** In the same commit, delete each written rule's old copy from the area's prime and lessons satellite. Leave one line under each heading that lost text: `Moved to [<area> requirements](<relative path>#<anchor>).` The prime keeps its routing sections, `## Traps`, the `Value:` and `Risk:` lines of `## Stakes`, the `## Lessons` pointer, and a link to the requirements file. A Stakes `Req:` line links to its rule's anchor instead of restating the rule. Lessons that record debugging or implementation experience stay in the satellite. When `do-work/lessons-index.md` lists that satellite, refresh its row's families and coverage in the same commit, because a removed bullet can change its family set; its rough Tokens size changes only when the prime audit flags it.
8. Update the area's row: set `Requirements`, and set `covered` only when the file holds every rule of the area and no pending question is open. Judge coverage for the whole area, never REQ by REQ.
9. If the area has no prime and needs one, create it for the whole area with `../../do-work-toolbox/actions/prime.md`, never a prime for one request.
10. Commit the requirements file, `areas.md`, the prime, the lessons satellite and any refreshed lessons-index row by exact path in one commit.

## Red Flags

- A Stakes `Req:` line in a covered area's prime restates a rule instead of linking to it.
- A rule entry has no `Reason:` or no `Proof:` line, or its proof names a test that does not exist.
- A row says `covered` while its file has an open pending question, or while some of the area's rules are still only in a prime or an archived REQ.
- `areas.md` has a third table, an extra column, a `State` value other than `covered` or `not covered`, or a request row whose `Area` names no area row.
- One prime name appears in two rows.

## Verification Checklist

- [ ] For each moved rule, a search for its sentence finds `<project-root>/docs/product-requirements/<area>.md` and nothing in the prime or lessons satellite.
- [ ] Every rule entry has Rule, Reason and Proof lines.
- [ ] Both tables in `areas.md` match the header shapes above, and `State` follows the definition.
- [ ] The requirements file, map, prime and satellite changes are in one commit.
