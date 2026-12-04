# REQ-804 hand-back (plan-and-build agent)

Route B. Branch `worktree-agent-REQ-804-gallery-sample-designs-collapse`, tip `f7c16352`, based on main `16f73a6a` (the template is unchanged on main since `f2326eb1`).

## Commits
- `b5b5fb00` [REQ-804] RED: sample designs collapse like a month group, in-page links open their group (tests only)
- `f7c16352` [REQ-804] GREEN: sample designs sit in one collapsible group, in-page links open their group

## Files
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml` — sample group markup, CSS guard `{{if or .Reports .Samples}}` for the month-group reset, `summary h2` style, search selector `.report-month[data-month]`, `openLinkTarget` script block
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go` — new `TestAIReportGallerySampleDesignsCollapseLikeMonthGroups`
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go` — new heavy `TestAIReportGalleryInPageLinksOpenTheirGroup`; the search test selects `.report-month[data-month]`
- `skills/do-work-toolbox/docs/ai-report-guide.md` — one sentence on the sample group

## Scope changes
None. Same four files as `## Scope`.

## Red-green evidence
- RED at `b5b5fb00` (`DO_WORK_HEAVY_TESTS=1 go test -count=1 -v -run '^(TestAIReportGallerySampleDesignsCollapseLikeMonthGroups|TestAIReportGalleryInPageLinksOpenTheirGroup|TestAIReportGallerySearchFiltersMonthGroups)$' ./internal/toolboxcommands/`): markup test FAIL (no closed group, no `[data-month]` selector, no `hashchange` handler, no open group and no reset on the page without reports); heavy test FAIL with `TypeError: Cannot read properties of null (reading 'open')` (no `.sample-group` element); search test PASS.
- GREEN at `f7c16352`: `bash do-work/runs/work-2026-12-04-180923/REQ-804-probe.sh` → `REQ-804 GREEN probe: 3 tests passed` (heavy test PASS, not SKIP).

## Verification
- `DO_WORK_HEAVY_TESTS=1 go test -count=1 ./internal/toolboxcommands/...` → ok (65.5s); `go test -count=1 ./internal/toolboxcommands/...` → ok (62.7s); `go test -count=1 ./internal/suiteinstall/...` → ok (13.8s, reads the guide); `gofmt -l` and `go vet` clean. No per-file budget failure.
- Visual check: generated a scratch gallery (shipped samples plus 18 real reports) with the GREEN binary and screenshotted it in headless Chrome. The row reads "▸ Sample designs · 11 designs" in the month-row style, and loading `#samples` opened it.
- Not checked: Firefox and Safari (the suite discovers only Chromium).
- `_dev/primes/prime-kanban-board.md` rules: none applied (the board is untouched).

## Decisions
D-01 to D-09 in the REQ. The ones the integrator must know:
- D-01: the group's summary holds the `<h2 id="samples-title">`; the hint paragraph moves inside the group.
- D-03: no samples → plain section with "No samples yet.", no group.
- D-06: the link handler is unguarded and runs at load, on `hashchange`, and on a click of a link to the current hash.
- D-09: tracked `docs/report-gallery/index.html` not regenerated (same as REQ-797).

## Discovered Tasks
None.

## Proposed CHANGELOG entry
**Report gallery sample designs collapse like the month groups.** The static report gallery puts its sample designs in one "Sample designs · N designs" group styled like a month row. It starts closed after the repository reports and open when the repository has no reports. A link to `#samples`, a sample permalink or a report permalink opens the group that holds it.
What changes for an installed copy: regenerate the gallery (`do-work-toolbox ai-report gallery`) to get the collapsible sample group.

## Proposed lesson
- A test that proves "X is absent" by searching for a bare class word breaks as soon as a script names that class; search for the markup (`class="…"`), not the word.
