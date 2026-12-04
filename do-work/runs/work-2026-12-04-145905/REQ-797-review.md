## Review: REQ-797 (report gallery same-size covers, month groups, and in-page search)

**Approve** — REQ-797 delivers all card, month-group, search, capture, and prose changes cleanly, with one visual CSS cascade defect when `presentation.css` is linked.
Route B | `fc10725b` (diff `61b3ff28..fc10725b`; RED `d4b9539c`, GREEN `fde64eed`)

### What's built
- Every repository report card now shows a `1040 / 740` cover: an HTML screenshot, stripped opening text for `.md` files (ignoring stale Markdown PNGs), or a title-and-kind placeholder when no PNG exists.
- Card titles clamp to three lines with a `title` attribute, `Design unavailable.` is removed, light mode uses `#ffffff`, and repository reports render in closed newest-first `<details class="report-month">` groups with counters and a hidden-without-JS search box.
- Running `ai-report-gallery` with no arguments captures only missing HTML previews before writing the page, warns without Chromium while keeping stdout unchanged, and leaves `do-work update` (`RefreshReportGallery`) browser-free.

### Decisions / risks for you
- **CSS reset missing on `.report-month` (F1):** In any repository where `presentation.css` exists, its bare `details` and `summary` rules override the intended flat month-group layout (adding 14px rounded boxes, mixed borders, 12px gaps, a dashed open line, and bold rounded counter text). Worth fixing in a small follow-up if you want the month list clean on installed repos.
- **First `do-work update` warning (D-13):** Upgrading from an older CLI renders the new template against an older struct lacking `ReportMonths`, which preserves the old gallery page and prints one gallery warning until the user runs `ai-report gallery` once. This is the existing designed fallback and is noted in the proposed CHANGELOG entry.

### Named Checks (a–f)

#### (a) Cards
- **Same `1040 / 740` cover:** `.sample-preview` (`report_gallery_page.gohtml:38`) and `.sample-text, .sample-placeholder` (`:42`) all set `aspect-ratio: 1040 / 740` inside `.sample-cover` (`:35`). Worked cards keep their manifest image dimensions as required (`:294`).
- **Markdown text preview & stale PNG ignored:** `renderReportGalleryPage` (`report_gallery_page.go:139-144`) branches on `reportGalleryMarkdownEntry(bundle.Entry)` (`.md`, case-insensitive at `report_gallery_preview.go:130-132`). Markdown entries call `reportGalleryTextPreview` (`report_gallery_page.go:336-441`: 4096-byte read, UTF-8 safe, front matter stripped, first `#` kicker when different from title, fences/tables/HTML/images/later headings dropped, `[text](url)` -> `text`, `**`/`__`/backticks/`>` removed, list items prefixed with `• `, trimmed near 600 bytes on a word boundary) and render `<div class="sample-text">` with `<span>Markdown</span>` and no `<img>` (`report_gallery_page.gohtml:310`). Stale Markdown PNGs are never read. Empty-text Markdown falls back to the placeholder (`:310-311`).
- **HTML placeholder:** HTML entries with empty `card.Preview` render `.placeholder-cover` holding `<strong>{{.Title}}</strong><small>{{.Kind}}</small>` (`report_gallery_page.gohtml:311`, `:46-48`), using the shared kind table (`report_gallery_page.go:260-282`).
- **Title clamp & no `Design unavailable.`:** `.gallery .card-heading h3` clamps to 3 lines (`report_gallery_page.gohtml:40`), generated cards set `<h3 title="{{.Title}}">` (`:312`), and `<p>Design unavailable.</p>` is removed from both `worked-report-card` (`:300-302`) and `generated-report-card` (`:316-318`).
- **Light/dark theme:** Light tokens are `--ground: #ffffff; --panel: #fbfbf9;` (`report_gallery_page.gohtml:9`); dark tokens (`:14-16`) are byte-identical to `61b3ff28`.

#### (b) Months and search
- **Month groups:** `renderReportGalleryPage` groups bundles in catalog arrival order via `reportGalleryMonthOf(bundle.Date)` (`report_gallery_page.go:164-170`, `:285-292`), emitting one closed `<details class="report-month" data-month="{{.Key}}">` per month (newest first, `Undated` last, no `open` attribute) with `1 report` / `N reports` (`report_gallery_page.gohtml:128-133`).
- **CSS cascade issue (F1):** `.report-month` (`report_gallery_page.gohtml:52-58`) does not reset `skills/do-work-toolbox/docs/ai-report-kit/presentation.css:202-205` (`details`, `details + details`, `summary`, `details[open] summary`). Unlike `.gallery-card details` (`:68-70`), month groups sit outside `.gallery-card` and inherit rounded 2px bordered boxes, 12px gaps, a 2px dashed bottom border when open, and `font: 750 1.1rem var(--display)` on `.month-count`.
- **Search box & inline script:** `<div class="gallery-search" hidden>` stays hidden without JS and is unhidden at `report_gallery_page.gohtml:227`. Both IDs (`report-search`, `report-search-status`) go through `UnclaimedID` (`:126`, `:202-203`). `card.Search` lower-cases title, entry path, and kind (`report_gallery_page.go:157-162`, including worked cards' name + subject + path + kind) into `data-search` (`:292`, `:306`).
- **Script audit (`report_gallery_page.gohtml:199-228`):** Splits on whitespace, matches all words case-insensitively (`words.every`), hides non-matching cards and empty months, opens matching months, updates counters (`shown + ' of ' + cards.length` vs `reportCount`), sets singular/plural status (`No report matches` / `1 report matches` / `N reports match`), and restores collapsed unfiltered state on empty input or `Escape`. Live viewer feedback forms (`galleryFeedbackScript`, `:368-424`) bind across closed `<details>` cleanly and do not conflict with `filterReports`. One minor gap (F3): restored input values across reload/bfcache do not trigger `filterReports()` on load.

#### (c) Capture
- **Missing HTML only:** `handleAIReportGallery` (`report_gallery.go:48-57`) calls `captureMissingReportGalleryPreviews` (`report_gallery_preview.go:71-100`) only when `len(args) == 0`. `reportGalleryCaptureEntries(..., "", true)` (`:105-128`) skips curated worked cards, `.md` entries, and any entry whose `previews/<entry>.png` already exists as a regular file (`reportGalleryFileLink`). Existing PNGs are never recaptured during regeneration.
- **No Chromium & per-entry failures:** Missing Chromium returns one warning finding `AI-REPORT-GALLERY-PREVIEWS-MISSING` with the count (`report_gallery_preview.go:88-90`) without stopping the page write. `commandruntime/command_runtime.go:95-103` writes warnings to stderr and keeps stdout strictly `docs/report-gallery/index.html\n`. Setup errors and per-entry capture failures (`report_gallery_preview.go:92-99`, `:158-167`) become warnings and never abort the loop or page write.
- **Browser-free ordinary tests:** `TestMain` (`report_gallery_test.go:23-26`) stubs `reportGalleryBrowserDiscovery` to `""`. Only the heavy tests in `report_gallery_preview_test.go` (`:18`, `:53`, `:94`, all gated by `requireJudgeBrowser`) use Chrome. `internal/suiteinstall/suite_commands_test.go:374` pre-writes the fixture PNG so its launcher run starts no browser (D-11). Grep across `skills/do-work/tools/do-work-cli/` and `_dev/` confirms no other ordinary test invokes `ai-report-gallery` or browser discovery.
- **Refusal ordering issue (F2):** `handleAIReportGallery` runs capture before `runReportGallery` checks for linked parents or a hand-made `docs/report-gallery/index.html`.

#### (d) Entry-path sweep
1. **Static regeneration (`ai-report-gallery` with no args; used by `ai-report gallery` and `ai-report gallery add` step 4):** `handleAIReportGallery` (`report_gallery.go:48-57`) -> `captureMissingReportGalleryPreviews` -> `runReportGallery` -> `writeReportGallery` (`:328`) -> `renderReportGalleryPage` (`report_gallery_page.go:89`). Captures missing HTML previews, renders grouped/searchable page, warns on missing Chromium/failures, keeps stdout to page path. (See F2 on hand-made refusal order.)
2. **Live viewer (`ai-report-gallery --serve [--no-open]`, `just run-report-gallery`):** `handleAIReportGallery` (`:49-50`, skips capture) -> `runReportGallery` (`:122-123`) -> `serveReportGallery` (`report_gallery_feedback.go:339-382`) -> `renderReportGalleryPage(..., live)` (`:345`). Shares both card templates, month groups, and search; keeps `id="{{.UnclaimedID "project-reports"}}"` on `.report-months` (`report_gallery_page.gohtml:127`) and all feedback forms intact.
3. **Update refresh (`do-work update` / `do-work install`):** `refreshInstalledReportGallery` (`suiteinstall/suite_commands.go:227-243`) -> `RefreshReportGallery` (`report_gallery.go:61-63`) -> `runReportGallery(..., nil, versionChanged)` -> `writeReportGallery` -> `renderReportGalleryPage`. Never calls capture (D-01). Older CLI fails cleanly on `ReportMonths` and preserves the previous page with one warning (D-13).
4. **Single-entry capture (`ai-report-gallery --capture-previews <entry>`, `ai-report` writer):** `handleAIReportGallery` (`:49-50`) -> `runReportGallery` (`:86-88`) -> `captureReportGalleryPreviews` (`report_gallery_preview.go:33-66`). Contract unchanged for HTML entries (recaptures existing PNG, prints preview path, fails on missing browser or capture error); `.md` entries are now rejected with `"no non-curated HTML report has primary entry %q"` (D-12, `text/plain` branch removed).
5. **No-path capture refresh (`ai-report-gallery --capture-previews`):** Same path with `only == ""`, `onlyMissing == false` (`report_gallery_preview.go:38`). Refreshes all non-curated HTML entries, skips `.md` and curated entries, returns empty output if none exist.
6. **Non-rendering subcommands (`--list`, `--resolve`, `--prepare-generation`, `--generation-digest`, `--record-generation`, `--record-factual-review`):** All take `len(args) != 0` at `report_gallery.go:49`, skipping capture and rendering unchanged.

#### (e) Anti-bloat
- **New files:** 0 (9 modified files: 8 in Scope/write_set + 1 two-line fixture fix in `suite_commands_test.go` documented in D-11).
- **New CLI flags/options:** 0.
- **New Go helpers (12 production, 4 test):** All unexported, single-purpose, and directly tied to REQ-797 requirements:
  - `report_gallery_page.go`: `reportGalleryKindRoutes`, `reportGalleryKindName`, `reportGalleryKindLabel` (C2/D-06 shared kind table), `reportGalleryMonthOf` (G1), `reportGalleryTextPreview`, `reportGalleryPlainText`, `reportGalleryTrimText` (C1).
  - `report_gallery_preview.go`: `reportGalleryBrowserDiscovery` (D-03 test seam), `captureMissingReportGalleryPreviews` (C3), `reportGalleryCaptureEntries` (D-04 shared filter), `reportGalleryMarkdownEntry` (C1/C3 `.md` check), `captureReportGalleryEntries` (shared capture loop).
  - Tests: `TestMain`, `galleryReportCard`, `generateGalleryFixturePage` (`report_gallery_test.go`), `useRealGalleryBrowser` (`report_gallery_preview_test.go`).
- **New tests:** 6 total (4 browser-free + 2 heavy-only), 0 decorative; every test maps directly to an explicit REQ requirement or Builder Guidance check (D-09).

#### (f) Restatement Sweep
- UR-213 (report gallery covers, month groups, and search) has no sibling REQs; REQ-797 is its last integration.
- **Confirmed updated:**
  - `skills/do-work-toolbox/actions/ai-report.md:298` — now states regeneration captures missing HTML previews, no-path `--capture-previews` is only for refreshing existing previews, and Markdown entries get text previews and are never captured.
  - `skills/do-work-toolbox/docs/ai-report-guide.md:115` — now describes closed month groups with counters, **Search reports** + Escape, same-size HTML/Markdown/placeholder covers, and automatic missing HTML screenshot capture.
- **Sweep result across `skills/`, `docs/`, `_dev/primes/` (skipping CHANGELOG history and `do-work/archive/`):** None. No other shipped prose file states a cream background, a flat newest-first grid without month groups, manual preview backfill advice, or Markdown screenshot capture. (Note: this repo's own generated `docs/report-gallery/index.html` was not regenerated in this REQ, which is expected and outside shipped prose.)

### Findings

**Important:**
- **F1:** `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:52-58` — `.report-month` does not reset `skills/do-work-toolbox/docs/ai-report-kit/presentation.css:202-205` (`details`, `details + details`, `summary`, `details[open] summary`), unlike `.gallery-card details` at lines 68–70. In every repo where `presentation.css` is linked, month groups inherit `background: var(--surface)`, `border: 2px solid var(--line)` on left/right/bottom (mixing with `1px solid var(--edge)` top border), `border-radius: 14px`, `padding: 4px 18px`, `margin-top: 12px`, a `2px dashed` bottom border when open, and `.month-count` inherits `font-weight: 750; font-family: var(--display)` from `summary` (bolder than the `600` `--sans` month heading). — `impact-user-visible` → report only

**Minor:**
- **F2:** `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go:48-57` — `handleAIReportGallery` runs `captureMissingReportGalleryPreviews` before `runReportGallery` checks for a linked output parent (`:95`) or hand-made `docs/report-gallery/index.html` (`:358-364`). A refused regeneration on a hand-made page with missing HTML previews launches Chromium and writes PNGs under `docs/report-gallery/previews/` before returning `OutcomeRefused` (or attaches `AI-REPORT-GALLERY-PREVIEWS-MISSING` beside the refusal without Chromium). — `impact-user-visible` → report only
- **F3:** `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:223-227` — The inline search script does not call `if (search.value) filterReports()` on load, so browser form restoration on reload/bfcache can show a query while month groups stay collapsed and unfiltered. — `impact-user-visible` → report only
- **F4:** `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go:164-170`, `:285-292` — `reportDatePattern` (`report_index.go:39`) accepts impossible months (e.g. `2026-13-01`); `sortReportBundles` sorts that string ahead of `2026-12` while `reportGalleryMonthOf` returns `"undated"`, which would create a second `Undated` group before valid months on a malformed folder name. — `impact-negligible` → report only

**Nit:**
- **F5:** `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go:89` — `AI-REPORT-GALLERY-PREVIEWS-MISSING` always formats `"%d report previews are missing"`, producing `"1 report previews are missing"` for count 1. — `impact-negligible` → report only

### Requirements Checklist
- [x] C1: Markdown `.md` cards show stripped text preview in `1040 / 740` box, ignore stale PNG, capture skips `.md`, `text/plain` branch removed — delivered (`report_gallery_page.go:139-141, 336-441`, `report_gallery_page.gohtml:310`, `report_gallery_preview.go:121, 130-132`)
- [x] C2: HTML cards without PNG show same-size placeholder with title and kind — delivered (`report_gallery_page.gohtml:42, 46-48, 311`, `report_gallery_page.go:138, 260-282`)
- [x] C3: No-arg regeneration captures only missing HTML previews, never recaptures existing PNG, warns with count without Chromium while writing page and keeping stdout — delivered (`report_gallery.go:48-57`, `report_gallery_preview.go:71-128`)
- [x] C4: Titles clamp to 3 lines with `title` attribute; `Design unavailable.` removed from both card templates — delivered (`report_gallery_page.gohtml:40, 300-302, 312, 316-318`)
- [x] C5: Light `--ground: #ffffff; --panel: #fbfbf9;`; dark tokens unchanged — delivered (`report_gallery_page.gohtml:9, 14-16`)
- [x] G1: One `<details class="report-month">` per month, newest first, counters, `Undated` last — delivered with visual CSS bleed when `presentation.css` is linked (F1; `report_gallery_page.go:164-170, 285-292`, `report_gallery_page.gohtml:52-58, 128-133`)
- [x] G2: All month groups start closed — delivered (`report_gallery_page.gohtml:128`)
- [x] G3: Hidden-without-JS search box filters by title/path/kind (case-insensitive, all words), opens matching months with `N of M`, hides empty months, status line, Escape/clear restores collapsed page — delivered (`report_gallery_page.gohtml:126, 199-228`)
- [x] Tests: C1, C2, G1–G3 markup, C3 no-Chromium + `RefreshReportGallery` boundary, plus heavy-only capture and search tests — delivered (`report_gallery_test.go:23-26, 592-748`, `report_gallery_preview_test.go:51-150`, `suite_commands_test.go:374`)
- [x] Shipped prose: `ai-report.md:298` and `ai-report-guide.md:115` updated — delivered

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised; Deployment and Live acceptance unassessed in read-only/no-browser review)
- Ran `go vet ./internal/toolboxcommands/ ./internal/suiteinstall/` from `skills/do-work/tools/do-work-cli`: exit 0.
- Ran `go test -count=1 ./internal/toolboxcommands/ ./internal/suiteinstall/` (without `DO_WORK_HEAVY_TESTS`): both packages PASS (`74.7s` and `14.1s`), no browser launched.
- Verified RED commit `d4b9539c` vs GREEN commit `fde64eed`: all four browser-free tests and moved pins trace cleanly to REQ-797.

### Suggested Additional Testing
- **Live acceptance (unassessed):** Regenerate a gallery in a repository that has `skills/do-work-toolbox/docs/ai-report-kit/presentation.css` (or `.claude/skills/do-work-toolbox/...`) present, open it in light and dark mode in a real browser, and inspect the `.report-month` borders, padding, and `.month-count` font weight (F1).
- **Heavy browser tests (unassessed in this review):** Run `DO_WORK_HEAVY_TESTS=1 go test -run 'TestAIReportGalleryRegenerationCapturesMissingPreviews|TestAIReportGallerySearchFiltersMonthGroups|TestAIReportGalleryPreviewRejectsHTTPErrorPage' ./internal/toolboxcommands/` on a machine with Chromium to re-verify live capture and search DOM transitions after merge.
- **Deployment / first upgrade (unassessed):** Verify one `do-work update` from a pre-REQ-797 installed binary to this release confirms the D-13 warning and preservation of the prior gallery page before running `ai-report gallery`.
- **Edge case:** Check gallery regeneration against a hand-made `docs/report-gallery/index.html` in a repo that also has uncaptured HTML reports (F2), and reload after typing a search query (F3).

### Scores (on the record — not the headline)

**Overall: 94%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 95% | All C1–C5, G1–G3, capture, tests, and prose delivered; `-5%` for `presentation.css` cascade on `.report-month` (F1) |
| Code Quality | 88% | Clean Go/JS structure and safe `os.Root` I/O; `-12%` for missing `.report-month` CSS resets (F1) and pre-refusal capture order (F2) |
| Test Adequacy | 92% | Real RED-before-GREEN proof, browser-free seam + D-11 fixture, heavy browser tests; `-8%` for missing `presentation.css`-linked style check and hand-made refusal + missing preview coverage |
| Scope | 100% | Exact write set plus justified 2-line D-11 fixture; zero bloat; all decisions D-01..D-13 documented |
| Risk | Low | Non-destructive visual bleed (F1) and hand-made refusal edge case (F2); first-upgrade path handled by D-13 |
| Acceptance | Pass | Implementation and Integration verified (`go vet` + full `toolboxcommands` and `suiteinstall` suites green without browser) |

### Follow-ups created
None (5 findings report only)

## Review

**Overall: 94%** | 2026-12-04T16:11:36Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 88% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:52-58` — `.report-month` does not reset `presentation.css:202-205` (`details`/`summary`), so in every repo with `presentation.css` linked, month groups inherit rounded 2px bordered boxes, 12px gaps, a dashed open border, and bold display font on `.month-count` — `impact-user-visible` → report only

**Minor findings:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go:48-57` — `handleAIReportGallery` captures missing previews before checking for linked parents or a hand-made `docs/report-gallery/index.html`, writing PNGs or warning on a refused run — `impact-user-visible` → report only
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:223-227` — inline search script does not run `filterReports()` on load if a browser restores a query across reload/bfcache — `impact-user-visible` → report only
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go:164-170`, `:285-292` — an invalid folder month (e.g. `2026-13-01`) sorts above valid dates and maps to `"undated"`, splitting `Undated` into two groups — `impact-negligible` → report only
- (Nit) `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go:89` — warning prints `"1 report previews are missing"` when count is 1 — `impact-negligible` → report only

**Acceptance:** Pass (Approve) — Implementation and Integration verified (`go vet` and full `internal/toolboxcommands` and `internal/suiteinstall` tests pass without a browser); Deployment and Live acceptance unassessed.
**Restatement sweep:** redefined gallery card covers (HTML screenshot, Markdown text preview, HTML placeholder, no `Design unavailable.`), light background (`#ffffff`), collapsed month groups with counters and in-page search, and automatic missing HTML preview capture on static regeneration (skipping Markdown; `--capture-previews` without path is refresh-only)
**Suggested testing:** 4 items
**Follow-ups created:** None (5 findings report only)

*Reviewed by review-work action*
