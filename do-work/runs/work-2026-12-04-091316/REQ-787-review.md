## Review: REQ-787

**Approve** — REQ-787 (pointing the blocking-question rule to Step 3.5) puts the user-only question rule in one home, removes the duplicate coordinator-shape copy, and narrows the Intent failure row to the no-defensible-choice case.
Route A | `8d41bf91..43db2682`

### What's built
- `skills/do-work/actions/work-selection-reference.md:114` adds one opening paragraph to Step 3.5. Any question only the user can answer from capture, the build, or integration finishes on its defensible default as an ESCALATE `D-XX` with Value and Risk. Step 8 opens the Confirm follow-up, a REQ never holds a claim while waiting for a person, and Intent failure applies only when no defensible choice exists. Line 140 narrows the skip sentence so it skips only the Open Questions scan and keeps line 114 active.
- `skills/do-work/actions/fan-out-reference.md:136` deletes `"A blocking question becomes a pending-answers follow-up, never a wait."` and replaces it with `"A question only the user can answer never holds a claim: actions/work-selection-reference.md Step 3.5."`
- `skills/do-work/actions/work-reference.md:705` narrows the Intent row Symptoms cell to require `"no defensible choice exists"` and points defensible-default questions to Step 3.5. The Recovery cell stays byte-identical.
- `_dev/tests/instruction-reading-volume.py:159-160` adds the original Step 3.5 skip line to the `allowed` set (D-09) and keeps the earlier allowance from REQ-784 (judging every merge of a REQ in the release guard) at line 158 (D-10).

### Decisions / risks for you
- None. All ten decisions (D-01 to D-10) match the diff and pass every check.

### Findings

**Important:**
- None

**Minor:**
- **F1** (`skills/do-work/crew-members/debugging.md:54`, `skills/do-work-toolbox/crew-members/debugging.md:54`): Both copies of the 3-attempt escalation rule point to `**Failure Classification (Step 8)**` in `work-reference.md`, but their parenthetical gloss still says `` `intent` for ambiguous requirements `` without `"when no defensible choice exists"`. A builder reading only the gloss without opening the table could treat a defensible-default ambiguity as an Intent failure. — `impact-rule-change` → report only

**Nit:**
- **F2** (`skills/do-work/actions/restart-with-parallel-handoff.md:117`): Agrees with Step 3.5 on never asking the user in the main thread and recording `D-NN` with Value and Risk, but cites `` `actions/work.md` Step 3.5 `` (an indirect two-hop route through `actions/work.md:49` to `actions/work-selection-reference.md:112`, kept valid by `actions/work.md:21`) instead of pointing straight to `actions/work-selection-reference.md` Step 3.5. The same two-hop citation also sits in `capture.md:109`, `capture-reference.md:59`, `clarify.md:99`, `stakeholder-answers.md:5`, and `work-reference.md:614, 624`. — `impact-negligible` → report only
- **F3** (`skills/do-work/docs/work-guide.md:94`, `skills/do-work/docs/work-guide.md:125`, `skills/do-work/docs/standing-preferences.md:19`): All three user-guide notes agree with the defensible-default path (never block, log best judgment, queue `pending-answers` or a stakeholder REQ). They frame the rule only around capture Open Questions and builders, without noting integration-time questions or the no-defensible-choice Intent boundary. — `impact-negligible` → report only

### Specific Checks (a–g)

#### (a) One home and wave-end Restatement Sweep
- **One home:** Step 3.5 (`skills/do-work/actions/work-selection-reference.md:112-140`) is the only full statement of the user-only question rule. `git grep -n -i "never a wait" skills/` returns zero hits. `git grep -n "pending-answers" skills/do-work/actions/` returns no restated rule that disagrees with Step 3.5.
- **Wave-end inheritance (REQ-784, REQ-785, REQ-786):**
  - REQ-784 (judging every merge of a REQ in the release guard) and REQ-786 (testing second-run append in `retire`) recorded `not run (not the wave's last integration)` on their `**Restatement sweep:**` lines and listed no redefined elements there.
  - REQ-785 (rewriting links on UR closure) already ran the UR-205 wave-end sweep across REQ-784, REQ-786, and REQ-785, found no stale shipped prose for any of them, and fixed `_dev/primes/prime-releases.md:13`.
- **Shipped prose sweep for REQ-787:**
  - `skills/do-work/actions/fan-out-reference.md:136`: Agrees. Points directly to `actions/work-selection-reference.md` Step 3.5. Citation resolves.
  - `skills/do-work/actions/work-reference.md:705`: Agrees. Points directly to `actions/work-selection-reference.md` Step 3.5. Citation resolves.
  - `skills/do-work/actions/work-reference.md:33` (Three-attempt stop): Agrees (D-05). Uses `pending-answers` only when progress genuinely requires a user decision. No broken citation.
  - `skills/do-work/actions/work-reference.md:708` (Environment row): Agrees. A missing external precondition before edits flips to `status: blocked` back in `queue/`, so no claim is held.
  - `skills/do-work/actions/restart-with-parallel-handoff.md:117`: Agrees on never asking in the main thread and queueing `pending-answers` or stakeholder REQs. Its citation `` `actions/work.md` Step 3.5 `` resolves indirectly in two hops (`actions/work.md:21, 49` → `actions/work-selection-reference.md:112`). Logged as **F2**.
  - `skills/do-work/docs/work-guide.md:94` and `:125`: Both agree on never blocking and opening `pending-answers` or stakeholder follow-ups. Neither carries a file citation (line 125 names the real commands `do-work stakeholder-answers` and `do-work clarify`). Logged as **F3**.
  - `skills/do-work/docs/standing-preferences.md:19`: Agrees on never blocking. Cites `actions/work.md` Open-Questions step, which resolves indirectly via `actions/work.md:49`. Included in **F3**.
  - `skills/do-work/crew-members/debugging.md:54` and `skills/do-work-toolbox/crew-members/debugging.md:54`: Cite `**Failure Classification (Step 8)**` in `work-reference.md` (resolves), but their inline gloss still says `` `intent` for ambiguous requirements `` without the no-defensible-choice condition. Logged as **F1**.
  - `skills/do-work/crew-members/communication-style.md:30`: Agrees (unattended prompts record open questions as pending answers instead of waiting). No broken citation.

#### (b) Exact condition match between Intent row and Step 3.5
- `skills/do-work/actions/work-selection-reference.md:114`: `"Only when no defensible choice exists does the REQ fail as Intent"`
- `skills/do-work/actions/work-reference.md:705`: `"Requirements are ambiguous or contradictory and no defensible choice exists, so the builder couldn't determine what to build. A question with a defensible default is not an Intent failure"`
- Exact phrase `"no defensible choice exists"` matches word for word in both locations.

#### (c) Cited headings in `skills/do-work/actions/work-reference.md`
- `## Builder-Decided Follow-up Template (Step 8)` resolves at `skills/do-work/actions/work-reference.md:577`. Its template sets `title: '[<impact token>] Confirm: [brief description of the choice]'` (line 586), `status: pending-answers` (line 587), `builder_decided: true` (line 591), and `# Confirm: [Brief Description]` (line 594). It is the Confirm follow-up.
- `## Failure Classification (Step 8)` resolves at `skills/do-work/actions/work-reference.md:685`.

#### (d) Maintenance rules (`skills/do-work/crew-members/maintenance.md`)
- **Deletion before addition:** Removed the duplicate coordinator-shape sentence in `fan-out-reference.md:136` and narrowed two over-broad lines (`work-selection-reference.md:140` and `work-reference.md:705`).
- **No new mechanism:** Zero new statuses, frontmatter keys, flags, templates, or commands.
- **Earned addition and net prose size:** The one added paragraph (`work-selection-reference.md:114`) closes a gap subtraction alone could not fix (no rule covered build/integration questions or forbade holding a claim) and is proven by the 15-check replay probe. Net shipped prose delta across the 3 action files: +2 lines, +132 words, +867 bytes (`work-selection-reference.md` +2 lines / +107 words / +684 bytes, `fan-out-reference.md` 0 lines / +4 words / +32 bytes, `work-reference.md` 0 lines / +21 words / +151 bytes).

#### (e) Entry-path sweep
1. `skills/do-work/actions/work.md`: Line 49 routes Steps 1–3.5 to `work-selection-reference.md`. Lines 16, 130, 136, and 157 route `pending-answers` to `do-work clarify` and render ESCALATE follow-ups. Lines 139 and 143 classify failures through Step 8. Reaches and agrees with Step 3.5.
2. `skills/do-work/actions/work-selection-reference.md`: Lines 112–140 hold the canonical Step 3.5 rule. Line 114 covers capture, build, and integration questions. Line 140 preserves line 114 when no Open Questions section exists.
3. `skills/do-work/actions/work-implementation-reference.md`: Step 6 (line 46) logs build choices as `D-XX` continuing Step 3.5's counter, with ESCALATE Value and Risk (and optional `Answerer:` / `Irreversible:`) feeding Step 8. Agrees with Step 3.5.
4. `skills/do-work/actions/work-reference.md` (and `work-finalization-reference.md:11, 13`): Step 8 **Builder-Decided Follow-up Template (Step 8)** (line 577) emits the Confirm `pending-answers` follow-up. **Failure Classification (Step 8)** (line 705) requires `"no defensible choice exists"` and points defensible-default questions to Step 3.5. **Three-attempt stop** (line 33) limits `pending-answers` to cases genuinely requiring a user decision. Reaches and agrees.
5. `skills/do-work/actions/fan-out-reference.md`: Coordinator shape (line 136) points directly to `actions/work-selection-reference.md` Step 3.5. Delegated integration entry (line 138) follows `actions/work.md` through Step 9. Reaches and agrees.
6. `skills/do-work/actions/restart-with-parallel-handoff.md`: Line 117 forbids asking the user in the main thread and routes through `actions/work.md` Step 3.5 (indirect two-hop route, **F2**) and Step 8. Agrees.
7. `skills/do-work/actions/clarify.md`: Lines 3–13, 30–40, 120–138, and 202–220 batch-review `pending-answers` and `builder_decided: true` Confirm follow-ups. Line 99 cites `actions/work.md` Step 3.5 for mid-run user answers. Agrees.

#### (f) Anti-bloat
- Helpers not named by REQ: **0**
- Options or flags not named by REQ: **0**
- New files not named by REQ: **0** (4 modified files total: the 3 action files named in REQ-787 plus `_dev/tests/instruction-reading-volume.py`, required by D-09/D-10 so the existing line-preservation replay passes)
- Decorative tests: **0**

#### (g) Narrowed skip line and `_dev/tests/instruction-reading-volume.py`
- `skills/do-work/actions/work-selection-reference.md:140` reads cleanly in place: `"If all - [ ] items are already [x] or [~], or no Open Questions section exists, skip the Open Questions scan; the first paragraph of this step still applies to a question that arises later."`
- `_dev/tests/instruction-reading-volume.py:159-160` follows the file's exact `# REQ-NNN: <reason>` + `allowed.add("<original line>")` pattern (matching lines 150–158).
- Command `uv run python3 _dev/tests/instruction-reading-volume.py` exited 0 and printed `Preservation replay: all original non-checklist procedure lines accounted for.`

### Requirements Checklist
- [x] Blocking-question rule has one home in `work-selection-reference.md` Step 3.5 covering capture, build, and integration — delivered (`work-selection-reference.md:114, 140`)
- [x] `fan-out-reference.md:136` removes `"never a wait"` and replaces the duplicate rule with a pointer to Step 3.5 — delivered (`fan-out-reference.md:136`)
- [x] `work-reference.md` Intent row states `"no defensible choice exists"` and keeps its Recovery cell unchanged — delivered (`work-reference.md:705`)
- [x] No held claim while waiting on a person (origin: UR-206 consumer run report on held claims) — delivered (`work-selection-reference.md:114`, `fan-out-reference.md:136`)
- [x] Implementation Summary matches the 4 files in `git diff 8d41bf91..43db2682` — verified

### Acceptance Testing

**Result: Pass** (stages exercised: Implementation, Integration)
- `bash do-work/runs/work-2026-12-04-091316/REQ-787-probe.sh`: exited 0, `REQ-787 probe PASS (15 checks)`.
- Red-green verification against base `8d41bf91` (read-only via `git show`): 4/15 passed, 11/15 failed before the change; 15/15 passed at `43db2682`.
- `uv run python3 _dev/tests/instruction-reading-volume.py`: exited 0, preservation replay passed.
- `bash _dev/tests/shipped-package-reference-contract.sh`: exited 0, `shipped package reference contract: PASS`.

### Suggested Additional Testing
- **Deployment (unassessed):** Verify the updated action files install cleanly into a consumer project on the next release/update.
- **Live acceptance (unassessed):** Run a `--coordinate` wave in a consumer project where a builder or integrator hits a user-only question with a defensible default, and confirm the REQ finishes on that default and opens a Confirm follow-up instead of holding a claim.

### Scores (on the record — not the headline)

**Overall: 98%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All REQ-787 and UR-206 requirements delivered and verified |
| Code Quality | 92% | Clean, minimal maintenance edit; Minor F1 gloss in `debugging.md` from Restatement Sweep |
| Test Adequacy | 100% | 15-check red-green probe (11 fail before, 15 pass after), reading-volume replay, and citation contract all pass |
| Scope | 100% | 3 REQ-named action files plus 1 replay allowance required by D-09/D-10; 0 unrequested additions |
| Risk | None | Wording-only change, zero new state or mechanism |
| Acceptance | Pass | Implementation and Integration checks pass |

### Follow-ups created
- None (3 findings report only)

## Review

**Overall: 98%** | 2026-12-04T10:11:11Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 (`skills/do-work/crew-members/debugging.md:54`, `skills/do-work-toolbox/crew-members/debugging.md:54`): 3-attempt escalation rule points to **Failure Classification (Step 8)**, but its inline parenthetical gloss still says `` `intent` for ambiguous requirements `` without `"when no defensible choice exists"` — `impact-rule-change` → report only
- F2 [Nit] (`skills/do-work/actions/restart-with-parallel-handoff.md:117`): agrees with Step 3.5, but uses the indirect two-hop citation `` `actions/work.md` Step 3.5 `` instead of pointing directly to `actions/work-selection-reference.md` Step 3.5 — `impact-negligible` → report only
- F3 [Nit] (`skills/do-work/docs/work-guide.md:94`, `skills/do-work/docs/work-guide.md:125`, `skills/do-work/docs/standing-preferences.md:19`): agree on the defensible-default path, but frame it only around capture Open Questions and builders without noting integration-time questions or the Intent boundary — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration exercised: `REQ-787-probe.sh` failed 11/15 at `8d41bf91` and passed 15/15 at `43db2682`; `instruction-reading-volume.py` and `shipped-package-reference-contract.sh` passed.
**Restatement sweep:** redefined user-only blocking-question home (`work-selection-reference.md` Step 3.5, no held claim) and Intent failure condition (`no defensible choice exists`); wave siblings REQ-784 (release guard per merge) and REQ-786 (retire second-run append test) had no redefined elements recorded and were already swept at REQ-785 (UR-closure link rewriting) with no stale shipped prose; REQ-787 sweep surfaced F1 (Minor), F2 (Nit), F3 (Nit).
**Suggested testing:** 2 items (Deployment and Live acceptance unassessed)
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
