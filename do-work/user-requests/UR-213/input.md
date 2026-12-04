---
id: UR-213
title: 'Report gallery: every card shows its report at one size, reports grouped by month with an in-page search'
created_at: 2026-12-04T15:20:09Z
requests: [REQ-797]
word_count: 2329
---
## Summary
Source: two upstream suggestions written by the maintainer's consumer-repo session "AI report gallery" and approved there by the user, observed against 0.335.16 (the sender says the gallery files are byte-identical in 0.335.27):
- `do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-cards-show-every-report.md` (cards: C1 to C5).
- `do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-month-groups-and-search.md` (month groups, collapsed, in-page search: its C1 to C3, renamed G1 to G3 in REQ-797 so the codes do not clash).

Both files are kept unchanged under `do-work/inbox/`, as for UR-212. Both approvals are stored verbatim at the end of the Full Verbatim Input. The ellipsis in approval 2 is in the text as the coordinator relayed it; the full first sentence of that approval also appears in source file 2's timeline.

Every citation in both files was re-checked at capture against main at 0.335.28. All of them hold (REQ-797 (report gallery cards, month groups and search), Context).

## Extracted Requests
| REQ | Title | Depends on |
| --- | --- | --- |
| REQ-797 | Report gallery: every card shows its report at one size, reports grouped by month with an in-page search | none |

## Capture Decisions
- **One REQ for both source files, with two acceptance sections (cards; months and search).** Reason (coordinator decision): both change the same template (`report_gallery_page.gohtml`) and the same Go function (`renderReportGalleryPage`), the month groups wrap the cards the first file changes, and one builder on one branch avoids a template collision and a second integration. Each consumer request can still be checked on its own against its own acceptance section.
- **No `depends_on`.** The queue held no other REQ at capture.

## Batch Constraints
- Unchanged by both requests: the gallery's file layout, the preview path rule (`previews/<entry>.png`), the `--capture-previews` CLI contract, the design records, the "Use this design" starter prompts, the sample-design section, and the live viewer's feedback forms.
- Search covers title, report path and kind only, never report contents.

## Full Verbatim Input
> ````
> Source file 1 of 2: do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-cards-show-every-report.md
> 
> # Upstream suggestion for `knews2019/skill-do-work` — every gallery card shows its report at one size, Markdown as readable text
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.335.16**; all line numbers are from that tag. Still
> present in v0.335.27 (the gallery Go files and template are byte-identical).
> 
> ---
> 
> ## Request
> 
> The report gallery shows a preview image on a repository-report card only when a PNG already exists under
> `docs/report-gallery/previews/`. Only the `ai-report` writer captures that PNG. Every other report producer
> (runbooks, upstream suggestions, architecture reports, hand-written Markdown reports) never does, so most
> cards are bare titles with no image. When a capture does run on a Markdown entry, the browser shows the raw
> file as plain text, and the card gets a thumbnail of tiny monospace text nobody can read. Cards also differ
> in height, because the title has no line limit, and the page sits on a cream background the user finds less
> clean than white. The user asked for: HTML reports with an image preview, Markdown reports with a text
> preview at the same size as the image, a consistent card layout, and a white background.
> 
> Please make these changes (C1 to C5):
> 
> 1. **C1, Markdown text preview** (`tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go:124`):
>    when the entry ends in `.md`, read the first part of the file at generation time and render a text preview
>    in the same `1040 / 740` box the image uses. No screenshot is needed.
> 2. **C2, placeholder for a missing image** (`report_gallery_page.gohtml:255-258`): when an HTML entry has no
>    preview PNG, draw the same-size box with the title and kind, so the grid never has an imageless card.
> 3. **C3, capture missing previews on regeneration** (`report_gallery_preview.go:29-49`, and the static
>    regeneration path): regenerating the gallery captures previews only for HTML entries that have no PNG yet,
>    and skips quietly when no Chromium is found.
> 4. **C4, equal card heights** (`report_gallery_page.gohtml:40`): clamp the card title to three lines and
>    reduce its size, and drop the bare "Design unavailable." line (`report_gallery_page.gohtml:250`, `:264`).
> 5. **C5, white background** (`report_gallery_page.gohtml:9`): light theme `--ground` becomes `#ffffff`,
>    `--panel` stays a faint off-white so the preview box still has an edge. Dark mode stays as it is.
> 
> Nothing here changes the gallery's file layout, the preview path rule (`previews/<entry>.png`), the
> `--capture-previews` CLI contract, the design records, or the "Use this design" starter prompts.
> 
> ## What happened, in one consumer repo (timeline)
> 
> A consumer repo with about 350 report bundles (HTML and Markdown) under `ai-reports/`, suite v0.335.16.
> 
> | When | Event |
> | --- | --- |
> | Dec 4 | The user opened the static gallery. It showed four columns of large serif titles with no images. Only the very last row had two preview images. Their words: "HTML reports should have an image that shows the preview of the report, markdown reports should have a text preview of them in the same size as the image for the HTML report, basically make it consistent useful and beautiful (update the background, I guess white is better)". |
> | Dec 4 | A session counted 10 preview PNGs for about 350 report entries. All 10 came from the `ai-report` writer's capture step. |
> | Dec 4 | The session ran `ai-report-gallery --capture-previews` with no path (the documented backfill). It took 67 s and wrote 333 PNGs (216 HTML, 127 Markdown, 56 MB in total). Then it regenerated the gallery. |
> | Dec 4 | Every card now had a same-size image. The 127 Markdown thumbnails show raw Markdown in a small monospace font: lines of `##`, `**`, link syntax and table pipes, not readable at card size. |
> 
> Cost: the backfill is a manual step the user had to discover. It must be repeated after every report that
> the `ai-report` writer did not produce, and it still leaves Markdown cards unreadable.
> 
> ## Where the behaviour lives today
> 
> - `report_gallery_page.go:124` (`renderReportGalleryPage`): `card.Preview = reportGalleryFileLink(repository,
>   reportGalleryPreviewPath(bundle.Entry))`. The card gets an image only if the PNG file exists. There is no
>   fallback for a missing PNG and no special case for a Markdown entry.
> - `report_gallery_page.gohtml:255-258` (`generated-report-card`): `{{if .Preview}}<a class="sample-cover" …>`.
>   Without a preview the cover block is omitted, so cards in one row have different heights.
> - `report_gallery_preview.go:64-69` (`captureReportGalleryPreviews`): "Render a Markdown-only legacy entry as
>   the browser's plain-text page." This is the source of the unreadable Markdown thumbnails.
> - `skills/do-work-toolbox/actions/ai-report.md:290-298` (Capture the gallery preview): "Run the same command
>   without a report path to backfill non-curated reports … Regenerate the static gallery or restart the live
>   viewer to pick up the new images." Only this writer runs the capture. Other report producers do not.
> - `report_gallery_page.gohtml:9`: `--ground: #faf9f5; --panel: #fffefa;` (cream page background).
> - `report_gallery_page.gohtml:40`: `.gallery .card-heading h3 { … font-size: clamp(1.5rem, 2vw, 2.15rem); }`
>   with no line clamp. Long titles of 5 to 6 lines push the next row down unevenly.
> - `report_gallery_page.gohtml:38`: `.sample-preview { … aspect-ratio: 1040 / 740; object-fit: cover;
>   object-position: top; }`. This is the box C1 and C2 should reuse, so every card has the same cover size.
> 
> ## Proposed direction
> 
> **C1.** Add a `TextPreview` field to `reportGalleryRepositoryCard`. For an entry ending in `.md`, read up to
> about 4 KB, take the first `#` heading as a small kicker if it differs from the title, then the first
> paragraphs and list items until about 600 characters. Strip Markdown syntax with plain string operations
> (leading `#`, `**`, backticks, link targets `[text](url)` to `text`, table rows dropped). Render it in the
> template as:
> 
> ```html
> <a class="sample-cover text-cover" href="{{.Report}}" aria-label="Open {{.Title}}">
>   <div class="sample-text">{{.TextPreview}}</div>
>   <span>Markdown</span>
> </a>
> ```
> 
> with `.sample-text { aspect-ratio: 1040 / 740; overflow: hidden; padding: 1.1rem 1.2rem; font: .92rem/1.5
> var(--sans); color: var(--text); mask-image: linear-gradient(#000 80%, transparent); }`. A Markdown PNG from
> an older backfill is ignored in favour of the text preview. The capture helper skips `.md` entries from now
> on, and the `text/plain` branch at `report_gallery_preview.go:64-69` goes away.
> 
> **C2.** When neither an image nor a text preview exists, render the same `.sample-cover` box holding the
> report title and its kind in a quiet style, so the grid stays regular.
> 
> **C3.** In the static regeneration path, call the capture for HTML entries whose PNG is missing, before the
> page is written. Never recapture an existing PNG during regeneration (refresh stays the explicit
> `--capture-previews` command). If no Chromium is found, write the page without new captures and print one
> line saying how many previews are missing.
> 
> **C4.** `report_gallery_page.gohtml:40`, replace the rule with:
> 
> > `.gallery .card-heading h3 { margin: 0; min-width: 0; font-size: clamp(1.2rem, 1.4vw, 1.5rem);
> > letter-spacing: -.02em; display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical;
> > overflow: hidden; }`
> 
> and add `title="{{.Title}}"` on the `h3` so the full title stays reachable. Remove `<p>Design
> unavailable.</p>` in both card templates. An absent "Use this design" control already says the same thing.
> 
> **C5.** `report_gallery_page.gohtml:9`, replace the light tokens with:
> 
> > `--ground: #ffffff; --panel: #fbfbf9;`
> 
> Tests: a `report_gallery_test.go` case with one `.md` entry asserts that the card contains its first
> paragraph as text and no `<img>`. One HTML entry without a PNG asserts that the placeholder cover is present.
> 
> ## Acceptance check
> 
> - In a repo with Markdown and HTML reports and no preview PNGs, regenerate the gallery with Chromium
>   available. Every repository-report card has a cover of the same size. HTML cards show a screenshot, and
>   Markdown cards show readable text in the page's sans font.
> - In the same repo with no Chromium, regeneration still succeeds, HTML cards show the placeholder cover, and
>   the output names the count of missing previews.
> - `grep -c 'Design unavailable' docs/report-gallery/index.html` prints `0`.
> - The light-theme page background is white. The dark theme is unchanged.
> - Unchanged: `--capture-previews <entry>` still captures one HTML entry, preview paths stay
>   `previews/<entry>.png`, sample-design cards and the "Use this design" starters render as before.
> 
> ## Out of scope
> 
> - Live viewer and feedback-form changes. Only the static page and its shared card templates are covered.
> - Committing or pruning preview PNGs in consumer repos. The consumer committed its 216 HTML previews and
>   deleted the 127 Markdown thumbnails, because C1 replaces them.
> 
> Source file 2 of 2: do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-month-groups-and-search.md
> 
> # Upstream suggestion for `knews2019/skill-do-work` — group gallery reports by month, collapsed, with an in-page search
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.335.16**; all line numbers are from that tag. Still
> present in v0.335.27 (the gallery Go files and template are byte-identical).
> 
> ---
> 
> ## Request
> 
> The report gallery lists every repository report as one flat grid, newest first. That works for a few
> dozen reports. In a repo with about 350 report bundles, the page is one very long scroll, and the only way
> to find a report is the browser's find-in-page, which also matches hidden starter prompts. The user asked
> for the reports to be organized per month with a counter, to start collapsed, and for an in-place
> JavaScript search so a report can be found quickly.
> 
> Please make these changes (C1 to C3). They build on the companion suggestion
> `2026-12-04_do-work-upstream-suggestion-gallery-cards-show-every-report` (same-size covers, white page),
> and both touch the same template, so one request or two adjacent ones both work:
> 
> 1. **C1, month groups with a counter** (`report_gallery_page.gohtml:107-112`, `report_gallery_page.go`
>    `renderReportGalleryPage`): split the repository-report grid into one `<details>` group per month,
>    newest month first. The summary reads like "December 2026 · 14 reports". Reports with no date go in a
>    last "Undated" group.
> 2. **C2, start collapsed**: every month group renders closed. Opening a group shows its normal card grid.
> 3. **C3, in-place search**: one search box above the groups filters cards as the user types. It matches
>    the card title, the report path and the report kind, case-insensitive, all words. A group with matches
>    opens, and its counter shows "3 of 14". Groups with no match are hidden. Clearing the box (or Escape)
>    restores the collapsed, unfiltered page. A line under the box says "12 reports match" or "No report
>    matches". Without JavaScript the page still works: groups stay openable and the box is hidden.
> 
> Nothing here changes the card markup, the preview paths, the design starters, the sample-design section or
> the live viewer's feedback forms.
> 
> ## What happened, in one consumer repo (timeline)
> 
> A consumer repo with about 350 report bundles under `ai-reports/`, suite v0.335.16.
> 
> | When | Event |
> | --- | --- |
> | Dec 4 | The consumer backfilled preview images for about 210 HTML reports, so every card now had a cover. |
> | Dec 4 | The user opened the regenerated gallery. It showed four columns of cards, with large titles and covers, in one grid running through all months from March to December. Their words: "organize them per month with a counter, start collapsed, also implement an inplace javascript search for them so we can find them quickly". |
> 
> Cost: finding one report means scrolling past hundreds of cards, or using find-in-page, which also matches
> text inside the hidden "Use this design" prompts.
> 
> ## Where the behaviour lives today
> 
> - `report_gallery_page.gohtml:107-112` (Repository reports section): one `<div class="gallery-grid">` holds
>   `{{range .Reports}}…{{end}}`. There is no grouping and no filter.
> - `report_gallery_page.go:108-137` (`renderReportGalleryPage`): builds `page.Reports` from
>   `reportGalleryBundles(bundles, worked)`, already sorted newest first by the catalog walk.
> - `report_index.go:70-82` (`reportBundle`): each bundle already carries `Date` (from the folder name via
>   `reportBundleDate`, `report_index.go:179`) and `Kind`. That is enough to group by month and to search by
>   kind, with no new metadata.
> - The template already has a small inline script for copy buttons. The search fits there and needs no
>   external library.
> 
> ## Proposed direction
> 
> Add `Month` (a `YYYY-MM` key and a label like "December 2026") to `reportGalleryRepositoryCard`, and a
> `ReportMonths []reportGalleryMonth` (`Key`, `Label`, `Cards`) to the page data, filled in
> `renderReportGalleryPage` in the order the cards already come in. In the template:
> 
> ```html
> <div class="gallery-search" hidden>
>   <input type="search" id="report-search" placeholder="Search reports" aria-describedby="report-search-status">
>   <p id="report-search-status" role="status"></p>
> </div>
> {{range .ReportMonths}}<details class="report-month" data-month="{{.Key}}">
>   <summary><h3>{{.Label}}</h3> <span class="month-count" data-total="{{len .Cards}}">{{len .Cards}} reports</span></summary>
>   <div class="gallery-grid">{{range .Cards}}…existing card templates…{{end}}</div>
> </details>{{end}}
> ```
> 
> Each card gets `data-search="{{lower title + entry path + kind}}"`. The script unhides the search box,
> filters on `input`, sets `hidden` on non-matching cards and empty groups, opens matching groups, rewrites
> each counter as "N of M", and on an empty query restores every group to closed and every counter to "M
> reports". Keep the per-month `h3` small (summary style), so the card titles stay the largest text in a
> group.
> 
> Tests: a `report_gallery_test.go` case with reports in two months and one undated report asserts three
> `<details class="report-month">` groups in newest-first order with the right counts, none with `open`.
> 
> ## Acceptance check
> 
> - In a repo with reports across several months, the regenerated gallery shows one closed group per month,
>   newest first, each with its report count. Undated reports sit in a last "Undated" group.
> - Typing a word from one report's title shows only that card's group, opened, with "1 of N". Clearing the
>   box returns every group to closed with its full count.
> - With JavaScript disabled, the search box is not visible and each month group still opens by click.
> - Unchanged: sample designs, presets, "Add a sample", the live viewer's feedback forms and the
>   "Use this design" starters render as before.
> 
> ## Out of scope
> 
> - Search inside report contents. The search covers title, path and kind only.
> - Grouping or search for the sample-design section, which stays small.
> 
> Maintainer approvals (2026-12-04, consumer-repo session "AI report gallery"):
> 1. For source file 1 (gallery cards show every report): "add the do-work capture-request for the do-work skill"
> 2. For source file 2 (month groups and search): "organize them per month with a counter, start collapsed, also implement an inplace javascript search… Capture the request also upstream"
> ````
