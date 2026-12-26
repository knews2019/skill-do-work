---
id: REQ-914
title: 'Board: add a colour setting for the three new views'
status: completed
created_at: 2026-12-26T10:37:22Z
user_request: UR-256
domain: frontend
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: ui-component
related: [REQ-911, REQ-912, REQ-913]
batch: kanban-concept-views
depends_on: [REQ-911, REQ-912, REQ-913]
claimed_at: 2026-12-26T13:00:06Z
route: B
write_set: [docs/product-requirements/kanban-board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/generate_test.go, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, skills/do-work-board/tools/queue-kanban/split_pane_view_test.go, skills/do-work-board/tools/queue-kanban/triage_view_test.go, skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go, skills/do-work-board/tools/queue-kanban/view_colours_test.go, skills/do-work-board/tools/queue-kanban/web/board-controls.js, skills/do-work-board/tools/queue-kanban/web/board-detail.js, skills/do-work-board/tools/queue-kanban/web/board-split-pane.js, skills/do-work-board/tools/queue-kanban/web/board-triage.js, skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js, skills/do-work-board/tools/queue-kanban/web/board-view-colours.js, skills/do-work-board/tools/queue-kanban/web/board.css, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/template.html]
estimate:
  p50_active_minutes: 60
  confidence: medium
  calculated_at: 2026-12-26T13:00:51Z
  basis:
    - Route B
    - 18-file write set
    - 2 new files
    - 10 acceptance criteria
    - browser evidence
    - cross-route regression gates
    - full-suite verification
dispatch_at: 2026-12-26T13:00:53Z
builder_handback_at: 2026-12-26T13:14:26Z
integration_at: 2026-12-26T13:14:27Z
review_at: 2026-12-26T13:28:05Z
remediation_at: 2026-12-26T13:29:30Z
re_review_at: 2026-12-26T13:37:30Z
commit: ad99dbd290508196e6f4675d843166e1a0928b07
heavy_verified_at: 2026-12-26T13:40:04Z
heavy_verified_revision: b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c
completed_at: 2026-12-26T13:40:33Z
release_at: 2026-12-26T13:40:33Z
---
# Board: add a colour setting for the three new views
## What
Add a colour setting for the three new views (Triage, Split pane and UR tracks). The builder tries colour sets on the finished views, picks the default that works best, and lets the user change it on the board.

## Why
Each concept has its own colours: warm light, dark, and cool light. Today's board follows the light or dark setting of the computer. The user does not want one fixed answer: "experiment with colors use what you think it makes more sense, have it configurable".

## Detailed Requirements
- Try at least two sets on each new view with the real queue: the board's own colours, and the colours of its concept.
- Choose the default yourself. Write the reason and what was tried in `## Decisions`, with screenshots.
- A small control on the board changes the colours at once, without a reload. It shows only in the new views.
- Offer at least the board's own colours and the colours of the concepts.
- The browser remembers the choice, as it does for the drawer width. The board still works when the browser refuses to store it.
- The control works on the live board and in the static snapshot.

## Red-Green Proof
**RED prompt/case:** Open the Triage view, look for a way to change its colours, choose the concept colours, and reload the page.

**Why RED now:** There is no colour setting. The board only follows the light or dark setting of the computer.

**GREEN when:** The choice changes the colours of the new views at once and is still active after the reload. Columns looks the same before and after.

**Validation:** Inferred during capture

## Constraints
- Each set must be readable with the computer in light and in dark mode. Text has a contrast of at least 4.5:1.
- A status keeps its meaning in every set, and colour is never the only sign for it.
- The current views and pages keep today's colours, whatever the setting says.
- The setting lives in the browser, not in a project file, because the board may not write one.
- Batch: add only. Columns, By UR and URs only, and every other page, keep their look, controls, links and behaviour. Columns stays the view that opens first.
- Batch: the concept pages hold invented sample data. The new views show the real queue, and never a value the record does not have.
- Batch: statuses go to the same groups as in the four columns, so two views never disagree about a card. The group names may follow the concept.
- Batch: the board stays a viewer. No new view writes a project file or a status ("The tool writes project files in exactly three places" in `docs/product-requirements/kanban-board.md`).
- Batch: the live board and the static snapshot show the same views. The snapshot still opens from disk with no network, and `index.html` stays under 1 MiB.
- Batch: the shared text, domain and status filters, the Recently done window and the live timers work in each new view.
- Batch: before the view is called done, look at the built board with this repository's real queue and with a small, an empty and a filtered queue, in light and in dark, at a wide and a narrow width. Earlier board layouts built from a picture of one state needed two more rounds.
- Batch: write the new rules into `docs/product-requirements/kanban-board.md`, and update the board guide, in the same commit.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-911, REQ-912 and REQ-913 (the three new views) first: the experiment needs the finished views.

## Builder Guidance
The user gave the choice of colours to the builder, so do not ask about it again. Firm: it can be changed on the board. Free: the number of sets, their names, the default, and whether one choice covers all three views or each view has its own.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` (10,000 tokens): its area matches (views, scroll and sticky layout), but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it for `mockup-every-state-before-build`, `hidden-panel-listener-guard`, `wrapping-flex-item-base-width` and `measure-the-css-you-reason-about`.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches (UI and browser behaviour), but for the same reason it does not fit. Search it for `paired-predicate-drift`.

## Assets
- `do-work/user-requests/UR-256/assets/REQ-911-screenshot-1-three-kanban-concepts.png`: The Tinka board "Kanban UI — Round 1 alternatives" with three clickable layouts side by side. Left, "Calm Editorial Triage": cream page, "Needs you" column with a question and a Resolve button, "Active & Up Next" with step pills, "Shipped today". Gains: blockers pinned left, calm reading. Cost: the slide-over drawer covers the right rail. Middle, "Command Center Split-Pane": dark page, four count tiles, status and UR lists, dense list, open details with a Copy button. Gains: no horizontal scroll, compact mode. Cost: denser, less room for long previews. Right, "UR Story-Track Swimlanes": cool light page, one track per UR with a progress bar and four stages, "depends on" tags. Gains: URs stay first-class, dependencies highlighted. Cost: grows long with more than 4 to 5 active URs.
- `design/prototypes/kanban/`: the three clickable concepts, with their colour variables at the top of each file.

## Full Context
See `do-work/user-requests/UR-256/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** see hand-back
- [x] **[APPLY]:** see hand-back
- [x] **[UNIFY]:** see hand-back

*Source: "given the concept can you add it to the dashboard?", "do not replace the current view, just add new views", "experiment with colors use what you think it makes more sense, have it configurable"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and the user left the choice of colours to the builder. The three views already take every colour from one block of variables. The open part is the experiment itself, so exploration ran and a separate plan did not.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- **Where the colours are.** `.reading-palette` in `web/board.css` (line 1686) maps 32 `--view-*` variables to the board's own colours, with a second block for a light computer. The three hosts in `web/template.html` carry this class. A colour set is one more block of values.
- **The ground behind a view.** Triage and UR tracks put text straight on the ground of the board, which belongs to the page and not to the palette. A light set on a dark computer would put dark text on a dark ground. `--view-ground` exists, so the set has to paint the ground of the view too.
- **Other values inside the views.** `.reading-palette` also holds the heading font. Native parts such as scrollbars follow `color-scheme`, so a fixed light or dark set has to name it on its host.
- **Parts that the views borrow.** Links to other requests, the "invalid" mark and the status words come from the drawer's styles (`.ticket-link-title`, `.detail-dep-status`, `.status-invalid-flag`) and use the board's colours directly.
- **What stays outside.** The top bar, the Verify strip, the notes and the drawer belong to the whole board and keep today's colours.
- **Storing a choice.** `web/board-detail.js:829` and `web/board-cards.js:876` show the pattern: `localStorage` in a try block, and a refusal loses only the memory.
- **Where a control can stand.** The top bar must not get higher, and older views must not change. The three views have different frames, so the control needs one owner that all three show.
- **Contrast.** `assertReadableContrast` in the view tests measures the text of a host at 4.5:1 and can run once for each set.
- **Review points from REQ-913 that belong here.** N1: `makeHoldReasonLines` in `web/board-triage.js:281` shows "Blocked by" on a cancelled card with a left-over `blocked_by`. N2: the Copy button is missing in the scroll margin list at `web/board.css:3285`.

*Explored by the orchestrator*

## Scope

**Files I will touch**:
- `skills/do-work-board/tools/queue-kanban/web/board-view-colours.js` (new): the control, the stored choice and how it reaches the three views
- `skills/do-work-board/tools/queue-kanban/web/board.css`, `skills/do-work-board/tools/queue-kanban/web/template.html` (modify): the colour sets and the control
- `skills/do-work-board/tools/queue-kanban/web/board.js`, `skills/do-work-board/tools/queue-kanban/web/board-controls.js`, `skills/do-work-board/tools/queue-kanban/generate.go` (modify): start of the setting, when the control shows, the script list
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js`, `skills/do-work-board/tools/queue-kanban/web/board-split-pane.js`, `skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js`, `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modify): parts that still use a board colour directly, and the open review point N1
- `skills/do-work-board/tools/queue-kanban/view_colours_test.go`, `skills/do-work-board/tools/queue-kanban/generate_test.go`, `skills/do-work-board/tools/queue-kanban/triage_view_test.go`, `skills/do-work-board/tools/queue-kanban/split_pane_view_test.go`, `skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go` (new and modify): tests for the setting, contrast in every set, and N1
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modify), `docs/product-requirements/kanban-board.md`, `skills/do-work-board/docs/board-guide.md` (modify): rules and guide

**Files I will NOT touch:** `VERSION`, both changelogs and other release files (the orchestrator writes the release), the board's own colour tokens in `:root`, Columns, By UR, URs only, the Timeline, Durations, Activity, Calendar and Testing pages, and the concept pages.

**Acceptance criteria (restated from REQ):**
- [ ] At least two sets were tried on each new view with the real queue: the board's own colours and the colours of its concept
- [ ] The default is chosen by the builder, with the reason and screenshots in Decisions
- [ ] A small control changes the colours at once, without a reload, and shows only in the three new views
- [ ] At least the board's own colours and the colours of the concepts are offered
- [ ] The browser remembers the choice, and the board works when the browser refuses to store it
- [ ] The control works on the live board and in the static snapshot
- [ ] Each set is readable with the computer in light and in dark mode, with text contrast of at least 4.5:1
- [ ] A status keeps its meaning in every set, and colour is never the only sign
- [ ] The current views and pages keep today's colours, whatever the setting says
- [ ] The setting is stored in the browser only, never in a project file

## Implementation Summary

**Files changed:**
- `docs/product-requirements/kanban-board.md` (modified)
- `skills/do-work-board/docs/board-guide.md` (modified)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modified)
- `skills/do-work-board/tools/queue-kanban/split_pane_view_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/triage_view_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/view_colours_test.go` (new)
- `skills/do-work-board/tools/queue-kanban/web/board-split-pane.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-view-colours.js` (new)
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modified)
- `skills/do-work-board/tools/queue-kanban/web/template.html` (modified)

**What was done:** Triage, Split pane and UR tracks have a Colours list with four sets: Like the board, Warm paper, Cool light and Dark blue. The change shows at once, and the browser remembers it. The default is Like the board. The older views keep their colours. The open review points N1 and N2 of UR tracks are fixed too. A repair round made UR tracks say "waits for" only on cards that wait, and keeps the Colours list right after the browser's Back.

## Decisions

- **D-01. The default is "Like the board".**
It follows the light or dark setting of the computer. There is no edge between the view and the page, and the tone does not jump when the user changes from Columns to a new view. What needs the user is read first, and the four groups are easy to tell apart, with 30 cards and with one.
- Tried: all four sets, on all three views, real queue, light and dark computer, and a queue with one card.
- Lost: Warm paper lifts the cards best, but clashes a little with the cool grey top bar and glares on a dark computer. Cool light is almost the board's own light look with stronger colours, so it gains little, and it glares in the dark too. Dark blue separates the groups best, but on a light computer it is a dark block under a light bar.
- Value: the views fit the rest of the board on every computer, without any setting.
- Risk: the first look is less special than the concepts, and a user may not notice the "Colours" list.
- Undo: change `defaultViewColours` in `web/board-view-colours.js`.
- Pictures: `REQ-914-compare-triage.jpg`, `REQ-914-compare-split-pane.jpg` and `REQ-914-compare-ur-tracks.jpg` in the assets folder of UR-256.

- **D-02. Four sets, and no "each view in its own concept colours".** I tried it. Changing the view jumps from light to dark and back to light, and at least one view always differs from the page.
- Value: a short list where one choice means one look.
- Risk: a user who wants warm Triage and dark Split pane must change the list each time.
- Picture: `REQ-914-own-colours-for-each-view.jpg` in the assets folder of UR-256.

- **D-03. The control is a native select with the label "Colours", inside each view.** It is not in the top bar, so the bar cannot grow and older views cannot change. In Split pane it stands in the bar above the list.
- Value: it works from the keyboard and always shows the active set.
- Risk: it takes some room in the control line of each view.

- **D-04. A fixed set fills the whole board area below the strips,** to both sides of the page. A coloured box with a margin looked like a hole in the page.
- Value: one clean straight edge.
- Risk: on a computer with the opposite theme the edge is still a strong change of tone.

- **D-05. The Split pane hint is shorter when the list is narrower than 730 px** ("Enter opens"), so the control fits on the same line. Below 600 px the bar wraps.
- Value: the list keeps its height.
- Risk: the short hint says less.

- **D-06.** The "invalid" mark and the text of an unknown status use the strong text colour in the three views. The first measured 3.90 to 4.41:1, the second 4.497:1.

- **D-07.** N2 covers every link and button of the detail line, not only Copy. With only Copy in the list, the others still stopped under the stage line.

- **D-08.** N1: no reasons on `claimed`, `completed`, `completed-with-issues` and `cancelled`. `pending` ignores a left-over `blocked_by`, but keeps "Waits for" and "Kept for". Every other status keeps every reason.

## Discovered Tasks

All out of scope and not changed:

- [impact-user-visible] The Verify strip is wider than a narrow board. The page scrolls sideways at 420 px, and at 1024 px with the drawer open, and "Show" covers text there. Already seen in REQ-913. → report only
- [impact-user-visible] In the drawer, a status beside a long dependency title breaks inside the word ("claime / d"). Already seen in REQ-913. → report only
- [impact-user-visible] The "invalid" mark in Columns and in the drawer uses the same red on the same tint that was under 4.5:1 in the new views. Concluded from the shared style, not measured there. → report only
- [impact-negligible] On a computer that always shows scrollbars, the page scrollbar keeps the computer's theme beside a fixed set. → report only

## Qualification

- **Files:** 14 files changed in `d1222a72b..ad99dbd29` by the build and one more by the repair, all inside the declared scope. Three declared files stayed untouched because the setting needs no hook there: `web/board.js`, `web/board-controls.js` and `web/board-detail.js`.
- **Substance:** the orchestrator read the whole diff. A set is one block of values for the `--view-*` names, and no layout rule exists twice. The choice is stored in the browser only.
- **Requirements:** each acceptance line has a test or a looked-at picture. The orchestrator looked at all four sets on Triage and UR tracks, on a light and on a dark computer.

## Remediation

**First attempt** (`d0aaa2568`): the colour setting met every criterion. Two points failed: UR tracks still said "waits for" on claimed, finished and cancelled cards (F1), and after the browser's Back the Colours list could name another set than the one shown (F2).

**Repair** (`ad99dbd29`, commits `ccd9469d4` failing tests, `62b24db81`, made by the orchestrator): "waits for" shows only on cards that wait, and the lists no longer take an old value from the browser.

**Fix check:** F1 and F2 are fixed. Nothing that blocks remains.

## Testing

**Tests run:**
- Repository gate on the merged tree after the repair: `bash _dev/tests/maintainer-verify.sh` (exit 0, 157 s). It also passed on the first merge (140 s).
- Focused: `go -C skills/do-work-board/tools/queue-kanban test ./...` (exit 0)
- On the builder branch before the repair: Node lane (88 tests) and browser lane with Chrome (48 tests), both exit 0

**Result:** ✓ All passing

**Red-green validation:** (failing tests are commits `b2594c9a2` and `ccd9469d4`, before the code)
- `TestBrowserBehaviorViewColoursChangeOnlyTheNewViewsAndStay`: ✗ no control on the page → ✓ after. This is the captured RED/GREEN case: the choice changes the new views at once, stays after a reload, and Columns looks the same.
- The same test: ✗ "after Back the list names "warm-paper", but the view has "board"" → ✓ after the repair
- `TestBrowserBehaviorOnlyWaitingCardsSayWhyTheyWait`: ✗ a cancelled card held by "Blocked by: the key" → ✓ after, and ✗ "↳ waits for REQ-700" on a finished card → ✓ after the repair
- `TestJavaScriptBehaviorStoredViewColoursFallBackToTheDefault`: ✗ before → ✓ after

**New tests added:** `view_colours_test.go`

**Existing tests updated:** `generate_test.go` for the new script, and the contrast tests of the three views, which now run once for each colour set.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

**Overall: 95%** | second review after the repair

| Dimension | Score |
|-----------|-------|
| Requirements | 97% |
| Code Quality | 95% |
| Test Adequacy | 91% |
| Scope | 97% |
| Risk | Low |
| Acceptance | Pass |

**First review:** Request changes for F1 and F2. Both are fixed, see `## Remediation`. The fix check approves.

**Important findings:** None

**Minor findings:**
- F3 `web/board.css:1830`: a fixed set moves the view down by 18 px when a strip stands above it. `impact-negligible` → report only
- N1 `view_colours_test.go:283`: the test for Back reads only the list in Triage, not all three. `impact-negligible` → report only
- N2 `web/board-ur-tracks.js:340`: a dependency that a record names twice shows twice. `impact-negligible` → report only

**Acceptance:** Pass. Lowest measured text contrast 4.67:1, over all sets, views and card states. The older views and pages are equal to the base with every set stored. The choice survives a reload on the static page and on the live server, and the board works when the browser refuses to store it.
**Restatement sweep:** the rule for hold reasons was redefined. Rules, guide and the three views agree.
**Suggested testing:** Safari and Firefox, a screen reader, a colour-blind reader.
**Follow-ups created:** None (report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked:** The three views had their colours in one block from the start, so a set is only one more block of values. One picture with all sets on a light and on a dark computer made the choice of the default easy.
**What didn't:** The rule "which cards wait" was repaired three times in three requests, each time in one view only. It holds now because one function, `isWaitingStatus`, answers it for all views.
**Worth knowing:** A browser puts the old value back into a form field after Back, after the script has run. A list that mirrors a stored setting needs `autocomplete="off"`. A fixed colour set must paint its own ground, because the page behind it follows the computer.

## Orientation

The three new lenses have a Colours list with four sets, and the browser remembers the choice. It lives in the queue-kanban tool. [MAP CHANGED] `web/board-view-colours.js` is a new script of the board, and the colour sets are the `--view-*` blocks in `web/board.css`. `prime-do-kanban.md` describes both.

## Heavy Verification Plan

- Base revision: `d1222a72be9a091d94dcfbc88e5b9880e7600cd5`
- Target revision: `ad99dbd290508196e6f4675d843166e1a0928b07`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 13 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 13 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 14 changed paths, first: skills/do-work-board/docs/board-guide.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `ad99dbd290508196e6f4675d843166e1a0928b07`
- **Execution revision:** `b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 62 s, 48 tests in Chrome, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 45 s, disposition `executed` (reason `fingerprint_uncertain`).

One run covers REQ-911 to REQ-914, because all four were merged before it.
