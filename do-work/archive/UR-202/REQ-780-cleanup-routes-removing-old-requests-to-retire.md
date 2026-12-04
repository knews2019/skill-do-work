---
id: REQ-780
title: 'Cleanup routes removing old requests to retire'
status: completed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-778, REQ-779, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-776]
domain: general
prime_files: [_dev/primes/prime-action-files.md]
write_set: [skills/do-work/actions/cleanup.md, skills/do-work/SKILL.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-04T02:01:49Z
dispatch_at: 2026-12-04T02:05:40Z
builder_handback_at: 2026-12-04T02:08:02Z
route: A
estimate:
  p50_active_minutes: 10
  confidence: high
  basis:
  - Route A
  - 2-file write set
  - 3 acceptance criteria
  calculated_at: 2026-12-04T02:04:28Z
integration_at: 2026-12-04T02:09:03Z
review_at: 2026-12-04T02:21:34Z
kb_status: pending
heavy_verified_at: 2026-12-04T02:27:00Z
heavy_verified_revision: 01384657eb3c01e132c95014811ac0b82c9b3ded
commit: 01384657eb3c01e132c95014811ac0b82c9b3ded
completed_at: 2026-12-04T02:27:31Z
release_at: 2026-12-04T02:27:31Z
---
# Cleanup Routes Removing Old Requests to Retire

## What

`cleanup`'s When to Use names `retire` as the one action that removes work items, and a request to "delete old requests" routes to `actions/retire.md`.

## Why

`skills/do-work/actions/cleanup.md:16` tells a user who wants to delete work that cleanup never deletes work items, and points nowhere. Once REQ-776 (retire command) ships, that user should find it.

## Detailed Requirements

- Append to `skills/do-work/actions/cleanup.md:16`: "To remove old finished work items from the working tree, route to `actions/retire.md`."
- Route "delete old requests" (and similar intent) to `actions/retire.md` in `skills/do-work/SKILL.md`.
- `cleanup.md:128` and `:288` stay as they are; they remain true for `cleanup` itself.

## Dependencies

- REQ-776 (retire command): `actions/retire.md` must exist.

## Red-Green Proof

**RED prompt/case:** Ask `do-work` to "delete old finished requests".
**Why RED now:** Routing reaches cleanup, which says it never deletes work items and names no alternative.
**GREEN when:** Routing reaches `actions/retire.md`, and cleanup's When to Use names it.
**Validation:** Inferred during capture

## Finding Provenance

Finding 7, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C7, `cleanup` wording** (`actions/cleanup.md:16`, `:128`, `:288`): name `retire` as the one action that removes work items, and route \"delete old requests\" to it."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/actions/cleanup.md:16` confirmed.
- **Surface-cost:** N/A (one-line routing pointer).
- **Verdict:** Discuss (useful only with C2); user answered Accept on 2026-12-03.
- **Remedy:** when a user asks to remove old finished work, routing and cleanup's text lead to `retire`.

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "changing action routing".

## Pre-Dispatch Notes

Pre-dispatch (Route A, no pre-flight). The REQ's line numbers are stale; find every edit by its text.

**Lessons consult.** `_dev/primes/lessons-action-files.md` (dropped for budget at claim) was matched by the family `alternate-writer-contract-drift`: adding a route is a reader-side change, so every other place that restates "cleanup never deletes work items" must be swept. The sweep is recorded under D-02 and D-03. The builder reads only the bullets tagged `[family: alternate-writer-contract-drift]` in that file.

**Edits (three hunks, two files):**

1. `skills/do-work/actions/cleanup.md`, When to Use, the **Do NOT use when** bullet that starts "User wants to *delete* or discard work". Keep REQ-781's wording (the `--sweep-stale-runs` exception) exactly. Append one sentence at the end of the bullet, after "...which is why it asks first.": `To remove old finished work items from the working tree, route to `actions/retire.md`; it is the one action that removes work items.` Use the repo's own citation form `actions/retire.md` (the same form the line above uses for `actions/forensics.md`).
2. `skills/do-work/actions/cleanup.md`, What This Action Does NOT Do, the first bullet "Delete work items — only run scratch is deleted outright ...". Keep its text; append at its end: ` Removing old finished work items is the separate `actions/retire.md` action.` (D-02.)
3. `skills/do-work/SKILL.md`, the existing routing row for `retire` (the row that ends `./actions/retire.md`): add the trigger words `delete old requests` and `remove old requests` between `retire old requests` and `show a retired REQ`. Do not add a second row. Do not touch the `cleanup` row or the argument hint (already names `retire [--older-than Nd]`).

**Left as is on purpose:** the Pass 4 sentence "URs, REQs, and every other `do-work/` artifact are still only ever moved, never deleted" (about 137 at HEAD; it describes Pass 4 only) and the help menu line `do-work retire [--older-than Nd]` in `skills/do-work/actions/help.md` (already shipped by REQ-776). `skills/do-work/docs/cleanup-guide.md` never says cleanup does not delete work items, so it needs no edit.

**Facts verified at HEAD cffe6c07 (0.335.14):** `skills/do-work/SKILL.md:4` argument hint names `retire [--older-than Nd]`; `skills/do-work/SKILL.md:45` is the retire row; `skills/do-work/actions/help.md:25` lists `do-work retire [--older-than Nd]`; `skills/do-work/actions/retire.md` exists (Use when: "retire", "retire old requests", "show a retired REQ").

### Pre-dispatch decisions

- **D-01 (DECIDE & STATE):** the retire sentence goes at the end of the line-16 bullet, as the REQ says, not after its first sentence. The exceptions list is one thought and a pointer in its middle would split it.
- **D-02 (DECIDE & STATE):** the REQ says its `:128` and `:288` stay as they are; at HEAD these are the Pass 4 sentence (about 137) and the "What This Action Does NOT Do" first bullet (about 296). Their claims stay true, and the coordinator asked to add the retire route beside the 296 bullet, so hunk 2 appends a pointer there and changes no claim. The Pass 4 sentence stays untouched. If the integrator disagrees, hunk 2 is the only one to drop.
- **D-03 (DECIDE & STATE):** `skills/do-work/actions/retire.md` "When to Use" is not edited (outside this REQ's write set). The router row in `SKILL.md` carries the new trigger words.
- **D-04 (DECIDE & STATE):** the trigger words added are `delete old requests` and `remove old requests`. `delete old finished requests` (the REQ's RED prompt) contains the first as a phrase and routes by intent, so it is not listed separately.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Read CLAUDE.md, the crew-member rules (general, coding-guardrails, communication-style), `_dev/primes/prime-action-files.md`, `skills/do-work/actions/retire.md`, the `[family: alternate-writer-contract-drift]` bullets in `_dev/primes/lessons-action-files.md`, decisions D-01 to D-04, the builder brief and `REQ-780-probe.sh`. Confirmed the base probe fails and found the three target lines by text. (from the builder hand-back)
- [x] **[APPLY]:** Made only the three planned one-line edits: `skills/do-work/actions/cleanup.md` (Do NOT use when delete bullet; What This Action Does NOT Do first bullet) and `skills/do-work/SKILL.md` (the retire routing row). (from the builder hand-back)
- [x] **[UNIFY]:** Reviewed `git diff`, `git diff --stat` and `git diff --check`. REQ-781's `--sweep-stale-runs` text and the Pass 4 sentence are unchanged; the `cleanup` row and the argument hint are unchanged; the reference, reading-volume and contract scripts passed. No other files changed. (from the builder hand-back)

## Triage

**Route: A** - Simple

**Reasoning:** Two prose edits in two files (`skills/do-work/actions/cleanup.md`, `skills/do-work/SKILL.md`), each located by text. No code, no tests, no discovery needed; the dependency `skills/do-work/actions/retire.md` already shipped in 0.335.14.

**Planning:** Not required

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C7 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*

## Decisions

Builder: none (from the builder hand-back; D-01 to D-04 in Pre-Dispatch Notes covered every choice, and `actions/retire.md` passed `shipped-package-reference-contract.sh`).

Integrator:
- **D-05 (DECIDE & STATE):** the `builder-work` timing event is not recorded. The builder handed back at 02:08:02Z, before the integrator started, and `record-timing-event` ends a span at the moment it is called, so a late call would record a wrong end.

- **D-06 (DECIDE & STATE, wave-end restatement fix):** `skills/do-work/actions/work-selection-reference.md` (the targeting-tokens rule and the `--skip-impact-negligible` comparison) and `skills/do-work/actions/run-simple-reqs.md` (the depends_on rationalization row) said an explicitly named REQ bypasses `depends_on`. Since REQ-771 (selection) and REQ-782 (claim, 0.335.13) a `gate_deferred: true` REQ still waits for its repair REQ when named. The rule now states that exception in a few words where it is stated, and the two restatements carry a short qualifier; the exception is not added anywhere else. Reason: REQ-782's review finding M1 left this report-only and the coordinator's brief assigns it to this wave-end integration. Commit `a9ad9b78` on the builder branch.
- **D-07 (DECIDE & STATE):** `_dev/tests/instruction-reading-volume.py` replays every original `work.md` procedure line and failed on the two reworded lines. They were added to its dated `allowed` set, the same way 0.334.0 and 0.335.4 handled their rewordings (commit `e1780324`), rather than weakening the replay.

- **D-08 (DECIDE & STATE, wave-end sweep):** the reviewer's M1, M2 and M3 are true contradictions in shipped prose, each a few words, so they are fixed now (commit `fa246f8b`) instead of left report-only: the D-06 clause names all of `depends_on`; the three `background-agents.md` copies name `--sweep-stale-runs`; `work-guide.md:122` and the blocked-dependency message at `work-reference.md:429` qualify "ignores dependency gating". The brief's "do not restate it elsewhere" is kept: the qualifier goes only where a sentence already states the bypass.
- **D-09 (DECIDE & STATE):** the fix delta gets no second reviewer (the guide allows one). It is re-checked by reading, the probe, the shell canonicalization test and a full gate at the final merge.

- **D-10 (DECIDE & STATE):** neither gate run is recorded as a timing event: each ended inside a background shell before the integrator could make the call, and `record-timing-event` ends a span when it is called.

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/SKILL.md` (modified)

**What was done:** `cleanup.md`'s **Do NOT use when** delete bullet now ends with a pointer to `actions/retire.md` as the one action that removes work items, and its first "What This Action Does NOT Do" bullet names `actions/retire.md` as the separate action for removing old finished work items. REQ-781's `--sweep-stale-runs` wording on both lines is kept byte for byte. The `SKILL.md` retire routing row gained the trigger phrases `delete old requests` and `remove old requests`; no second row, and the `cleanup` row and argument hint are unchanged.

Builder: Gemini 4 Neon (high), T3 delegate. One commit `083de298`, merged as `f496786a` (pre `5ca6a69a`). 2 files, +3/-3.

Integrator additions (D-06, D-07), committed on the builder branch and re-merged as `51ea8d31` with the same pre: `skills/do-work/actions/work-selection-reference.md` (modified), `skills/do-work/actions/run-simple-reqs.md` (modified), `_dev/tests/instruction-reading-volume.py` (modified). Review fixes (D-08), commit `fa246f8b`: `skills/do-work/actions/work-reference.md`, `skills/do-work/docs/work-guide.md` and `crew-members/background-agents.md` in `skills/do-work`, `skills/do-work-toolbox` and `skills/do-work-knowledge` (modified), re-merged as `01384657` with the same pre. Cumulative range `5ca6a69a..01384657`: 10 files, +19/-14.

## Discovered Tasks

none (from the builder hand-back)

## Qualification

**Gate records:** `advance --diff-range 5ca6a69a..f496786a` and again over the cumulative `5ca6a69a..51ea8d31` → `qualify` satisfied (no debug artifacts). Route A, so there is no declared scope list; the write set names `cleanup.md` and `SKILL.md`, and the three extra files are the integrator's D-06/D-07 additions. No `do-work/`, `CHANGELOG.md` or `VERSION` hunks in the project diff.

**Requirement trace (read against the merged files):**
- "Append to `cleanup.md:16` a pointer to `actions/retire.md`": the **Do NOT use when** delete bullet (`skills/do-work/actions/cleanup.md:16`) now ends "To remove old finished work items from the working tree, route to `actions/retire.md`; it is the one action that removes work items." REQ-781's `--sweep-stale-runs` text before it is unchanged. The phrase "working tree" matches `actions/retire.md`'s own When to Use.
- "Route 'delete old requests' to `actions/retire.md` in `SKILL.md`": the retire row (`skills/do-work/SKILL.md:45`) lists `delete old requests` and `remove old requests`; the `cleanup` row (`:44`) is unchanged, and the retire row comes after it but `cleanup`'s triggers (`cleanup`, `organize archive`, `fix archive`) do not match "delete old finished requests", so first-match routing reaches retire.
- "`cleanup.md:128` and `:288` stay as they are": the Pass 4 sentence ("still only ever moved, never deleted", now `:137`) is untouched; the does-NOT-do bullet (`:296`) keeps its claim and gains one pointer sentence (D-02).
- Red-Green Proof: the GREEN probe asserts both `cleanup.md` sentences and the router phrase and runs the reading-volume, reference and contract scripts; it failed at base `519651a5` (`FAIL: cleanup.md delete bullet lacks: actions/retire.md`, from the hand-back) and passes at the builder tip `e1780324` (24 s, integrator run).

**Scope:** builder touched exactly the two write-set files (+3/-3). The integrator's D-06 (stale explicit-REQ restatements), D-07 (reading-volume allow-list) and the review fixes D-08 are recorded in `## Decisions`; the D-08 delta was qualified by reading (D-09).

## Testing

**Tests run:** `bash do-work/runs/work-2026-12-03-222020/helpers/gate.sh <merge> <log>` (runs `bash _dev/tests/maintainer-verify.sh` with stage reuse off in the detached checkout `.git/work-run-2026-12-03-222020/drain-head`), at `51ea8d31` and at the final merge `01384657`. Then `advance REQ-780 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-780-probe.sh` recorded the green gate at `01384657` (probe `BLOCKED-PROBE-SUCCEEDED`).
**Result:** ✓ All passing.
- `51ea8d31` (builder change + D-06/D-07): gate exit 0 in 150 s (1-minute load 4.82 at start).
- `01384657` (adds the D-08 review fixes): gate exit 0 in 139 s (load 4.76); probe PASS.
- Builder branch tip `fa246f8b`: `REQ-780-probe.sh` PASS (reading-volume, shipped-reference and contract scripts) and `_dev/tests/prescribed-shell-canonicalization.sh` exit 0, both integrator runs.

**Red-green validation (tdd: false, from the hand-back):** the probe failed at base `519651a5` with `FAIL: cleanup.md delete bullet lacks: actions/retire.md` (exit 1) and passes at every later revision. The D-06 rewording first failed `_dev/tests/instruction-reading-volume.py`'s replay (the two original lines went missing) and passes after D-07.

**New tests added:** none. **Existing tests updated:** `_dev/tests/instruction-reading-volume.py` allow-list gains the two reworded lines (D-07).

**Heavy verification plan:**
- Range: `5ca6a69ad7edba9f54bb48eefc7d3e1b0186af95..01384657eb3c01e132c95014811ac0b82c9b3ded`. The plan is `uncertain`: the range holds coordinator run files for REQ-783 and `do-work/working/baseline.json`, which no lane covers, so every lane is selected.
- queue-kanban-javascript, queue-kanban-browser, do-work-cli-integrations, staged-skills, updater, installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>` — coverage uncertain for the uncovered paths above.

**Timing:** `handback-merge` and `review` recorded, each in the call that ended it; the heavy drain records its event in the same shell call that ends it. Not recorded: `builder-work` (D-05) and both gate spans (D-10).

*Verified by work action*

## Review

**Overall: 95% (reviewer's score at `51ea8d31`)** | 2026-12-04T02:21:34Z

Reviewer: native Agent tool, general-purpose, session model (Claude Opus 5.5), foreground, read-only; not Gemini, because the builder was Gemini. Full report: `do-work/runs/work-2026-12-03-222020/REQ-780-review.md`. Range `5ca6a69a..51ea8d31`, Route A quick scan plus the wave-end Restatement Sweep over REQ-775, REQ-776, REQ-777, REQ-778, REQ-779 and REQ-781.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 90% |
| Test Adequacy | N/A (prose change; GREEN probe present) |
| Scope | 95% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Approve. No Important findings. The three Minor findings were true contradictions in shipped prose, so the integrator fixed them (D-08).

**Findings, each checked against the code by the integrator:**
- **M1 (fixed, `fa246f8b`):** the D-06 clause said a gate-deferred REQ waits for "its repair REQ". `DependenciesBinding` (`skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go:97`) returns true for any `gate_deferred: true` REQ, so all of its `depends_on` bind, not only the repair. The clause now says it "keeps all of its `depends_on`, its repair included".
- **M2 (fixed, `fa246f8b`):** `crew-members/background-agents.md` in do-work, do-work-toolbox and do-work-knowledge said "Cleanup may delete only `consumed` runs" and "It must never sweep `in-progress` or `synthesized` runs". Since 0.335.8, `--sweep-stale-runs` deletes a stale run whatever its status, with the user's consent. Both sentences now say "on its own" and name the flag. The "(nothing else prunes it)" aside at `:74` stays: it predates the wave (the consumed sweep already existed) and no automatic path prunes runs -> report only.
- **M3 (fixed, `fa246f8b`):** `skills/do-work/docs/work-guide.md:122` and the blocked-dependency message at `skills/do-work/actions/work-reference.md:429` told the user `do-work run REQ-NNN` ignores dependency gating. For a gate-deferred REQ that run refuses, so both now carry a short qualifier.
- **N1 (report only):** D-04 says "delete old finished requests" contains "delete old requests" as a phrase; it does not ("finished" sits between). Routing still reaches retire by intent, and no earlier row matches.
- **N2-N5 (report only):** `cleanup-guide.md:24` (true in context, `:28` states the stale sweep), `clear-questions.md:41` x3 ("permanent intent trail": Git history and `retired.md` keep it), `work-reference.md:114,258` (`gate_deferred` described as priority only; incomplete, predates the wave), `cleanup.md:137` (scoped to Pass 4, still true).

**Delta re-check (D-09):** the guide allows one reviewer, so the fix delta `51ea8d31..01384657` (9 lines in 6 files, each the reviewer's own suggested wording) was re-checked by reading, the probe (PASS, also at the builder tip `fa246f8b`) and `_dev/tests/prescribed-shell-canonicalization.sh` (exit 0), and the full gate at `01384657`.

**Restatement sweep:** no other contradictions on id allocators, archive readers, rule homes, the baseline action or `retired.md`. REQ-775, REQ-778 and REQ-781 recorded no sweep line; the reviewer swept their topics directly.

**Anti-bloat:** 0 unrequested helpers, options, files or decorative tests. Files outside the write set: D-06, D-07 and D-08, each with its reason.

## Heavy Verification Plan

- Base `5ca6a69ad7edba9f54bb48eefc7d3e1b0186af95`, target `01384657eb3c01e132c95014811ac0b82c9b3ded`. The plan is `uncertain` (REQ-783 run files and `do-work/working/baseline.json` in the range are uncovered), so all six lanes are selected.
- queue-kanban-javascript, queue-kanban-browser, do-work-cli-integrations, staged-skills, updater, installer — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>` — coverage uncertain.

## Heavy Verification Result

- Target `01384657eb3c01e132c95014811ac0b82c9b3ded`, execution revision `01384657eb3c01e132c95014811ac0b82c9b3ded` (detached checkout `.git/work-run-2026-12-03-222020/drain-head`, `QUEUE_KANBAN_BROWSER` set by `heavy.sh`; 1-minute load 4.52 at start).
- queue-kanban-javascript: executed, exit 0, 7 s
- queue-kanban-browser: executed, exit 0, 75 s
- do-work-cli-integrations: executed, exit 0, 71 s
- staged-skills: executed, exit 0, 33 s
- updater: executed, exit 0, 69 s
- installer: executed, exit 0, 28 s

## Lessons Learned

**What worked:**
- Applying the brief's known stale restatement before the first gate meant one gate and one review covered the builder change and the fix together.

**What didn't:**
- The first wording of the D-06 exception named only the repair REQ; the code binds every `depends_on` of a gate-deferred REQ. Reading `DependenciesBinding` before writing the clause would have caught it.

**Worth knowing:**
- `_dev/tests/instruction-reading-volume.py` replays every original `work.md` line against `actions/work*.md`, so rewording a rule there needs the old line in its dated `allowed` set.
- The builder proposed no lesson, so no satellite bullet.

## Orientation

The `SKILL.md` router now sends removal requests to `actions/retire.md`, and `actions/cleanup.md` points there; the explicit-REQ `depends_on` rule lives in `actions/work-selection-reference.md` → Input (see `_dev/primes/prime-action-files.md`).

## Timing

Observed 2026-12-04T02:02:35Z to 2026-12-04T02:26:33Z: 23m 58s total, 12m 13s attributed across 4 events, 11m 45s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 4m 54s | 1 |
| verification-gate | 4m 47s | 1 |
| planning | 2m 25s | 1 |
| handback-merge | 7s | 1 |

Slowest stage: review / review (native Agent, quick scan + wave-end sweep), 4m 54s, outcome success.
