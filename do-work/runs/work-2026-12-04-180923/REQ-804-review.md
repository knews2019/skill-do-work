# Review: REQ-804 (Report Gallery Sample Designs Collapse)

**Approve** — The sample-designs section collapses like the month groups, links open their groups, and all unit and browser tests pass. One important non-blocking script guard issue (F1) stays report only.
Route B | `8d6bd67d..f4e61ace`

### What's built
- The gallery template wraps the sample grid in `<details class="report-month sample-group">` with a "Sample designs · N design(s)" summary. It renders closed after repository reports, open when there are no repository reports, and as a plain "No samples yet." section when there are no samples.
- The month-group reset CSS now emits whenever reports or samples exist, the report search narrows to `.report-month[data-month]`, and an inline `openLinkTarget` block opens closed groups for `#samples`, `#sample-<name>`, and worked-report `#<name>` links.
- Unit and heavy Chromium tests cover the markup, CSS guard, search isolation, and link handler. The AI report guide adds one sentence documenting the collapsed/open rule and link behavior.

### Decisions / risks for you
- **F1 (report only, default: fix none or wrap `decodeURIComponent` in one `try/catch`).** Opening the gallery with a malformed percent-encoded hash such as `#%E0%A4%A` aborts the rest of the inline script on load, hiding the report search box and disabling the sample preview modal. Gallery-generated links never emit `%`, so this only happens on a manually broken URL.

### Findings

**Important:**
- **F1** (`important`) — [report_gallery_page.gohtml:205](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:205) and [report_gallery_page.gohtml:215](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:215) — Unguarded `decodeURIComponent(location.hash.slice(1))` runs synchronously at top level of the single inline `<script>` before registering `hashchange`, the report search block, and the sample preview dialog block. **Failure scenario:** A reader opens a truncated or hand-edited gallery URL like `docs/report-gallery/index.html#%E0%A4%A` or `#100%`. Line 205 throws an uncaught `URIError`, stopping the script at line 215. The `<div class="gallery-search" hidden>` element stays hidden so search never appears, clicking a sample cover navigates directly to the raw PNG instead of opening the preview dialog, and later `hashchange` or same-hash clicks do not open closed groups. Wrapping `decodeURIComponent` in `try/catch` fixes it in one line. — `impact-user-visible → report only`

**Minor:**
- None.

**Nit:**
- None.

### Required Checks (a–h)

**(a) Search script selector and sample-group isolation — Pass.**
In [report_gallery_page.gohtml:228](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:228), `months` now queries `.report-month[data-month]`. Every month group carries `data-month="{{.Key}}"` (line 129), while the sample group carries `class="report-month sample-group"` with no `data-month` attribute (line 298). `filterReports` only iterates `months`, so typing a query or pressing Escape never hides, closes, rewrites `.month-count`, or counts the sample group. The heavy browser test `TestAIReportGalleryInPageLinksOpenTheirGroup` proves that search and Escape leave an open sample group open and visible.

**(b) Month-group reset CSS before and after — Pass.**
Before (`8d6bd67d`), lines 52–59 sat inside `{{if .Reports}}` (opened at line 41, closed at line 60). After (`f4e61ace`), `{{if .Reports}}` closes at line 52 and lines 52–60 sit in `{{if or .Reports .Samples}}`.
- On a page with samples and no reports, `.generated-design`, `.sample-text`, `.sample-placeholder`, and `.gallery-search` stay omitted, while `.report-month` reset rules and `.month-count` now render and override `presentation.css` bare `details`/`summary` styles.
- On a page with reports, the emitted CSS is identical to before except the comment mentions the sample group and line 56 adds `.gallery .report-month > summary h2` alongside `h3`, which matches only the sample group heading. Nothing else changes.

**(c) In-page link handler `openLinkTarget` — Partial (see F1).**
In [report_gallery_page.gohtml:204-221](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:204-221):
- `#samples`: finds `<section id="samples">`, matches `:scope > .sample-group`, opens `.sample-group` if closed, and calls `scrollIntoView()`. Works on load, `hashchange`, and same-hash click (lines 218–221).
- `#sample-<name>`: finds `<article id="sample-<name>">`, walks ancestor `<details>` up to `.sample-group`, opens it, and scrolls into view.
- `#<name>` (worked report permalink): finds `<article id="<name>">`, walks up to its month `<details class="report-month">`, opens it, and scrolls into view.
- Empty hash (`""` or `"#"`) and unknown hash (`#missing`): `target` is falsy or `null`, so the handler returns early and does nothing harmful.
- Malformed percent-encoded hash (for example `#%E0%A4%A`): `decodeURIComponent` throws an uncaught `URIError` at line 205. Because `openLinkTarget()` runs synchronously at top level (line 215) in the same `<script>` tag before the search block (lines 223–253) and the preview-dialog block (lines 254–288), that uncaught error stops the rest of the script at load. Search stays hidden, the preview modal does not attach, and `hashchange` never registers. This matters enough to report as **F1 (`important`, `impact-user-visible → report only`)**, because one bad URL fragment breaks unrelated page features, even though gallery-emitted links themselves never contain `%`.

**(d) Closed/open rule — Pass.**
In [report_gallery_page.gohtml:297-318](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:297-318):
- Reports + samples (called at line 153): renders `<details class="report-month sample-group">` closed, with `Sample designs · N design(s)`.
- No reports + samples (called at line 136): renders `<details class="report-month sample-group" open>` open, with `Sample designs · N design(s)`.
- No samples (either line 136 when no reports, or line 153 when reports exist without worked reports): renders the plain `<div class="section-note"><h2 id="samples-title">Sample designs</h2></div>` and `<p>No samples yet.</p>` with no `<details>` and no count.
- Reports + worked reports + no samples: line 153 condition is false, so `sample-designs` does not render at all (unchanged).

**(e) Heavy browser test execution and proof — Pass.**
Ran `DO_WORK_HEAVY_TESTS=1 go test -count=1 -v -run Gallery ./internal/toolboxcommands/` from `skills/do-work/tools/do-work-cli`: all 23 gallery tests passed (exit 0, 11.03s). Both heavy browser tests reported `PASS`, not `SKIP`:
- `TestAIReportGallerySearchFiltersMonthGroups`: `PASS` (1.55s)
- `TestAIReportGalleryInPageLinksOpenTheirGroup`: `PASS` (1.43s)

In [report_gallery_preview_test.go:194-220](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go:194-220), `viaHashChange` uses `history.replaceState` plus `window.dispatchEvent(new HashChangeEvent('hashchange'))` for `#sample-two-measures` and `#worked-one`, avoiding Chrome's built-in fragment-navigation auto-open. The `#samples` case sets `#samples` with `history.replaceState` and clicks `.gallery-nav a[href="#samples"]` on the already-current hash, where no `hashchange` fires and `#samples` sits outside `<details>`. This proves the handler works on its own.

**(f) Entry-path sweep — Pass.**
- **Template calls of `"sample-designs"`:** Two sites in `report_gallery_page.gohtml`: line 136 (when `.Reports` is empty) and line 153 (when `.Reports` is non-empty and either `not .HasWorkedReports` or `.Samples`). Both pass `.` and produce the intended closed/open/no-samples output.
- **Callers and commands rendering the gallery:**
  1. `do-work-cli ai-report-gallery` (`handleAIReportGallery` at `report_gallery.go:48`) -> `writeReportGallery` -> embedded template.
  2. `do-work update` / suite install (`refreshInstalledReportGallery` at `suite_commands.go:227` -> `RefreshReportGallery` at `report_gallery.go:61`) -> `installedReportGalleryTemplate` when `versionChanged` is true, or embedded template otherwise. No new Go template fields were added, so an older binary upgrading to this template parses and renders cleanly. `go test -count=1 ./internal/suiteinstall/` passed (14.58s).
  3. `do-work-cli ai-report-gallery --serve` / `just run-report-gallery` (`serveReportGallery` at `report_gallery_feedback.go:339`) -> `renderReportGalleryPage` with `live != nil`. Live feedback uses separate `<style>`/`<script>` blocks and `.review-details`, with no CSS or script conflict.
- **In-page links targeting IDs:**
  - `#samples` (line 120) -> `<section id="samples">` -> opens `:scope > .sample-group`. Worked report names require a hyphen (`^[a-z]+(-[a-z]+){1,2}$` in `report_gallery_worked.go:20`), so `"samples"` cannot collide with a worked report ID.
  - `#sample-<name>` (line 310) -> `<article id="{{.AnchorID}}">` inside `.sample-group` -> opens `.sample-group`.
  - `#<name>` (line 325) -> `<article id="{{.Name}}">` inside `.report-month` -> opens that month group.
  - Other nav links (`#generated-designs`, `#report-kinds`, `#presets`, `#add-sample`) target sections outside any `<details>` and without `:scope > .sample-group`, so `openLinkTarget` is a harmless no-op.
  - Nested IDs inside card `<details>` (`#prompt-<name>`, `#worked-prompt-<name>`, `#samples-title`, `#name-<name>`) also open all ancestor `<details>` via the `closest('details')` loop.
- **JavaScript-off behavior:** Every month group and the sample group are native `<details>` elements that open by click. Without reports, `<details ... open>` renders open in static HTML. Without JS, search stays hidden and preview covers stay plain links to the image.

**(g) Anti-bloat count — Clean (0 bloat).**
- Unrequested helpers: 0
- Unrequested options or flags: 0
- Unrequested files touched: 0 (4 declared Scope files, +175 / -10 lines)
- Decorative tests: 0 (1 focused unit test covering all markup/CSS/selector assertions, 1 focused heavy browser test, and 1 cross-REQ selector fix traced to REQ-797)

**(h) Restatement Sweep — Clean (0 stale shipped statements).**
Ran `git grep -n -i "sample design" f4e61ace -- skills/` and checked `skills/do-work-toolbox/actions/ai-report.md` and `skills/do-work-toolbox/docs/ai-report-guide.md`.
- `skills/do-work-toolbox/docs/ai-report-guide.md:115` was updated in this diff and matches the new closed/open and link behavior.
- `skills/do-work-toolbox/docs/ai-report-guide.md:117` describes copy, Use this design, Permalink, and presets — still accurate.
- `skills/do-work/CHANGELOG.md:394` is a historical entry from 0.333.x describing section order only — still accurate and historical.
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go:380,388,408` are test fixture strings for upgrade checks (`>Sample designs</h2>` still holds).
- No shipped prose claims that sample designs are always open or not collapsible.

### Requirements Checklist

- [x] One collapsible `<details class="report-month sample-group">` with "Sample designs · N design(s)" summary styled like a month row — delivered
- [x] Closed when the page has repository reports, `open` when it has none, plain "No samples yet." section when no samples — delivered
- [x] In-page link handler opens the group for `#samples`, `#sample-<name>`, and worked report `#<name>` — delivered (with F1 edge-case finding on malformed `%` hashes)
- [x] Shipped prose in `skills/do-work-toolbox/docs/ai-report-guide.md` updated — delivered
- [x] Sample cards, copy-name buttons, preview dialog, starter prompts, and report search unchanged — delivered

### Acceptance Testing

**Result: Pass** (Implementation and Integration stages exercised)
- Ran `DO_WORK_HEAVY_TESTS=1 go test -count=1 -v -run Gallery ./internal/toolboxcommands/` — 23/23 tests PASS (including `TestAIReportGallerySampleDesignsCollapseLikeMonthGroups`, `TestAIReportGallerySearchFiltersMonthGroups`, and `TestAIReportGalleryInPageLinksOpenTheirGroup`).
- Ran `go test -count=1 ./internal/suiteinstall/` — PASS (14.58s).
- Ran `go vet ./internal/toolboxcommands/ ./internal/suiteinstall/` — clean (exit 0).

### Suggested Additional Testing

- **Deployment (unassessed):** After the integrator cuts the release commit, confirm a version-changing `do-work update` regenerates `docs/report-gallery/index.html` cleanly in a consumer repository.
- **Live acceptance / environment-specific testing (unassessed):** Open a regenerated gallery in Firefox and Safari to verify `#samples`, `#sample-<name>`, and `#<worked-name>` fragment links open closed groups and scroll cleanly, and inspect the collapsed and expanded sample-group spacing visually in light and dark mode.
- **Edge case:** Load a generated gallery URL with a malformed hash (`index.html#%E0%A4%A`) and with `#samples` on initial page load if F1 is fixed later.

### Scores (on the record — not the headline)

**Overall: 94%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All 4 requirements and 4 acceptance criteria delivered |
| Code Quality | 88% | Clean, minimal diff; F1 unguarded `decodeURIComponent` can abort inline script on load |
| Test Adequacy | 90% | Unit and heavy browser tests PASS and prove handler; no malformed-hash or load-with-hash browser test |
| Scope | 100% | Exact 4 Scope files, D-01..D-09 documented, zero bloat |
| Risk | Low | F1 only triggers on manually broken `%` URL fragments; no template compatibility risk |
| Acceptance | Pass | Implementation and Integration verified with unit, suiteinstall, and heavy browser tests |

### Follow-ups created
- None (1 finding report only)

---

## Review

**Overall: 94%** | 2026-12-04T19:58:52Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 88% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1 (`report_gallery_page.gohtml:205,215`): unguarded `decodeURIComponent(location.hash.slice(1))` at top-level load throws `URIError` on a malformed percent-encoded hash (e.g. `#%E0%A4%A`) and stops the rest of the inline script, leaving search hidden and the preview modal and `hashchange` handler unwired — impact-user-visible → report only

**Minor findings:** None
**Acceptance:** Pass — Implementation and Integration verified (`DO_WORK_HEAVY_TESTS=1 go test -count=1 -v -run Gallery ./internal/toolboxcommands/` 23/23 PASS, `suiteinstall` PASS, `go vet` clean)
**Restatement sweep:** redefined gallery sample-designs presentation (now collapsible group, closed after reports and open without them) — no stale shipped prose found across `skills/`
**Suggested testing:** 3 items
**Follow-ups created:** None (1 finding report only)

*Reviewed by review-work action*
