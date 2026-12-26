---
id: REQ-911
title: 'Board: add a Triage view that puts what waits on the user first'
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
related: [REQ-912, REQ-913, REQ-914]
batch: kanban-concept-views
claimed_at: 2026-12-26T10:39:39Z
route: B
write_set: [skills/do-work-board/tools/queue-kanban/web/board-triage.js, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/board-controls.js, skills/do-work-board/tools/queue-kanban/web/board-filters.js, skills/do-work-board/tools/queue-kanban/web/board-cards.js, skills/do-work-board/tools/queue-kanban/web/board-testing.js, skills/do-work-board/tools/queue-kanban/web/board-clipboard.js, skills/do-work-board/tools/queue-kanban/web/board.css, skills/do-work-board/tools/queue-kanban/web/template.html, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/model.go, skills/do-work-board/tools/queue-kanban/request_brief.go, 'skills/do-work-board/tools/queue-kanban/*_test.go', skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, docs/product-requirements/kanban-board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/actions/board.md]
estimate:
  p50_active_minutes: 65
  confidence: medium
  calculated_at: 2026-12-26T10:40:32Z
  basis:
    - Route B
    - 17-file write set
    - 3 new files
    - 2 subsystems involved
    - 11 acceptance criteria
    - browser evidence
    - cross-route regression gates
    - full-suite verification
dispatch_at: 2026-12-26T10:41:51Z
builder_handback_at: 2026-12-26T11:03:05Z
integration_at: 2026-12-26T11:03:16Z
review_at: 2026-12-26T11:13:15Z
commit: 48acac894b9a0e7d425e17f7f3574acab9a1259b
heavy_verified_at: 2026-12-26T13:40:04Z
heavy_verified_revision: b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c
completed_at: 2026-12-26T13:40:23Z
release_at: 2026-12-26T13:40:23Z
---
# Board: add a Triage view that puts what waits on the user first
## What
Add a new reading of the Board page, called Triage. It follows the concept "Calm Editorial Triage". What waits on the user stands on the left, work in progress and next work in the middle, and finished work is quiet on the right. The current views stay as they are.

## Why
The user liked the concept and wants it on the real board, next to the current views. In Triage the first thing to see is the question or the blocked card that stops work.

## Detailed Requirements
- Offer Triage beside Columns, By UR and URs only, with its own link such as `#board/triage`. Build the switch so that REQ-912 and REQ-913 (Split pane and UR tracks) only add their own entry.
- A summary line shows four counts: waiting on you, building now, queued next, and done in the chosen window.
- Left, "Needs you": every card of the Needs input · Blocked column. A card with an open question shows the question on the card.
- Middle, "Active & Up Next": first Building now (claimed), then Queued next (pending). Ready, Waiting and Earmarked stay recognisable inside Queued next.
- Right: the cards of the Recently done window, without the summary text. The heading names the window. "Shipped today" in the concept is only right for 24h.
- A card shows its id, UR, route, status, title, a short summary when the record has one, its domain and its time.
- A claimed card shows the steps of the work and marks where it is now. The concept shows Plan, Build, Test and Review. Use the phases that the record really has.
- A route filter: all routes, A, B, C.
- Clicking a card opens the existing docked drawer, so the right column stays usable.

## Red-Green Proof
**RED prompt/case:** Open the board of a queue with one `pending-answers`, one claimed, one pending and one finished REQ at `#board/triage`.

**Why RED now:** The board does not know that link and shows Columns. No view puts the waiting question first.

**GREEN when:** The Triage view opens. The `pending-answers` card is on the left with its question, the claimed and the pending card are in the middle in that order, and the finished one is on the right. The four counts match. `#board`, `#board/by-ur` and `#board/urs-only` still open the same views as before.

**Validation:** Inferred during capture

## Constraints
- The concept has an answer box with a Resolve button. The board may not write answers. Show the question with its recommended answer, and a Copy button for the command that answers it (`do-work clarify`).
- The concept's "Group by UR" switch is already the By UR view, so do not build it twice.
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
None. REQ-912, REQ-913 and REQ-914 build on the view switch from this REQ.

## Builder Guidance
Firm: a new view beside the current ones, with the layout of the concept. Free: the exact name, where the view switch sits, spacing, and how the real data is shortened. Use the board's colour variables, because REQ-914 (colour setting) adds the choice of colours later.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` (10,000 tokens): its area matches (views, scroll and sticky layout), but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it for `mockup-every-state-before-build`, `hidden-panel-listener-guard`, `wrapping-flex-item-base-width` and `measure-the-css-you-reason-about`.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches (UI and browser behaviour), but for the same reason it does not fit. Search it for `paired-predicate-drift`.

## Assets
- `do-work/user-requests/UR-256/assets/REQ-911-screenshot-1-three-kanban-concepts.png`: The Tinka board "Kanban UI — Round 1 alternatives" with three clickable layouts side by side. Left, "Calm Editorial Triage": cream page, "Needs you" column with a question and a Resolve button, "Active & Up Next" with step pills, "Shipped today". Gains: blockers pinned left, calm reading. Cost: the slide-over drawer covers the right rail. Middle, "Command Center Split-Pane": dark page, four count tiles, status and UR lists, dense list, open details with a Copy button. Gains: no horizontal scroll, compact mode. Cost: denser, less room for long previews. Right, "UR Story-Track Swimlanes": cool light page, one track per UR with a progress bar and four stages, "depends on" tags. Gains: URs stay first-class, dependencies highlighted. Cost: grows long with more than 4 to 5 active URs.
- `design/prototypes/kanban/option-a-editorial-v01.html`: the clickable concept for this REQ (on the left in the picture). It is the guide for layout and controls. Its data is invented.

## Full Context
See `do-work/user-requests/UR-256/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Failing tests first. Then one table of readings with one shared redraw, two small page fields from Go, and the view as a static frame that a script fills from `boardData.columns`.
- [x] **[APPLY]:** As planned. Two things changed on the way. The brief now comes from the parse that also renders the body, because an existing test allows two parses for each body and my first version made a third. Colours and spacing were corrected after looking at screenshots.
- [x] **[UNIFY]:** `git diff --stat 063ed312a..HEAD`: 20 files, 1639 insertions, 83 deletions, all in scope. Every check below ran on the head commit's tree: - `go -C skills/do-work-board/tools/queue-kanban test ./...`: ok, 15.2 s - `maintainer-verify.sh --heavy-lane queue-kanban-javascript`: exit 0, 85 tests - `maintainer-verify.sh --heavy-lane queue-kanban-browser` with Chrome: exit 0, 41 tests - `gofmt -l`: no output. `go vet ./...`: exit 0 - `shipped-package-reference-contract.sh`: PASS. `audit-lockins.sh`: passed - The full repository gate was not run, as the brief says.

*Source: "given the concept can you add it to the dashboard?", "do not replace the current view, just add new views", "experiment with colors use what you think it makes more sense, have it configurable"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and has a clickable concept. The places to change had to be found in the board code, so exploration ran and a separate plan did not.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- **View switch.** The Lens group in `web/template.html` (line 118 on) and `web/board-controls.js` (`applyLensSelection`, `applyLens`, `boardStateFromFragment`, `boardFragmentFromState`, `applyBoardStateSelection`) know two values: `flat` and `user-request`. URs only is `user-request` plus a fold.
- **Copies of one rule.** Four places each decide by themselves whether the By UR view must be drawn again: `board-cards.js:559` (time window), `board-filters.js:175` and `:195` (filters), `board-testing.js:344` (testing change), `board-controls.js:376` (Active / All). Three more views would multiply these copies. One shared "draw the active reading again" function, fed by a small table of readings, is the simple form.
- **Script order.** `boardJavaScriptFragmentPaths` in `generate.go` is the only manifest. Each new `web/*.js` file goes there. Function declarations are hoisted inside the one closure, so the order matters only for top-level code.
- **Columns.** `boardData.columns` already has `needsInputOrBlocked`, `claimed`, `pendingReady`, `pendingWaiting`, `pendingEarmarked`. `recentlyDoneIds(windowHours)` gives the finished cards. Triage reuses these and never sorts statuses itself.
- **Missing data.** The page has `bodyHtml` for the drawer, but no short summary and no open question as fields. Go must read them from the Markdown body: the first paragraph of `## What`, and the first open `- [ ]` item of `## Open Questions` with its `Recommended:` line. `render.go:31` documents this question format. A fenced or quoted example in a body is not a question.
- **Phases.** `phaseBreakdown` holds the observed phases in pipeline order: claim, planning, dispatch, builder handback, integration, review, remediation, re-review, completion, release. There is no "test" stamp.
- **Drawer.** Any element with `data-detail-kind` and `data-detail-id` opens the docked drawer. Nothing new is needed for the click.
- **Timers.** `refreshTickingSurfaces` in `board-core.js` updates every node that the shared time helpers made.
- **Copy.** `board-clipboard.js` owns the clipboard and its feedback.
- **Tests that pin the current state.** `TestGenerateOffersThreeLensButtons` (generate_test.go), the fragment tests in `javascript_behavior_d_test.go` from line 1448, `TestBrowserBehaviorTopBarStaysInsideTheViewport`, `TestBoardJavaScriptAssemblyStructure`.
- **Rules to extend.** `docs/product-requirements/kanban-board.md`: "Three readings of the board" and "Each page and lens has a link". `board-guide.md:25-29`.
- **Size.** `index.html` is 587 KB now. The limit is 1 MiB.

*Explored by the orchestrator*

## Scope

**Files I will touch**:
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js` (new): draws the Triage view
- `skills/do-work-board/tools/queue-kanban/web/board.js`, `skills/do-work-board/tools/queue-kanban/web/board-controls.js`, `skills/do-work-board/tools/queue-kanban/web/board-filters.js`, `skills/do-work-board/tools/queue-kanban/web/board-cards.js`, `skills/do-work-board/tools/queue-kanban/web/board-testing.js` (modify): one table of readings and one shared redraw
- `skills/do-work-board/tools/queue-kanban/web/board-clipboard.js` (modify): copy a command, when the existing helper needs it
- `skills/do-work-board/tools/queue-kanban/web/template.html`, `skills/do-work-board/tools/queue-kanban/web/board.css` (modify): the button, the panel and its styles
- `skills/do-work-board/tools/queue-kanban/request_brief.go` (new), `skills/do-work-board/tools/queue-kanban/generate.go`, `skills/do-work-board/tools/queue-kanban/model.go` (modify): the short summary and the open question for the page
- `skills/do-work-board/tools/queue-kanban/generate_test.go`, `skills/do-work-board/tools/queue-kanban/javascript_behavior_b_test.go`, `skills/do-work-board/tools/queue-kanban/javascript_behavior_c_test.go`, `skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go`, `skills/do-work-board/tools/queue-kanban/request_brief_test.go`, `skills/do-work-board/tools/queue-kanban/triage_view_test.go` (new and modify): tests for the new fields, the view, its link and its layout
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modify), `docs/product-requirements/kanban-board.md`, `skills/do-work-board/docs/board-guide.md`, `skills/do-work-board/actions/board.md` (modify): rules and guide

**Files I will NOT touch:** `VERSION`, both changelogs and other release files (the orchestrator writes the release), `web/board-detail.js`, the Timeline, Durations, Activity, Calendar and Testing pages, and the concept pages.

**Acceptance criteria (restated from REQ):**
- [ ] Triage is offered beside Columns, By UR and URs only, and `#board/triage` opens it
- [ ] Four counts: waiting on you, building now, queued next, done in the window
- [ ] Left: every Needs input · Blocked card, with its open question, the recommended answer and a Copy button for the answer command
- [ ] Middle: Building now, then Queued next with Ready, Waiting and Earmarked still visible as groups
- [ ] Right: the Recently done window, quiet, and named after the window
- [ ] Cards show id, UR, route, status, title, a short summary when there is one, domain and time
- [ ] Claimed cards show observed steps and where the work is now
- [ ] Route filter: all, A, B, C
- [ ] A click opens the existing drawer, and the right column stays usable
- [ ] Current views, links and the first view are unchanged
- [ ] Works live and static, with filters, time window and timers, empty and full, light and dark, wide and narrow

## Implementation Summary

**Files changed:**
- `docs/product-requirements/kanban-board.md` (modified)
- `skills/do-work-board/docs/board-guide.md` (modified)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_b_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_c_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modified)
- `skills/do-work-board/tools/queue-kanban/request_brief.go` (new)
- `skills/do-work-board/tools/queue-kanban/request_brief_test.go` (new)
- `skills/do-work-board/tools/queue-kanban/triage_view_test.go` (new)
- `skills/do-work-board/tools/queue-kanban/web/board-cards.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-clipboard.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-controls.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-filters.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-testing.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js` (new)
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/template.html` (modified)

**What was done:** The Board page has a new reading, Triage, at `#board/triage`. It puts waiting work first, then current and next work, then finished work. All readings now come from one table and share one redraw. Go adds a short summary and the first open question of each request to the page data.

## Decisions

- **D-01** The steps are Prepare, Build, Merge and Review, not the concept's Plan, Build, Test and Review.
  - Value: every step comes from a recorded time.
  - Risk: a reader who knows the concept may miss Test. No stamp records a test.
- **D-02** A step that was passed without a stamp of its own is drawn without a check mark and reads "not recorded" to a screen reader.
  - Value: a guess never looks like a fact.
  - Risk: a sighted reader gets no words for it.
- **D-03** The status words stay as in the record (`pending-answers`, `claimed`).
  - Value: the word on the card is the word in the file and in the status filter.
  - Risk: less friendly than the concept's words.
- **D-04** The route filter stands in the summary line of the view, not in the top bar. While it is set, a note counts queued cards that have no route yet.
  - Value: it is clear that it filters only Triage, and an empty queue is explained.
  - Risk: on the real queue today, routes A, B and C hide all 33 queued cards.
- **D-05** The Copy command shows only on `pending-answers` cards. Blocked and failed cards show their reason.
  - Value: the command appears only where it helps.
  - Risk: a blocked card offers no next step beyond its reason.
- **D-06** Needs you stays in place while the page scrolls at wide widths. With a narrow board or the drawer open, Done moves under Needs you, and below that width all is one column.
  - Value: the open question stays in sight next to a long queue.
  - Risk: a long Needs you list scrolls inside its own box.
- **D-07** The Triage frame is static HTML and only the lists are filled by script. All its colours are `--view-*` variables on `.reading-palette`, ready for REQ-914.
- **D-08** Two browser tests instead of the one the brief asked for. The second pins text contrast, which failed once during the build (4.45:1 on the needs count).

## Discovered Tasks

- `impact-user-visible`, already in the base: at 420 px the board is wider than its window (470 px of content in 405 px, the same in the base and in the new build). In the pictures the Verify strip's text runs under its Show button and past the edge, and the page buttons in the top bar are cut off. → report only
- `impact-user-visible`: a card has no "selected" mark while its details are open. The place that knows the open card is `web/board-detail.js`, outside this scope. REQ-912 (Split pane) will probably need it. → report only

## Qualification

- **Files:** 20 files changed in `17e87f7e5..48acac894`, all inside the declared scope. Two declared files stayed untouched because nothing there needed a change: `model.go` and `actions/board.md`.
- **Substance:** the orchestrator read the diff of every script file and of `request_brief.go`. The groups come from `boardData.columns`, so Triage and Columns cannot disagree about a card. No record text enters the page as HTML.
- **Requirements:** each acceptance line has a test or a looked-at picture in the hand-back. The orchestrator looked at the small project in light and at the real queue in dark.
- **Judged deviation:** the concept's Test step is missing because the record has no such time (D-01).

## Testing

**Tests run:**
- Repository gate on the merged tree: `bash _dev/tests/maintainer-verify.sh` (exit 0, 136 s, do-work-cli 1,255 tests, slowest file 24.6 s)
- Focused: `go -C skills/do-work-board/tools/queue-kanban test ./...` (exit 0)
- On the builder branch: Node lane (85 tests) and browser lane with Chrome (41 tests), both exit 0

**Result:** ✓ All passing

**Red-green validation:** (failing tests are commit `1ad08b930`, before the code)
- `TestBrowserBehaviorTriageViewPutsWaitingWorkFirst`: ✗ "waited 45s for the triage button and it never became true" → ✓ after. This is the captured RED/GREEN case.
- `TestRequestBriefQuestionIsTheFirstOpenOne`: ✗ "the open question is missing from the payload" → ✓ after
- `TestJavaScriptBehaviorSharedRedrawReachesEveryBoardReading`, `TestJavaScriptBehaviorTriageStepsComeFromTheRecord`, `TestGenerateOffersEveryBoardReading`, `TestBrowserBehaviorTriageTextKeepsReadableContrast`: ✗ before → ✓ after

**New tests added:** `request_brief_test.go`, `triage_view_test.go`

**Existing tests updated:** `generate_test.go` and `javascript_behavior_b/c/d_test.go` follow the table of readings and the shared redraw. Their expectations about the old views did not change.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

**Overall: 93%** | 2026-12-26T11:10:00Z

| Dimension | Score |
|-----------|-------|
| Requirements | 97% |
| Code Quality | 93% |
| Test Adequacy | 86% |
| Scope | 98% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None

**Minor findings:**
- `web/board-triage.js:253`: a request that is built a second time keeps its old stamps, so its card can say Merge while a builder works. The record cannot tell the difference. `impact-user-visible` → report only
- `web/board.css:1766`: the sticky Needs you box assumes a top bar of two rows. At 1160 to 1260 px it ends 40 px below the window. `impact-user-visible` → report only (passed to the REQ-912 builder, who needs the same height)
- `web/board.css:2143`: with the drawer open, Done stands under the whole Needs you list, so it is far down when many cards wait. `impact-user-visible` → report only
- `web/template.html:137`: the fourth button adds a row to the top bar at 1040 to 1100 px. `impact-user-visible` → report only (passed to the REQ-912 builder)
- `triage_view_test.go`: no test for the small card parts and for the hold texts. Checked by eye. `impact-negligible` → report only
- (Nit) two comments still count three lens buttons, the small "invalid" mark has contrast below 4.5, the Copy button wraps at 1440 px, step text is clipped at 320 px. `impact-negligible` → report only

**Acceptance:** Pass. The reviewer built base and head, tried 26 awkward records, real mouse and keyboard input and the live server, and compared the old views pixel by pixel.
**Restatement sweep:** the set of lenses, their redraw rule and the link list were redefined. Rules, guide and prime agree.
**Suggested testing:** a real phone, a screen reader, another browser.
**Follow-ups created:** None (report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked:** One table of readings replaced four copies of "draw the By UR view again". The next views need one entry each.
**What didn't:** A first version parsed each request body a third time, and an existing test caught it. The brief now comes from the same parse as the drawer text.
**Worth knowing:** Lifecycle stamps never change once written, so the steps on a card describe the first attempt of a request that is built twice. The height of the top bar changes with the window width, so a fixed offset for a sticky box is wrong at some widths.

## Orientation

The Board page has a new lens, Triage (`#board/triage`): what waits on the user first, then current and next work, then finished work. It lives in the queue-kanban tool. [MAP CHANGED] All readings of the Board page now come from the table `boardReadings` in `web/board.js`, and `request_brief.go` adds a summary and the first open question to the page data. `prime-do-kanban.md` describes both.

## Heavy Verification Plan

- Base revision: `17e87f7e5327061654d0c74fa5458e41cd79420d`
- Target revision: `48acac894b9a0e7d425e17f7f3574acab9a1259b`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 18 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 18 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 19 changed paths, first: skills/do-work-board/docs/board-guide.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `48acac894b9a0e7d425e17f7f3574acab9a1259b`
- **Execution revision:** `b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 62 s, 48 tests in Chrome, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 45 s, disposition `executed` (reason `fingerprint_uncertain`).

One run covers REQ-911 to REQ-914, because all four were merged before it.
