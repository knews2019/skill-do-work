# Review: REQ-780 (cleanup routes removing old requests to retire)

Mode: orchestrated, Route A quick scan, wave-end review for UR-202 (retire finished requests behind a product-requirements baseline).
Range: `5ca6a69a..51ea8d31`, project files only: 5 files, +11/-6.

## Verdict

Approve. The three Detailed Requirements are met and REQ-781's `--sweep-stale-runs` wording is intact. The integrator's D-06 exception (an explicitly named gate-deferred REQ still waits) is true against the code, but its wording is narrower than the code (M1). The wave-end sweep found two restatements that the wave left false (M2, M3). All three are small prose fixes.

## What's built

- `skills/do-work/actions/cleanup.md:16`: the "User wants to *delete*" bullet keeps REQ-781's text byte for byte and now ends "To remove old finished work items from the working tree, route to `actions/retire.md`; it is the one action that removes work items."
- `skills/do-work/actions/cleanup.md:296`: the "Delete work items" bullet keeps its claim and adds "Removing old finished work items is the separate `actions/retire.md` action."
- `skills/do-work/SKILL.md:45`: the one retire routing row gains `delete old requests` and `remove old requests`. No second row; the `cleanup` row and the argument hint are unchanged.
- Integrator D-06: `skills/do-work/actions/work-selection-reference.md:69` and `:76`, and `skills/do-work/actions/run-simple-reqs.md:84`, now say a gate-deferred REQ is the exception to "an explicitly named REQ bypasses `depends_on`".
- Integrator D-07: `_dev/tests/instruction-reading-volume.py` adds the two replaced original lines to its dated `allowed` set, the same way as the 0.334.0 and 0.335.4 entries.

## Requirements check

1. Pointer at `cleanup.md:16`: met (see above). `--sweep-stale-runs` text unchanged on both cleanup lines (diff shows only an appended sentence).
2. Routing: met. `SKILL.md` routes by first match. No row above the retire row (lines 33-44) has a trigger contained in "delete old finished requests" (checked each: `run`, `go`, `check`, `cancel`, `cleanup`, `status`, `update` and the rest do not occur in it). The retire row is the first row whose triggers name this intent, so the request reaches `./actions/retire.md`.
3. `cleanup.md` Pass 4 sentence (now `:137`) untouched; the Does-NOT-Do bullet (now `:296`) keeps its claim and gains one pointer (D-02). Acceptable reading of "stay as they are": no claim changed.

Acceptance (static): the probe's grep assertions (`REQ-780-probe.sh` lines 1-46) pass at HEAD, and `python3 _dev/tests/instruction-reading-volume.py` passes ("Preservation replay: all original non-checklist procedure lines accounted for."). I did not rerun `shipped-package-reference-contract.sh` or `contract-regressions.sh` (they may write scratch; read-only rule). The integrator recorded them green at `e1780324`.

## Check 2: D-06 against the code

- `internal/requestmodel/request_model.go:97`: `DependenciesBinding(explicit)` returns `!explicit || record.GateDeferredValue == "true"`.
- Selection (`internal/nextselection/next_selection.go:282`) and claim (`internal/requeststate/state_plan.go:130`) both call it. When it is true they enforce the whole dependency node: every `depends_on` entry, plus missing, ambiguous and cyclic checks (`next_selection.go:283-300`, `state_plan.go:131-138`).
- `internal/publication/defer_gate.go:178,187-188` appends the repair to the parent's existing `depends_on` and sets `gate_deferred: true`. Nothing in `internal/` clears `gate_deferred` afterwards.

So the exception is real, and it lives where the rule lives (`work-selection-reference.md:69`, the Input section that `work.md:49` delegates to). The two restatements carry short qualifiers and nothing else was added. One inaccuracy: the prose says the REQ "still waits for its repair REQ", but the code makes all of its `depends_on` binding, not only the repair (M1).

## Findings

**Important:** none.

**Minor:**

- **M1** `skills/do-work/actions/work-selection-reference.md:69`: "except that a `gate_deferred: true` REQ still waits for its repair REQ" is narrower than the code. `DependenciesBinding` makes every `depends_on` edge binding for a gate-deferred REQ, so a REQ that was first claimed by explicit naming past an unmet dependency, then gate-deferred, now also waits for that original dependency when named again. Suggested wording: "except that a `gate_deferred: true` REQ keeps all of its `depends_on`, its repair included". impact-user-visible. Fix now (one clause, D-06's own text).
- **M2** (wave-end sweep, REQ-781 run-scratch sweep) `skills/do-work/crew-members/background-agents.md:224` "Cleanup may delete only `consumed` runs." and `:82` "It must never sweep `in-progress` or `synthesized` runs"; the same two sentences in `skills/do-work-toolbox/crew-members/background-agents.md:82,225` and `skills/do-work-knowledge/crew-members/background-agents.md:82,225`. Shipped fact (0.335.8): `cleanup --sweep-stale-runs` deletes a stale run whatever its manifest `Status:` (`internal/cleanup/cleanup_stale_runs.go:69` skips only `consumed`). `:74` "nothing else prunes it" is false for the same reason. REQ-781's review (I2) left these report-only because no automatic call deletes stale runs; that is true, but the sentences state a universal rule that the flag now breaks. impact-user-visible. Fix now: add "or, with the user's `--sweep-stale-runs`, a stale run" in each copy (3 files, mirrored).
- **M3** (D-06 restatements not covered) `skills/do-work/docs/work-guide.md:122` "To force a scoped run that ignores dependency gating for a specific REQ, use `do-work run REQ-NNN`" and `skills/do-work/actions/work-reference.md:429` (exit-summary row 5 remedy) "To force a scoped run that ignores dependency gating, use do-work run REQ-NNN." Both contradict the D-06 exception for a gate-deferred REQ: the selector excludes it with `DEPENDENCIES-UNMET` and the claim refuses with `CLAIM-DEPENDENCY-FAILED`. Row 5 is exactly where a gate-deferred parent appears ("pending; depends on REQ-MMM"), so its remedy is wrong for that row's most likely case. The failure is a typed refusal that names the repair, so nothing is damaged. impact-user-visible. Fix now with the same short qualifier `run-simple-reqs.md:84` uses ("unless a gate deferred it behind a repair").

**Nit (report only):**

- **N1** REQ-780 D-04 says "delete old finished requests" contains `delete old requests` as a phrase; it does not ("finished" sits between). Routing still reaches retire (see Requirements check 2). REQ record only. -> report only
- **N2** `skills/do-work/docs/cleanup-guide.md:24` "`synthesized` and legacy `complete` runs are preserved" is literally false with `--sweep-stale-runs`, but `:28` in the same section states the stale sweep. Incomplete in isolation, true in context. -> report only
- **N3** `skills/do-work/crew-members/clear-questions.md:41` (and the toolbox and knowledge copies, same line) "the archive is the permanent intent trail". Retire now removes archived files, but Git history and `do-work/archive/retired.md` keep the trail. Incomplete but true. -> report only
- **N4** `skills/do-work/actions/work-reference.md:114` and `:258` describe `gate_deferred` as changing selector priority only; since 0.335.13 it also keeps `depends_on` binding under explicit naming. The text does not say "only", so it is incomplete, not false. Predates this wave. -> report only
- **N5** `skills/do-work/actions/cleanup.md:137` "URs, REQs, and every other `do-work/` artifact are still only ever moved, never deleted" is scoped to cleanup's Pass 4 and stays true; the REQ asked to keep it. -> report only

## Wave-end restatement sweep (UR-202)

Inputs read: the `## What` and `## Implementation Summary` of REQ-775 (baseline action, `areas.md`), REQ-776 (retire command, `retired.md`), REQ-777 (allocators skip retired ids), REQ-778 (archive readers resolve retired ids), REQ-779 (rule change edits its baseline home at close), REQ-781 (stale run sweep, `--sweep-stale-runs`), and CHANGELOG 0.335.6 to 0.335.14. Recorded **Restatement sweep:** lines: REQ-776 "not run", REQ-777 "no wave-end sweep", REQ-779 "nothing redefined"; REQ-775, REQ-778 and REQ-781 have no such line. As the coordinator asked, I swept each shipped topic directly in `skills/**` (CHANGELOG files excluded).

True contradictions: M2 (run scratch swept only when consumed) and M3 (explicit REQ ignores dependency gating). M1 is an accuracy gap in this REQ's own D-06 text.

Checked and consistent:
- "Cleanup / nothing deletes work items": `cleanup.md:16,137,296` now name retire or are scoped to cleanup; `abandon.md:131` is scoped to abandon; `retire.md:52` forbids hand deletion. No other shipped sentence claims nothing ever deletes archived work items.
- Allocators: `capture.md:78`, `do-work-board/tools/queue-kanban/prime-do-kanban.md:10`, `work-reference.md:354` and `work-exploration-reference.md:47` (via capture's scan) all include `retired.md`.
- Archive ids present on disk: `work-reference.md:279` (retired dependency is met), `cleanup.md:72,85` (Pass 1 and Pass 2 skip retired ids). `abandon.md:83` and `work-reference.md:429` ("a dependency on a cancelled or failed REQ never self-resolves") stay true because retire holds such a UR (`RETIRE-HELD-CANCELLED-DEPENDENCY`, `RETIRE-HELD-FAILED-ORIGINAL` in `internal/cleanup/retire_plan.go:409,417`).
- Rule home and baseline: `work-review-reference.md:76`, `do-work-toolbox/actions/prime.md:53,285`, `do-work-knowledge/actions/baseline.md:5`, both `general.md` Stakes lines agree. No sentence names the prime or lessons file as a rule's home.
- Retire cross-references: `SKILL.md:4,45`, `help.md:25`, `retire.md` When to Use agree.
- `work-guide.md:122`: answered under M3. It contradicts the D-06 exception for gate-deferred REQs and is otherwise true.

## Anti-bloat

New helpers: 0. New options or flags: 0. New files: 0. Decorative tests: 0. Trigger phrases added: 2, both named by D-04. Edits outside the REQ's write set: 3 files (D-06 two prose files, D-07 one test allow-list), each recorded with its reason in `## Decisions`; the allow-list follows the file's existing dated pattern and does not weaken the replay.

## Review

**Overall: 95%** | 2026-12-04T02:16:04Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 90% |
| Test Adequacy | N/A (prose change; GREEN probe present) |
| Scope | 95% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:**
- M1 `skills/do-work/actions/work-selection-reference.md:69`: the D-06 exception says a gate-deferred REQ waits for "its repair REQ"; the code makes all its `depends_on` binding — impact-user-visible → report only (recommend fix now, one clause)
- M2 `skills/do-work/crew-members/background-agents.md:74,82,224` plus toolbox and knowledge copies (`:74,82,225`): "Cleanup may delete only `consumed` runs" / "must never sweep `in-progress` or `synthesized`" / "nothing else prunes it", contradicted by `--sweep-stale-runs` (0.335.8) — impact-user-visible → report only (recommend fix now, 3 mirrored files)
- M3 `skills/do-work/docs/work-guide.md:122` and `skills/do-work/actions/work-reference.md:429`: "`do-work run REQ-NNN` ignores dependency gating", contradicted by D-06 for gate-deferred REQs — impact-user-visible → report only (recommend fix now, same qualifier as `run-simple-reqs.md:84`)
- Nits N1-N5 (D-04 phrase claim; `cleanup-guide.md:24`; `clear-questions.md:41` x3; `work-reference.md:114,258`; `cleanup.md:137`) — impact-negligible → report only

**Acceptance:** Pass — static only: probe grep assertions and `instruction-reading-volume.py` pass at HEAD; routing traced by first match; contract scripts not rerun (integrator recorded them green).
**Restatement sweep:** redefined cleanup's "never deletes work items" (now names retire), the retire router triggers, and the explicit-REQ `depends_on` rule (D-06); wave-end topic sweep over REQ-775..779 and REQ-781 found M2 and M3 | unread for the sweep (no recorded line): REQ-775, REQ-778, REQ-781
**Suggested testing:** 0 items
**Follow-ups created:** None (8 findings report only)

*Reviewed by review-work action*
