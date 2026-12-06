# Retire Action

> **Part of the do-work skill.** Removes old, finished UR folders from `do-work/archive/` once the baseline covers their feature areas, and prints a removed REQ back from Git. It belongs in core because it removes the archive's own work items, beside `actions/cleanup.md`, and it runs the core CLI.

Retire is deterministic: the CLI decides which URs are safe, and the plan is the default. Only `--commit` deletes, and it makes one commit. Git history keeps every removed file, and `do-work/archive/retired.md` keeps one lookup line per removed id, so allocators never reuse an id and links still resolve.

## When to Use

**Use when:**
- The user wants old finished work items out of the working tree ("retire", "retire old requests").
- The user wants to read a REQ or UR that retire removed ("show a retired REQ").

**Do NOT use when:**
- The user wants the archive reorganized, not shrunk: `actions/cleanup.md`.
- The user wants the area map or a requirements file written or checked: `../../do-work-knowledge/actions/baseline.md`.
- The user wants diagnostics on queue health: `actions/forensics.md`.

## Input

`$ARGUMENTS` may hold `--older-than <N>d` (default `30d`), or `show <REQ-N|UR-N>`. There are no other targets: the command chooses the URs.

## Steps

### Step 1: Plan

Run `<skill-root>/tools/do-work-cli.sh --repo-root <project-root> --format json retire --dry-run`, adding `--older-than <N>d` when given. The plan changes nothing. A UR is eligible only when every REQ that names it is finished, its newest `completed_at` is older than the limit, it is not under `archive/hold/`, and every area its REQs map to is `covered` in `<project-root>/docs/product-requirements/areas.md`. A refusal (missing or invalid area map, unreadable records, Git read failure) stops the action with its finding; never work around it by hand.

### Step 2: Report

List each `RETIRE-ELIGIBLE` UR with its REQs, age and areas, and each held UR with every `RETIRE-HELD-*` reason and its evidence. For a `RETIRE-HELD-NOT-COVERED` UR, point at `do-work-knowledge baseline <area>`. For `RETIRE-HELD-UNMAPPED`, point at the area map's request table or the REQ's `prime_files`. Under each eligible UR, show the ID, title and status from every `member_status` entry in `observed_evidence` before asking for approval. Those members stay eligible. Under each eligible UR, show the files and matched paths from any `RETIRE-WARN-CODE-REFERENCE` finding before asking for approval. Ask the user to check whether the listed files still read the archive paths. These warnings leave eligibility intact. When nothing is eligible, stop here.

### Step 3: Ask

Load `crew-members/clear-questions.md`, then ask with the ask-user tool whether to retire the listed URs. Name the count of URs and files and say that the deletion is one commit that `git revert` undoes. An unattended run reports the plan and stops; it never passes `--commit`.

### Step 4: Commit

On a yes, run the same command with `--commit` in place of `--dry-run`, from the integration branch, because the commit lands on the checked-out branch. It rechecks the plan right before the first change and refuses with `RETIRE-PLAN-CHANGED` if anything moved. Report the `RETIRE-COMMITTED` commit and the batch heading. Relative links, and links written as this repository's own GitHub blob URL, in tracked Markdown outside `do-work/` now point at each id's line in `retired.md`; other absolute URLs are not rewritten.

After the commit lands, run the project's own test command once (if the project defines one). When a test fails because a removed path is missing, report the failure with the exact `git revert <commit>` command from the `RETIRE-COMMITTED` evidence and ask with the ask-user tool whether to revert; never revert without the user's yes. Report any unrelated test failure as it is, without suggesting a revert.

### Step 5: Read a retired file

Run `<skill-root>/tools/do-work-cli.sh --repo-root <project-root> --format text show REQ-NNN` (or `UR-NNN`). It prints the file from disk when it still exists, else from the batch commit its lookup line names. To search removed text, run `git grep <text> <commit> -- do-work/archive` with that commit.

## Output Format

The plan report (eligible URs with code-reference warnings and held URs with reasons), the user's answer, and after a commit its hash, batch heading, and post-commit test result (with the `git revert <commit>` question when a removed path broke a test). `show` prints the record's exact bytes.

## Rules

- Retire never runs automatically: no work loop, cleanup pass or hook calls it.
- Never pass `--commit` without the user's yes in this session.
- Never delete archive files by hand: a hand deletion leaves no lookup line, so readers treat the id as missing.
- Retire never touches `queue/`, `working/`, `user-requests/` or `archive/hold/`, and never rewrites history.
