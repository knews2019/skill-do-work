# Inspect Action

> **Part of the do-work-toolbox skill.** Invoked when routing determines the user wants to understand uncommitted changes. Read-only — examines the working tree, explains what changed, traces changes to REQs, and assesses commit readiness. When scoped to a REQ or UR, also inspects committed files from the Implementation Summary for a complete picture. User-facing walkthrough: [`docs/inspect-guide.md`](../docs/inspect-guide.md).

Unlike `../../do-work/actions/commit.md` (which stages and commits), this action only reads and reports. Use it to understand what's in your working tree before deciding whether to commit, fix, or discard.

## When to Use

**Use when:**
- User wants to understand what's in the working tree before committing
- User says "inspect", "explain changes", "what changed", or "show changes"
- Read-only examination of uncommitted changes with REQ tracing

**Do NOT use when:**
- See `SKILL.md` routing table for sibling action selection.

## When This Runs

- **Manually** when the user invokes it (e.g., `do-work-toolbox inspect`, `do-work-toolbox explain changes`)

## Input

`$ARGUMENTS` determines the scope of the inspection. Three modes:

### Mode 1: All Changes (default)

`do-work-toolbox inspect` — no arguments. Inspects ALL uncommitted changes in the working tree.

### Mode 2: REQ Scope

`do-work-toolbox inspect REQ-005` — inspects ALL files from REQ-005's Implementation Summary, both uncommitted and already committed. Uncommitted files are assessed for commit readiness; committed files are shown for informational completeness. Unassociated uncommitted files are listed as paths at the bottom of the report without full analysis.

### Mode 3: UR Scope

`do-work-toolbox inspect UR-003` — inspects files associated with ANY REQ under UR-003 (both uncommitted and committed). Equivalent to Mode 2 across all REQs in the UR, with a unified report.

## Steps

### Step 1: Preflight

Start the core protected-inventory wrapper, with inspect's own worktree-safe quarantine named by `--quarantine-name`. The wrapper defaults to the current directory and accepts `--repo-root <root>` (placed before or after the mode) when running from a subdirectory. Without `--quarantine-name` the wrapper writes `commit`'s file, `do-work-commit-secret-quarantine`:

```bash
<skill-root>/../do-work/scripts/protected-inventory.sh start --quarantine-name do-work-inspect-secret-quarantine
```

It prints one `<tag>\t<path>` row per inventory entry. The tag legend, the secret-shaped basename patterns, and the by-hand inventory to fall back on are canonical in [Protected inventory fallbacks](../../do-work/docs/prescribed-shell-primitives.md#protected-inventory-fallbacks); below is only what this read-only action does with those rows.

Exit 2 means this is not a git repo — report and exit. Exit 1 means the working tree is clean:

- **No REQ/UR scope:** Report "No uncommitted changes" and exit.
- **REQ/UR scope:** Continue to Step 2 — committed files from the Implementation Summary will still be inspected.

**`X` rows are reported, never skipped silently.** Carry them into the report so the user knows a secret-shaped, secret-derived, or ambiguity-quarantined file is sitting uncommitted; never read, diff, stage, or commit them.

Start a run-level quarantine with the first inventory. The deterministic file comes from `git rev-parse --git-path`, so every later command block re-derives the same worktree-safe location per the canonical [State across command blocks](../../do-work/docs/prescribed-shell-primitives.md#state-across-command-blocks) rule. Before consuming any inventory, add every current `X` path to that set and overlay the full set on the current rows, changing any matching M/A path back to `X`. Apply this before every later read or REQ association in Steps 2 and 3. The invariant is **once `X`, always `X` for this action run**: a later inventory with degraded rename provenance cannot make an excluded destination readable.

**`XD` rows are also reported.** A later commit action may stage their deletion, but this read-only action inspects only the path and deletion state. Never read, diff, reconstruct, or retrieve the former contents from the index, a commit, or any other Git history.

### Step 2: Read Changes

Build a semantic understanding of each uncommitted file, reading each tag class exactly as [Protected inventory fallbacks](../../do-work/docs/prescribed-shell-primitives.md#protected-inventory-fallbacks) prescribes.

#### Committed files (REQ/UR scope only)

When `$ARGUMENTS` specifies a REQ or UR, also collect committed files from the target REQ's Implementation Summary that are **not** in the uncommitted file list:

1. Read the target REQ file(s) and extract the file list from `## Implementation Summary`.
2. For each file in the list that has no uncommitted changes:
   - **Deleted files** (marked `(deleted)` in the Implementation Summary): Note the path and that it was deleted by this REQ. Do not attempt `git show` — there is no content to read. If the basename is secret-shaped, do not consult any historical source either. Mark as **committed (deleted)**.
   - **All other files**: Read content via `git show <commit>:<path>`:
     - Use the `commit:` field from the REQ's frontmatter if present.
     - Otherwise, fall back to `HEAD`.
3. Skip binary files, applying the same extension check the uncommitted read above uses. For large files (>500 lines), read the first 100 and last 50 lines.
4. Mark these files as **committed** — they will be reported separately from uncommitted files.

The goal is to understand each file well enough to explain it and assess its readiness.

### Step 3: Associate with REQs

Skip this step entirely if no `do-work/` directory exists. The action still works — it just skips REQ tracing.

#### Scoped mode (REQ/UR specified in `$ARGUMENTS`)

When a specific REQ or UR is targeted, all files from the target REQ's Implementation Summary are **pre-associated** — skip the scanning/matching logic below and go directly to Step 5 (assessment). Both uncommitted and committed files collected in Step 2 are already associated with the target REQ.

Uncommitted files that are **not** in the target REQ's Implementation Summary remain unassociated and move to Step 4 (listed as paths at the bottom of the report without full analysis, per the scoping filter).

#### Unscoped mode (default)

Feed the current protected M/A/D/XD paths into association, excluding every path quarantined as `X` during this inspect run. Run it with the same `--quarantine-name` as Step 1 (and pass `--repo-root <root>` if running from a subdirectory): `associate` reads the quarantine file `start` wrote, and exits 2 with a `HELPER-USAGE` finding when that file is missing (or when `start` was run with `--dry-run`):

```bash
<skill-root>/../do-work/scripts/protected-inventory.sh associate --quarantine-name do-work-inspect-secret-quarantine
```

The wrapper moves paths through files rather than interpolating them into shell source. It appends the new X rows to Step 1's quarantine before filtering, so both current X rows and paths excluded by an earlier inventory stay out. M/A/D/XD participate in association only when the path has never been X. The delegated check walks `do-work/working/` and `do-work/archive/` to any depth, skipping symlinks, reads the `## Implementation Summary` file list of each `REQ-*.md` there that counts (the next paragraph links what counts), and prints one `<owner>\t<path>` row only for a candidate a REQ claims; it prints no placeholder for the rest. Exit 1 means there were no candidates other than X; continue with the reported X rows only. Exit 2 with `NO-DO-WORK-DIR: nothing to associate against` means no `do-work/` directory exists (the skip condition already stated above) — skip REQ tracing. A REQ file whose `## Implementation Summary` cannot be parsed claims no paths and does not stop association: the check still exits 0, names that REQ file on stderr in an `ASSOCIATION-SUMMARY-UNPARSED` warning, and you report it in your summary. Any other exit 2, such as a `HELPER-USAGE` finding (a wrong invocation, running outside a Git repository, an unreadable REQ file, or running `associate` before `start` or after `start --dry-run`), is an error to report, not a silent skip.

[Protected inventory fallbacks](../../do-work/docs/prescribed-shell-primitives.md#protected-inventory-fallbacks) states what the script settles — terminal-success aliases, in-flight REQs, conflict resolution, metadata exclusion, partial matches — and the by-hand association to fall back on.

A path from Step 1 that appears in no row is unassociated and moves to Step 4. A quarantined `X` path is absent from this output too, even when a REQ claims it, so match rows only against the M/A/D/XD set that survived the quarantine overlay; a missing row is never permission to read an `X` path.

### Step 4: Group Unassociated Files

Cluster the remaining files into semantic groups of 1-5 files each:

1. **Use the safe evidence from Step 2** for each unassociated file — diffs/contents for M/A, path metadata for D/XD
2. **Identify logical changes** — files that work together toward a single purpose:
   - A component and its test file
   - Multiple files in the same module touching the same feature
   - Config file changes that go together
   - Documentation updates related to the same topic
3. **Use directory proximity as a secondary signal** — files in the same directory are more likely related, but don't group unrelated changes just because they're neighbors
4. **Assign a short descriptive label** to each group (e.g., "API client error handling", "Config updates")

**When uncertain, prefer smaller groups.** Two groups of 2 files is better than one group of 4 loosely-related files.

**Single-file groups are fine.** A standalone change gets its own group.

### Step 5: Assess Readiness

For each file (or group), evaluate readiness against six signals:

#### Completeness

Scan added/modified lines for work-in-progress indicators:
- `TODO`, `FIXME`, `HACK`, `XXX`, `TEMP`, `TEMPORARY` comments
- Commented-out code blocks (3+ consecutive commented lines in added lines)
- Empty function/method bodies (`{}`, `pass`, `...`, or just a comment)
- Debug statements: `console.log`, `console.debug`, `print(`, `debugger`, `binding.pry`, `import pdb`
- Placeholder values: `"placeholder"`, `"TODO"`, `"CHANGEME"`, `"xxx"`, `lorem ipsum`

#### Test Coverage

For each source file, check whether a corresponding test file exists:
- Look for common patterns: `foo.test.ts`, `foo.spec.ts`, `tests/foo.test.ts`, `__tests__/foo.test.ts`
- Adapt to the project's test convention (check existing test file locations)
- Check whether the test file is also among the uncommitted changes (good sign if modified too)
- For deleted source files, check if the corresponding test was also deleted
- Skip for non-code files (markdown, config, assets, images)

#### REQ Traceability

Based on Step 3 results:
- **Traced (completed)** — file listed in a completed REQ's Implementation Summary
- **Traced (in-progress)** — file listed in a working REQ's file list
- **Untraced** — no matching REQ found

#### Coherence

Check whether the changes work together as a coherent whole:
- Does one file add a feature that another file's changes would break?
- Are two files implementing the same thing differently (e.g., different error handling strategies)?
- Does a config change conflict with assumptions in the code changes?
- Does a deleted file still have imports or references from other changed files?
- Only flag clear contradictions, not stylistic differences

When contradictions are found, surface them in the report under a **Contradictions** label with enough context to resolve them.

#### Safety

Scan diff content for sensitive data patterns:
- API key prefixes: `sk-`, `pk_`, `AKIA`, `ghp_`, `glpat-`
- Connection strings with passwords: `://user:pass@`
- Inline secrets: `password = "..."`, `secret = "..."`, `token = "..."`
- This is a heuristic scan. False positives are acceptable — better to flag and be wrong.

Run this scan only on the M/A diff or content that Step 2 permits reading. D, X, and XD are path-only report entries; X and XD must never enter a content or diff scan.

#### Improvement Hints

Flag obvious opportunities without redesigning. Only mention what jumps out:
- File exceeds ~300 lines — may benefit from splitting
- Logic duplicated from another file in the codebase — point to the existing implementation
- Missing types or type assertions where the rest of the codebase is typed
- Overly cryptic naming (single-letter variables, abbreviations that aren't project conventions)
- A simpler pattern exists in the codebase for the same task — reference it
- Dead code introduced (exports with no consumers, unreachable branches)

**Keep it light.** One or two sentences per file, only when something is clearly worth noting. Omit this section entirely for files with nothing to flag.

#### Overall Verdict

Each uncommitted file/group gets one verdict:

- **Ready** — no blocking issues, safe to commit
- **Needs attention** — minor issues (missing tests, TODOs) the user should be aware of
- **Not ready** — blocking issues (WIP code, possible secrets, incomplete implementation)

X paths are excluded and receive no readiness verdict. XD may be marked **Ready (deletion only)** from its path, REQ association, and deletion state alone; no content-based judgment is permitted.

Committed files (REQ/UR scope only) get a separate label:

- **Already Committed** — already in the repository; shown for informational completeness only. The six readiness signals above are evaluated and any findings are reported, but the verdict label is always "Already Committed" regardless of findings — the user is not deciding whether to commit these files. This is a status label, not a quality judgment.

### Step 6: Report

Remove the run's Git-private quarantine file before reporting: `rm -f "$(git rev-parse --git-path do-work-inspect-secret-quarantine)"`. Do this on every exit after Step 1; the next run truncates the same deterministic path defensively, but a completed inspection leaves no scratch state behind. This temporary Git-private file is the action's only write; the working tree and index remain untouched.

Print the structured report. See Output Format below.

## Output Format

The report uses a **hybrid format**: narrative explanations per group (like a colleague walking you through the code), followed by a compact readiness summary table at the end for quick scanning. The report's `<timestamp>` is the current UTC instant (Timestamp rule, `../../do-work/actions/work-reference.md`).

For each REQ-associated or unassociated group, explain **What** changed and **Why**. Show hints and contradictions only when relevant. Report excluded X paths and XD deletions separately. Include counts by inventory tag, scope, UTC timestamp, and a readiness summary table with File, REQ, Status and Verdict columns.

Whenever XD appears, add this warning: committing the deletion removes the path from the new tree only; it does not erase the secret from Git history or rotate/revoke the credential.

**Formatting rules:**

- **What** explains the change in plain language — what each file does and how they relate.
- **Why** traces to the REQ or infers the purpose. Always answer "why does this change exist?"
- **Hints** appear only when something is worth flagging. Omit entirely when nothing stands out.
- **Contradictions** appear only when conflicting changes are found. Omit when none.
- In REQ/UR scope, each REQ group has **Uncommitted** and **Committed Files** subsections. Omit either subsection if empty (e.g., all files committed → no "Uncommitted" subsection).
- The **Readiness Summary** table includes a **Status** column (`committed` / `uncommitted`) alongside the verdict. Committed files always show verdict "Already Committed".
- The **Overall** line at the bottom counts only uncommitted files for the readiness assessment. Committed files are noted separately ("N committed files shown for context").
- Omit sections with no entries (e.g., skip "REQ-Associated Changes" if no files match any REQ).

If the working tree is clean and no REQ/UR scope was specified — same `<timestamp>` stamping (Timestamp rule, `../../do-work/actions/work-reference.md`):

```markdown
# Inspect Report

**Date:** <timestamp>
**Scope:** All changes

No uncommitted changes.
```

## Error Handling

| Situation | Action |
|-----------|--------|
| Not a git repo | Report "Not a git repository" and exit |
| Clean working tree (no scope) | Report "No uncommitted changes" and exit |
| Clean working tree (REQ/UR scope) | Continue — inspect committed files from the Implementation Summary |
| No `do-work/` directory | Skip REQ association (Step 3), still analyze and assess all files |
| Scoped to REQ/UR that doesn't exist | Report "{REQ/UR}-NNN not found in archive or working directory" and exit |
| Scoped REQ/UR has no matching uncommitted files | Continue with committed-only inspection from Implementation Summary. Report shows only committed files under the REQ group |
| Binary files in untracked | Note as binary, skip content analysis, assess based on path/name only |
| Very large number of files (50+) | Process normally but warn: "Large changeset — {N} files. Consider reviewing in smaller batches." |
| All paths are X/XD | Report X exclusions and XD deletion states; perform no content analysis |

## What This Action Does NOT Do

- Create commits — use `do-work commit` for that
- Modify files — use your editor or `do-work run` to fix issues
- Create REQ files — it only reads existing REQs for traceability
- Replace code review — this is a readiness check, not a thorough review
- Run tests — it checks for test file existence, not test results
- Stage changes — it never touches the git index
- Push to remote

## Rules

- **Read-only.** This action never modifies files, creates commits, stages changes, or writes to the do-work queue. It only reads and reports.
- **X and XD are restricted.** X is never read or diffed. XD may be associated and reported as a deletion, but its former or historical contents are never read, diffed, or reconstructed.
- **Safe to run anytime.** No side effects. Can be run mid-work, between sessions, or before deciding whether to commit.
- **Explain, don't act.** The report tells the user what changed, why, and whether it's ready. The user decides what to do next.

