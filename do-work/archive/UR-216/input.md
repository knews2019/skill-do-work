---
id: UR-216
title: 'Addendum: report gallery sample designs collapse like the month groups'
created_at: 2026-12-04T18:13:09Z
requests: [REQ-804]
word_count: 616
---
## Summary
Source: one upstream suggestion written by the maintainer's consumer-repo session "AI report gallery" as a follow-up to REQ-797 (report gallery cards, month groups and search; shipped in 0.335.31, archived under `do-work/archive/UR-213/`). The user's words in it: "sample designs are not collapsible, it should be right?"

The file `do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-sample-designs-collapse.md` is kept unchanged under `do-work/inbox/` and committed by exact path, as UR-213 did (commit `d46f4ca7`). Every citation in it was re-checked at capture against main at 0.335.31; all of them hold (REQ-804 (sample designs collapse like the month groups), Context).

## Extracted Requests
| REQ | Title | Depends on |
| --- | --- | --- |
| REQ-804 | Addendum: report gallery sample designs collapse like the month groups | none |

## Capture Decisions
- **One addendum REQ to REQ-797.** The source extends REQ-797's month groups to the sample-design section, and REQ-797 is archived, so the work is a new REQ with `addendum_to: REQ-797`.
- **Out of scope, not captured as REQs:** the source's two cosmetic gaps (a literal `---` line in Markdown text previews; raw custom kind names in the Report kinds list) and sample designs in the report search. Each is one line in REQ-804's Out of Scope section.
- **No `depends_on`.** The queue held no pending REQ at capture.

## Batch Constraints
- Unchanged: the sample cards, the copy-name buttons, the preview dialog, the "Use this design" starters and the report search.

## Full Verbatim Input
> ```
> Source file: do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-sample-designs-collapse.md
> 
> # Upstream suggestion for `knews2019/skill-do-work` — sample designs collapse like the report months
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.335.31**; all line numbers are from that tag.
> 
> ---
> 
> ## Request
> 
> Since 0.335.31 the gallery shows repository reports as closed month groups (`<details class="report-month">`)
> with a counter. The "Sample designs" section below them is still an always-open grid of large cards. On a
> page where every other block starts collapsed, the samples are now the longest thing on the page, and the
> user expected them to collapse too: "sample designs are not collapsible, it should be right?"
> 
> Please make the sample-design grid one collapsible group that matches the month groups:
> 
> 1. **Collapsed group** (`report_gallery_page.gohtml:274-291`, `sample-designs`): wrap the grid in
>    `<details class="report-month sample-group">` with the summary "Sample designs · 11 designs" (the count
>    from `len .Samples`, singular for one). Reuse the `.report-month` styles so it looks like a month row.
> 2. **Closed only when reports come first**: the group starts closed when the page also has repository
>    reports (the call at `report_gallery_page.gohtml:153`). When there are no repository reports (the call at
>    `:136`), samples are the main content and the group renders `open`.
> 3. **Links still land**: the nav link `#samples` (`:120`) and every sample `Permalink` (`#sample-<name>`,
>    `:287`) open the group before scrolling. A small `hashchange` + load handler that sets `open` on the
>    ancestor `details` of the target is enough. The same handler fixes the reported edge case of a report
>    permalink inside a closed month group in browsers other than Chrome.
> 
> Nothing here changes the sample cards, the copy-name buttons, the preview dialog, the "Use this design"
> starters or the report search.
> 
> ## What happened, in one consumer repo (timeline)
> 
> A consumer repo on v0.335.31 with about 345 reports and 11 sample designs.
> 
> | When | Event |
> | --- | --- |
> | Dec 4 | The consumer regenerated its gallery after updating to 0.335.31. All 9 month groups rendered closed, and the report search worked. |
> | Dec 4 | The user scrolled down and found the 11 sample designs as a fully open grid of large cards, with no way to fold it. |
> 
> ## Where the behaviour lives today
> 
> - `report_gallery_page.gohtml:274-277` (`sample-designs`): `<section class="samples" id="samples" …>` then
>   `<div class="gallery-grid">`. There is no `details` wrapper, so the grid is always open.
> - `report_gallery_page.gohtml:129`: the month groups use `<details class="report-month" data-month="…">`
>   with `<summary><h3>{{.Label}}</h3> <span class="month-count">…</span></summary>`. This is the pattern to
>   reuse.
> - `report_gallery_page.gohtml:136` and `:153`: the two places that render `sample-designs`, one when the
>   page has no repository reports and one after them.
> 
> ## Acceptance check
> 
> - In a repo with repository reports and samples, the regenerated gallery shows "Sample designs · N designs"
>   as one closed row styled like a month row. Clicking it shows the usual sample grid.
> - In a repo with no repository reports, the sample group renders open.
> - Clicking the "Sample designs" nav link, or opening a page URL ending in `#sample-<name>`, opens the group
>   and scrolls to the target. A `#` link to a report inside a closed month opens that month.
> - Unchanged: sample card markup, copy-name buttons, the preview dialog and the report search.
> 
> ## Out of scope
> 
> - Including sample designs in the report search.
> - Two cosmetic gaps seen in the same check, each a possible separate suggestion: Markdown text previews show
>   a horizontal rule as a literal `---` line, and the "Report kinds" list shows custom kinds by their raw
>   names (`result-ledger`, `review`).
> ```
