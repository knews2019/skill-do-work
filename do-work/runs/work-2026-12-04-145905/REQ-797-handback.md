# REQ-797 hand-back — report gallery: same-size covers, month groups, in-page search

Branch `worktree-agent-REQ-797-report-gallery-same-size-covers-month-groups-search`, tip `fde64eed`, based on `e725151d` (code identical to main `447e6519`). Pre-flight recorded by this agent inside the lock (advance phase `preflight`, outcome success).

## Commits
- `d4b9539c` [REQ-797] RED: gallery text previews, placeholders, month groups and missing-preview count
- `fde64eed` [REQ-797] GREEN: same-size gallery covers, month groups and in-page search

## Files
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go` — card `Kind`, `TextKicker`, `TextPreview`, `Search`; `ReportMonths` grouped in catalog order; Markdown text preview (4096-byte read, about 600 characters, plain string stripping); one shared kind-label table
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml` — white light tokens, 3-line clamped card titles with `title`, text and placeholder covers, closed month groups with counters, hidden search box and its script, no "Design unavailable"; live id `project-reports` on the wrapping `.report-months`
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go` — `reportGalleryBrowserDiscovery` seam, shared selection that skips Markdown, `captureMissingReportGalleryPreviews` (warnings only), shared capture loop; `text/plain` branch removed
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go` — the no-argument command captures missing previews before the page write
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go` — `TestMain` browser stub, four new tests, three moved pins
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go` — two heavy-only browser tests
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go` — one fixture line (D-11)
- `skills/do-work-toolbox/actions/ai-report.md` — backfill sentence (line 298)
- `skills/do-work-toolbox/docs/ai-report-guide.md` — gallery paragraph (line 115)

## Scope changes
- Added `report_gallery_preview_test.go` to the write set at plan time (heavy tests).
- Added `internal/suiteinstall/suite_commands_test.go` during build (D-11): its launcher test ran the real gallery command with a report lacking a preview, so it would have started a real Chromium.

## Red-green evidence
- RED at `d4b9539c`: `go test -run TestAIReportGallery ./internal/toolboxcommands/` failed 6 tests for the stated reasons: no text cover on the Markdown card, no placeholder cover, `month groups = 0; want 3`, no missing-preview warning, plus the two moved pins (`<h3 title=…>`, legacy text cover).
- GREEN at `fde64eed`: `bash do-work/runs/work-2026-12-04-145905/REQ-797-probe.sh` → "REQ-797 GREEN probe: 4 tests passed" (run from the worktree).

## Verification
- `go test -count=1 ./internal/toolboxcommands/` at `fde64eed`: ok (51.0 s), no browser started (TestMain stub). An earlier full run before the stub existed: ok (61.2 s).
- `go test -count=1 ./internal/suiteinstall/`: ok (16.2 s).
- `DO_WORK_HEAVY_TESTS=1 go test -run 'TestAIReportGalleryRegenerationCapturesMissingPreviews|TestAIReportGallerySearchFiltersMonthGroups|TestAIReportGalleryPreviewRejectsHTTPErrorPage'`: all PASS with a real Chrome.
- `go vet` on both packages and `gofmt -l`: clean.
- Manual: built the CLI into scratch, generated a 4-report demo gallery. The first run captured the 3 missing HTML previews and skipped the Markdown report; the second run captured nothing (0.01 s). A headless screenshot showed the white page, month groups with counters, the Markdown text cover at the screenshot's size, and the clamped long title.
- Kanban prime rules: none applied (no board change).
- Not run, by the guide: `_dev/tests/maintainer-verify.sh`.

## Decisions
D-01 to D-09 (plan) and D-10 to D-13 (build) are in the REQ. For the integrator:
- D-01: capture runs only on `ai-report-gallery` with no arguments, never in `do-work update`.
- D-02: the missing count is a warning finding `AI-REPORT-GALLERY-PREVIEWS-MISSING` on stderr. Stdout stays the page path, and captured PNGs appear in `changes` only.
- D-13: the first `do-work update` to this version renders the new layout with the older running CLI. That fails on `ReportMonths`, keeps the old page and prints one gallery warning, which is the existing designed path. `ai-report gallery` once fixes it. Worth one sentence in the CHANGELOG entry.

## Discovered Tasks
none

## Proposed CHANGELOG entry
**Report Gallery Cards Share One Size, Grouped by Month with an In-Page Search.** Every repository report card now has a cover of one size: the screenshot of an HTML report, the opening text of a Markdown report, or a quiet placeholder with the title and kind. Titles stop at three lines, and the light page is white. Reports sit in closed month groups, newest first, each with a counter, and a search box filters them by title, path and kind. `ai-report gallery` now captures missing HTML screenshots itself when Chromium is installed, and otherwise warns with the count. What changes for an installed copy: the regenerated gallery looks and groups differently, and the first `do-work update` to this version keeps the old gallery page with one warning, so run `ai-report gallery` once.

## Proposed lesson
- [family: test-hook-scope] A `TestMain` stub only covers tests that run in the same process. A test elsewhere that runs the real CLI through its launcher (`suiteinstall` `TestVersionChangingUpdateRendersInstalledGalleryLayout`) reaches the real browser discovery. When a command gains a side effect such as starting a browser, grep every test that runs it as a process, not only the package's own tests.
