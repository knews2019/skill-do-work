Branch: worktree-agent-REQ-860-every-resume-recovers-pre-from-first-merge
Tip commit: 9c766abb9de39c5161c244c8179ef5e23c9b6f61

## Files
- `skills/do-work/actions/work-implementation-reference.md` (modified) — recover the first merge's parent before choosing a resume path.
- `skills/do-work/actions/worktree-isolation-reference.md` (modified) — use that parent when capturing the range for a re-merge.

## Tests
- `bash _dev/tests/shipped-package-reference-contract.sh` — passed.
- `python3 _dev/tests/instruction-reading-volume.py` — passed; preservation replay accounted for all original non-checklist procedure lines.
- `grep -rn "Capture .<pre>\|first parent of the oldest\|once per REQ" skills` — checked matches; no conflicting restatement.
- `git diff --check` — passed.
- Focused tests passed on first try: yes.
- Failed review, fix hand-back landed, restart before re-merge: “If any exist, set `<pre>` to the first parent of the oldest merge.” The later hand-back merge uses that same parent.
- Failed review in one session: “This is the integration tip before this REQ's **first** merge and the range's lower bound, even on a remediation re-merge.” The original bound remains in use.
- Crash after merge: “If any exist, set `<pre>` to the first parent of the oldest merge.” The already-merged path then goes to Step 6.25.
- Restart before any merge: “**Capture `<pre>`** — use the first parent of this REQ's oldest merge if one exists; otherwise run `git rev-parse --short HEAD` and read the hash.” No merge exists, so capture the current tip.

## Decisions
- D-01 (DECIDE & STATE): Updated both named files. The merge sequence also needs the rule so a resumed re-merge cannot capture the current tip.

## Discovered Tasks
None.

## Lessons read
- `_dev/primes/lessons-action-files.md` — relevant alternate-writer contract drift and action-file guidance.

## Checks
- Planned the two prose edits and the four-case walkthrough before editing.
- Stayed inside the request's two named files.
- Ran `git diff --stat main...HEAD`, reread both changed files, and checked the diff for debug output and unfinished markers; none remain.
- `git status --short` was empty after the commit. `git log --oneline main..HEAD` showed the commit above.
