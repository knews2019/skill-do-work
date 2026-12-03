# Delta Re-Check: REQ-775 (baseline action)

**Approve** — all six first-review findings are resolved at `48498f1a` (`003f354e..48498f1a`, 9 files). Three minor findings and one nit remain report-only.

## 1. First-review findings

| ID | Status | Evidence at `48498f1a` |
|---|---|---|
| I1 | Resolved | `skills/do-work-knowledge/actions/baseline.md:42-48,52,62` adds `Request \| Area`, updates mapping, and lists unprimed/unrowed REQs. `baseline_areas.go:70-72,82` emits `affected_ids` per prime and points unprimed REQs to that table. |
| I2 | Resolved | `baseline.md:81,88` names kept prime sections and links `Req:`. `skills/do-work-toolbox/actions/prime.md:111,285` updates create Step 4 and audit Step 6.5. Both `general.md` copies match. |
| M1 | Resolved | `baseline.md:50` adds **Parse contract** (padded headers, table end, trim + one backtick strip, byte-exact match, literal `none`, comma-split first). |
| M2 | Resolved | `baseline_areas_test.go:20-21,26-27,42,45` pins `BASELINE-REQ-UNREADABLE` (broken frontmatter) and `BASELINE-PRIME-MISSING` (`docs/prime-folder.md/`). |
| M3 | Resolved | `README.md:30`, `skills/do-work/SKILL.md:13`, and `skills/do-work-toolbox/SKILL.md:49` list the product-requirements baseline. |
| N1 | Resolved | `baseline.md` deletes `## Rules` and replaces the duplicate Red Flag with a Stakes `Req:` check (`:88`). |

## 2. Restatement sweep (`## Stakes` / `Req:`)

Grepped `skills/` and `README.md` at `48498f1a`:
- `skills/do-work/crew-members/general.md:15` and `skills/do-work-toolbox/crew-members/general.md:13` carry the identical clause (`when the area has a requirements file under <project-root>/docs/product-requirements/, a Req: line links to its rule there`). Only the relative link to `prime.md` differs.
- `skills/do-work-toolbox/actions/prime.md:139` (Step 5 template) still shows `Req:   {what it must do / why it exists}` without mentioning links. Step 4 (`:111`) overrides it (nit F4).
- `prime.md:283,286` (audit Step 6.5) stay aligned because `:285` converts any restating `Req:` into a link.
- `prime-guide.md:51,73`, `clarify.md`, `work-reference.md:787`, and `work-selection-reference.md:124` do not tell anyone to restate `Req:`. Work and clarify read `Value:`/`Risk:` only.
- Shipped repo primes (`prime-do-kanban.md`, `prime-do-work-cli.md`, `prime-do-work-update.md`) keep inline `Req:` text, valid with no baseline yet.

## 3. Parse contract and mapping (`baseline.md`)

Both tables (`:30-34`, `:44-48`), literal `none`, comma-split-first (`:50`), Red Flags (`:88,91`), and Verification Checklist (`:98`) agree on two tables. Two gaps remain: `:52` is vacuously true for empty `prime_files` (F1), and `:69` ignores archived REQs mapped via `Request | Area` (F2).

## 4. Go check (`baseline_areas.go` and tests)

- `go test -v -count=1 -run 'BaselineAreas|HandlersRegisterKnowledgeCommands' ./internal/knowledgecommands/`: 3/3 PASS (0.168s).
- `affected_ids` is sorted (`:70`) but not deduplicated per REQ (`:43-54`). Because `requestmodel.decodeFlowList` keeps duplicates, one REQ naming the same prime twice double-counts and repeats its ID (F3).
- `baseline_areas_test.go:20-21,42,45` genuinely pins both M2 checks: dropping `IsRegular()` flips `docs/prime-folder.md` to `BASELINE-PRIME-PRESENT`, and skipping `DamagedRecords` drops `BASELINE-REQ-UNREADABLE`.

## 5. Anti-bloat

0 unrequested helpers (`countBaselineValue` reused), 0 CLI options, 0 extra files (all 9 delta files match I1-N1), 0 decorative tests.

## Findings

**Important:** None.

**Minor:**
- **F1.** `skills/do-work-knowledge/actions/baseline.md:52`: "every one of its `prime_files` values matches a row" is vacuously true on empty `prime_files`, risking wrong mapping in REQ-776 (retire command). Fix: write "when it has at least one `prime_files` value and every one matches a row, or when the request table assigns it." — impact-rule-change → report only
- **F2.** `skills/do-work-knowledge/actions/baseline.md:69`: Step 4 reads archived REQs "(those whose `prime_files` maps to this row)", missing `Request | Area` rows. Fix: change to "(those mapped to this area by either table)". — impact-rule-change → report only
- **F3.** `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go:43-54`: duplicate `prime_files` entries in one REQ double-count `requestCount`/`archivedCount` and repeat its ID in `affected_ids`. Fix: deduplicate `primeNames` per REQ with a `seen` map before tallying and pin it in the test. — impact-negligible → report only

**Nit:**
- **F4.** `skills/do-work-toolbox/actions/prime.md:139`: Step 5 template omits the link form from `:111`. Fix: add "or link to its rule in `<project-root>/docs/product-requirements/`" to the `Req:` placeholder. — impact-negligible → report only

## Review

**Overall: 96%** | 2026-12-03T22:53:54Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 94% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Verdict:** Approve

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 `baseline.md:52` empty `prime_files` vacuous-truth wording — impact-rule-change → report only
- F2 `baseline.md:69` Step 4 omits `Request | Area` archived REQs — impact-rule-change → report only
- F3 `baseline_areas.go:43-54` duplicate `prime_files` in one REQ double-counts and repeats `affected_ids` — impact-negligible → report only

**Acceptance:** Pass — implementation and integration (`go test` 3/3 pass, I1-N1 verified at `48498f1a`)
**Restatement sweep:** redefined prime `## Stakes` `Req:` rule and two-table `areas.md` format (checked `skills/` and `README.md`, 1 template nit F4)
**Suggested testing:** 1 item (duplicate `prime_files` per REQ after F3, empty `prime_files` in REQ-776)
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*
