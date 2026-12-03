## Review: REQ-775 (baseline action writes one feature area's product rules)

**Approve** — the action, the area map and the `baseline-areas` tally deliver every Detailed Requirement; two contract gaps should be closed before REQ-776 (retire command) starts parsing the map.
Route B | `b077f8ed..003f354e` (merge `003f354e`)

### What's built

- `do-work-knowledge baseline areas` drafts `docs/product-requirements/areas.md` from a new deterministic `do-work-cli baseline-areas` tally; `baseline <area>` writes one area's rules (Rule, Reason, Proof) and turns the prime and lessons copies into one-line pointers in the same commit.
- Routing, both help menus, the staged contract lists and one `prime create` principle are updated.
- Still missing: a way for the area map to place REQs that name no `prime_files` value (167 REQs in this repository), and a prime-audit rule that stops `## Stakes` from re-adding rule text to a covered prime.

### Decisions / risks for you

- **D-04 (a prime name sits in at most one row) puts cross-cutting primes into one area.** In this repository the four `_dev/primes/` names cover about 635 of the tallied REQs (action files 210, kanban 172, shell commands 152, releases 101). Value: the mapping rule stays unambiguous for REQ-776. Risk: "shell commands" and "releases" become feature areas, so a REQ maps to the area of the prime it read, not the feature it changed; retire coverage then follows the prime, not the product rule. Reversible: the rule is one sentence in `baseline.md:40`.
- **How a REQ with no `prime_files` value gets an area (finding I1).** Options: (O1) add an `Assigned REQs` column, value: such URs can retire, risk: a sixth column REQ-776 must parse; (O2) state that such a REQ holds its UR forever until someone adds a `prime_files` value to it, value: no format change, risk: about 22% of this repository's REQs never retire without frontmatter edits to archived files.

### Findings

**Important:**

- **I1.** `skills/do-work-knowledge/actions/baseline.md:40` and `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go:79`: the area map has no place to assign a REQ that names no `prime_files` value, yet the CLI tells the agent to "assign their area by judgment" and C2 in `do-work/user-requests/UR-202/input.md` says such a REQ "holds its UR until the map assigns it". The rule is also silent on a REQ whose values are only partly named by rows. Failure scenario: `baseline-areas` on this repository reports `167 REQs name no prime_files value; assign their area by judgment`; the action's `baseline areas` steps 2-5 give no cell to write that assignment into, so the agent either invents a column (breaking the exact shape) or drops the instruction, and REQ-776 holds those URs forever. A REQ with `prime_files: [a, b]` where only `a` has a row is retired or held depending on how REQ-776 reads "every feature area its REQs map to". Fix: pick O1 or O2 above, then make the mapping rule state the outcome for both cases ("a value no row names holds the REQ's UR"), and change the CLI evidence text to the chosen outcome. — impact-user-visible → report only
- **I2.** `skills/do-work-knowledge/actions/baseline.md:69` vs `skills/do-work-toolbox/actions/prime.md:111` and `:283`, `skills/do-work/crew-members/general.md:15`, `skills/do-work-toolbox/crew-members/general.md:13`: restatement drift on what a prime holds. Step 7 says the prime "keeps only where the code is (its routing sections) plus a link"; the new bullet `prime.md:53` sits only in `create` Principles. `prime create` Step 4 and `prime audit` Step 6.5 still write `## Stakes` with `Req:` lines ("what it must do / why it exists"), which is a rule plus its reason, and both `general.md` copies call Stakes "the one place durable value/risk belongs". Failure scenario A: after `baseline checkout` is committed, `prime audit` "Add when missing" re-spelunks the checkout prime and writes `Req:` lines that restate the moved rules, so each rule has two homes again and the baseline Red Flag (`baseline.md:82`) fires on the next run. Failure scenario B: an agent following step 7 literally deletes `## Stakes` and `## Traps`; `do-work/actions/work-selection-reference.md:124` and `work-reference.md:787` then lose the Value/Risk they source from Stakes. Fix: in step 7 name what the prime keeps (routing sections, `## Traps`, the Stakes `Value:`/`Risk:` lines, the `## Lessons` pointer) and say a Stakes `Req:` line links to the rule's anchor instead of restating it; add the same one-line exception to `prime.md` Step 4 and Step 6.5. — impact-rule-change → report only

**Minor:**

- **M1.** `skills/do-work-knowledge/actions/baseline.md:25-40`: the table is exact enough to parse, but four details a deterministic parser needs are unstated. (a) How cells compare: trimmed, backticks removed, byte-exact? A `./src/x/prime.md` value never equals `src/x/prime.md`. (b) Where the table ends: prose above is allowed, below is not addressed. (c) Whether a formatter-padded header (`| Area     | ...`) still matches. (d) Whether a cell without backticks is an error or accepted. Failure scenario: REQ-776's parser and this action's writer pick different answers, and a row that the action wrote reads as malformed or unmapped. Fix: one sentence: "Cells are trimmed and their backticks removed before comparison; values match byte for byte; padding is allowed; the table ends at the first line that does not start with `|`." — impact-rule-change → report only
- **M2.** `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas_test.go`: the `BASELINE-REQ-UNREADABLE` branch (`baseline_areas.go:81-87`) and the `IsRegular` check (`:132`) are untested. Mutation run: making the damaged-record loop skip every record left both tests green. Failure scenario: a refactor drops unreadable REQs from the output and the area draft silently omits them. Fix: add one REQ with broken frontmatter and one directory named as a prime to the first fixture and pin both findings. — impact-negligible → report only
- **M3.** `README.md:30`, `skills/do-work/SKILL.md:13`, `skills/do-work-toolbox/SKILL.md:49`: these list what the knowledge package holds ("BKB, memory, dreams, interviews, and prompts") and now omit the baseline. The toolbox line is a routing hint for where knowledge work lives. Fix: add "product-requirements baseline" to each list. — impact-user-visible → report only

**Nit:**

- **N1.** `skills/do-work-knowledge/actions/baseline.md:74-78`: `## Rules` restates line 5 and steps 3-6 (one home, top-down, owner settles), and Red Flag line 82 repeats checklist line 90. Earned sections need content a capable model would otherwise get wrong (`_dev/primes/lessons-action-files.md#template`). Fix: delete `## Rules`. — impact-negligible → report only

### Requirements Checklist

- [x] New action under `skills/do-work-knowledge/actions/`, routed from `SKILL.md`, one area per run, pilot first — delivered (`baseline.md:54`, `SKILL.md` routing row)
- [x] Baseline in `docs/product-requirements/`, one file per area, plain words, one home per rule — delivered (`:5`, `:58-67`)
- [x] Rule entry: present tense, reason, proof (named test or repeatable manual check) — delivered (`:61-65`, D-07 for no proof)
- [x] Top-down from code, tests, prime; archived REQs only for decisions, exceptions, rejected alternatives; no model summary of old REQs — delivered (`:56-57`)
- [x] Disagreement becomes a pending question; never assume code or test is right — delivered (`:68`, D-02, D-03)
- [x] Same commit removes old copies from prime and lessons, one-line pointer per moved heading; prime becomes a short pointer — delivered (`:69`, `:72`), but see I2 for prime-audit drift
- [x] `areas.md` lists area, requirements file, prime, archived prime names, `covered`/`not covered`, in an exact shape — delivered (`:25-38`), parse details in M1
- [~] `baseline areas` drafts the map from code folders and `prime_files`/`domain` values and lists areas with no prime — delivered for areas; REQs with no prime have no home in the map (I1)
- [x] Prime only for a whole area; coverage per area — delivered (`:70-71`)
- [x] No REQ template change; `baseline check`/`rebuild-drill` out of scope — respected

### Acceptance Testing

**Result: Pass** (implementation and integration stages)

- `bash do-work/runs/work-2026-12-03-222020/REQ-775-probe.sh`: PASS (3 named Go tests and the shipped package reference contract).
- `bash _dev/tests/contract-regressions.sh`: exit 0, 22s. `go vet` and `gofmt -l` on `internal/knowledgecommands`: clean.
- `go run ./cmd/do-work-cli --repo-root <this repo> --format json baseline-areas`: success; 8 present primes, 3 missing names (including `tools/queue-kanban/prime-do-kanban.md`, the pre-move path of a prime that now lives under `skills/do-work-board/`), 6 domains, 167 REQs without a prime.
- Mutations on a scratch copy of the CLI: counting the defaulted `general` domain (D-05) — killed; dropping the escape guard — killed; skipping damaged records — survived (M2); dropping `TrimSpace` on prime names — survived, harmless because the list parser already trims; dropping `IsRegular` — no result (compile error), branch untested (M2).
- Builder fixture `$TMPDIR/req775-fixture` inspected: `areas.md` row, `greeting.md` (two rules with Rule/Reason/Proof, empty pending questions), prime and satellite pointer lines all match the documented shape; the GREEN grep holds.

### Suggested Additional Testing

- Deployment: unassessed. Install the suite into a consumer project and run `do-work-knowledge baseline areas` through the installed launcher.
- Live acceptance: unassessed. Pilot `baseline <area>` on one real area of a consumer project with an existing `## Stakes` section, then run `do-work-toolbox prime audit` and confirm it does not re-add moved rule text (I2).
- Heavy lane: `_dev/tests/staged-skills-contract.sh` (route contract row) was not run by the builder or this review.
- Edge case for REQ-776: a REQ whose `prime_files` names one mapped and one unmapped value.

### Restatement sweep

Elements redefined: what a prime holds (`prime.md:53`, `baseline.md:69`); the knowledge package's action list; the knowledge CLI command list; the new area-map format. Checked: `prime.md` create Step 4 and audit Step 6.5, both `general.md` copies, `work-selection-reference.md:124`, `work-reference.md:787` (stale or conflicting, I2); `README.md:30`, `skills/do-work/SKILL.md:13`, `skills/do-work-toolbox/SKILL.md:49` (stale lists, M3); `skills/do-work/docs/command-line-guide.md:25` and `skills/do-work-board/justfile.template` (list recipes only; no recipe exists, D-06, still true); `skills/do-work-toolbox/docs/prime-guide.md` (describes audit's Stakes write, consistent with I2's source); both help menus and `SKILL.md` (updated). The area map has no consumer yet; REQ-776 is the first. No shipped file cites `CLAUDE.md`; cross-package paths in `baseline.md` and `prime.md` resolve from their own directories.

### Scores (on the record — not the headline)

**Overall: 88%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 90% | All delivered; unprimed REQs have no map home (I1) |
| Code Quality | 88% | Clear names, typed model reused, escape guard; CLI hint promises an action step that does not exist |
| Test Adequacy | 75% | Two focused tests; 2 of 5 mutations survived or untested |
| Scope | 100% | 10 files, Go scope declared as D-01 |
| Risk | Low | Prime-audit drift can re-create duplicate rule homes (I2) |
| Acceptance | Pass | Implementation and integration stages |

### Follow-ups created

None (6 findings report only).
