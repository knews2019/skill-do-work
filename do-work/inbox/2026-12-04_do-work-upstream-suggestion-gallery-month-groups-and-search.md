# Upstream suggestion for `knews2019/skill-do-work` — group gallery reports by month, collapsed, with an in-page search

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.335.16**; all line numbers are from that tag. Still
present in v0.335.27 (the gallery Go files and template are byte-identical).

---

## Request

The report gallery lists every repository report as one flat grid, newest first. That works for a few
dozen reports. In a repo with about 350 report bundles, the page is one very long scroll, and the only way
to find a report is the browser's find-in-page, which also matches hidden starter prompts. The user asked
for the reports to be organized per month with a counter, to start collapsed, and for an in-place
JavaScript search so a report can be found quickly.

Please make these changes (C1 to C3). They build on the companion suggestion
`2026-12-04_do-work-upstream-suggestion-gallery-cards-show-every-report` (same-size covers, white page),
and both touch the same template, so one request or two adjacent ones both work:

1. **C1, month groups with a counter** (`report_gallery_page.gohtml:107-112`, `report_gallery_page.go`
   `renderReportGalleryPage`): split the repository-report grid into one `<details>` group per month,
   newest month first. The summary reads like "December 2026 · 14 reports". Reports with no date go in a
   last "Undated" group.
2. **C2, start collapsed**: every month group renders closed. Opening a group shows its normal card grid.
3. **C3, in-place search**: one search box above the groups filters cards as the user types. It matches
   the card title, the report path and the report kind, case-insensitive, all words. A group with matches
   opens, and its counter shows "3 of 14". Groups with no match are hidden. Clearing the box (or Escape)
   restores the collapsed, unfiltered page. A line under the box says "12 reports match" or "No report
   matches". Without JavaScript the page still works: groups stay openable and the box is hidden.

Nothing here changes the card markup, the preview paths, the design starters, the sample-design section or
the live viewer's feedback forms.

## What happened, in one consumer repo (timeline)

A consumer repo with about 350 report bundles under `ai-reports/`, suite v0.335.16.

| When | Event |
| --- | --- |
| Dec 4 | The consumer backfilled preview images for about 210 HTML reports, so every card now had a cover. |
| Dec 4 | The user opened the regenerated gallery. It showed four columns of cards, with large titles and covers, in one grid running through all months from March to December. Their words: "organize them per month with a counter, start collapsed, also implement an inplace javascript search for them so we can find them quickly". |

Cost: finding one report means scrolling past hundreds of cards, or using find-in-page, which also matches
text inside the hidden "Use this design" prompts.

## Where the behaviour lives today

- `report_gallery_page.gohtml:107-112` (Repository reports section): one `<div class="gallery-grid">` holds
  `{{range .Reports}}…{{end}}`. There is no grouping and no filter.
- `report_gallery_page.go:108-137` (`renderReportGalleryPage`): builds `page.Reports` from
  `reportGalleryBundles(bundles, worked)`, already sorted newest first by the catalog walk.
- `report_index.go:70-82` (`reportBundle`): each bundle already carries `Date` (from the folder name via
  `reportBundleDate`, `report_index.go:179`) and `Kind`. That is enough to group by month and to search by
  kind, with no new metadata.
- The template already has a small inline script for copy buttons. The search fits there and needs no
  external library.

## Proposed direction

Add `Month` (a `YYYY-MM` key and a label like "December 2026") to `reportGalleryRepositoryCard`, and a
`ReportMonths []reportGalleryMonth` (`Key`, `Label`, `Cards`) to the page data, filled in
`renderReportGalleryPage` in the order the cards already come in. In the template:

```html
<div class="gallery-search" hidden>
  <input type="search" id="report-search" placeholder="Search reports" aria-describedby="report-search-status">
  <p id="report-search-status" role="status"></p>
</div>
{{range .ReportMonths}}<details class="report-month" data-month="{{.Key}}">
  <summary><h3>{{.Label}}</h3> <span class="month-count" data-total="{{len .Cards}}">{{len .Cards}} reports</span></summary>
  <div class="gallery-grid">{{range .Cards}}…existing card templates…{{end}}</div>
</details>{{end}}
```

Each card gets `data-search="{{lower title + entry path + kind}}"`. The script unhides the search box,
filters on `input`, sets `hidden` on non-matching cards and empty groups, opens matching groups, rewrites
each counter as "N of M", and on an empty query restores every group to closed and every counter to "M
reports". Keep the per-month `h3` small (summary style), so the card titles stay the largest text in a
group.

Tests: a `report_gallery_test.go` case with reports in two months and one undated report asserts three
`<details class="report-month">` groups in newest-first order with the right counts, none with `open`.

## Acceptance check

- In a repo with reports across several months, the regenerated gallery shows one closed group per month,
  newest first, each with its report count. Undated reports sit in a last "Undated" group.
- Typing a word from one report's title shows only that card's group, opened, with "1 of N". Clearing the
  box returns every group to closed with its full count.
- With JavaScript disabled, the search box is not visible and each month group still opens by click.
- Unchanged: sample designs, presets, "Add a sample", the live viewer's feedback forms and the
  "Use this design" starters render as before.

## Out of scope

- Search inside report contents. The search covers title, path and kind only.
- Grouping or search for the sample-design section, which stays small.
