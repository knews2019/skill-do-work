# Builder brief for REQ-775 (baseline action writes one feature area's product rules)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases.

- Branch and operative name: given in the dispatch message.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-775-baseline-action-writes-one-area-product-rules.md`. Its Detailed Requirements, Constraints, Red-Green Proof, Exploration and Scope are the contract. The verbatim source is `do-work/user-requests/UR-202/input.md` (section C1); read it for intent.
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-775-handback.md`.
- Before and after any command you expect to take over a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-775-progress.log`.
- Keep these files out of the index and your commits. They are your only writable main-tree paths.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`.
2. `_dev/primes/prime-action-files.md` (adding an action file) and the template it points to in `_dev/primes/lessons-action-files.md#template`.
3. `skills/do-work-knowledge/SKILL.md`, `skills/do-work-knowledge/actions/memory.md` (closest shape) and `skills/do-work-toolbox/actions/prime.md`.

## What to build

1. `skills/do-work-knowledge/actions/baseline.md`: the `baseline <area>` and `baseline areas` action, in the house shape (blockquote, When to Use, Steps, Rules, Red Flags, Verification Checklist). Keep it short; judgment stays in prose. It states every Detailed Requirement of the REQ, including: pilot on one area first; one home per rule; rule entry = present-tense rule + reason + proof (named test or repeatable manual check); top-down from code, tests and prime; archived REQs only for decisions, exceptions and rejected alternatives; a disagreement between intent and behaviour becomes a pending question for the owner, never resolved silently; the same commit moves rules out of the prime and lessons file and leaves a one-line pointer under each moved heading; a prime only for a whole feature area; coverage per area, never per request.
2. **The area map's exact shape**, because REQ-776 (the retire command) parses it. Use one markdown table in `docs/product-requirements/areas.md` with exactly this header row and one row per area:

   `| Area | Requirements | Prime | Archived prime names | State |`

   - `Area`: a kebab-case area name.
   - `Requirements`: the backticked repo-relative path of the area's requirements file, or `none`.
   - `Prime`: the backticked repo-relative path of the area's prime, or `none`.
   - `Archived prime names`: comma-separated backticked `prime_files` values that archived REQs used for this area (including names whose file no longer exists), or `none`.
   - `State`: exactly `covered` or `not covered`. `covered` means the requirements file exists and holds every rule of the area.
   A `prime_files` value maps to an area when it equals that row's `Prime` or appears in its `Archived prime names`. State this mapping rule in the action, since REQ-776 uses it.
3. `baseline areas`: drafts `areas.md` from the code folders and from the `prime_files` and `domain` values of all REQs (queue, working, archive), and lists the areas with no prime. Decide whether this is prose plus a short command or a deterministic CLI command under `skills/do-work/tools/do-work-cli/internal/knowledgecommands/`. Rule: a command sequence longer than about 5 lines of shell belongs in a program. If you add a CLI command, it is a scope change: list it under `## Scope changes`, with Go tests, and record the decision.
4. Registration: `skills/do-work-knowledge/SKILL.md` (argument-hint, description, routing row), `skills/do-work-knowledge/actions/help.md` (menu), `skills/do-work/actions/help.md:42` (suite list), `_dev/tests/staged-skills-contract.sh` (`knowledge_files` and `sibling_route_contracts`).
5. `skills/do-work-toolbox/actions/prime.md`: when an area has a requirements file under `docs/product-requirements/`, its prime links to it and restates no rule. Keep this to a sentence or two, and cite the new action by its literal relative path.

Do not edit `VERSION`, changelogs, lessons files or any `do-work/` path. Stay inside the Scope list; a needed file outside it goes under `## Scope changes` with its reason.

## Verify in the worktree

1. From the worktree root: `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, `git diff --check`. If you add Go, also `go test`, `go vet` and `gofmt -l` on the changed package. Rerun a 30-second per-file budget failure once under load and record both runs.
2. Walk the Red-Green Proof by hand on a throwaway fixture under `$TMPDIR` (one area, a prime holding two rules, two archived REQs): follow your action text step by step and confirm each rule lands once in the requirements file, nothing remains in the prime or lessons file but a pointer, and `areas.md` matches the shape above. Record what you did.
3. The repository gate `_dev/tests/maintainer-verify.sh` and the heavy `staged-skills-contract.sh` lane belong to the orchestrator: do not run them.

Commit by exact path. Subjects start with `[REQ-775]`; each message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push, merge or touch `/Users/t2/.claude/`. Record any open choice as a decision (D-01 onward) and continue.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — the manual walk of the Red-Green Proof.
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in the branch diff).
- `## Decisions` — D-01 onward, each with its reason; mark DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Proposed CHANGELOG entry` — a descriptive title and a short "What changes for an installed copy" paragraph.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read.
