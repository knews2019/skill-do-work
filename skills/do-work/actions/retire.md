# Retire Action

> **Part of the do-work skill.** Removes old, finished UR folders and standalone REQs from `do-work/archive/` once the baseline covers their feature areas, and prints a removed REQ back from Git. It belongs in core because it removes the archive's own work items, beside `actions/cleanup.md`, and it runs the core CLI.

Retire is deterministic: the CLI decides which candidates are safe, and the plan is the default. Only `--commit` deletes, and it makes one commit. Git history keeps every removed file, and `do-work/archive/retired.md` keeps one lookup line per removed id, so allocators never reuse an id and links still resolve.

## When to Use

**Use when:**
- The user wants old finished work items out of the working tree ("retire", "retire old requests").
- The user wants to read a REQ or UR that retire removed ("show a retired REQ").

**Do NOT use when:**
- The user wants the archive reorganized, not shrunk: `actions/cleanup.md`.
- The user wants the area map or a requirements file written or checked: `../../do-work-knowledge/actions/baseline.md`.
- The user wants diagnostics on queue health: `actions/forensics.md`.

## Input

`$ARGUMENTS` may hold `--older-than <N>d` (default `30d`), or `show <REQ-N|UR-N>`. There are no other targets: the command chooses the parent groups and standalone REQs.

## Steps

### Step 1: Plan

Run `<skill-root>/tools/do-work-cli.sh --repo-root <project-root> --format json retire --dry-run`, adding `--older-than <N>d` when given. The plan changes nothing. A parent group is eligible only when every member REQ is finished, its newest `completed_at` is older than the limit, it is not under `archive/hold/`, and every area its REQs map to is `covered` in `<project-root>/docs/product-requirements/areas.md`. A standalone REQ uses the same completion, age, coverage, dependency, committed-state and reference checks. Its deletion boundary is exactly its file; sibling evidence remains. An explicit parent reference or physical membership in a parent folder prevents independent retirement, even when that parent is missing or ambiguous. A refusal (missing or invalid area map, unreadable records, Git read failure) stops the action with its finding; never work around it by hand.

When missing metadata or misplaced members cause a hold, follow [cleanup's historical metadata repair](cleanup.md#historical-metadata-repair), then rerun the retirement preview. A supported inference may clear a metadata hold; it never waives requirements coverage, the preview, separate retirement approval or recovery through Git.

Before removal, inspect linked evidence named by asset/link holds and code-reference warnings. Preserve evidence that readers still need in the repository's existing requirements, guide or other durable documentation, and repair the referring links there. Verify the preserved content before rerunning the plan; a lookup link for a retired id is not a substitute for an image, attachment or explanation the reader needs. Do not create a parallel evidence database.

### Step 2: Report

Use prose or simple lists that read well aloud. Start with `RETIRE-SUMMARY`: distinguish parent groups, standalone candidates and distinct member work items, then eligible and held candidates, even when none are eligible. Standalone candidates include held files whose parent ownership needs repair. Name each eligible request and its work items, age and areas. Give the title and status from every `member_status` entry in the eligible finding's `observed_evidence`. Show the files and matched paths from each `RETIRE-WARN-CODE-REFERENCE` finding and ask the user to check whether those files still read the archive paths. These members and warnings preserve eligibility. Name each held request with every `RETIRE-HELD-*` reason and its evidence. Put UR and REQ ids in a reference list at the end, paired with the names used in the report, including each exceptional member's id.

Close the spoken preview with the `RETIRE-NEXT-STEP` findings, in the order emitted. Use the program's counts for each step. For each assignment step, give the guide, the number of work items and both request counts. An empty guide means the items cite none. If the guide is shared by work items in one feature area, listing it in that area's row maps the guide for every item that cites it. For guides used across feature areas or items without a guide, assign the items individually in the request table with `do-work-knowledge baseline areas`. A request waiting only for assignments counts in every guide group it touches. It may still need other assignments or a baseline for its assigned area. Speak each row separately.

For a baseline step, name the area and the rules file from `affected_paths` when present. Give the create or finish action, the command `do-work-knowledge baseline <area>`, the requests that covering the area would free, and those that have other holds. Take reference ids from the eligible and held findings.

For `RETIRE-NEXT-NONE`, close with “There is no assignment or baseline work to recommend.” Give any id references after the spoken summary. When nothing is eligible, stop here.

### Step 3: Ask

Load `crew-members/clear-questions.md`, then ask with the ask-user tool whether to retire the listed candidates. Name the counts of eligible parent groups, standalone REQs and files and say that the deletion is one commit that `git revert` undoes. An unattended run reports the plan and stops; it never passes `--commit`.

### Step 4: Commit

On a yes, run the same command with `--commit` in place of `--dry-run`, from the integration branch, because the commit lands on the checked-out branch. It rechecks the plan right before the first change and refuses with `RETIRE-PLAN-CHANGED` if anything moved. Report the `RETIRE-COMMITTED` commit and the batch heading. Relative links, and links written as this repository's own GitHub blob URL, in tracked Markdown outside `do-work/` now point at each id's line in `retired.md`; other absolute URLs are not rewritten.

After the commit lands, run the project's own test command once (if the project defines one). When a test fails because a removed path is missing, report the failure with the exact `git revert <commit>` command from the `RETIRE-COMMITTED` evidence and ask with the ask-user tool whether to revert; never revert without the user's yes. Report any unrelated test failure as it is, without suggesting a revert.

### Step 5: Read a retired file

Run `<skill-root>/tools/do-work-cli.sh --repo-root <project-root> --format text show REQ-NNN` (or `UR-NNN`). It prints the file from disk when it still exists, else from the batch commit its lookup line names. To search removed text, run `git grep <text> <commit> -- do-work/archive` with that commit.

## Output Format

The plan report (eligible parent groups and standalone REQs with code-reference warnings, and held candidates with reasons), the user's answer, and after a commit its hash, batch heading, and post-commit test result (with the `git revert <commit>` question when a removed path broke a test). `show` prints the record's exact bytes.

## Rules

- Retire never runs automatically: no work loop, cleanup pass or hook calls it.
- Never pass `--commit` without the user's yes in this session.
- Never delete archive files by hand: a hand deletion leaves no lookup line, so readers treat the id as missing.
- Retire never touches `queue/`, `working/`, `user-requests/` or `archive/hold/`, and never rewrites history.
