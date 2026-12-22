# Upstream suggestion for `knews2019/skill-do-work` — retire must commit the batch the user approved and report it plainly

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.343.0**; all line numbers are from that tag. Still
present in v0.344.0.

---

## Request

Retire by age (0.341.2) works: the first large batch in one consumer repo removed 326 old user requests in
one clean commit, and every retired record prints byte for byte with `show`. Four gaps remain around that
change. The user approves a batch, but the age limit counts back from the day of the run, so the commit can
delete more than was approved. A successful `--commit` exits 1. Retire rewrites Markdown links only, so
plain-text archive paths in live docs go dead without a clear signal. And the area states `covered` and
`not covered`, which only the old retirement gate used, are still required by the baseline action.

Please change four things:

1. **C1, a fixed cutoff** (`tools/do-work-cli/internal/cleanup/retire_commands.go:17-18`, `actions/retire.md:38-42`):
   add `--completed-before <YYYY-MM-DD>` as an absolute cutoff, print it in the plan, and have the action ask
   for approval naming that date and pass the same date with `--commit`.
2. **C2, success means success** (`tools/do-work-cli/internal/cleanup/retire_commands.go:83-88`): a held
   candidate must not turn the outcome into `findings`. A plan that was built, and a commit that landed,
   report `success`; holds and warnings stay as findings.
3. **C3, show the dead paths in the approval question** (`tools/do-work-cli/internal/cleanup/retire_plan.go:530`,
   `actions/retire.md:38`): name in the approval question the live documents that will keep a plain-text
   or HTML path to a removed file, so the user can fix them in the same batch.
4. **C4, drop the area states** (`skills/do-work-knowledge/actions/baseline.md:21`, `:40`, `:66`, `:82`, `:91`):
   nothing reads `covered` or `not covered` since retirement stopped using them. Remove the State column, or
   at least stop requiring it.

Nothing here changes eligibility, the lookup-line format of `retired.md`, `show`, the plan-then-ask flow,
or the rule that only `--commit` deletes.

## What happened, in one consumer repo (timeline)

A consumer repo with about 500 archived user requests, several live sessions in one checkout, suite 0.342.1
installed for the batch. The batch ran from a private worktree and was merged afterwards.

| When (UTC) | Event |
| --- | --- |
| Dec 9 | A plan with the default 30-day limit listed 320 eligible user requests. The user approved "all 320 old user requests in one commit". |
| Dec 10, 11:11 | A run coordinator recorded the approval and started the batch. |
| Dec 10, 11:30 | `retire --commit` committed 326 candidates. The coordinator's note: "the 30-day limit gives the approved 320 plus 6 user requests of the same kind that turned 30 days old since the approval, and the 31-day limit gives 319 (one approved request drops out). The retire command has no option to pick ids." |
| Dec 10 | The same note: "`retire --commit` takes about 8 minutes on this archive and exits 1 even after it commits (warnings make the outcome \"findings\"); read `RETIRE-COMMITTED` instead of the exit status." |
| Dec 10 | Link audit: 44 links in old HTML reports now land on removed files. A later review found a live lessons file whose plain-text path `do-work/archive/UR-<n>/` pointed at a removed folder. The plan had listed 85 `RETIRE-WARN-CODE-REFERENCE` findings, and nobody read all of them before approval. |

Cost: the deletion went 6 user requests past the approval, a coordinator had to explain the gap in a
decision note, every caller has to ignore the exit status, and one live doc needed a follow-up commit.

## Where the behaviour lives today

**Gap 1, the cutoff moves with the clock.**
- `tools/do-work-cli/internal/cleanup/retire_commands.go:17-18`: "retireDefaultOlderThanDays is the age limit
  when --older-than is not given" and `const retireDefaultOlderThanDays = 30`. The only cutoff is relative
  to the run time (`retireNow`), so the plan the user approved and the plan `--commit` rebuilds differ by
  every request that aged past the limit in between.
- `actions/retire.md:42`: "It rechecks the plan right before the first change and refuses with
  `RETIRE-PLAN-CHANGED` if anything moved." The recheck compares two plans built inside the same command,
  not the plan the user approved earlier.

**Gap 2, the outcome.**
- `tools/do-work-cli/internal/cleanup/retire_commands.go:85-88` (`planResult`): the result starts as
  `OutcomeSuccess` and becomes `OutcomeFindings` as soon as any candidate has a hold. In a real archive some
  candidate is always held (too recent), so every plan and every successful commit exits 1.

**Gap 3, what the rewrite misses.**
- `tools/do-work-cli/internal/cleanup/retire_plan.go:530`: only documents whose name ends in `.md` are
  collected for rewriting. HTML links and plain-text paths are not rewritten.
- `tools/do-work-cli/internal/cleanup/retire_commands.go:122-128`: those mentions become one
  `RETIRE-WARN-CODE-REFERENCE` finding per candidate, mixed with hundreds of eligible and held findings.
  `actions/retire.md:38` asks the approval question with counts of groups, REQs and files only.

**Gap 4, states nobody reads.**
- `skills/do-work-knowledge/actions/baseline.md:40`: "**State:** exactly `covered` or `not covered`." Also
  `:21` (bare `baseline` prints the `not covered` rows), `:66` (the pilot rule), `:82` (set `covered`) and
  `:91` (a State value other than the two is a finding).
- No Go file under `tools/` reads either state since 0.341.2 removed the area-map reader from retire.

## Proposed direction

**C1.** Option A (smaller, recommended): `retire --completed-before 2026-11-10 [--dry-run | --commit]`, an
absolute cutoff that replaces `--older-than` in the approval flow. The dry run prints the date it used.
Option B: `--commit --approved <file>` takes the dry-run JSON and refuses unless the eligible ids match.
Option A keeps one flag and no file handling.

**`actions/retire.md:38`, replace the approval sentence:**

> Ask with the ask-user tool whether to retire the listed candidates. Name the cutoff date, the counts of
> eligible parent groups, standalone REQs and files, and the live documents listed under
> `RETIRE-WARN-CODE-REFERENCE` outside `do-work/`. Say that the deletion is one commit that `git revert`
> undoes.

**`actions/retire.md:42`, replace the first sentence:**

> On a yes, run the same command with `--commit` in place of `--dry-run` and the same
> `--completed-before` date, so the commit deletes exactly the approved batch.

**C2.** In `planResult`, keep holds and warnings as findings but leave `Outcome` at `success`. Test: a plan
with one held and one eligible candidate exits 0; a `--commit` that lands exits 0 with `RETIRE-COMMITTED`.

**C3.** Group `RETIRE-WARN-CODE-REFERENCE` paths into one summary finding that lists each live document once,
so the approval question can name them. Rewriting HTML `href` values the same way as Markdown links is a
possible second step.

**C4, `skills/do-work-knowledge/actions/baseline.md:40`, replace:**

> **Requirements file:** the path of the area's rules file, or `none`. A row has no state; whether a rules
> file is complete is a review judgement, not a table value.

Then drop the State column from the template table (`:32-33`) and the rules at `:21`, `:66`, `:82` and `:91`.
A consumer map that still has the column must keep working until the next baseline run rewrites it.

## Acceptance check

- `retire --dry-run --completed-before <date>` run on two different days lists the same eligible ids.
- A `--commit` with the approved date deletes exactly the approved ids, and exits 0 with `RETIRE-COMMITTED`.
- The approval question names each live document that keeps a path to a removed file.
- `grep -n 'covered' skills/do-work-knowledge/actions/baseline.md` finds no State rule.
- Unchanged: every hold reason, `retired.md` lines, `show`, the one-commit transaction and its undo line.

## Out of scope

- Committing only the transaction's own paths, the HEAD-moved refusal, the slow reference scan and the UR
  number guard: the earlier suggestion
  `2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan`, already triaged. The
  `commit --only` change shipped; the other three were declined. This report does not reopen them.
- The queued request "retire reports success when its commit landed" covers a post-commit check that fails
  after the commit exists. C2 here is a different cause: a held candidate turns a clean plan or commit into
  `findings`. Fold C2 into that request if that is simpler.
- The consumer's own dead plain-text path is already fixed there.
