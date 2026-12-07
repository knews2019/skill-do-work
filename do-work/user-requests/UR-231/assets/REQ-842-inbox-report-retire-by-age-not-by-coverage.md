# Upstream suggestion for `knews2019/skill-do-work` — retire by age, and stop letting a self-declared "covered" cell decide deletion

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.337.2**; all line numbers are from that tag. Still
present in v0.338.0.

---

## Request

`retire` holds a user request (UR) until every feature area its REQs map to is `covered` in the area map
(`actions/retire.md:26`). `covered` is one word that a session types into a table cell at the end of
`baseline <area>` (`skills/do-work-knowledge/actions/baseline.md:82`). No program checks it. So the only
thing between an old decision and its deletion from the working tree is a claim by the session that wrote the
rules file. In one consumer repo that claim was wrong three times in one night, and 43 URs were retired
behind it within 28 minutes.

The gate also joins two jobs that have nothing in common. Deleting a finished record is cheap, mechanical and
undone by one `git revert`; `show` prints any retired record byte for byte. Writing every rule of a feature
area is slow judgment work. Because most URs touch several areas, covering one more area frees few URs, the
archive stays large until almost every area is written, and that pressure rewards marking an area covered
early. The baseline is written top-down from code, tests and the prime anyway
(`skills/do-work-knowledge/actions/baseline.md:68-69`), so it does not need the old records in the working
tree; it needs them readable, and Git keeps them readable.

Please separate the two jobs:

1. **C1, retire eligibility** (`tools/do-work-cli/internal/cleanup/retire_plan.go:400-410`): by default a UR is
   eligible when every REQ naming it is finished, its newest `completed_at` is older than the limit, it is not
   under `archive/hold/`, and no asset link holds it. Coverage and area mapping no longer hold a UR. Keep the
   old behaviour behind `--require-covered` for a consumer that wants it. A UR that no REQ names (a capture
   that only folds an addendum into queued REQs creates one) uses its own `created_at` as its finish time;
   today it is held for ever with `RETIRE-HELD-NO-COMPLETION-TIME` (21 URs in the measured plan).
2. **C2, the plan output** (`tools/do-work-cli/internal/cleanup/retire_next_steps.go`): without
   `--require-covered`, emit no `RETIRE-HELD-NOT-COVERED`, no `RETIRE-HELD-UNMAPPED` and no baseline or
   assignment next steps, and do not refuse when the area map is missing.
3. **C3, `baseline <area>` reads retired REQs too** (`skills/do-work-knowledge/actions/baseline.md:69`, step 4):
   the area's REQs include the ones `retired.md` lists. `baseline-areas` gains a per-area list of REQ ids with,
   for a retired one, the batch commit and path, read from the frontmatter Git holds at that commit. Step 4
   reads them with `show`.
4. **C4, `covered` is earned in its own step** (`skills/do-work-knowledge/actions/baseline.md:66` and `:82`):
   one area per run, always, not only for the pilot. The run that writes a rules file leaves the row
   `not covered`. The state changes in a separate commit, after the owner or an independent reviewer has
   checked the file against the code and against the area's REQ list from C3.
5. **C5, wording** (`actions/retire.md:3`, `:5`, `:26`): drop "once the baseline covers their feature areas"
   and describe the default as retire by age.

Nothing here changes the lookup file, `show`, the id allocators, the plan-then-ask flow, or the rule that
only `--commit` deletes after the user's yes.

## What happened, in one consumer repo (timeline)

A consumer repo with 31 feature areas and about 540 archived URs, on suite 0.337.x.

| When (UTC) | Event |
| --- | --- |
| Dec 3 to 6 | The area map, a prime for every area and one pilot rules file (52 entries, built and reviewed through the pipeline) land. The pilot row stays `not covered` because one pending question is open. |
| Dec 6, 22:41 | A session outside the pipeline writes two more rules files in one commit, cuts about 900 lines from two lessons satellites, and sets both rows to `covered`. |
| Dec 6, 23:09 | `retire --commit` removes 43 URs (184 files, 90 REQs) whose areas are now all `covered`. |
| Dec 6, 23:31 | The same session writes a third rules file and sets its row to `covered`. |
| Dec 7 | Three independent reviewers check the three files against the code. |

What the reviewers found. File one, the largest product area (about 595 archived REQs): 28 entries where the
pilot's grain predicts 120 to 200; 3 of 15 checked entries wrong; no proof names a test title. File two: 47
entries, 24 of them file descriptions pasted from the old prime with one of two boilerplate reasons. File
three: all 12 checked entries correct, about half the area's rules missing, one "owner decision" with no
record. Text cut from the satellites exists nowhere in the tree now. A REQ about a sign-in test left with the
batch because it cited a neighbouring area's prime.

The plan on Dec 7, 493 URs: 39 eligible, 425 held as not covered (283 of them held by nothing else), 126 too
recent, 21 with no completion time, 19 held by an asset link. Summed over the 28 unwritten areas, only about
113 URs wait for a single area; every other held UR needs two or more areas finished first.

Cost: after four days the working tree held more tracked files than before the work began, the user set all
three rows back to `not covered`, and three repair requests were captured.

## Where the behaviour lives today

- `actions/retire.md:26` (Step 1): "every area its REQs map to is `covered` in
  `<project-root>/docs/product-requirements/areas.md`". The whole deletion decision rests on that cell.
- `tools/do-work-cli/internal/cleanup/retire_plan.go:407-408`: `if areaMap.AreaState(areaName) != "covered"`
  then hold with `RETIRE-HELD-NOT-COVERED`. The state is read as a string and nothing else is checked.
- `skills/do-work-knowledge/actions/baseline.md:82` (step 8): "set `covered` only when the file holds every
  rule of the area and no pending question is open". This is an instruction to the writing session, and the
  writing session is the only judge.
- `skills/do-work-knowledge/actions/baseline.md:66` (step 1): "When no row is `covered` yet, this run is the
  pilot ... Never write several areas in one run." The sentence can be read as a rule for the pilot only, and
  the session wrote two areas in one run.
- `skills/do-work-knowledge/actions/baseline.md:68-69` (steps 3 and 4): rules come from code, tests and the
  prime; archived REQs are read "only for decisions, exceptions and rejected alternatives". This is why the
  records do not need to stay in the working tree.

## Proposed direction

Option A (smaller): add `--by-age` and leave the coverage gate as the default. Option B: retire by age by
default and make the gate opt-in. B matches the suite's own description of retire as deterministic
(`actions/retire.md:5`): with B no part of the deletion decision depends on a cell a session typed.

**`actions/retire.md:26`, replace the eligibility sentence:**

> A UR is eligible only when every REQ that names it is finished, its newest `completed_at` is older than the
> limit, it is not under `archive/hold/`, and no asset link holds it. With `--require-covered`, every area its
> REQs map to must also be `covered` in the area map.

**`skills/do-work-knowledge/actions/baseline.md:66`, replace step 1's last sentence:**

> Write one area per run, always. The run that writes a requirements file leaves its row `not covered`.

**`skills/do-work-knowledge/actions/baseline.md:82`, replace step 8:**

> Update the area's row: set `Requirements` and leave `State` unchanged. `covered` is set in a separate commit,
> after the owner or an independent reviewer has checked the file against the area's code and against the
> area's REQ list, retired REQs included, and no pending question is open.

**`skills/do-work-knowledge/actions/baseline.md`, Red Flags, append:**

> - A commit that writes or rewrites a requirements file also changes its row to `covered`.

## Acceptance check

- Fixture: one archived UR, all REQs completed 40 days ago, mapped to an area that is `not covered`.
  `retire --dry-run` reports `RETIRE-ELIGIBLE`. With `--require-covered` it reports `RETIRE-HELD-NOT-COVERED`.
- Fixture with no area map: `retire --dry-run` plans without a refusal.
- After a retire commit, `baseline-areas` lists the retired REQ under its area with the batch commit, and
  `show REQ-N` prints it.
- `grep -n 'separate commit' skills/do-work-knowledge/actions/baseline.md` finds the new step 8.
- Unchanged: too-recent, no-completion-time, asset-link and `archive/hold/` holds; the lookup line; the id
  guards; `--commit` only after the user's yes.

## Out of scope

- The commit, recheck and scan defects of the retire program: separate suggestion
  (`retire-commit-only-its-paths-and-fast-scan`).
- Any program that judges whether a rules file is complete. The ask is to stop a deletion from depending on
  that judgment, not to automate it.
- The consumer's own repair of its three rules files, handled there.
