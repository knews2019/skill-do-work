# Commit Action

> **Part of the do-work skill.** Invoked when routing determines the user wants to commit accumulated uncommitted files. Analyzes changes, associates them with existing REQs for traceability, groups the rest semantically, and commits everything in small atomic batches. User-facing walkthrough: [`docs/commit-guide.md`](../docs/commit-guide.md).

Unlike the commit steps embedded in other actions (capture Step 7, work.md's Commit Phase, review-work standalone, cleanup), this action handles files that accumulated outside the normal pipeline — manual edits, ad-hoc fixes, or work done between do-work runs.

**Commit pathway deconfliction:** `actions/work.md` delegates its complete lifecycle, archive, release, exact commit, and provenance tail to canonical finalization. Standalone review may commit its own appended report; this action handles only leftover files discovered through `git status`. It never replaces, retries, or reconstructs a lifecycle transaction.

## When to Use

**Use when:**
- User wants to commit accumulated uncommitted files with REQ tracing
- User says "commit", "commit changes", "save changes", or "save work"
- Files have accumulated outside the normal pipeline (manual edits, ad-hoc fixes)

**Do NOT use when:**
- User just wants to *understand* uncommitted changes — route to `../../do-work-toolbox/actions/inspect.md` instead
- Committing as part of actions/work.md (work.md has its own commit step)

## When This Runs

- **Manually** when the user invokes it (e.g., `do-work commit`, `do-work save work`)

## Steps

```
commit action
  │
  ├── Preflight ── not a git repo? → exit
  │                 clean tree? → "Nothing to commit" → exit
  │
  ├── Read Changes ── diffs for modified, contents for new, paths for deleted
  │
  ├── Associate with REQs ── match files to archived REQ Implementation Summaries
  │
  ├── Group Unassociated ── semantic clustering (1-5 files per group)
  │
  ├── Commit ── REQ-linked groups first, then unassociated groups
  │
  └── Report ── summary table of all commits
```

### Step 1: Preflight

Before protected association or reading any uncommitted path, invoke the canonical recovery composition:

```bash
<skill-root>/tools/do-work-cli.sh --repo-root <project-root> --format json recover
```

**A refusal is a finding to judge, not a stop.** When `recover` refuses — for example `FINALIZATION-DISCOVERY-AMBIGUOUS` naming paths it cannot attribute — apply [`actions/work-reference.md`](./work-reference.md) → **Stuck Runs Hand Off to Judgment (any step)** to each `blocked_paths` entry, with one difference: the user's own leftover work is exactly what this action commits, so a blocked path you judge to be that work joins the inventory below as an ordinary change. A blocked path that is shared lifecycle state whose owner you cannot decide (an interrupted finalization tail, a foreign hunk in a lifecycle file, a claim another checkout may hold) stays uncommitted and out of every group: name it and the verb that resolves it in the report, then commit the rest.

On typed `success`, read the ordered `finalizations` one record at a time: a record carrying `FINALIZATION-SET-ASIDE` in its `reason_codes` is one REQ recovery excluded, and the remaining records still count as settled when their `blocked_paths` and `reason_codes` are empty. **A set-aside REQ's paths are not this action's to commit.** Its journal, working claim, and implementation changes are deliberately left in place with an open finalization transaction, so treat every path in that record's `commit_paths` exactly as a recovered path: excluded from the inventory grouping below, never associated with another REQ, never committed as an ordinary or unassociated change. Committing them here would bypass the unfinished transaction and leave its lifecycle and provenance unresolved. Name each excluded REQ once in the report and continue with what is left — a set-aside is not a reason for this action to stop. Recovery commits all safe finalization groups in its returned order, preserves unfinished working claims without authority, and refuses before this action selects ordinary groups when staged, protected, shared, or multiply-owned evidence remains ambiguous. Group only the changes left after recovery; never re-associate a recovered path.

Start the protected inventory wrapper; it owns the worktree-safe run quarantine, defaults to the current directory, and accepts `--repo-root <root>` (placed before or after the mode) when running from a subdirectory:

```bash
<skill-root>/scripts/protected-inventory.sh start
```

It enumerates every uncommitted path except an untracked hidden file under `do-work/`, which it drops as editor or operating-system metadata, and prints one `<tag>\t<path>` row per remaining file. The tag legend, the secret-shaped basename patterns, and the by-hand inventory to fall back on are canonical in [Protected inventory fallbacks](../docs/prescribed-shell-primitives.md#protected-inventory-fallbacks); below is only what this action does with those rows.

Exit 1 means the working tree is clean — report "Nothing to commit" and exit. Exit 2 means this is not a git repo, `git status` failed, or writing the quarantine file failed — report and exit.

**`X` rows are reported, never skipped silently.** Carry them into the final report so the user knows a secret-shaped, secret-derived, or ambiguity-quarantined file is sitting uncommitted; never read, diff, stage, or commit them.

Start a run-level quarantine with the first inventory. The deterministic file comes from `git rev-parse --git-path`, so every later command block re-derives the same worktree-safe location per the canonical [State across command blocks](../docs/prescribed-shell-primitives.md#state-across-command-blocks) rule. Before consuming any inventory, add every current `X` path to that set and overlay the full set on the current rows, changing any matching M/A path back to `X`. Apply this before every later read, REQ association, or staging decision in Steps 2, 3, and 5. The invariant is **once `X`, always `X` for this action run**: resetting a pre-staged rename destination must not make its contents readable when the next inventory can see only an addition.

If an X path was already staged before this action began, stop before making any commit. Remove it from the index without reading it (for example, `git reset -- <path>`), then re-run the inventory with `start` — noting that `start` replaces the quarantine file rather than appending to it (only `associate` unions into it), so re-derive the Git-private path, retain the quarantine set across the re-run, and overlay the full set before consuming the result. The action must not let a pre-staged X path ride along with an otherwise safe group.

**`XD` rows are also reported, but only the deletion may proceed.** Never read, diff, reconstruct, or retrieve the former contents from the index, a commit, or any other Git history. The path and its current deletion state are the complete inspection surface.

### Step 2: Read Changes

Build a semantic understanding of each uncommitted file, reading each tag class exactly as [Protected inventory fallbacks](../docs/prescribed-shell-primitives.md#protected-inventory-fallbacks) prescribes.

The goal is to understand each file well enough to group it with related changes and write a meaningful commit message.

### Step 3: Associate with REQs

Feed the current protected M/A/D/XD paths into association, excluding every path quarantined as `X` during the run (pass `--repo-root <root>` if running from a subdirectory, as in Step 1):

```bash
<skill-root>/scripts/protected-inventory.sh associate
```

The wrapper moves paths through files rather than interpolating them into shell source. It appends the new X rows to Step 1's quarantine before filtering, so both current X rows and paths excluded by an earlier inventory stay out. M/A/D/XD participate in association only when the path has never been X. The delegated check walks `do-work/working/` and `do-work/archive/` to any depth, skipping symlinks, reads the `## Implementation Summary` file list of each `REQ-*.md` there that counts (the next paragraph links what counts), and prints one `<owner>\t<path>` row only for a candidate a REQ claims; it prints no placeholder for the rest. Exit 1 means there were no candidates other than X; continue with the reported X rows only. Exit 2 with `NO-DO-WORK-DIR: nothing to associate against` means no `do-work/` directory exists — skip REQ tracing and send the remaining safe M/A/D/XD files to Step 4. A REQ file whose `## Implementation Summary` cannot be parsed claims no paths and does not stop association: the check still exits 0, names that REQ file on stderr in an `ASSOCIATION-SUMMARY-UNPARSED` warning, and you report it in your summary. Any other exit 2, such as a `HELPER-USAGE` finding (a wrong invocation, running outside a Git repository, an unreadable REQ file, or running `associate` before `start` or after `start --dry-run` where no quarantine file was written), is an error to report, not a silent skip.

[Protected inventory fallbacks](../docs/prescribed-shell-primitives.md#protected-inventory-fallbacks) states what the script settles — terminal-success aliases, in-flight REQs, conflict resolution, metadata exclusion, partial matches — and the by-hand association to fall back on.

A path from Step 1 that appears in no row is unassociated and moves to Step 4. A quarantined `X` path is absent from this output too, even when a REQ claims it, so match rows only against the M/A/D/XD set that survived the quarantine overlay; a missing row is never permission to read, stage, or commit an `X` path.

### Step 4: Group Unassociated Files

Cluster the remaining files into semantic groups of 1-5 files each:

1. **Use the safe evidence from Step 2** for each unassociated file — diffs/contents for M/A, path metadata for D/XD
2. **Identify logical changes** — files that work together toward a single purpose:
   - A component and its test file
   - Multiple files in the same module touching the same feature
   - Config file changes that go together
   - Documentation updates related to the same topic
3. **Use directory proximity as a secondary signal** — files in the same directory are more likely related, but don't group unrelated changes just because they're neighbors
4. **Assign a short descriptive label** to each group (e.g., "API client error handling", "Test coverage for auth module", "Config and dependency updates")

**When uncertain, prefer smaller groups.** Two commits of 2 files each is better than one commit of 4 loosely-related files.

**Single-file groups are fine.** A standalone change that doesn't relate to anything else gets its own commit.

### Step 5: Commit

Commit each group in order — REQ-associated groups first, then unassociated groups.

For each XD path, re-run the protected association immediately before staging and proceed only while the exact row is still XD and the path has never been X. Then invoke the exact-deletion guard, which checks cached name/status without reading content:

```bash
<skill-root>/scripts/stage-exact-deletion.sh "$path"
```

This accepts a path already staged as one exact deletion without changing the index. Otherwise it refuses, with the index unchanged, any path that is not one exact unstaged tracked deletion, removes only that path's index entry, and verifies the same exact cached metadata afterward. Never inspect a staged diff. If the path is no longer XD, stop and reclassify it. X paths are never staged by any command, and no commit proceeds while an X path remains pre-staged.

**REQ-associated commits** (one per REQ):

```bash
git add src/specific-file.ts src/other-file.ts

git commit -m "$(cat <<'EOF'
[REQ-NNN] {REQ title} — additional changes

Traced-to: do-work/archive/UR-NNN/REQ-NNN-slug.md

- Modified src/specific-file.ts
- Added src/other-file.ts

EOF
)"
```

**Format:** `[{REQ id}] {REQ title} — additional changes` + `Traced-to:` line pointing to the archived REQ + file list bullets. Note: this format intentionally differs from actions/work.md's primary commit format (`[{id}] {title} (Route {route})` + `Implements:`). The `— additional changes` suffix and `Traced-to:` prefix signal these are supplementary commits for files that missed the original work commit, not the primary implementation commit.

**Unassociated commits** (one per semantic group):

```bash
git add src/specific-file.ts src/other-file.ts

git commit -m "$(cat <<'EOF'
[do-work] {descriptive label}

- Modified src/specific-file.ts
- Added src/other-file.ts

EOF
)"
```

**Format:** `[do-work] {descriptive label}` + file list bullets.

**Rules:** see `## Rules` below for the staging/hook guard. One commit per group — keep them atomic. List each file in the commit body with its action (Modified, Added, Deleted).

Committing an XD deletion removes the path from the new tree only. It does **not** erase the secret from Git history and does **not** rotate or revoke the credential; report those as separate remediation needs when applicable.

### Step 6: Report

Remove the run's Git-private quarantine file before reporting: `rm -f "$(git rev-parse --git-path do-work-commit-secret-quarantine)"`. Do this on every exit after Step 1; the next run truncates the same deterministic path defensively, but a completed action leaves no scratch state behind.

Print a summary of all commits:

```
Committed {N} groups ({M} files):
  abc1234  [REQ-003] Dark Mode — additional changes (3 files)
  def5678  [do-work] API client error handling (2 files)
  ghi9012  [do-work] Test coverage for auth module (4 files)
  jkl3456  [do-work] Config and dependency updates (5 files)
```

If files were excluded:

```
Excluded (potential secrets):
  .env.local — skipped
  credentials.json — skipped
```

Report committed or still-pending XD paths separately as **secret-shaped deletions (contents not inspected)** and repeat that a deletion does not clean Git history or rotate credentials.

If nothing was committed (all files were excluded):

```
No files committed. All uncommitted files matched exclusion patterns.

Excluded:
  .env.local — potential secrets
```

## Error Handling

| Situation | Action |
|-----------|--------|
| Not a git repo | Report "Not a git repository" and exit |
| Clean working tree | Report "Nothing to commit" and exit |
| `recover` refuses | Judge each blocked path (Step 1): commit the user's leftover work, leave shared lifecycle state whose owner you cannot decide uncommitted, and name the verb that resolves it in the report |
| Pre-commit hook failure | Fix the underlying issue, re-stage, and retry as a **new** commit (see `## Rules` — never `--no-verify`). |
| File matches multiple REQs | Associate with the most recently completed REQ (`completed_at` timestamp) |
| Ambiguous semantic grouping | Prefer smaller groups (1-2 files) over larger uncertain groups |
| Binary files in untracked | Skip reading contents, group by directory proximity and filename |
| Very large number of files (50+) | Process normally but warn the user: "Large changeset — {N} files across {M} commits. Review the commit log." |
| All paths are X | Report the exclusions clearly, commit nothing |

## What This Action Does NOT Do

- Create REQ files — it only traces back to existing archived REQs
- Modify archived REQ files — `Traced-to:` is in the commit message only, not written to the REQ
- Push to remote — only creates local commits
- Handle interactive staging (`git add -p`) — it commits complete files
- Replace the commit steps in other actions — those remain for their specific pipelines
- Stage or commit secret file contents — X is always excluded; XD permits only the deletion entry

## Rules

**Canonical statement of the commit-staging/hook guard** — every other action in this skill that stages or commits files points here rather than restating it:

- **Never `git add -A` or `git add .`.** Stage only the specific files that belong to the commit you're making. A blanket add risks sweeping in secrets, `.env` files, or unrelated in-progress changes from other work — the whole point of grouping files by REQ/semantic purpose (Steps 3-4) is defeated if staging ignores those groups.
- **Never revert, stash or discard a change you did not make.** Another session or the user may own it.
- **X and XD have different boundaries.** Never read, diff, stage, or commit X. For XD, stage only the verified deletion with the Step 5 procedure; never read, diff, or reconstruct its former contents.
- **Never bypass a failing pre-commit hook** with `--no-verify` (or signing with `--no-gpg-sign`). Fix the underlying issue, re-stage, and retry as a **new** commit — never amend past a hook failure.

## Red Flags

- An X path staged for commit, or an XD path whose staged state is anything other than deletion
- Commit message has no REQ reference when matching REQs exist in the system
- Files from multiple unrelated REQs grouped in a single commit
- Uncommitted files belonging to a terminal-success REQ aren't associated to it — Step 3 is filtering on the literal `completed` instead of the full success set (`completed`, `completed-with-issues`, plus `complete`/`done`/`finished`/`closed` aliases; see `actions/work-reference.md`)

## Verification Checklist

- [ ] Every commit traces to a REQ or a clear semantic group
- [ ] No secret contents committed; every X path stayed excluded and every committed XD path contributed only a deletion
- [ ] Commit messages follow the established format
- [ ] Each commit is atomic — one logical change per commit
- [ ] All excluded files reported to the user with reason
