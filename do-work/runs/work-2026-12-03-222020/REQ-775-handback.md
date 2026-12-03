# REQ-775 hand-back (baseline action writes one feature area's product rules)

Branch `worktree-agent-REQ-775-baseline-action-writes-one-area-product-rules`, base `718efa9d`.

## Commits

- `f0eb45be` [REQ-775] baseline-areas CLI tallies prime_files and domain values for the area map
- `2bfc293b` [REQ-775] baseline action writes one feature area's product rules

## Files

- `skills/do-work-knowledge/actions/baseline.md` (new, 93 lines): the `baseline <area>` and `baseline areas` action. Blockquote with package justification, When to Use, Input, The Area Map (exact table header, column rules, mapping rule), Steps for both forms, Rules, Red Flags, Verification Checklist.
- `skills/do-work-knowledge/SKILL.md`: argument-hint gains `baseline [areas|<area>]`; description and package paragraph name the product-requirements baseline; routing row `baseline`, `product requirements`, `product rules` → `./actions/baseline.md`.
- `skills/do-work-knowledge/actions/help.md`: two menu lines (`baseline areas`, `baseline <area>`).
- `skills/do-work/actions/help.md`: suite list of knowledge actions gains `baseline`.
- `skills/do-work-toolbox/actions/prime.md`: one Principles bullet: when the area has a requirements file under `<project-root>/docs/product-requirements/` (written by `../../do-work-knowledge/actions/baseline.md`), the prime links to it and restates no rule.
- `_dev/tests/staged-skills-contract.sh`: `knowledge_files` gains `skills/do-work-knowledge/actions/baseline.md`; `sibling_route_contracts` gains `'do-work-knowledge|baseline'`.
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go` (new): `baseline-areas` command. Uses `repositorymodel.DiscoverRepository`; per prime name emits `BASELINE-PRIME-PRESENT` or `BASELINE-PRIME-MISSING` with REQ and archived counts; per written domain value `BASELINE-DOMAIN`; `BASELINE-REQ-WITHOUT-PRIME` with the REQ ids; `BASELINE-REQ-UNREADABLE` per damaged REQ. Takes no arguments. A prime name that escapes the repository counts as missing.
- `.../knowledgecommands/baseline_areas_test.go` (new): two tests (tally across quoting forms and sections, kept missing names, defaulted domain not counted; escaping name and argument refusal).
- `.../knowledgecommands/commands.go`, `commands_test.go`: register the handler; registration count 18 → 19.

## Scope changes

- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go`, `baseline_areas_test.go`, `commands.go`, `commands_test.go`: the deterministic `baseline-areas` command (D-01). Reason: the tally parses quoted YAML lists (`[a]`, `["a"]`, `['a']` all occur in this repository's archive) and checks file existence; a shell version ran past 5 lines, and the repository model already parses these fields.

## Red-green evidence

Fixture: `$TMPDIR/req775-fixture` (git repo) with `src/greeting/greet.py`, `src/greeting/test_greet.py` (two named tests), `src/greeting/prime-greeting.md` holding two rules under `## Rules`, `src/greeting/lessons-greeting.md` holding one of those rules plus one debugging lesson, and two archived REQs: REQ-001 (`prime_files: [src/greeting/prime-greeting.md]`, decision: error on empty name rejected) and REQ-002 (`prime_files: ["src/greeting/prime-greet-old.md"]`, a prime that no longer exists; exception: cut counts characters).

- **RED:** at `718efa9d`, `skills/do-work-knowledge/SKILL.md` has 0 `baseline` matches, `actions/baseline.md` does not exist, and the main checkout's CLI answers `baseline-areas` with `UNKNOWN-COMMAND`.
- **GREEN, `baseline areas`:** the branch CLI (`go run ./cmd/do-work-cli --repo-root <fixture> --format json baseline-areas`) returned `success` with `BASELINE-PRIME-PRESENT src/greeting/prime-greeting.md` (1 REQ, 1 archived), `BASELINE-PRIME-MISSING src/greeting/prime-greet-old.md` (1 REQ, 1 archived), and `BASELINE-DOMAIN backend` (2 REQs). Following steps 2-5, I wrote `docs/product-requirements/areas.md` with one row: `greeting | none | prime-greeting.md | prime-greeting.md, prime-greet-old.md | not covered`.
- **GREEN, `baseline greeting`:** following steps 3-10, I wrote `docs/product-requirements/greeting.md` with two rule entries (Rule, Reason from the REQ decision and exception only, Proof naming `test_greet.py::test_empty_name_greets_guest` and `::test_long_name_is_cut_to_twenty`). In the same commit (`c33f1c1` in the fixture) the prime's `## Rules` and the satellite's `## Name length` each kept one `Moved to [greeting requirements](...)` line. The debugging lesson stayed. The row became `covered` with the requirements path.
- **Checks:** `git grep -F` for each rule sentence outside `do-work/` found only `docs/product-requirements/greeting.md` (one line each). A Python check confirmed the exact header row, 5 cells per row, a kebab-case area, and a `State` of `covered`/`not covered`.
- **Gap found during the walk, fixed:** removing a family-marked lesson bullet changes the satellite's `do-work/lessons-index.md` row (prime audit's family drift). Step 7 now says to refresh that row in the same commit, and step 10 commits it.

## Verification

Run from the worktree root on the final tree:

- `bash _dev/tests/contract-regressions.sh`: exit 0, 24.5s. The first run failed on one finding: `docs/product-requirements/` in `prime.md` read as a same-package citation. Fixed by writing `<project-root>/docs/product-requirements/` (the suite's convention for consumer paths). The second run was green in 27.7s.
- `bash _dev/tests/shipped-package-reference-contract.sh`: PASS, 1.2s. This run first showed 6 more failures in `baseline.md` once the new file was in the index (`git add -N`); fixed the same way. The fenced example rows keep repo-relative values, which is the map's format.
- `python3 _dev/tests/instruction-reading-volume.py`: exit 0, 1.6s.
- `git diff --check`: clean.
- `go test ./internal/knowledgecommands/ -count=1`: ok, 8.8s. `go test ./cmd/... ./internal/commandruntime/`: ok. `go vet ./internal/knowledgecommands/`: clean. `gofmt -l internal/knowledgecommands/`: empty.
- No per-file budget failure occurred, so no retry was needed.
- Not run (orchestrator-owned): `_dev/tests/maintainer-verify.sh`, the heavy `staged-skills-contract.sh` lane.
- Sanity run against this repository: `baseline-areas` reported 6 domains, and prime names including two missing ones (`skills/do-work-toolbox/tools/audit-metrics/prime-audit-metrics.md`, `tools/prime-do-work-update.md`).

## P-A-U

- **PLAN:** Write one action file in the house shape, an exact area-map table, and a deterministic tally for `baseline areas`. Register the route in the knowledge router, both menus and the staged contract lists. Add one sentence to `prime.md`.
- **APPLY:** As planned. The only addition was the Go command (Scope changes, D-01).
- **UNIFY:** `git diff --stat 718efa9d..HEAD` shows 10 files and 308 lines, and nothing is outside the Scope list plus the declared Go scope change. I checked each file:
  - `baseline.md`: every Detailed Requirement is present. That covers the pilot, one home per rule, the rule/reason/proof entry, top-down sources, archived REQs for decisions/exceptions/rejected alternatives only, pending questions, move-in-same-commit with a one-line pointer, the area map, `baseline areas` with the no-prime list, a prime only for a whole area, and coverage per area.
  - Router, menus and contract lists: the column alignment holds.
  - `prime.md`: the new bullet cites the action by its literal relative path.
  - Go: no debug output, gofmt clean.
  - No `do-work/`, `VERSION`, changelog or lessons file is in the diff.

## Decisions

- **D-01 (DECIDE & STATE):** `baseline areas` uses a deterministic `do-work-cli baseline-areas` command rather than prose plus shell. Grouping values into areas stays as judgment in the action. The archive mixes three quoting forms of `prime_files`, and the tally must also test file existence. A shell version passed the 5-line limit, and the typed repository model already parses these fields.
- **D-02 (DECIDE & STATE):** an area with an open pending question stays `not covered`. Reason: the retire command gates on `covered`. Retiring REQs that hold the evidence for an unresolved disagreement would remove what the owner needs to answer it.
- **D-03 (DECIDE & STATE):** pending questions live under `## Pending questions` in the area's requirements file, and the owner is asked through `crew-members/clear-questions.md` when present. No queue item is created. Reason: the REQ forbids queue or template changes, and the question belongs beside the rule it blocks.
- **D-04 (DECIDE & STATE):** the map allows a prime name in at most one row, and a REQ with no `prime_files` value maps to no area. This makes the mapping rule unambiguous for the retire command, which must hold such a REQ's UR.
- **D-05 (DECIDE & STATE):** `baseline-areas` counts a domain only when the field is written. The typed record defaults a missing domain to `general`, and that default would inflate the tally.
- **D-06 (DECIDE & STATE):** the command has no Just recipe and no `command-line-guide.md` entry. Reason: both live outside the write set (the board package template), and the action calls the launcher directly as `dream.md` does. The finding's `next_just_recipe` is empty, so it never names a recipe that does not exist.
- **D-07 (DECIDE & STATE):** a rule with no proof yet is written with `Proof: none yet`, never with an invented test name.

## Discovered Tasks

- `do-work/archive` REQs in this repository name two prime files that no longer exist (`skills/do-work-toolbox/tools/audit-metrics/prime-audit-metrics.md`, `tools/prime-do-work-update.md`). This is expected input for the area map, not a defect → report only.
- impact-low: `skills/do-work/docs/command-line-guide.md` and the Just templates do not list `baseline-areas`; add a recipe if the board package wants every knowledge command runnable through Just → report only.

## Proposed CHANGELOG entry

**Knowledge baseline action writes one feature area's product rules**

What changes for an installed copy: `do-work-knowledge baseline areas` drafts `docs/product-requirements/areas.md`, the map of feature areas with their requirements file, prime, archived prime names and `covered`/`not covered` state. It uses a new `do-work-cli baseline-areas` tally of every REQ's `prime_files` and `domain` values. `do-work-knowledge baseline <area>` then writes that area's rules into `docs/product-requirements/<area>.md`, one home per rule with reason and proof. In the same commit it turns the prime and lessons satellite copies into one-line pointers. `do-work-toolbox prime` now says a prime links to its area's requirements file instead of restating rules.

## Proposed lesson

- [family: consumer-path-citation] A consumer project path such as `docs/product-requirements/` written bare in a shipped action reads as a same-package citation whenever the package has its own `docs/`. Write it as `<project-root>/docs/...`. A new untracked file escapes the reference contract until it is in the index (`git add -N`), so check it that way before trusting a PASS.

## Lessons read

- `CLAUDE.md`
- `skills/do-work/crew-members/general.md` (PRIME and Lessons Discipline sections)
- `coding-guardrails.md` section headings
- `communication-style.md`
- `_dev/primes/prime-action-files.md`
- the template and earned-section rules in `_dev/primes/lessons-action-files.md#template`
- `_dev/primes/prime-shell-commands.md` (Closed Enumerations Go Stale)
- `skills/do-work-knowledge/SKILL.md`
- `skills/do-work-knowledge/actions/memory.md`, `setup-memory.md`, `dream.md`, `bkb.md`, `interview.md` (the launcher-delegation wording)
- `skills/do-work-toolbox/actions/prime.md`
- The full `_dev/primes/lessons-action-files.md` satellite (the REQ lists it as dropped for budget) was not read beyond its template section.
