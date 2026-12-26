# Common brief for the board view builders of UR-256

You are the builder for ONE request of the do-work skill suite. The orchestrator claimed it, explored the code and declared the scope. You implement it on your own branch and hand that branch back. You do not merge, and you start no subagents.

## Where you work
- Your worktree and branch are named in your own brief. Edit only there.
- The only path under `/Users/t2/2code/skill-do-work2` you may write is your hand-back file.
- Never read or write a `do-work/` path inside the worktree. It is a stale copy. Your brief holds the request text. To see the REAL queue, run your built tool with `--repo-root /Users/t2/2code/skill-do-work2` (read only).
- Put scratch files under the scratch folder named in your brief, never in the worktree.
- Never read or edit anything under `~/.claude/`.

## Read before you edit (paths inside the worktree)
1. `AGENTS.md`. The important part: delete before you add, keep it simple.
2. Crew rules in `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `frontend.md` if it exists, `testing.md`, `go-style.md`, `anti-slop.md`.
3. `skills/do-work/specs/ui-component.md` as guidance.
4. Primes: `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` and `_dev/primes/prime-kanban-board.md`.
5. Lessons, by keyword only: in `_dev/primes/lessons-kanban-board.md` the bullets with `mockup-every-state-before-build`, `hidden-panel-listener-guard`, `wrapping-flex-item-base-width`, `measure-the-css-you-reason-about`, `probe-reads-live-queue`, `probe-state-leaks-between-measurements`. In `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` the bullets with `paired-predicate-drift`.
6. The board rules in `docs/product-requirements/kanban-board.md`, Part 1 and "One client for live and static".
7. The concept page named in your brief: read its HTML and CSS, not only its script.

## House rules
- Add only. Columns, By UR, URs only and every other page keep their look, controls, links and behaviour. Columns stays the first view.
- The concept pages hold invented data. Never show a value the record does not have. A part without data is left out.
- Take groups from `boardData.columns` and the existing helpers. Never sort statuses a second time.
- The board stays a viewer: no new view writes a project file, a status or an answer.
- Everything works from `file://` with no network. No external font, script or image. `index.html` stays under 1 MiB.
- Colours come only from CSS variables. Put the colours of the new views behind variables on the panel (for example `--view-surface: var(--surface-1)`), because a later request adds a colour setting for the three new views. Use the board's own colours now, in light and dark.
- Match the design quality of the concept: its hierarchy, spacing and rhythm. It should look finished, not like a list of boxes.
- Accessible: real buttons, visible focus, `aria-pressed` / `aria-current` where it fits, text contrast at least 4.5:1, colour never the only sign.
- User text goes in with `textContent` or the existing helpers, never by building HTML strings from record data.
- Code style: match the file around you. Names of two words or more for anything with reach. Comments short, only where the reason is not obvious.
- Shipped files under `skills/` never cite `CLAUDE.md`, `AGENTS.md`, `_dev/` or `design/`, nor a vendor or model name.
- Text for people: plain English, short sentences, no em-dash chains.
- Do not touch `VERSION`, any changelog, `**Current version**`, or other release files. The orchestrator writes the release.
- A needed file outside the scope: stop editing there and report it in the hand-back.

## Order of work (test first)
1. Write the failing tests first: Go tests for new payload fields, a `TestJavaScriptBehavior…` test (runs in Node) for the logic, and ONE focused `TestBrowserBehavior…` test for layout and clicks. See them fail, keep the output, commit them as their own commit.
2. Implement.
3. LOOK at the result. Build the tool, run `generate` for (a) the real queue, (b) a small made-up project with one card of each kind, (c) an empty project. Take screenshots with headless Chrome of the new view for: light and dark, 1440 px and about 420 px wide, a filter that hides cards, and the drawer open. Read the screenshots with your Read tool and compare them with the concept. Fix what looks wrong, and repeat until you would show it to the user. Keep the final PNG files in the scratch folder and list them in the hand-back.
4. Update the rules and the guide.

Tests: focused, not slop. Each new test names the real failure it pins. Build test data in a temp folder, never from the live queue.

## Commands
- Go tests, from the worktree root: `go -C skills/do-work-board/tools/queue-kanban test ./...` (about 15 s)
- Node lane: `bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`
- Browser lane: `bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`, with `QUEUE_KANBAN_BROWSER="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"` in front, because Chrome is not on PATH.
- While you work, run only the tests you touched with `-run`. Run independent checks at the same time in one tool call. At the end run everything below once.
- Known trap: headless Chrome may print its result and then not exit. Give each call a time limit, and use a fresh `--user-data-dir` in your scratch folder for each call.

## Commits
- Every subject starts with `[REQ-NNN] ` (your number). Stage by exact path. Never `git add -A`, never `git commit -a`, never push.
- End each message with: `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`
- The branch ends green and fully committed.

## Checks before you hand back
1. The three commands above, all green.
2. `gofmt -l` prints nothing and `go vet` passes in the module.
3. `bash _dev/tests/shipped-package-reference-contract.sh` and `bash _dev/tests/audit-lockins.sh`.
4. `git status --short` is clean and `git diff --stat <base>..HEAD` lists only scope files.

Do not run the full repository gate. The orchestrator runs it on the merged tree. After three failed attempts on one problem, or 20 minutes without progress, stop and report the blocker.

## Hand-back file
Write it to the absolute path in your brief and return only a short status. Headings:
- `# REQ-NNN hand-back`: branch, base, each commit hash with its subject
- `## File Manifest`: every file, with the verb
- `## P-A-U`: PLAN, APPLY, UNIFY (diff stat and each check with its result)
- `## Red-Green Evidence`: real failing lines before, passing lines after
- `## Acceptance`: one line for each acceptance criterion and how you proved it
- `## Screenshots`: absolute paths, and one honest sentence about each
- `## Decisions`: start at D-01. A choice the user would feel also gets a `Value:` and a `Risk:` line
- `## Discovered Tasks`: out-of-scope finds, each with its impact word, or "None"
- `## Lesson Evidence`: which primes and lessons you read
- `## Integration Seams`: lines the orchestrator must add, or "None"
