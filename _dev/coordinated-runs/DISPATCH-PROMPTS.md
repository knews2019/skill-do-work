# Dispatch prompts (for the coordinator)

Every coordinated run uses this folder as it is: never copy it into a run folder or edit it for one run. Per-run values go only in `RUN/manifest.md` and each REQ's brief (`RUN/REQ-NNN-brief.md`, `RUN/REQ-NNN-integrate.md`, or the plan-and-build dispatch prompt itself).

Run setup, from ROOT: `mkdir do-work/runs/<run id>`; `git worktree add --detach .git/work-run-<run id>/drain-head main` (the gate checkout `helpers/gate.sh` and `helpers/heavy.sh` use); `worktree new REQ-NNN` (or `git worktree add`) per builder.

## What every brief names
- All: ROOT, the run id, the REQ path and its UR, the private scratch folder, the commit trailer, and the members (id, what, code area, depends on).
- Plan-and-build prompt, also: operative name and worktree, and the repository gate run pre-flight cites (revision, exit 0, wall time).
- `REQ-NNN-integrate.md` (shape: the newest one under `do-work/runs/`), also: hand-back path, operative name, worktree and branch commits, builder model, dispatch instant, route and the decisions to read, whether it closes its UR (archive path) and releases (patch, minor or none), members finalized before it and still in flight, whether it is the UR's last successful integration, the lessons satellite, mid-run addendum text, and the REQ's own review points.

## Prompts
Pre-dispatch: `Act as the pre-dispatch agent for REQ-NNN (<plain description>) in <ROOT>. Read and follow, in full: <ROOT>/_dev/coordinated-runs/PREDISPATCH-GUIDE.md. <brief values>. Never ask the user a question. End with the final message the guide describes.`

Plan-and-build: `Act as the implementation sub-agent for this task. You plan and build REQ-NNN (<plain description>) in <ROOT>. Read and follow, in full: <ROOT>/_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md; it overrides the pre-dispatch guide where they differ. Your REQ file: <path> (claimed; dispatch_at stamped). <brief values and REQ-specific notes>. Sibling agents (<ids>) write only their own REQ files, RUN/REQ-<id>-* files and worktrees. Do not start subagents. Never ask the user a question. Never end your turn while a command you started is still running. End with the final message the guide describes (under 1200 characters).`

Integrator: `Act as the integrator for REQ-NNN (<plain description>) in <ROOT>. Read your brief <RUN>/REQ-NNN-integrate.md, then follow, in full: <ROOT>/_dev/coordinated-runs/INTEGRATOR-GUIDE.md. Never ask the user a question. Never end your turn while a command you started is still running. End with the report the guide describes.`
