# Board

Renders the `do-work/` queue in your browser: a Kanban board plus the other pages in its page switcher. Read-only toward the work pipeline — it never claims a REQ or edits a `status`. The one thing it writes is the testing record (see Testing view).

> **Needs the Go toolchain.** The board and the core deterministic command platform are compiled Go programs. Without `go` on your `PATH`, the requested command reports the missing prerequisite and stops instead of falling back to prose mutation.

## Modes

| Mode | What you get |
|------|--------------|
| **serve** (default) | Live board at `http://localhost:8090` (`--port N` to change). Reload the page to see new state — it re-reads the queue per request rather than pushing updates. Ctrl-C stops it. |
| **static** | Self-contained HTML under `build/queue-kanban-board/` (`--out DIR` to change) — opens from `file://`, no server, shareable. Throwaway; safe to delete. |
| **summary** | Column counts in the terminal. No browser. |
| **open-work** | What's in flight, in the terminal: the open total (pending / claimed / needs-input-blocked), every claimed REQ with its title, and every needs-input/blocked REQ with the status parking it there. Nothing finished, no browser — the two-second check when opening a board tab is more than the question deserves. |

## Board view

Four columns: **Pending**, **Claimed**, **Needs input · Blocked**, **Recently done**. Pending splits into *Ready*, *Waiting* and *Earmarked*. A `pending` REQ with an unsatisfied `depends_on` stays in Pending and sorts under Waiting. A `pending` REQ with no unmet dependency but a non-empty `assigned_to` sorts under Earmarked, because the default work scan skips it; an assigned REQ that is still waiting on a dependency stays under Waiting. A bare `blocked` REQ with an unmet dependency also displays there until every dependency is source-ready, while retaining its blocked status and badges; once its dependencies are source-ready, its external blocked condition is actionable and the card returns to Needs input · Blocked. Source-ready means terminally successful, or `claimed` while carrying a `commit:` — a REQ held for heavy lanes has landed its implementation, so its dependents are already selectable. A REQ whose `status` isn't in the schema vocabulary parks under Needs input · Blocked with an `invalid` flag.

Two strips sit above the columns and stay visible in every view:

- **Notes** — your `do-work-toolbox note` lines, verbatim and collapsible. Hidden when there are none.
- **Completion anomalies** — finished REQs whose completion bookkeeping is broken: an unresolvable completion instant, or an impossible one (`completed_at` earlier than `claimed_at`). Bookkeeping to fix, not recent work, so the strip ignores the filters and the window.

The toolbar carries a text filter (partial id or title, or a whole resolved cited ticket id; citation-only matches show a “cites” badge), domain and status selects, a **Recently done** window (24h / 48h / 7d), a **Lens** toggle (flat **Columns**, grouped **By UR**, **URs only**, **Triage**, **Split pane** and **UR tracks**), and the page switcher, which covers all six pages: **Board**, **Activity**, **Calendar**, **Timeline**, **Durations** and **Testing**. In the By UR lens, **Active** shows URs with open work or a REQ inside the selected Recently done window; **All** also browses older resolved URs. Calendar carries every REQ, colour-keyed by status: work that has not started sits in a band at the top, claimed REQs sit on the day they were claimed, and completed, cancelled, and failed REQs sit on the day they resolved. Each day label counts what happened on it, and the summary line above doubles as the colour key.

Each page and each Board lens has its own link: `#board`, `#board/by-ur`, `#board/urs-only`, `#board/triage`, `#board/split-pane`, `#board/ur-tracks`, `#activity`, `#calendar`, `#timeline`, `#durations` and `#testing`. Add one to the board's address to open that page directly. Clicking a page or lens updates the address bar without adding Back steps, so Back still leaves the board. Filters are not part of the link. Links also work on a static snapshot opened from disk.

### The Triage lens

**Triage** sorts the same cards by who has to act:

- **Needs you** (left) holds the cards of Needs input · Blocked. A card that waits for an answer shows its first open question, the recommended answer, and the command `do-work clarify` with a **Copy** button. Run that command in your agent to answer. The board itself never writes an answer. A blocked or failed card shows what blocks it or why it failed. When the record gives more than one reason, the card shows each of them.
- **Active & up next** (middle) shows **Building now** first, then **Queued next** with its *Ready*, *Waiting* and *Earmarked* groups. A claimed card shows four steps, Prepare, Build, Merge and Review, and how long the current one has run. The steps come from the times the work loop recorded. A step that passed without a recorded time says so to a screen reader and has no check mark.
- **Done in the last 24 hours** (right) follows the Recently done window, and so does its name.

The line on top counts the four groups. Beside it, **All routes / A / B / C** filters this lens by route. Queued cards usually have no route yet, because the route is chosen when the work starts, so a note counts them while a route is chosen. When a filter hides cards, a count reads `shown / total`. Click a card to open its details beside the list. The open card has a ring.

### The Split pane lens

**Split pane** is for going through many cards quickly. The list and the details of one card stand side by side:

- **Left:** four counts, then a list of statuses and a list of URs. Click one to narrow the list in the middle. The number beside an entry is how many lines you get. **All items** brings everything back, and so does **Clear**.
- **Middle:** one line for each card, in the groups Needs input / Blocked, Building now, Queued next and Done. The bars show the route: one for A, two for B, three for C. A claimed card with an estimate shows `time so far / estimate`. **Compact rows** makes the lines lower.
- **Right:** the details of the selected card, with its facts, checklist and declared files. A part the record does not have is left out.

The details also show the command that fits the card, with a **Copy** button: `do-work clarify` when it waits for you, `do-work catch-up REQ-NNN` while it is built, `do-work run REQ-NNN` when it can start. A card that waits for another request says so and has no command. The checklist only shows ticks. You cannot tick a box on the board.

Click a line, or move with the arrow keys, **Home** and **End**. **Enter** or **Full record** opens the whole record. It takes the place of the details until you close it. When the record is a card with a line in the list, that line is selected. A record without a line, such as a user request, leaves the list as it is. On a smaller window the counts and the two lists on the left make room while the record is open, and a line above the list says what it is narrowed to. On a narrow screen the three parts stand one under the other.

### The UR tracks lens

**UR tracks** shows where each active user request stands. Each one has a track:

- **The header** shows the id, the title, the goal in one line, how many cards wait on you, and how many are done. Click it to fold the track. **Details** opens the user request beside the board.
- **Four stages** hold the cards: Queued, Building, Needs attention and Done. A stage without cards shows a dash. The finished cards are folded behind their count. Click the count to open them.

Click a card to open a line with its details. **Full record** in that line opens the whole record beside the board. Click the card again, or **Close detail**, to close the line.

The selected card also shows its links. A card it depends on is marked `needed by REQ-NNN`, and a card that depends on it is marked `needs REQ-NNN`, also in another track. **Highlight dependencies** makes all other cards paler. On each card, `waits for` names what is not ready yet and `depends on` names what is ready. A card that is being built or is finished waits for nothing, so it shows only `depends on`.

**With blockers only** hides the user requests that have nothing in Needs attention. **Clear** brings them back. The filters change which cards you see. They never change the progress in the header. A card without a user request has no track, and a note under the tracks counts such cards.

### Colours of Triage, Split pane and UR tracks

These three lenses have a **Colours** list, at the end of the line on top or above the list in Split pane:

- **Like the board** follows the light or dark setting of your computer, as the other lenses do. The board starts with it.
- **Warm paper** is light, with a cream ground.
- **Cool light** is light, with a pale blue ground and stronger colours.
- **Dark blue** is dark, with bright colours for the groups.

One choice counts for all three lenses and changes them at once. The rest of the board keeps its colours. Your browser remembers the choice for the next visit. No project file changes.

### The By UR and URs only lenses

**By UR** groups every REQ under its user request and starts with each group's cards visible. **URs only** is the same reading with the cards folded away, for scanning many user requests at once; its groups start collapsed. In both, the group header is a real button that folds its own card grid — several groups can be open or closed at once — and **Details** beside it is a separate button that opens the drawer. Folding is view state only: it lives in the page, resets when the board re-renders or reloads, and never touches the queue.

The By UR header also carries a progress strip for the whole user request. It reads the UR's complete membership across queue, working and archive, so the text filter, the domain and status selects, the Recently done window and the Active/All scope change which cards you see and never change these five figures or their denominators:

- **Grouped REQs** — how many REQs belong to the user request.
- **Active** — time already spent. It sums the spans the board already accepted for finished members (measured from each REQ's FIRST recorded lifecycle stamp, the same rule behind the done card's `wall time …` span) plus the live elapsed time of every member claimed right now, and it ticks with the rest of the board while the page is open.
- **Remaining** — an approximate forecast, always marked with `~`. Each unfinished member contributes its saved `estimate.p50_active_minutes` when it has one, otherwise the Timeline's median for its effort class, and only while the Timeline has enough history to call that median confident. A claimed member spends its estimate down and stops at zero rather than going negative, and every member that stopped at zero is counted, so `~0 min (2 over estimate)` cannot be mistaken for nearly finished work.
- **Successful** — `completed` plus `completed-with-issues`, with the count and the total.
- **Resolved** — successful plus `cancelled`, with the count and the total. A failed REQ counts toward neither percentage.

It says so when it does not know. `at least` means the figure is a floor because something is missing; `N excluded` counts finished members whose span the board refused (a gap over 2h between two consecutive lifecycle stamps, or reversed stamps); `N unmeasured` counts members whose work has ended with no usable span at all, including every cancellation; `N unknown` counts unfinished members whose remaining time cannot be forecast — no saved estimate and no confident fallback, or a claim stamp the board refuses, since how much of that estimate is already spent is exactly what an unreadable stamp hides; `N over estimate` counts unfinished members that have already run past their estimate and now contribute nothing to the forecast; `⚠ clock skew` means a claim is stamped ahead of your clock; and a user request with no members reads `unavailable` rather than dividing by zero. Missing evidence is never counted as zero. The **URs only** reading deliberately shows no strip — it exists to see many user requests at once — so there the header keeps its plain REQ count.

## Badges

| Badge | Meaning |
|-------|---------|
| domain, UR id, `route` | frontmatter, as declared |
| `blocked by …` | the external condition named in `blocked_by` |
| `unblocks N` | how many other REQs this one releases when it lands |
| `overlaps …` | declared write sets could collide — see below |
| `anomaly`, `⚠ future stamp` | broken completion bookkeeping (unresolvable or reversed span), or a timestamp later than now |
| `wall time …` | on a done card: the span from the REQ's earliest lifecycle stamp to `completed_at`; informational, not a workflow state |
| `last activity …` | claimed cards only: the newest of the REQ's lifecycle stamps and the git commits correlated to it (a commit touching its REQ file or run artifacts, a `[REQ-NNN]` subject prefix, or the tip of its live `worktree-agent-REQ-NNN-*` branch once that branch has a commit of its own), with a ticking stopwatch and the phase it fell in; a number that keeps growing means nobody has touched the REQ |
| `reversed stamps` | `completed_at` is earlier than `claimed_at`, so the card refuses to state a duration; use the `anomaly` badge to find the stamp to repair |
| `testing …` | the card carries a testing record |

A long `wall time …` span is not marked as a pause. To see whether a claimed or recently finished REQ sat idle, open its drawer: the **Largest gap between events** row states the longest stretch between two consecutive activity events and the phases on each side, for example `1h 07m (dispatch → builder handback)`. It does not count the open stretch from the last event to now on a claimed card, which the card's `last activity` line already shows. It is an observation, with no threshold. The Durations page's Panel B does apply a threshold: it leaves a REQ out of its day medians when the largest gap between two consecutive lifecycle stamps is over 2h. That rule reads stamps only, while the drawer row also counts commits, and a commit can only shorten a gap — so a REQ that Panel B excludes can show a smaller gap in its drawer.

### Reading the `overlaps` badge

It names the other pending/claimed REQs whose declared `write_set` could touch the same files — an informational heads-up, never a block.

It under-reports, so read it as a floor, not a guarantee:

- **No badge doesn't mean safe.** A REQ that never declared a `write_set` can't overlap anything as far as the board can tell.
- **Globs match one path segment at a time.** `*` never crosses `/`, and `**` is not recursive — it behaves like a single `*`.
- **A malformed pattern matches nothing** in that direction — except that identical text short-circuits, so two REQs declaring the *same* malformed pattern still badge each other.
- **A directory entry never badges a file inside it.** `actions/` and `actions/board.md` don't see each other.

## Card drawer

Clicking a card opens a docked panel: the REQ's frontmatter as labelled rows — status, dependencies, write set and its overlaps, route, timestamps, testing record, file location — above the rendered REQ body. Claim and block rows tick as live timers while the hold is open. REQ and UR ids are links, **Copy** grabs the ticket file with its frontmatter fence byte-for-byte as it sits on disk — so the paste can be saved straight back as a valid REQ or UR — and adds two things to the body so the paste is not a wall of bare numbers: the first mention of each id it cites gains that ticket's title, and a **Referenced requests** list at the end names every id the body mentioned, with its title and status. Code is left alone: a code block (also one inside a blockquote), a code span or a link's text keeps its exact words. Plain quoted prose is treated like other prose and gains titles. The divider drags to resize (double-click resets). Three drawer rows can't come along, because they aren't in the file: **Tree** (which directory it's in), **Overlapping write sets** and **Unblocks** are all worked out while the board is built. Relative times don't carry either — you get the raw stamps they were computed from. If a board was generated by an older version and its source-text bundle is missing, Copy falls back to the rendered text under a `# REQ-042: <title>` heading rather than inventing a frontmatter block.

Opening a **UR** shows the same five progress figures as the By UR header, as labelled rows above the rest — the two surfaces render one rollup, so they cannot disagree. Below them, **REQ ids** lists every grouped REQ as a link. That row starts open, is height-capped so a user request with dozens of members cannot push `input.md` and the body out of the panel, and its label is a button that folds the list away entirely. Folding hides the ids and nothing else; the figures and the body stay put. Like the group folds, this is per-open view state and resets the next time you open the drawer.

## Testing view

Tracks who tested which finished REQ, in four columns: **Ready to test → In testing → Returned with feedback → Tested**. The toolbar also shows the repo root's free disk space, for example `disk: 61.3 GiB free of 177.5 GiB`: amber below 10 GiB, red below 3 GiB, `(at generation)` on a static snapshot, and `not measured` when the platform cannot measure it. The live board measures it on page load and shows that value until you reload. Pick your name in the toolbar or add it — profiles are one bullet each in `do-work/testers.md`, hand-editable. Then use the card buttons: *Start testing*, *Mark tested*, *Return with feedback* (prompts for the note), *Clear*. All but Clear need a tester selected.

Each action writes the record into the REQ's own frontmatter, so `git log` on the REQ file answers "who tested this, and when" — and the main board shows a `testing` badge without you switching views. One board makes its testing writes one at a time, but nothing locks the files against another program: changes land in your working tree for you to review and commit. A static snapshot renders this view read-only.

## Usage

```
do-work-board board
do-work-board static
do-work-board summary
do-work-board cli
do-work-board board
```

The full-suite installer publishes a managed flat recipe surface for board, core, knowledge, and toolbox commands. Run `just --list` for the live inventory. Board shortcuts remain `just run-kanban`, `run-kanban-cli`, `kanban-static`, and `kanban-summary`; `just do-work-update` is canonical, while `just run-do-work-update` remains a compatibility alias over the same transaction.
