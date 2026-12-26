# Cleanup

Consolidates the archive — moves loose files into the right places, closes completed URs, organizes legacy items. Runs automatically at the end of every work loop, or manually on demand.

The canonical implementation is `<skill-root>/tools/do-work-cli.sh --repo-root <project-root> cleanup`. It plans and applies mechanical repairs; the agent supplies historical interpretation when metadata is missing. Use `--dry-run` to inspect exact changes, `--format json` before the command for structured evidence, and `--commit` to create one guarded exact-path commit. Use an exact consent token for a blanked record or an explicit do-work builder discard. Run `--discard-worktree` separately from `--commit`.

## Missing historical metadata

Follow [Historical metadata repair](../actions/cleanup.md#historical-metadata-repair) for the inference procedure and JSON example. Contents, related records and a completing commit can support missing values without an exact historical time. Preview with `cleanup --dry-run --metadata-repairs <file>`; apply with `cleanup --metadata-repairs <file> --commit`. Both outputs identify proposed/applied values and evidence. Existing values and original body bytes survive; a required move and repair succeed together or remain unchanged.

Conflicting or unavailable evidence is reported as a hold when it prevents a supported inference. Ask only about uncertainty that materially affects ownership, completion or retirement eligibility. An intact old request without frontmatter differs from a truncated record requiring restoration. Installation and hooks never modify archives through this procedure.

## What it does

Seven passes, in order (matching `actions/cleanup.md`):

### Pass 0: Sweep finished queue items
Moves terminal-status REQs (canonical statuses and documented aliases, including `complete`/`done`/`finished`/`closed` → `completed`) from `do-work/queue/` and `working/` into `archive/`.

### Pass 1: Close completed User Requests
When every REQ for a UR is resolved (`completed`, `completed-with-issues`, or `cancelled`), moves the entire UR folder from `user-requests/` into `archive/UR-NNN/`. Being archived isn't enough — a `failed` REQ holds its UR open until it is cancelled with `do-work abandon REQ-NNN` (or `do-work abandon UR-NNN`, which reaches the UR's still-open members — including that `failed` one — in a single itemized confirmation). A completed follow-up REQ does the recovery work but never flips the original out of `failed`, so cancelling the failed REQ is the only thing that closes the UR — do it once the follow-up has done the work, or when no follow-up is wanted.

### Pass 2: Consolidate loose REQ files
Moves explicitly parented archived members into their existing UR folders, including misplaced members under `legacy/`. Parentless root records go to `archive/legacy/`; standalone work never gets an invented parent. Holds, ambiguous identities, active or missing parents, collisions and dirty paths remain in place with reasons.

### Pass 3: Report foreign `do-work/` folders and fix misplaced archive UR folders
Reports nested `do-work/` directories outside the project root without moving them, because they may belong to another project. Catches UR folders nested under `archive/user-requests/` and moves them up.

### Pass 4: Sweep consumed run scratch and list stale runs
Deletes `do-work/runs/*/` directories whose root `manifest.md` says exactly `Status: consumed`. In-progress runs remain resumable, while `synthesized` and legacy `complete` runs are preserved because their assembled output may not have reached the user yet. Tracked deletions are staged by their exact run path.

An entirely untracked consumed run is spent scratch but has no Git rollback source. Cleanup therefore revalidates its exact regular-file inventory and consumed manifest immediately before deletion and labels the result as a non-rollback spent-scratch deletion. Mixed tracked/untracked consumed runs and durable dirty targets remain refused.

Every other run is checked for staleness. A run is stale when every REQ id in its root `manifest.md` is one archived REQ with a stopped status, no queue or working REQ names the run or those ids, no `CHECKPOINT.md` claim holds those ids, and nothing in the run changed for 14 days. A run with no manifest, or a manifest that names no REQ id, is never stale. Each cleanup call lists stale runs with their size and reason, and the old runs it keeps with theirs; the list never changes the exit status. Stale runs are deleted only when you pass `--sweep-stale-runs`, and `--dry-run --sweep-stale-runs` previews that. Just before deleting, cleanup checks each run again and keeps any run that changed.

After the run list, look for `CLEANUP-OLD-DELIVERABLE`. It shows the path, total bytes and reason for each old file or folder directly under `do-work/deliverables/`. Nothing inside it has changed for at least 14 days. Every request number in its name belongs to an archived or retired request that completed, was cancelled or failed. A claim or a mention in an open request keeps the entry off the list. Entries without a request number, including `periodic-check/`, stay off it too.

Cleanup leaves all deliverables in place. Check the contents before deciding what to keep. A finished video project can appear here.

### Pass 5: Remove orphaned worktrees
Checks every linked checkout, including T3 and detached worktrees, plus leftover local `t3/*` and `worktree-agent-*` branches. Cleanup removes a clean candidate when merging its tip would leave the files on the integration branch, the branch checked out in the primary checkout, unchanged. This includes squash merges. The primary checkout, invoking checkout, a worktree on `main` and the `main` branch itself (even when the primary checkout is on another branch), locked worktrees, local edits and conflicting changes are protected. Cleanup also protects named do-work lanes with an active or ambiguous request. Use `cleanup --dry-run` to see each planned removal and retained candidate.

### Pass 6: Restore blanked archived REQs
Finds archived REQ and UR files that have lost their content — 0 bytes, or no frontmatter left — and offers to write it back from git history. That damage is the signature of an unguarded `commit:` write-back: the file was complete at its implementation commit and the metadata commit right after it replaced the whole thing with nothing. Cleanup shows you a dry run first (which file, which commit the content comes from, how many bytes, which hash goes back into `commit:`), then asks before writing anything; running unattended, it only reports. Recovery has a deadline — the lost content survives in git only until a `git gc` collects it — so a file reported here is worth acting on. Restoring overwrites the file, so anything written to it since it was blanked is discarded.

### After all passes: repoint doc links
Every move above changes a file's path. Cleanup tracks each old → new path and rewrites links in the repo's tracked markdown outside `do-work/` that pointed at the moved file (e.g. a prime doc's Lessons link to an archived REQ), so consolidation doesn't leave broken links behind. The summary reports `Repointed: N doc links in M files` (or `Repointed: none`).

## Result

```
do-work/
├── archive/
│   ├── UR-001/              # Self-contained: input.md + completed REQs
│   │   ├── input.md
│   │   ├── REQ-001-done.md
│   │   └── REQ-002-done.md
│   ├── UR-002/
│   └── legacy/              # Standalone REQs without UR references
│       └── REQ-010-done.md
├── user-requests/            # Only open URs remain here
├── queue/                    # Only active queue items remain here
│   └── (pending REQs)
```

## Key rules

- Preserves work items. Pass 4 sweeps consumed run scratch and, only with `--sweep-stale-runs`, stale run scratch, and Pass 5 removes stale worktrees and builder branches.
- Preserves historical intent and valid metadata. Supported missing-field repairs follow the procedure above; other changes are terminal-status normalization, documentation link repointing and consented blanked-record restoration.
- Skips active queue items (`pending`, `claimed`)

## Usage

```
do-work cleanup
do-work tidy
do-work consolidate
<skill-root>/tools/do-work-cli.sh --repo-root <project-root> cleanup --dry-run
```
