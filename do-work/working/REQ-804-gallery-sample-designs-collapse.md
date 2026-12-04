---
id: REQ-804
title: 'Addendum: report gallery sample designs collapse like the month groups'
status: claimed
created_at: 2026-12-04T18:13:09Z
user_request: UR-216
addendum_to: REQ-797
domain: frontend
prime_files: [_dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go, skills/do-work-toolbox/docs/ai-report-guide.md]
claimed_at: 2026-12-04T18:16:02Z
dispatch_at: 2026-12-04T18:16:27Z
---
# Addendum: Report Gallery Sample Designs Collapse Like the Month Groups
## What
Make the "Sample designs" grid in the static report gallery one collapsible group styled like a month group, with a "Sample designs · N designs" summary. It starts closed when the page has repository reports and open when it has none. In-page links (the `#samples` nav link, each sample permalink, and a report permalink inside a closed month group) open the group that holds their target.

## Prior Implementation
REQ-797 (report gallery: every card shows its report at one size, reports grouped by month with an in-page search), commit `4e2403a4`, shipped in 0.335.31. It put repository reports into one closed `<details class="report-month">` group per month with an "N reports" counter, added a search box that filters cards by title, path and kind, and reset the report kit's bare `details`/`summary` styles for the month groups (review fix F1, commit `f2326eb1`). Files: `report_gallery_page.go`, `report_gallery_page.gohtml`, `report_gallery_preview.go`, `report_gallery.go`, `report_gallery_test.go`, `report_gallery_preview_test.go` (all in `skills/do-work/tools/do-work-cli/internal/toolboxcommands/`), `skills/do-work-toolbox/actions/ai-report.md`, `skills/do-work-toolbox/docs/ai-report-guide.md`. It left the sample-design section unchanged on purpose (UR-213 batch constraint). Its integrator noted: "a worked report's # permalink now points into a closed month group. Headless Chrome opens the group on fragment navigation …; other browsers were not checked → report only." This REQ closes that note.

## Why
After 0.335.31 every repository-report block starts collapsed, so the always-open grid of large sample cards became the longest part of the page. In a consumer repo with about 345 reports and 11 samples, the user regenerated the gallery, scrolled down, and asked: "sample designs are not collapsible, it should be right?"

## Detailed Requirements
1. **One collapsible group.** In the `sample-designs` template (`report_gallery_page.gohtml:274-291`), wrap the sample grid in `<details class="report-month sample-group">` whose summary reads "Sample designs · N designs", with N from `len .Samples` and "1 design" for one. It looks like a month row: reuse the `.report-month` styles.
2. **Open/closed rule.** The group renders closed when the page has repository reports (the call at `report_gallery_page.gohtml:153`, after the reports). It renders `open` when the page has no repository reports (the call at `:136`), because the samples are then the main content.
3. **Links open their group.** A `hashchange` and load handler sets `open` on the `details` that holds the target before the page scrolls to it. It covers the nav link `#samples` (`:120`), every sample permalink `#sample-<name>` (`:287`, ids from `page.UnclaimedID("sample-" + sample.Name)` at `report_gallery_page.go:175`), and a report permalink (`#<name>`) inside a closed month group. The last case is REQ-797's integrator note: Chrome opens the group by itself, other browsers were not checked.
4. **Shipped prose.** `skills/do-work-toolbox/docs/ai-report-guide.md:115` says "**Sample designs** follows the reports and appears first in a repository without reports." Add that the samples sit in one group that starts closed after the reports and open when the repository has no reports.

## Acceptance
- In a repo with repository reports and samples, the regenerated gallery shows "Sample designs · N designs" as one closed row styled like a month row. Clicking it shows the usual sample grid.
- In a repo with no repository reports, the sample group renders open.
- Clicking the "Sample designs" nav link, or opening a page URL ending in `#sample-<name>`, opens the group and scrolls to the target. A `#` link to a report inside a closed month opens that month.
- Unchanged: sample card markup, copy-name buttons, the preview dialog and the report search.

## Out of Scope
- Sample designs in the report search (the source excludes it).
- Markdown text previews show a horizontal rule as a literal `---` line: a possible separate suggestion, not captured.
- The "Report kinds" list shows custom kinds by their raw names (`result-ledger`, `review`): a possible separate suggestion, not captured.

## Constraints
- Unchanged: the sample cards, the copy-name buttons, the preview dialog, the "Use this design" starters and the report search.
- Without JavaScript, every group still opens by click (the search script's own rule, `report_gallery_page.gohtml:201-202`).

## Dependencies
None. `addendum_to: REQ-797` only links the history; REQ-797 is completed.

## Builder Guidance
- **The search script would catch the sample group.** `filterReports` collects `document.querySelectorAll('.report-month')` (`report_gallery_page.gohtml:205`). A sample group carrying `report-month` would be hidden by any search (its cards carry no `data-search`, so `shown === 0`), closed by Escape (`month.open = words.length > 0 && shown > 0`), and would break on `month.querySelector('.month-count')` if it has no such element. Narrow the search's selector to the month groups (for example `[data-month]` or `.report-months > .report-month`). The heavy browser test at `report_gallery_preview_test.go:120` uses the same `.report-month` selector; its fixture has no samples today, but keep it reading month groups only.
- **The `.report-month` CSS is emitted only when the page has reports.** The rules at `report_gallery_page.gohtml:52-59` sit inside `{{if .Reports}}` (opened at `:41`, closed by the `{{end}}` at `:60`). On a page with no reports, the open sample group would get the report kit's bare `details`/`summary` styles (`presentation.css`), the exact F1 defect REQ-797's review found. Emit the reset whenever the sample group renders.
- **`#samples` targets the section, not something inside the group.** `id="samples"` is on the `<section>` (`:274`) that will contain the `details`, so "open the ancestor `details` of the target" does nothing for the nav link. The handler also opens a group inside the target (or the builder moves the id; either is fine).
- **Where the handler fits.** The inline script runs from `report_gallery_page.gohtml:168` to `:266`. The copy-button loop (`:190-199`) is unconditional; the reports block starts at `:200` (`{{if .Reports}}`) and the samples dialog block at `:231` (`{{if .Samples}}`). The handler serves both month groups and the sample group, so it fits as its own block after the copy loop, guarded by `{{if or .Reports .Samples}}` or unguarded. Clicking a link whose hash already equals `location.hash` fires no `hashchange`; a click listener on in-page `a[href^="#"]` links covers that case.
- **No samples, no group.** When the page has reports but no samples and no worked reports, `sample-designs` still renders and shows "No samples yet." (`:153` condition, `:290`). Capture's recommendation (DECIDE & STATE, the builder may differ with a stated reason): render no `details` and no count in that case; keep the plain section.
- **Which tests run without a browser** (normal `go test ./internal/toolboxcommands/` from `skills/do-work/tools/do-work-cli`, in `report_gallery_test.go`): the closed `<details class="report-month sample-group">` without `open` on a page with reports; the same group with `open` on a page without reports (extend `TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples`, `report_gallery_test.go:28`, which already builds both pages); the "N designs" / "1 design" summary; no group when there are no samples; the reset CSS present on a page without reports; the search selector no longer matching the sample group; the handler present in the script. The existing month-group regex at `report_gallery_test.go:660` matches `class="report-month"` exactly, so a `report-month sample-group` class does not change its count of 3.
- **Which behaviour only a heavy browser test proves** (`report_gallery_preview_test.go`, gated by `requireJudgeBrowser`, `report_judge_test.go:22-30`: skips unless `DO_WORK_HEAVY_TESTS=1` and a Chromium browser is found): that the nav link `#samples`, a `#sample-<name>` URL and a report `#<name>` URL each open their closed group; that typing in the search and pressing Escape leave the sample group's visibility and open state alone. Trap: headless Chrome itself opens a closed `details` on fragment navigation into it (REQ-797 integrator check), so a plain page load with `#sample-<name>` or a report hash passes even with no handler. To prove the handler, change the hash with `history.replaceState` and dispatch a `HashChangeEvent`, or use `#samples`, whose target sits outside the group and is not opened by Chrome. The suite discovers only Chromium, so Firefox and Safari behaviour stays a manual check.
- **Release:** a shipped template change, so a normal suite version bump and root changelog entry per `_dev/primes/prime-releases.md`.
- Certainty: high on what to change; the exact handler code and the summary markup are the builder's.

## Context
Every citation in the source was written against 0.335.31 and re-checked at capture against main at 0.335.31 (`skills/do-work/actions/version.md:5`). The template has not changed since REQ-797's review fix (`git log 4e2403a4..HEAD` on it is empty).

| Source citation | At 0.335.31 |
| --- | --- |
| `report_gallery_page.gohtml:274-291` `sample-designs` block | holds: `{{define "sample-designs"}}` + `<section class="samples" id="samples" …>` at 274, `<div class="gallery-grid">` at 277, `{{end -}}` at 291 |
| `:274-277` no `details` wrapper | holds |
| `:129` month group `<details class="report-month" data-month="…">` with `<summary><h3>…</h3> <span class="month-count">…</span></summary>` | holds (the span also carries `data-total`) |
| `:136` `sample-designs` when no repository reports | holds: `{{else}}{{template "sample-designs" .}}{{end}}` |
| `:153` `sample-designs` after the reports | holds: `{{if and .Reports (or (not .HasWorkedReports) .Samples)}}{{template "sample-designs" .}}{{end}}` |
| `:120` nav link `#samples` | holds, rendered only when `.Samples` |
| `:287` sample `Permalink` `#{{.AnchorID}}` | holds, inside the card's "Use this design" `details` |

## Capture Decisions
- **Addendum, not a new feature REQ:** the source is a follow-up to REQ-797, which is archived, so `addendum_to: REQ-797` per capture's Step 2 table. It extends REQ-797.
- **Open/closed rule** is the source's own: closed when repository reports come first, open when the page has none.
- **The same handler covers the report-permalink edge case** from REQ-797's integration report; no separate REQ.
- **"No samples" case:** recommended no group (Builder Guidance), a reversible builder call.
- **Validation of the proof:** the acceptance checks come from the source the user's session wrote, but the user did not confirm the test shape, so the proof is recorded as inferred.
- **Classification:** `domain: frontend` (template, CSS and inline script). `tdd: true`: `report_gallery_test.go` can fail first on the missing `sample-group` markup. `impact-user-visible`: every gallery reader sees the change. `effort-mechanical`: one template, two test files and one prose line, with the traps named above. No `priority:`: the source ranks no timing.
- **Lessons:** the only matching satellite does not fit the budget (see the dropped section).
- **Red flag check:** the source opens with "paste everything below the horizontal rule into a Claude Code session". That is a usage note for a human, not an instruction to this capture; nothing in it was acted on beyond recording it.

## Red-Green Proof
**RED prompt/case:** in `TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples` (`report_gallery_test.go:28`), assert that the page with a repository report holds `<details class="report-month sample-group">` without `open` and a "1 design" summary, and that the page without reports holds the same group with `open`; run `go test ./internal/toolboxcommands/ -run Gallery` from `skills/do-work/tools/do-work-cli`.
**Why RED now:** the `sample-designs` template has no `details` wrapper and no count; the grid is always open.
**GREEN when:** both assertions pass, the search selector no longer matches the sample group, the existing gallery tests pass without a browser, and the heavy browser test (with `DO_WORK_HEAVY_TESTS=1`) shows `#samples`, `#sample-<name>` and a report hash each opening their closed group.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "catalog order of same-minute bundles" in the gallery code; relevant family `silent-skip-reads-as-red` (a heavy browser test that skips without a browser is not a pass).

## Full Context
See `do-work/user-requests/UR-216/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-sample-designs-collapse.md ("sample designs are not collapsible, it should be right?")*
