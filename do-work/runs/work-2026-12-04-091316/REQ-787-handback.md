# REQ-787 hand-back — the blocking-question rule points to Step 3.5 so a claim never waits on a person

Branch `worktree-agent-REQ-787-blocking-question-rule-points-to-step-3-5`, tip `afbfc0cb`, base `42198437` (main with REQ-784's merge). Not pushed.

## Commits

- `afbfc0cb` — `[REQ-787] blocking questions finish on their default: Step 3.5 is the one home, the coordinator shape points to it, Intent needs no defensible choice` (trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`).

## Files

- `skills/do-work/actions/work-selection-reference.md` — one new paragraph (D-02 text, verbatim) between the `### Step 3.5: Open Questions — Best Judgment, Not a Gate` heading and "After triage, scan the REQ". Heading and every existing line unchanged.
- `skills/do-work/actions/fan-out-reference.md` — in the "Under `--coordinate` this shape is mandatory." paragraph, the sentence "A blocking question becomes a `pending-answers` follow-up, never a wait." is replaced by "A question only the user can answer never holds a claim: `actions/work-selection-reference.md` Step 3.5." (D-03). Rest of the paragraph unchanged.
- `skills/do-work/actions/work-reference.md` — `| **Intent** |` row: Symptoms cell only (D-04 text). The Recovery cell is byte-for-byte the same (the probe pins its last sentence, and the diff shows only the Symptoms cell changed).

## Scope changes

none

## Red-green evidence

Before the edit (worktree at `42198437`), exit 1:

```
FAIL: fan-out-reference.md still restates the rule ('never a wait')
FAIL: coordinator-shape pointer is missing: never holds a claim
FAIL: coordinator-shape pointer is missing: `actions/work-selection-reference.md` Step 3.5
FAIL: Step 3.5 is missing: during the build or the integration
FAIL: Step 3.5 is missing: the REQ finishes on that default
FAIL: Step 3.5 is missing: Step 8 opens the Confirm follow-up
FAIL: Step 3.5 is missing: **Builder-Decided Follow-up Template (Step 8)**
FAIL: Step 3.5 is missing: never holds a claim
FAIL: Step 3.5 is missing: no defensible choice exists
FAIL: Step 3.5 is missing: **Failure Classification (Step 8)**
FAIL: Intent row is missing: no defensible choice exists
REQ-787 probe FAIL (11 of 15 checks failed)
```

After the edit, exit 0: `REQ-787 probe PASS (15 checks)` (well under a second). `grep -n 'never a wait' skills/do-work/actions/fan-out-reference.md` prints nothing (exit 1).

## Verification

All run at the worktree root after the commit.

| Command | Result | Time |
| --- | --- | --- |
| `bash _dev/tests/shipped-package-reference-contract.sh` | PASS (both new `→ **heading**` citations resolve) | 9 s |
| `bash _dev/tests/contract-regressions.sh` (run 1) | exit 1: only `FAIL: _dev/tests/contracts/core-checks.sh took 35s; each fast test file must finish under 30s`. Its probes passed ("core-checks contract probes passed."). Load average was 35 / 21 / 14 at the time. | 73 s |
| `bash _dev/tests/contract-regressions.sh` (rerun once, per brief) | exit 0, "Contract regression checks passed.", core-checks 7 s | 43 s |
| `bash _dev/tests/action-shell-blocks.sh` | exit 0, "Shell-block lint passed: 98 fenced blocks and 35 shipped shell files; ShellCheck enabled." | 4 s |
| `git diff --check main...HEAD` | clean, exit 0 | <1 s |

`_dev/tests/maintainer-verify.sh` was not run (integrator's job).

## P-A-U

- **PLAN:** Apply D-02, D-03, D-04 exactly; touch no other line. Locate each passage by text, not line number. Confirm both cited headings exist with full text: `## Builder-Decided Follow-up Template (Step 8)` (line 577) and `## Failure Classification (Step 8)` (line 685) in `work-reference.md`. Confirm "Confirm follow-up" matches the template (its title is `'[<impact token>] Confirm: …'`).
- **APPLY:** One Python replace per file, each asserting its old text occurs exactly once. One commit, files added by exact path.
- **UNIFY:** `git diff --stat main...HEAD` lists exactly the three action files (4 insertions, 2 deletions). `work-finalization-reference.md` is not in the diff. `git status --short` is clean after the commit. Read the full diff: no debug artifacts, no other lines moved. Maintenance check: the change deletes the restated rule in `fan-out-reference.md` and narrows the Intent row; the one addition is the Step 3.5 paragraph, earned by the probe (fails without, passes with).

## Decisions

- **D-07 — ESCALATE.** Step 3.5's last line still says "If all `- [ ]` items are already `[x]` or `[~]`, or no Open Questions section exists, skip this step entirely." Read literally, a reader with no Open Questions section could skip the new first paragraph too, which now covers build- and integration-time questions. I left it unchanged because the brief forbids rewording any existing Step 3.5 line (`instruction-reading-volume.py` replay). Value: keeps the line-preservation replay intact and the change minimal. Risk: a literal reader may skip the widened rule when the REQ had no capture questions; low, because the new paragraph sits first and the fan-out pointer and Intent row both lead to it; reversible by narrowing the skip line to "skip the Open Questions procedure below". See Discovered Tasks.
- **D-08 — DECIDE & STATE.** The REQ-784 merge was already on the base (`42198437`); my edit sits in **Failure Classification (Step 8)**, far from REQ-784's Step 9 sentence, so no merge was needed and nothing conflicted.

## Discovered Tasks

- Narrow the skip sentence at the end of `skills/do-work/actions/work-selection-reference.md` Step 3.5 so it skips only the Open Questions checklist, not the new any-question paragraph (D-07). Needs a decision on whether `_dev/tests/instruction-reading-volume.py` may lose that replayed line.
- No fourth copy of the blocking-question rule found: searched `skills/` for "never a wait", "blocking question", claim-holding and wait-for-user wording; `work.md` and `clarify.md` mention `pending-answers` only for routing the clarify flow.

## Integration seams

| Seam | Report |
| --- | --- |
| REQ-784 (release guard reads every merge of a REQ) | I located the Intent row by its text (`| **Intent** |`; still line 705). REQ-784's merge was already on my base, so no merge was needed; the diff touches only the Intent row in `work-reference.md`. |
| REQ-785 (lifecycle moves rewrite links) | `work-finalization-reference.md` is not in my diff. |
| REQ-786 (retire second-run append test) | none |

## Proposed CHANGELOG entry

**A question only the user can answer no longer holds a claim**

What changes for an installed copy: when a coordinator, integrator or builder meets a question only the user can answer, and the question has a defensible default, the REQ now finishes on that default. The choice is recorded as an escalated decision with value and risk, and Step 8 opens a Confirm follow-up for the user. The claim is never held while waiting for a person. Work-selection Step 3.5 is now the single home of this rule, and the coordinator shape in the fan-out reference points to it. The Intent failure (fail and recapture) now applies only when no defensible choice exists.

## Proposed lesson

- [family: restated-mechanism-unchecked] REQ-787: a one-line restatement of a rule in another file ("a blocking question becomes a `pending-answers` follow-up, never a wait") dropped what happens to the original REQ, so a coordinator held two claims for about 10 hours; replace restatements with a pointer to the rule's one home, and widen the home when the pointer's case is not covered there.

## Lessons read

- `[family: restated-mechanism-unchecked]` REQ-689: cite a heading's full text and let `shipped-package-reference-contract.sh` prove it. Applied: both citations use the full headings, and the contract passed.
- `[family: restated-mechanism-unchecked]` REQ-639: a REQ's verified facts are claims; read the source before restating. Applied: checked both headings and the template's "Confirm:" title in `work-reference.md`.
- `[family: condition-preserving-prose-extraction]` REQ-653: search for duplicates of each moved rule and compare for dropped reason clauses. Applied: searched `skills/` for other copies (none); the replaced fan-out sentence had no reason clause, and the Intent Recovery cell is unchanged.
- `[family: condition-preserving-prose-extraction]` REQ-509: a moved rule must keep its source condition. Applied: the condition "a question only the user can answer" travels with the pointer.
