# REQ-803 hand-back (restated rule deleted to a pointer, never reworded)

Route A. Branch `worktree-agent-REQ-803-restated-rule-deleted-to-pointer`, tip `5dad4f7888196cb94185e33d3427497a79fe8277`, base main `a67a3d44`. No pre-flight (Route A).

## Commits
- `5dad4f78` [REQ-803] GREEN: a stale restatement found in review is deleted to a pointer, never reworded

No separate RED commit: the change is prose only and adds no test. The RED evidence is the GREEN probe failing at base (below).

## Files
- `skills/do-work/actions/review-work.md` — Step 6 Restatement Sweep item 3: label names the remedy; new sentences state pointer-to-one-home, widen the home, never reword, lesson bullets annotated; routing now points to Step 10 instead of restating it.
- `skills/do-work/actions/work-review-reference.md` — **Restatement sweep (MUST)** cut to a one-sentence pointer to review-work.md Step 6.
- `skills/do-work/actions/fan-out-reference.md` — **Restatement sweep and wave-end set-aside** opening cut to one pointer sentence; drops the wrong citation "`actions/work.md` Step 7's **Restatement sweep (MUST)**" (that text lives in work-review-reference.md).

`git diff --numstat a67a3d44 HEAD`: 1/1 lines per file (each paragraph is one line). Words: 169 removed, 62 added. review-work.md 6735 → 6729 words, work-review-reference.md 1767 → 1691, fan-out-reference.md 7350 → 7325.

## Scope changes
None beyond D-02: item 3's routing sentence and the work-review-reference routing sentence were also restatements of review-work.md Step 10, so both became pointers. Write set is the three files the REQ named.

## Red-green evidence
- RED (main `a67a3d44`): `bash do-work/runs/work-2026-12-04-180923/REQ-803-probe.sh` → `FAIL: 'never reword' must appear exactly once under skills (outside CHANGELOG.md); found 0`, exit 1.
- GREEN (worktree `5dad4f78`): same probe → `PASS: REQ-803 remedy stated once; callers point to Step 6`, exit 0.

## Verification
- `bash _dev/tests/shipped-package-reference-contract.sh` → PASS, exit 0, 1 s.
- `bash _dev/tests/contract-regressions.sh` → "Contract regression checks passed.", exit 0, 28 s.
- No Go package touched, so no Go suite ran. The repository gate was not run (integrator's job).

## Decisions
D-01 to D-06 are in the REQ file `## Decisions`, updated to the final wording. The integrator should know:
- D-02: item 3 now says "It routes like any other finding (Step 10)." instead of restating the report-only rule.
- D-03: the work-review-reference line no longer mentions the wave-end hand-off; the next paragraph (**How to run it:**) already carries it.
- D-05: the probe excludes `CHANGELOG.md` from the `never reword` count, so a release entry may quote the phrase.

## Discovered Tasks
None.

## Proposed CHANGELOG entry
**A stale restatement found in review is deleted to a pointer, never reworded.** For an installed copy: review-work.md Step 6 item 3 now tells the reviewer how to fix a stale restatement (point to the rule's one home, widen the home if needed, never reword the copy), and the two caller files point to Step 6 instead of restating its trigger.

## Proposed lesson
none
