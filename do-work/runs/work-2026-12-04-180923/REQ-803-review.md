## Review: REQ-803

**Approve** — REQ-803 (deleting restated rules found in review to a pointer, never rewording) lands cleanly in one home, cuts both callers to pointers with zero meaning lost, and shortens all three files by 107 words total.
Route A | `a0116a9d` (merge of `5dad4f78` onto `4ad829a2`)

### What's built
- `skills/do-work/actions/review-work.md:139` (Step 6, **Restatement Sweep**, item 3) now carries the fix remedy: delete a stale restatement to a pointer naming the rule's one home, widen that home when needed, never reword the copy, and annotate lesson bullets as history.
- `skills/do-work/actions/work-review-reference.md:15` and `skills/do-work/actions/fan-out-reference.md:210` shrink from restated triggers and routing rules to one-sentence pointers to Step 6, dropping a broken citation of `actions/work.md` Step 7.

### Decisions / risks for you
- None. Decisions D-01 through D-06 match the diff, and no caller loses needed context.

### Findings

**Important:**
- None

**Minor:**
- None

**Nit:**
- None

### Requirements Checklist
- [x] State the remedy once by extending `review-work.md` Step 6 item 3 and the REQ-787 (blocking-question pointer rule) lesson — delivered (`skills/do-work/actions/review-work.md:139`).
- [x] Include "widen the home when the pointer's case is not covered there", "never reword", and lesson-bullet annotation carve-out — delivered (`skills/do-work/actions/review-work.md:139`).
- [x] Replace restated sweep descriptions in `work-review-reference.md` and `fan-out-reference.md` with pointers to Step 6 — delivered (`skills/do-work/actions/work-review-reference.md:15`, `skills/do-work/actions/fan-out-reference.md:210`).
- [x] Drop the wrong `actions/work.md` Step 7 citation (D-04) — delivered (`skills/do-work/actions/fan-out-reference.md:210`).
- [x] Net deletion across the change per UR-215 (run-5 retrospective prose reductions) — delivered (1/1 lines per file because each paragraph is one unwrapped line, documented in hand-back; -107 words, -702 bytes total; all three files got shorter).
- [x] Write set limited to the three declared action files with no new section or `_dev/primes/prime-action-files.md` edit (D-06) — delivered.

### Focused Checks (a–e, Entry-Path Sweep, Anti-Bloat)

**(a) Single home, extending Step 6 item 3 and REQ-787 lesson:**
`skills/do-work/actions/review-work.md:139` extends item 3 directly with no second rule and no new section. It carries the REQ-787 (`_dev/primes/lessons-action-files.md:65`, family `restated-mechanism-unchecked`) wording ("widening the home when the pointer's case is not covered there") plus "never reword the copy" and "A lesson bullet is history: annotate it instead."

**(b) Removed sentences vs. surviving owners (no meaning lost):**
- `review-work.md:139`:
  - Removed undeclared-file rationale ("drift between a canonical home and its restatements is exactly what this check exists to surface") and separate scope-drift sentence → merged into `A file the REQ never declared still counts, and is not the builder's scope drift.` The rationale already lives in the Step 6 intro (`review-work.md:134`).
  - Removed report-only routing sentence ("Record it in the report with its impact token; unless it is `impact-critical`, its line ends `→ report only` and no queue or prose-backlog destination is mutated.") → replaced by `It routes like any other finding (Step 10).` Step 10 (`review-work.md:340-347`) owns every part of that contract verbatim.
- `work-review-reference.md:15`:
  - Removed trigger examples ("a contract token, a schema field's semantics, a gate's wording, a prescribed command's output shape") → all four live in `review-work.md:136` (Step 6 item 1).
  - Removed wave-end trigger clause → owned by `review-work.md:137` (Step 6 item 1); the orchestrator hand-off instruction survives intact in the very next paragraph (`work-review-reference.md:17`, **How to run it:**).
  - Removed undeclared-file and Fold-First/report-only clauses → owned by `review-work.md:139` and Step 10 (`review-work.md:347, 351`), and already pointed to at `work-review-reference.md:22, 28, 34`.
- `fan-out-reference.md:210`:
  - Removed wrong citation and trigger restatement → replaced by one self-contained pointer (`This section is how the orchestrator knows the wave-end trigger of \`actions/review-work.md\` Step 6 (**Restatement Sweep**) and passes it on.`). Replacing "the second condition" with "the wave-end trigger" avoids any dangling reference for the bullets at lines 212–214.

**(c) D-04 verification (`skills/do-work/actions/work.md` Step 7):**
Confirmed. `skills/do-work/actions/work.md:104-106` contains only `### Step 7: Review` and `Read [the review procedure](./work-review-reference.md).` The word "restatement" does not appear anywhere in `work.md`. The bold label `**Restatement sweep (MUST).**` lives in `skills/do-work/actions/work-review-reference.md:15`.

**(d) Shipped-tree grep for restatements:**
- `git grep -n -i "never reword\|reword" skills/` returned 6 hits:
  - `skills/do-work/actions/review-work.md:139` — the one home (only match for `never reword`).
  - `skills/do-work-board/tools/queue-kanban/generate_test.go:1507`, `skills/do-work/CHANGELOG.md:1097`, `skills/do-work/actions/clarify.md:135`, `skills/do-work/actions/stakeholder-answers.md:101`, `skills/do-work/actions/verify-requests.md:116` — all unrelated (paste backoff text, release changelog rules, question-routing markers, cosmetic repair estimates).
- `git grep -n -i "restatement" skills/` returned 29 hits:
  - `review-work.md:132, 134, 137, 139, 142, 418, 488, 506` — the one home, its output template line, its undeclared-file rationalization row, and its verification checklist item (none duplicates the delete-to-pointer remedy).
  - `work-review-reference.md:7, 15, 17`, `fan-out-reference.md:3, 112, 208, 210`, `ai-evaluation-loop-reference.md:41`, `work-planning-reference.md:16` — clean pointers or section headers; none restates the trigger or remedy.
  - `fan-out-reference.md:200` — unrelated (mid-run user message verbatim rule).
  - `CHANGELOG.md` (6 hits), `lessons-do-kanban.md:24`, `lessons-do-work-cli.md:18` — historical records.
  - `queue-kanban/*_test.go` (3 hits) — unrelated Go test comments and assertions.
- Synonym check (`re-word`, `rewrite the copy`, `stale copy`, `delete.*to a pointer`, `widen.*the home`) found no other restatement in `skills/`.

**(e) Length reduction (`git diff --numstat 4ad829a2..a0116a9d` and counts):**
- Numstat: `1 1` on each of the 3 files (`3 insertions(+), 3 deletions(-)` — each edited paragraph is one unwrapped line).
- Word and byte counts:
  - `skills/do-work/actions/review-work.md`: 6,735 → 6,729 words (-6), 45,428 → 45,381 bytes (-47)
  - `skills/do-work/actions/work-review-reference.md`: 1,767 → 1,691 words (-76), 12,157 → 11,682 bytes (-475)
  - `skills/do-work/actions/fan-out-reference.md`: 7,350 → 7,325 words (-25), 47,901 → 47,721 bytes (-180)
  - Total: -107 words (-702 bytes); `git diff --word-diff=porcelain`: 169 words removed, 62 added.

**Entry-path sweep (callers of `review-work.md` Step 6 Restatement Sweep):**
1. `skills/do-work/actions/work.md:104-106` (Step 7) → routes to `work-review-reference.md`. Clean.
2. `skills/do-work/actions/work-review-reference.md:7` (Selected AI-Evaluation-Loop) → keeps restatement sweep contract below (line 15). Clean.
3. `skills/do-work/actions/work-review-reference.md:15` (`**Restatement sweep (MUST).**`) → points directly to `actions/review-work.md` Step 6 (**Restatement Sweep**). Clean.
4. `skills/do-work/actions/work-review-reference.md:17` (**How to run it:**) → passes wave-end fact and sibling REQ ids via `actions/fan-out-reference.md` → **Restatement sweep and wave-end set-aside**. Clean.
5. `skills/do-work/actions/fan-out-reference.md:112` (non-interference proof) → points to *Restatement sweep and wave-end set-aside*. Clean.
6. `skills/do-work/actions/fan-out-reference.md:208-214` (wave-end section) → points directly to `actions/review-work.md` Step 6 (**Restatement Sweep**); bullets read cleanly.
7. `skills/do-work/actions/ai-evaluation-loop-reference.md:41` → requests `actions/review-work.md` including the restatement sweep. Clean.
8. `skills/do-work/actions/work-planning-reference.md:16` → plan-time counterpart pointing to `actions/review-work.md`'s **Restatement Sweep**. Clean.
9. `skills/do-work/actions/review-work.md:132-142, 418, 488, 506` → direct standalone and orchestrated entry, template line, rationalization row, and checklist item. All consistent.
10. `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:47` → hands reviewer `review-work.md` (orchestrated mode) and requests wave-end Restatement Sweep when applicable. Clean.

**Anti-bloat count:** 0. Zero extra helpers, options, files, sections, or decorative tests added (`git diff --stat` touches only the 3 declared action files; `REQ-803-probe.sh` stays in the run folder). All three P-A-U checkboxes in REQ-803 are `[x]`.

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- Confirmed RED at base `4ad829a2`: `git grep -n -i "never reword" 4ad829a2 -- skills/` returned 0 hits.
- Ran `bash do-work/runs/work-2026-12-04-180923/REQ-803-probe.sh` on merged tree `a0116a9d`: exit 0 (`PASS: REQ-803 remedy stated once; callers point to Step 6`).
- Ran `bash _dev/tests/shipped-package-reference-contract.sh` on merged tree `a0116a9d`: exit 0 (`shipped package reference contract: PASS`).
- Confirmed REQ-803 Testing records the repository gate `bash _dev/tests/maintainer-verify.sh` passing at `a0116a9d` (exit 0, 165 s).

### Suggested Additional Testing
- Live acceptance: unassessed. On the next review that finds a stale prose restatement, confirm the reviewer prescribes deleting it to a pointer rather than rewording the copy.

### Scores (on the record — not the headline)

**Overall: 100%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All REQ-803 and UR-215 requirements delivered |
| Code Quality | 100% | Clear prose, clean cross-references, no meaning lost |
| Test Adequacy | N/A | Prose-only Route A (`tdd: false`); RED/GREEN probe and reference contract pass |
| Scope | 100% | Exact 3-file write set, 0 bloat, D-01..D-06 documented |
| Risk | None | Prose-only tightening; all 10 caller paths verified |
| Acceptance | Pass | Implementation and Integration stages verified on `a0116a9d` |

### Follow-ups created
- None (0 findings)

## Review

**Overall: 100%** | 2026-12-04T18:27:31Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:** None
**Acceptance:** Pass — Implementation and Integration stages verified (`REQ-803-probe.sh` and `shipped-package-reference-contract.sh` exit 0 on `a0116a9d`; base `4ad829a2` had 0 hits for `never reword`).
**Restatement sweep:** redefined stale-restatement fix remedy (`review-work.md` Step 6 item 3; swept `skills/` — 0 stale restatements)
**Suggested testing:** 1 item
**Follow-ups created:** None (0 findings report only)

*Reviewed by review-work action*
