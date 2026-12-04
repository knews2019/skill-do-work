---
id: REQ-797
title: 'Report gallery: every card shows its report at one size, reports grouped by month with an in-page search'
status: claimed
created_at: 2026-12-04T15:20:09Z
user_request: UR-213
domain: frontend
prime_files: [_dev/primes/prime-releases.md, _dev/primes/prime-action-files.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go, skills/do-work-toolbox/actions/ai-report.md, skills/do-work-toolbox/docs/ai-report-guide.md]
claimed_at: 2026-12-04T15:25:06Z
dispatch_at: 2026-12-04T15:25:27Z
---
# Report Gallery: Every Card Shows Its Report at One Size, Reports Grouped by Month with an In-Page Search
## What
Make every repository-report card in the static report gallery carry a cover of one size: an HTML report shows its screenshot, a Markdown report shows readable text, and a report with neither shows a placeholder. Cards get equal heights and the light page turns white (cards part, C1 to C5). Then group the repository reports into one collapsed `<details>` group per month, newest first, each with a report counter, with one in-page search box that filters cards by title, path and kind (months and search part, G1 to G3).

## Why
In a consumer repo with about 350 report bundles, the gallery showed mostly bare titles: only the `ai-report` writer captures a preview PNG, so 10 of about 350 entries had one. A manual backfill (`ai-report-gallery --capture-previews` with no path, 67 s, 333 PNGs) gave every card an image, but the 127 Markdown thumbnails were raw Markdown in tiny monospace text, unreadable at card size. Titles of 5 to 6 lines made rows uneven, and the user found the cream background less clean than white. With every card filled, the page became one very long scroll across ten months, and find-in-page also matched text inside the hidden "Use this design" prompts. The user's words: "HTML reports should have an image that shows the preview of the report, markdown reports should have a text preview of them in the same size as the image for the HTML report, basically make it consistent useful and beautiful (update the background, I guess white is better)" and "organize them per month with a counter, start collapsed, also implement an inplace javascript search for them so we can find them quickly".

## Detailed Requirements

### Cards (source file 1, C1 to C5)
- **C1, Markdown text preview** (`report_gallery_page.go:124`, in `renderReportGalleryPage`): when a card's entry ends in `.md`, read the first part of the file at generation time and render a text preview in the same `1040 / 740` box the image uses. No screenshot.
  - Source's proposed direction: add a `TextPreview` field to `reportGalleryRepositoryCard`. Read up to about 4 KB. Take the first `#` heading as a small kicker if it differs from the title, then the first paragraphs and list items until about 600 characters. Strip Markdown syntax with plain string operations (leading `#`, `**`, backticks, link targets `[text](url)` to `text`, table rows dropped).
  - Template shape from the source: `<a class="sample-cover text-cover" href="{{.Report}}" aria-label="Open {{.Title}}"><div class="sample-text">{{.TextPreview}}</div><span>Markdown</span></a>`, with `.sample-text { aspect-ratio: 1040 / 740; overflow: hidden; padding: 1.1rem 1.2rem; font: .92rem/1.5 var(--sans); color: var(--text); mask-image: linear-gradient(#000 80%, transparent); }`.
  - A Markdown PNG from an older backfill is ignored in favour of the text preview.
  - The capture helper skips `.md` entries from now on, and the `text/plain` branch at `report_gallery_preview.go:64-69` goes away.
- **C2, placeholder for a missing image** (`report_gallery_page.gohtml:255-258`, `generated-report-card`): when an HTML entry has no preview PNG (and so no text preview), render the same-size `.sample-cover` box holding the report title and its kind in a quiet style, so the grid never has an imageless card.
- **C3, capture missing previews on regeneration** (`report_gallery_preview.go:29-49` and the static regeneration path, see Builder Guidance): regenerating the gallery captures previews only for HTML entries that have no PNG yet, before the page is written. Never recapture an existing PNG during regeneration; refresh stays the explicit `--capture-previews` command. If no Chromium is found, write the page without new captures and print one line saying how many previews are missing.
- **C4, equal card heights** (`report_gallery_page.gohtml:40`): replace the rule with `.gallery .card-heading h3 { margin: 0; min-width: 0; font-size: clamp(1.2rem, 1.4vw, 1.5rem); letter-spacing: -.02em; display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }` and add `title="{{.Title}}"` on the `h3` so the full title stays reachable. Remove `<p>Design unavailable.</p>` from both card templates (`report_gallery_page.gohtml:250` worked card, `:264` generated card); an absent "Use this design" control already says the same thing.
- **C5, white background** (`report_gallery_page.gohtml:9`): light theme becomes `--ground: #ffffff; --panel: #fbfbf9;`, so the page is white and the preview box still has an edge. Dark mode (`report_gallery_page.gohtml:14-15`) stays as it is.

### Months and search (source file 2, its C1 to C3 renamed G1 to G3)
- **G1, month groups with a counter** (`report_gallery_page.gohtml:107-112`, `report_gallery_page.go:108-137`): split the repository-report grid into one `<details class="report-month">` group per month, newest month first. The summary reads like "December 2026 · 14 reports". Reports with no date go in a last "Undated" group.
  - Source's proposed direction: add `Month` (a `YYYY-MM` key and a label like "December 2026") to `reportGalleryRepositoryCard`, and `ReportMonths []reportGalleryMonth` (`Key`, `Label`, `Cards`) to the page data, filled in `renderReportGalleryPage` in the order the cards already come in. Keep the per-month heading small (summary style), so the card titles stay the largest text in a group.
- **G2, start collapsed:** every month group renders closed (no `open` attribute). Opening a group shows its normal card grid.
- **G3, in-place search:** one search box above the groups filters cards as the user types.
  - It matches the card title, the report path and the report kind, case-insensitive, all words. Each card gets a `data-search` value holding those three, lower-cased.
  - A group with matches opens, and its counter shows "3 of 14". Groups with no match are hidden.
  - Clearing the box (or Escape) restores the collapsed, unfiltered page with every counter back to "M reports".
  - A status line under the box says "12 reports match" or "No report matches" (`role="status"`).
  - Without JavaScript the page still works: the search box stays `hidden` and groups stay openable. The script unhides it.
  - The search fits in the template's existing inline script (`report_gallery_page.gohtml:145`); no external library.
  - Source's markup shape: `<div class="gallery-search" hidden><input type="search" id="report-search" placeholder="Search reports" aria-describedby="report-search-status"><p id="report-search-status" role="status"></p></div>` above `{{range .ReportMonths}}<details class="report-month" data-month="{{.Key}}"><summary><h3>{{.Label}}</h3> <span class="month-count" data-total="{{len .Cards}}">{{len .Cards}} reports</span></summary><div class="gallery-grid">…existing card templates…</div></details>{{end}}`.

### Tests (from both sources)
- In `report_gallery_test.go`: one `.md` entry asserts that its card contains its first paragraph as text and no `<img>`.
- One HTML entry without a PNG asserts that the placeholder cover is present.
- Reports in two months plus one undated report assert three `<details class="report-month">` groups in newest-first order with the right counts, none with `open`.

## Acceptance — Cards (source file 1)
- In a repo with Markdown and HTML reports and no preview PNGs, regenerate the gallery with Chromium available. Every repository-report card has a cover of the same size. HTML cards show a screenshot, and Markdown cards show readable text in the page's sans font.
- In the same repo with no Chromium, regeneration still succeeds, HTML cards show the placeholder cover, and the output names the count of missing previews.
- `grep -c 'Design unavailable' docs/report-gallery/index.html` prints `0`.
- The light-theme page background is white. The dark theme is unchanged.
- Unchanged: `--capture-previews <entry>` still captures one HTML entry, preview paths stay `previews/<entry>.png`, and sample-design cards and the "Use this design" starters render as before.

## Acceptance — Months and search (source file 2)
- In a repo with reports across several months, the regenerated gallery shows one closed group per month, newest first, each with its report count. Undated reports sit in a last "Undated" group.
- Typing a word from one report's title shows only that card's group, opened, with "1 of N". Clearing the box returns every group to closed with its full count.
- With JavaScript disabled, the search box is not visible and each month group still opens by click.
- Unchanged: sample designs, presets, "Add a sample", the live viewer's feedback forms and the "Use this design" starters render as before.

## Constraints
- Unchanged (both sources): the gallery's file layout, the preview path rule (`previews/<entry>.png`, `report_gallery_preview.go:25-27`), the `--capture-previews` CLI contract (`report_gallery.go:66-68`), the design records, the "Use this design" starter prompts, the sample-design section (no grouping or search there), presets, "Add a sample", and the live viewer's feedback forms.
- Search covers title, path and kind only, never report contents.
- Out of scope: live viewer and feedback-form changes beyond what the shared card templates bring with them; committing or pruning preview PNGs in consumer repos.

## Dependencies
None. The queue held no other REQ at capture.

## Builder Guidance
- **The regeneration path C3 changes.** `writeReportGallery` (`report_gallery.go:318-367`) renders and publishes the static page. Two callers reach it:
  1. `ai-report-gallery` with no arguments (`runReportGallery` default branch, `report_gallery.go:115`), which is what `ai-report gallery` and the gallery-add step run.
  2. `RefreshReportGallery` (`report_gallery.go:51-53`), called by `do-work update` after verification (`internal/suiteinstall/suite_commands.go:228`, `refreshInstalledReportGallery`).
  - Capture's recommendation (DECIDE & STATE, the builder may differ with a stated reason): capture missing previews only on path 1. On path 2 a suite update would otherwise start a headless Chromium and screenshot every new report, which nobody asked for at update time.
  - Today `captureReportGalleryPreviews` fails when no browser is found (`report_gallery_preview.go:55-58`) and returns a failure outcome when one entry fails (`:96-99`). During regeneration neither may stop the page write: no Chromium gives one count line, and a per-entry capture failure stays a warning with the page still written.
- **A test seam is needed so ordinary `go test` never launches a browser.** `discoverJudgeBrowser` (`report_judge.go:359-371`) finds any installed Chromium by `PATH` and app paths. After C3, a regeneration test with a missing HTML preview would start a real browser on a developer machine that has one, for example `TestAIReportGalleryDiscoversGeneratedAndLegacyPreviews` (`report_gallery_test.go:396`, whose fixture leaves one preview missing at `:439`).
- **Which tests can run without Chromium** (capture note requested by the coordinator):
  - Without Chromium, in the normal suite: C1 text preview (markup and stripping), C2 placeholder, C4 and C5 (CSS and markup presence, no `Design unavailable`), G1 and G2 (server-side month groups, order, counts, no `open`), G3's markup (hidden search box, `data-search` values, the script present), the C3 no-Chromium path (discovery stubbed to empty: page written, count line printed, success outcome), and the C3 selection rule (HTML entries with no PNG only; `.md` and existing PNGs skipped) if it is a pure function.
  - Chromium only, heavy-gated like the existing `TestAIReportGalleryPreviewRejectsHTTPErrorPage` (`report_gallery_preview_test.go:11-12`, `requireJudgeBrowser` at `report_judge_test.go:22-30`: skips unless `DO_WORK_HEAVY_TESTS=1` and a browser is found): a real capture of a missing HTML preview during regeneration, and G3's filtering behaviour (typing, "N of M", Escape). No browser test exercises this template today, so G3 behaviour is otherwise a manual check in a browser.
- **Cards today.** `reportGalleryRepositoryCard` (`report_gallery_page.go:44-49`) has no `Kind` and no date; `reportBundle` carries both (`report_index.go:70-82`, `Date` from `reportBundleDate` at `report_index.go:179`, format `YYYY-MM-DD` with an optional `THH:MM[:SS]`). `card.Preview` is set only for non-worked cards (`report_gallery_page.go:121-125`); worked cards always carry their manifest image (`report_gallery_page.gohtml:241-243`). Worked cards are in `page.Reports` too, so they join the month groups; a manifest-only worked report gets its date from its folder name (`report_gallery_page.go:200-204`). Bundles are already sorted newest first with undated last (`sortReportBundles`, `report_index.go:169-177`), so G1 can group in arrival order.
- **Live viewer shares the template.** `--serve` renders through the same `renderReportGalleryPage` with `live != nil`. The single grid carries `id="project-reports"` in live mode (`report_gallery_page.gohtml:109`), and `report_gallery_test.go:449` lists `project-reports` among the unclaimed ids. Month groups make several grids, so keep that id on one wrapping element. Card changes reach the live viewer by design; its feedback forms must keep rendering.
- **Existing assertions that pin today's markup** and may need updating: `report_gallery_test.go:54` and `:64` (`<div class="gallery-grid">`), `:429` (`class="sample-cover" href="`), `:481` (worked-card cover).
- **Shipped prose this change makes wrong** (capture note requested by the coordinator):
  - `skills/do-work-toolbox/actions/ai-report.md:298`: "Run the same command without a report path to backfill non-curated reports or refresh their previews after organizing them. Regenerate the static gallery or restart the live viewer to pick up the new images." After C3, regeneration captures missing HTML previews itself, the no-path command is only needed to refresh existing previews, and Markdown entries are never captured.
  - `skills/do-work-toolbox/docs/ai-report-guide.md:115`: "Repository reports appear newest first. Click a report preview to open the report." After G1 to G3, reports sit in collapsed month groups with a search box, and Markdown reports show a text preview.
  - `skills/do-work-toolbox/docs/ai-report-guide.md:137` ("Future version-changing updates regenerate the static page…") stays true; it needs a sentence only if the builder lets the update-time refresh capture previews.
  - Still true, no edit: `ai-report.md:250` and `:323` (the preview sits outside the bundle) and `ai-report.md:290-296` (the single-entry capture step). Historical changelog text stays as written.
- **Release:** a shipped Go and template change, so a normal suite version bump and root changelog entry per `_dev/primes/prime-releases.md`.
- Certainty: high on what to change; the exact stripping rules, kicker, character limits and placeholder style are the builder's within the source's "about".

## Context
Prior work: REQ-753 (show an actual preview for every gallery report, UR-186, commit `a3339a0e`) added the capture helper this REQ extends; REQ-757 (repository reports before samples) and REQ-763 (render with the newly installed CLI) shaped the page and the update refresh.

Every citation in both source files was written against 0.335.16 and was re-checked at capture against main at 0.335.28 (`skills/do-work/actions/version.md:5`). The gallery files have not changed since REQ-763 (`git log` on the three files):

| Source citation | At 0.335.28 |
| --- | --- |
| `report_gallery_page.go:124` `card.Preview = reportGalleryFileLink(...)` | unchanged, line 124 |
| `report_gallery_page.go:108-137` reports loop in `renderReportGalleryPage` | unchanged: loop opens at 108, `append` at 137 |
| `report_gallery_page.gohtml:9` `--ground: #faf9f5; --panel: #fffefa;` | unchanged |
| `report_gallery_page.gohtml:38` `.sample-preview { … aspect-ratio: 1040 / 740 … }` | unchanged |
| `report_gallery_page.gohtml:40` card `h3` rule, no line clamp | unchanged |
| `report_gallery_page.gohtml:107-112` one `gallery-grid` with `{{range .Reports}}` | unchanged |
| `report_gallery_page.gohtml:250`, `:264` `<p>Design unavailable.</p>` | unchanged, both |
| `report_gallery_page.gohtml:255-258` `{{if .Preview}}` cover | unchanged |
| `report_gallery_preview.go:29-49` entry selection in `captureReportGalleryPreviews` | unchanged |
| `report_gallery_preview.go:64-69` Markdown served as `text/plain` | unchanged (comment at 65, branch 66-68) |
| `report_index.go:70-82` `reportBundle` with `Date` and `Kind` | unchanged |
| `report_index.go:179` `reportBundleDate` | unchanged |
| `skills/do-work-toolbox/actions/ai-report.md:290-298` capture step and backfill sentence | unchanged: heading 290, command 295, prose 298 |
| inline script for copy buttons | present, `report_gallery_page.gohtml:145` (a second script at `:315` belongs to the feedback block) |

## Capture Decisions
- **One REQ for both source files** (coordinator decision): both change `report_gallery_page.gohtml` and `renderReportGalleryPage`, the month groups wrap the cards the first file changes, and one builder on one branch avoids a template collision and a second integration. The two acceptance sections let each consumer request be checked on its own. Source file 2's C1 to C3 are renamed G1 to G3 here.
- **C3 at update time:** recommended off (Builder Guidance); left to the builder as a reversible call to state.
- **Inbox source handling:** both files stay unchanged under `do-work/inbox/` and are committed by exact path in their own commit, following the UR-212 precedent (commit `baad02a0`). Their full text is also in the UR's verbatim input.
- **Validation of the proof:** the tests and acceptance checks come from the sources the user approved, so the proof is recorded as user confirmed.
- **Classification:** `domain: frontend` (template, CSS and inline script carry most of the change; the Go side feeds them). `tdd: true`: `report_gallery_test.go` can fail first on the Markdown text-preview case. `impact-user-visible`: the gallery page changes what every reader sees. `effort-substantive`: two Go files, the template, a test seam and two prose files. No `priority:`: the sources rank no timing.
- **Red flag check:** each source opens with "paste everything below the horizontal rule into a Claude Code session". That is a usage note for a human, not an instruction to this capture; nothing in it was acted on beyond recording it.

## Red-Green Proof
**RED prompt/case:** a `report_gallery_test.go` case with one repository report whose entry is `ai-reports/<dated folder>/report.md` (a heading and one paragraph), one HTML report with no preview PNG, and reports in two months plus one undated; run `go test ./internal/toolboxcommands/ -run Gallery` from `skills/do-work/tools/do-work-cli`.
**Why RED now:** the Markdown card has no cover at all (only a PNG can make one), the HTML card without a PNG has no cover, and the page has one flat `gallery-grid` with no `report-month` groups.
**GREEN when:** the Markdown card holds its first paragraph as text and no `<img>`; the HTML card holds the placeholder cover; there are three `<details class="report-month">` groups, newest first, the undated one last, with correct counts and no `open`; `Design unavailable` is absent; the light `--ground` is `#ffffff`; the go test package passes without a browser.
**Validation:** User confirmed

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing … catalog order of same-minute bundles"; relevant families `silent-skip-reads-as-red` (the no-Chromium skip must print its count, never pass silently) and `catalog-tie-order` (month groups keep the catalog's order).

## Full Context
See `do-work/user-requests/UR-213/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-cards-show-every-report.md and do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-month-groups-and-search.md plus the two maintainer approvals, verbatim in UR-213*
