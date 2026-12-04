---
id: UR-202
title: 'Retire finished requests behind a product-requirements baseline'
created_at: 2026-12-03T22:02:51Z
requests: [REQ-775, REQ-776, REQ-777, REQ-778, REQ-779, REQ-780, REQ-781]
word_count: 2231
---
## Summary

An upstream suggestion from a consumer session asks the suite to keep one current statement of the product's rules (a baseline) and to remove old finished work items from the working tree behind it, with git history keeping them. `do-work-toolbox validate-feedback --capture` triaged its eight findings against the code on 2026-12-03. Source of every finding: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`.

| Finding | Verdict | Discuss answer | REQ |
| --- | --- | --- | --- |
| C1 `baseline <area>` action | Discuss | Accept | REQ-775 |
| C2 `retire` command and action | Discuss | Accept | REQ-776 |
| C3 both id allocators read retired ids | Discuss | Accept | REQ-777 |
| C4 archive readers treat a retired id as resolved | Discuss | Accept | REQ-778 |
| C5 rule edit at REQ close | Discuss | Accept | REQ-779 |
| C6 `baseline check` and `baseline rebuild-drill` | Push back | not asked | none |
| C7 cleanup routes "delete old requests" to retire | Discuss | Accept | REQ-780 |
| C8 stale run scratch | Accept (narrowed) | not asked | REQ-781 |

- **C6 push back:** no baseline exists yet. Journey predictions and rebuild drills by a fresh agent cost model runs again and again, and no incident asks for them. Revisit after the first C1 area is written.
- **C8 narrowed:** the stale-run sweep lives in `cleanup` Pass 4, not in `retire --runs`. The tracked-deliverables half was dropped, because git already keeps tracked files.

## Extracted Requests

| REQ | Finding | Title |
| --- | --- | --- |
| REQ-775 | C1 | Baseline action writes one feature area's product rules |
| REQ-776 | C2 | Retire command removes old covered archived URs |
| REQ-777 | C3 | Id allocators never reuse a retired REQ or UR id |
| REQ-778 | C4 | Archive readers treat a retired id as resolved |
| REQ-779 | C5 | A REQ that changes a rule edits its baseline home at close |
| REQ-780 | C7 | Cleanup routes removing old requests to retire |
| REQ-781 | C8 | Cleanup lists and sweeps stale run directories |

## Batch Constraints

- Nothing changes queue semantics or statuses. `cleanup` still never deletes a work item and still runs automatically.
- `retire` never runs automatically, never touches `queue/`, `working/`, `user-requests/` or `archive/hold/`, and never rewrites git history.
- No model-written summary per retired REQ. The lookup line plus git history is the whole record. The first `## What` sentence is copied by the program, never rewritten.
- Order: REQ-777 (allocators) and REQ-778 (readers) ship before REQ-776 (retire), so no id is ever retired while a reader would treat it as missing. REQ-776 also needs REQ-775's area map. REQ-779 needs REQ-775. REQ-780 needs REQ-776. REQ-781 is independent.
- `do-work/archive/retired.md` has one line grammar and one parser. REQ-777 defines it; REQ-778 and REQ-776 reuse it.
- Out of scope: history rewrite or shrinking `.git`, a retention rule for generated report bundles, changes to the REQ template, and consumer-side work (consumer tests that open archived files, a search-ignore file, the consumer's list of areas without a prime).

## Full Verbatim Input
> ```
> # Upstream suggestion for `knews2019/skill-do-work` — retire finished request records behind a product-requirements baseline
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.335.1**; all line numbers are from that tag. Still
> present in v0.335.3.
> 
> ---
> 
> ## Request
> 
> Today the suite never removes a finished work item. `cleanup` moves URs and REQs into `do-work/archive/` and
> keeps them forever. That is correct while a project is young. It goes wrong on a long-lived project: the
> archive becomes the largest tracked folder, most of its text is process narrative, older REQs contradict newer
> ones, and every file search returns them. The owner then has no single current statement of what the product
> must do, and cannot delete the archive by hand, because the id allocator, the board and many doc links read it.
> 
> Please add a reusable capability with two halves. The first half writes and maintains a **baseline**: one
> current description of the product's rules. The second half **retires** old finished records. "Retire" means
> the file leaves the working tree and git history keeps it.
> 
> 1. **C1, new action `baseline`** (`skills/do-work-knowledge/actions/`, new file): write the product rules for
>    one feature area per run into `docs/product-requirements/`, and turn that area's prime into a pointer.
> 2. **C2, new action `retire`** (`actions/retire.md` plus a deterministic CLI command): remove finished UR
>    folders older than a limit, only when their feature areas are covered by the baseline.
> 3. **C3, both id allocators** (`tools/do-work-cli/internal/repositorymodel/repository_model.go:397-411`,
>    `skills/do-work-board/tools/queue-kanban/allocate.go:25-29`): take the highest id from the retired-id
>    lookup file too.
> 4. **C4, every reader of the archive** (board, next-selection, cleanup Pass 1, doctor): treat a retired id as
>    terminally resolved, never as missing.
> 5. **C5, close-time fold-in** (`actions/work.md` Lessons-Capture Phase, next to `actions/kb-lessons-handoff.md`):
>    a REQ that changes a rule edits that rule's one home in the same commit.
> 6. **C6, `baseline check` and `baseline rebuild-drill`**: a runnable test of the baseline.
> 7. **C7, `cleanup` wording** (`actions/cleanup.md:16`, `:128`, `:288`): name `retire` as the one action that
>    removes work items, and route "delete old requests" to it.
> 8. **C8, run scratch and deliverables** (`actions/cleanup.md:125-126`): retire unconsumed run directories and
>    old deliverables with proof that the run ended.
> 
> Nothing here changes queue semantics or statuses. `cleanup` still never deletes a work item and still runs
> automatically. `retire` never runs automatically, never touches `queue/`, `working/`, `user-requests/` or
> `archive/hold/`, and never rewrites git history.
> 
> ## What happened, in one consumer repo (timeline)
> 
> One consumer repo, built mostly by agents over nine months and about 13,000 commits, measured on Dec 3 with
> suite 0.335.1 installed. No incident: this is a size and consistency finding.
> 
> | Measure | Value |
> | --- | --- |
> | Ids reached | REQ about 2,950, UR about 710 |
> | `do-work/archive/` | 2,639 tracked files, 486 UR folders, largest tracked folder by direct children (549) |
> | Archived REQ text | 1,800 files, 42 MB, median 20 KB |
> | Share that is intent | 8.8 MB in What, Why, Requirements, Constraints, Scope, Decisions. The other 79% is process text |
> | Screenshots in UR `assets/` | 257 files, 371 MB |
> | UR folders with no commit for 30 days | 249 of 486 |
> | Inbound links | 174 tracked files link to 1,045 archive paths in 313 of the 486 UR folders |
> | Cited ids | 2,142 distinct REQ ids appear in source comments and docs |
> | Direct readers | 3 consumer tests open archived `input.md` or REQ files by path |
> | `do-work/runs/` (untracked) | 35 directories, 56,861 files, 5.2 GB. One directory is 4.1 GB |
> | `do-work/deliverables/` | 708 tracked files |
> | REQ frontmatter | 1,664 of 1,751 carry `prime_files`. 7 of the cited prime names no longer exist |
> 
> The owner's words: "every file is there with a reason", "keep an up-to-date product requirement definition
> based on which we could rebuild the system", and "they are still in git, so you don't need to be too scared of
> deleting things". Two outside reviews of a first design rejected one idea that looked natural: summarising
> every old REQ with a model. REQ text is a builder's claim, so a summary of 1,750 claims copies old mistakes
> into the baseline. The design below is top-down for that reason.
> 
> ## Where the behaviour lives today
> 
> - `actions/cleanup.md:16` (When to Use): "cleanup only reorganizes work items (URs, REQs), never deletes
>   them." There is no action a user can route "remove old finished requests" to.
> - `actions/cleanup.md:128` (Pass 4): "URs, REQs, and every other `do-work/` artifact are still only ever
>   moved, never deleted." Growth has no upper limit.
> - `actions/cleanup.md:126` (Pass 4): "If the manifest is missing, or `Status:` is anything other than
>   `consumed` ... leave it untouched". Run directories whose session ended without the `consumed` stamp stay
>   forever. In the measured repo that is nearly all of them.
> - `tools/do-work-cli/internal/repositorymodel/repository_model.go:397-411` (`ReserveNextRequestID`): the
>   highest number comes from `snapshot.RequestFiles` and the reservation markers only. Remove the files that
>   hold the highest ids and the next id can repeat an old one.
> - `skills/do-work-board/tools/queue-kanban/allocate.go:25-29` (`nextRequestNumber`): "one past the highest
>   number already in use across do-work/queue/, do-work/working/, the whole do-work/archive/ subtree ... and
>   prior reservation markers". Same gap, second implementation.
> - `skills/do-work-toolbox/actions/prime.md:3`: "Prime files (`prime-*.md`) are AI context documents — semantic
>   indexes that help an AI coder navigate a utility in minimum tokens." A prime is defined per utility. Nothing
>   in the suite defines a home for the rules in force, or checks that each feature area has one.
> - `actions/kb-lessons-handoff.md:3`: lessons are handed to the knowledge base at close. Rules get no
>   equivalent step, so the only record of a rule is the REQ that introduced it.
> - Existing pieces to reuse: Pass 1's closure predicate (`actions/cleanup.md:54`, membership by scanning
>   `user_request:`), the Repoint Documentation Links step (`actions/cleanup.md:172-189`), and Pass 5's "own
>   worktree, recheck against the integration tip" pattern (`actions/cleanup.md:134-138`).
> 
> ## Proposed direction
> 
> **C1. `baseline <area>` (do-work-knowledge).** One feature area per run. Pilot on one area before the rest.
> 
> > A baseline is the one current description of what the product must do. It lives in
> > `docs/product-requirements/`, one file per feature area, in plain words. Each rule has exactly one home.
> > A rule entry holds the rule in the present tense, the reason, and the proof: a named test or a manual check
> > that can be repeated.
> >
> > Write the rules top-down from the current code, the tests and the area's prime. Read the area's archived
> > REQs only for decisions, exceptions and rejected alternatives. When intent and behaviour disagree, record a
> > pending question for the owner. Never resolve the disagreement silently, and never assume the code or the
> > test is right.
> >
> > A prime is a short pointer: where the code is, plus links to the rules. In the commit that writes an
> > area's rules, remove the old copies of those rules from the matching prime and lessons file, and leave a
> > one-line pointer under each moved heading.
> >
> > `docs/product-requirements/areas.md` is the area map. It lists every feature area with its requirements
> > file, its prime, the prime names that archived REQs used for it, and a state: `covered` or `not covered`.
> > `baseline areas` builds the first draft from the code folders and from the `prime_files` and `domain`
> > values of all REQs, and lists the areas that have no prime. Create a prime only for a whole feature area,
> > never for one request. Coverage is judged per feature area, never request by request.
> 
> **C2. `retire` (core, deterministic, no model).** `do-work retire [--older-than 30d] [--dry-run] [--commit]`.
> 
> > A UR is eligible when all of these hold: it sits in `do-work/archive/`; every REQ that names it in
> > `user_request:` is terminally resolved (the Pass 1 predicate); its newest `completed_at` is older than the
> > limit; it is not under `archive/hold/`; and every feature area its REQs map to is `covered` in the area map.
> > A REQ maps to an area through `prime_files`. A REQ with no usable `prime_files` holds its UR until the map
> > assigns it.
> >
> > For each eligible UR the command: (1) appends one line per REQ and one for the UR to
> > `do-work/archive/retired.md`, holding the id, the title, the exact path and, for a REQ, the first sentence
> > of its own `## What` section copied by the program, under a batch heading that names one commit containing
> > every listed path; (2) rewrites each inbound link in tracked files outside
> > `do-work/` so that it keeps its label and points at that id's anchor in `retired.md`; (3) removes the
> > folder with `git rm`; (4) commits by exact path. It works in its own worktree and rechecks eligibility
> > against the integration tip before it integrates.
> >
> > The command holds a UR and reports why when a tracked file outside `do-work/` embeds one of its assets as
> > an image, or opens one of its files by path in code. `--dry-run` prints the full plan and the held list.
> >
> > `do-work show REQ-NNN` prints a retired file from git by its lookup line. The batch commit also serves
> > `git grep <text> <commit> -- do-work/archive` for a search by content.
> 
> **C3. Allocators.** Both functions also read the highest REQ and UR number in `retired.md`. Test first: in a
> fixture, retire the highest-numbered REQ, reserve an id, and expect a number above the retired one.
> 
> **C4. Readers.** A `depends_on`, `related` or `addendum_to` that names a retired id counts as terminally
> resolved. Pass 1's "listed in requests: array but found nowhere" warning (`actions/cleanup.md:72`) and the
> doctor stay silent for a retired id. The board renders with retired ids absent, and its Durations, Calendar
> and Timeline views cover the retention window only. State that limit in the board help text.
> 
> **C5. Fold-in at close.** Add to the Lessons-Capture Phase:
> 
> > If this REQ changed a rule in force, edit that rule in its one home under `docs/product-requirements/` in
> > the same commit. If the REQ's feature area has no requirements file yet, say so in the hand-back. Lessons
> > files carry debugging and implementation experience only, never a rule in force.
> 
> **C6. Baseline check.**
> 
> > `baseline check <area>` keeps a journey list per area: the critical journeys and the important edge cases,
> > each with its expected outcome. Gaps are listed openly. A fresh agent that reads only the requirements file
> > and the product definitions it links predicts each outcome. Compare the predictions with the tests and with
> > the intended behaviour. Investigate every disagreement.
> >
> > `baseline rebuild-drill <area>` is occasional. A fresh agent rebuilds one small, important subsystem from
> > the baseline alone in a throwaway worktree, and the existing tests run against it. The result is evidence
> > for that area only. Rebuildability stays the goal.
> 
> **C7. Cleanup wording.** `actions/cleanup.md:16`, append: "To remove old finished work items from the working
> tree, route to `actions/retire.md`." Lines 128 and 288 stay true for `cleanup` itself.
> 
> **C8. Scratch and deliverables.** `retire --runs` lists, and with consent deletes, a run directory when no REQ
> in `queue/` or `working/` names it, every REQ it names is terminal, no live session holds it, and nothing in
> it changed for 14 days. Untracked scratch has no git recovery, so the default is report-only with sizes. A
> tracked file under `do-work/deliverables/` is retired together with the REQ or run that owns it.
> 
> ## Acceptance check
> 
> - In a fixture with three archived URs (old and covered, old and not covered, recent), `retire --dry-run`
>   lists exactly the first as eligible and names the reason for each of the other two.
> - After `retire --commit`: the folder is gone, `retired.md` has its lines, `do-work show` prints the old REQ
>   text byte for byte, and a doc that linked the REQ still has a valid relative link.
> - The next reserved REQ id is higher than every retired id, from the CLI and from the board allocator.
> - A pending REQ whose `depends_on` names a retired id is selectable, and the board shows no warning for it.
> - `baseline <area>` leaves each moved rule in one file only: a grep for the rule's sentence finds the
>   requirements file and nothing in the prime or lessons file.
> - `baseline check` reports predicted versus tested outcome per journey and a separate list of gaps.
> - Unchanged: `cleanup` output on a repo with nothing to retire, the terminal-resolved status set, and every
>   path under `queue/`, `working/`, `user-requests/` and `archive/hold/`.
> 
> ## Out of scope
> 
> - No model-written summary per retired REQ. The lookup line plus git history is the whole record. The
>   owner chose the copied first `## What` sentence so the lookup file can be read alone; it is copied, never
>   rewritten.
> - No history rewrite and no shrinking of `.git`. Retiring stops growth of the working tree only.
> - No retention rule for generated report bundles. A consumer may serve them from disk, so that rule is local.
> - No change to the REQ template or to what a new REQ records.
> - Consumer-side work, handled in the consumer: tests that open archived files by path, a search-ignore file,
>   the list of feature areas without a prime.
> ```
