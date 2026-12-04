---
id: REQ-797
title: 'Report gallery: every card shows its report at one size, reports grouped by month with an in-page search'
status: completed
created_at: 2026-12-04T15:20:09Z
user_request: UR-213
domain: frontend
prime_files: [_dev/primes/prime-releases.md, _dev/primes/prime-action-files.md]
tdd: true
maintenance: false
route: B
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go, skills/do-work-toolbox/actions/ai-report.md, skills/do-work-toolbox/docs/ai-report-guide.md]
claimed_at: 2026-12-04T15:25:06Z
dispatch_at: 2026-12-04T15:25:27Z
builder_handback_at: 2026-12-04T16:03:44Z
integration_at: 2026-12-04T16:04:00Z
review_at: 2026-12-04T16:14:31Z
kb_status: pending
heavy_verified_at: 2026-12-04T16:20:15Z
heavy_verified_revision: 4e2403a430ddda8a3cc919ef0b60998f3a846676
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-04T15:28:40Z
  basis:
    - Route B
    - 8-file write set
    - 9 acceptance criteria
commit: 4e2403a430ddda8a3cc919ef0b60998f3a846676
completed_at: 2026-12-04T16:20:27Z
release_at: 2026-12-04T16:20:27Z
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
- [x] **[PLAN]:** Text cover, placeholder cover and month groups in the page data and template; capture of missing HTML previews only in the no-argument gallery command, warnings only (D-01 to D-09).
- [x] **[APPLY]:** RED d4b9539c, GREEN fde64eed on worktree-agent-REQ-797-report-gallery-same-size-covers-month-groups-search; the eight Scope files plus one suiteinstall fixture line (D-11).
- [x] **[UNIFY]:** git diff --stat e725151d fde64eed: 9 files, 685+/64-. go test of toolboxcommands (51.0 s, no browser) and suiteinstall (16.2 s) pass; the heavy browser tests pass with a real Chrome; go vet and gofmt clean; no debug output.
*Source: do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-cards-show-every-report.md and do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-month-groups-and-search.md plus the two maintainer approvals, verbatim in UR-213*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** The REQ names every change with exact CSS, markup shapes, file:line anchors and tests, all in one Go package plus two prose files. The open points are local reads (how warnings reach the user without changing stdout, where the update path enters, which existing assertions pin today's markup) and small choices the capture left to the builder, recorded as D-01 to D-09. No design question is open.

**Planning:** Not required

## Decisions

The REQ has no Open Questions. The choices the capture left to the builder are fixed here.

- **D-01 (DECIDE & STATE, plan)** — C3 runs only on the `ai-report-gallery` command with no arguments (`handleAIReportGallery`), never on `RefreshReportGallery` (the `do-work update` path). This is the capture's recommendation: a suite update must not start a headless Chromium. Value: update stays fast and browser-free. Risk: after an update, new HTML reports show the placeholder until the next `ai-report gallery`; `ai-report-guide.md:137` needs no new sentence.
- **D-02 (DECIDE & STATE, plan)** — The no-Chromium count and any per-entry capture failure during regeneration are warning findings (`AI-REPORT-GALLERY-PREVIEWS-MISSING`, and the capture failure downgraded to a warning), not stdout lines. Text mode prints warnings to stderr as one line each (`commandruntime/command_runtime.go:95-103`), so stdout keeps its contract of exactly the page path (pinned by `report_gallery_test.go:207` and `:294`). Captured previews are listed in `changes` only. Value: no stdout contract change, nothing silent (family silent-skip-reads-as-red). Risk: none.
- **D-03 (DECIDE & STATE, plan)** — Test seam: a package variable `reportGalleryBrowserDiscovery = discoverJudgeBrowser` in `report_gallery_preview.go`, used by both capture paths, and a `TestMain` in `report_gallery_test.go` that sets it to return `""` for the whole package. The two heavy tests put the real discovery back for their own run. Value: no ordinary `go test` can start a browser, whichever test regenerates a gallery. Risk: none; other browser users (`report_judge.go:136`, `report_second_opinion.go:1674`) keep calling `discoverJudgeBrowser` directly.
- **D-04 (DECIDE & STATE, plan)** — Capture selection: an entry qualifies when it is a non-curated generated source, its extension is not `.md`, and (regeneration only) `previews/<entry>.png` is not a regular file. `--capture-previews` with no path now also skips `.md`; `--capture-previews <x.md>` fails with the existing "no non-curated report" message. Value: one shared selection. Risk: none.
- **D-05 (DECIDE & STATE, plan)** — Text preview rules: read at most 4096 bytes; skip a leading `---` front-matter block; the first `#` heading becomes a kicker only when it differs from the card title (case-insensitive); later headings, table rows (`|`), fenced code, HTML lines and images are dropped; `[text](url)` becomes `text`; `**`, `__`, backticks and a leading `>` are removed; list items become their own paragraph with a `• ` prefix; consecutive lines join into one paragraph; stop near 600 characters on a word boundary with `…`. Rendered as a kicker plus `<p>` per paragraph inside `.sample-text`. A Markdown file with no text left gets the C2 placeholder.
- **D-06 (DECIDE & STATE, plan)** — The placeholder shows the title (clamped to 4 lines) and the kind label in a quiet style on `--panel`. Kind label: the existing route labels ("Completed work", "Proposal", "Root cause", "Architecture report"), `unknown` reads as "Completed work" like `reportGalleryKinds`, any other kind as its raw value. The label list moves into one shared table used by both.
- **D-07 (DECIDE & STATE, plan)** — `data-search` holds title, entry path and kind label, lower-cased. A worked card's title is its name plus its subject line (the subject is the readable title of a worked card); its kind is the manifest kind.
- **D-08 (DECIDE & STATE, plan)** — `page.Reports` stays filled beside the new `ReportMonths`, because the template's `{{if .Reports}}` switches read it. The live id `project-reports` moves to one wrapping `<div class="report-months">`. The search ids go through `UnclaimedID` so a worked report named `report-search` cannot collide.
- **D-09 (DECIDE & STATE, plan)** — Test names (fixed for the probe): `TestAIReportGalleryMarkdownCardShowsTextPreview` (C1), `TestAIReportGalleryHTMLCardWithoutPreviewShowsPlaceholder` (C2), `TestAIReportGalleryGroupsReportsByMonthNewestFirst` (G1, G2, G3 markup, C4, C5), `TestAIReportGalleryRegenerationReportsMissingPreviewsWithoutBrowser` (C3 no-Chromium path and the D-04 selection through its count). Heavy-only, in `report_gallery_preview_test.go`: `TestAIReportGalleryRegenerationCapturesMissingPreviews` and `TestAIReportGallerySearchFiltersMonthGroups`.

- **D-10 (DECIDE & STATE, build)** — The RED commit holds the four browser-free tests and the moved pins only; `TestMain` and the two heavy tests land with GREEN because they name the new discovery variable. Value: RED compiles and fails on behavior. Risk: none.
- **D-11 (DECIDE & STATE, build)** — `internal/suiteinstall/suite_commands_test.go` (`TestVersionChangingUpdateRendersInstalledGalleryLayout`) runs the real `ai-report-gallery` through the launcher, outside `TestMain`, and its fixture report had no preview, so it would start a real Chromium on any machine that has one. Its fixture now writes that preview first (one line, outside the planned write set). Value: no ordinary test starts a browser. Risk: none; the test checks layout, not capture.
- **D-12 (DECIDE & STATE, build)** — `--capture-previews <x.md>` now fails with "no non-curated HTML report has primary entry", one word more than before, so the message says why a Markdown entry is refused.
- **D-13 (DECIDE & STATE, build)** — Upgrade note for the integrator: `do-work update` renders the newly installed layout with the running, older CLI (`report_gallery.go:49-53`). An older CLI has no `ReportMonths` field, so the first update to this version keeps the previous gallery page and prints one gallery warning, the path `TestUnusableInstalledLayoutPreservesGeneratedGallery` ("incompatible field") already pins. Running `ai-report gallery` once regenerates it, as `ai-report-guide.md` already says after an updater change. Not fixable in this change: Go templates cannot test for a missing struct field.

- **D-14 (DECIDE & STATE, integration)** — Scope-drift named `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go` as undeclared. It is D-11's one fixture line, recorded by the builder and needed so no ordinary test starts a browser, so the integrator added it to Scope as an accepted scope change instead of reverting it. Value: the record matches the diff. Risk: none.

- **D-15 (DECIDE & STATE, integration)** — Review findings F1 (month groups inherit the report kit's boxed details style), F3 (a restored search query is not applied) and F5 (singular warning text) were fixed by the integrator on the builder branch (f2326eb1), re-merged with the same pre as 4e2403a4, re-gated and re-drained. Value: F1 would have shown boxed, bold month groups in every installed repository, where the gallery links presentation.css. Risk: none; the fix only resets styles and the existing tests pass.
- **D-16 (DECIDE & STATE, integration)** — F2 (capture runs before a hand-made or linked gallery page refuses the write) stays report only: the refusal itself is unchanged, the screenshots land only in the previews folder, and moving capture after the page checks would split the write function's ownership check. Value: no new branch in the write path. Risk: a refused run on a hand-made page can still add preview files.

<!-- D-XX counter: last used D-16. Next decision: D-17. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Checked at main HEAD `447e6519` (code identical to `166aaa2e`; only release files, one board lesson and `do-work/` records changed since). Paths are under `skills/do-work/tools/do-work-cli/internal/toolboxcommands/` unless they start at the repository root.

**Required lessons consult.** The matching satellite `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` was dropped for budget at capture; its two named families still guide the build: `silent-skip-reads-as-red` (`lessons-do-work-cli.md:66`, `:140`: a skipped capture must announce itself, so the no-Chromium path raises a warning with the count, D-02, and a heavy test that skips is not a pass), and `catalog-tie-order` (`lessons-do-work-cli.md:54`: month groups keep the catalog's arrival order and never re-sort). Archived Lessons Learned: `git log` on the gallery files shows REQ-753, REQ-757 and REQ-763 as the last changes; their constraints (installed-layout refresh, repository reports before samples, the preview path rule) are kept.

**Code.**
- `report_gallery.go:45-47` `handleAIReportGallery`: the only entry of path 1; C3 runs here before `runReportGallery` when `len(args) == 0` (D-01). `report_gallery.go:51-53` `RefreshReportGallery` (path 2, `internal/suiteinstall/suite_commands.go:228`) stays capture-free.
- `report_gallery.go:318-367` `writeReportGallery`: page write; unchanged apart from receiving the earlier capture's findings and changes through the caller.
- `report_gallery_preview.go:29-102` `captureReportGalleryPreviews`: split into a selection step (D-04, lines 38-48 today) and a capture loop (lines 55-95) shared with regeneration; the `text/plain` branch at `:64-69` goes; `:55` reads the new `reportGalleryBrowserDiscovery` variable (D-03).
- `report_judge.go:359-371` `discoverJudgeBrowser`: untouched; the variable defaults to it.
- `report_gallery_page.go:44-49` `reportGalleryRepositoryCard`: add `Kind`, `TextKicker`, `TextPreview []string`, `Search`. `:57-66` page data: add `ReportMonths []reportGalleryMonth`. `:108-138` the reports loop: fill the new fields, skip the PNG for `.md` (C1), group by `bundle.Date[:7]` in arrival order (G1). `:225-260` `reportGalleryKinds`: its label list becomes the shared kind table (D-06).
- `report_index.go:169-177` `sortReportBundles` (newest first, undated last) and `:179` `reportBundleDate` (`YYYY-MM-DD[THH:MM[:SS]]`): read only.
- `report_gallery_page.gohtml:9` light tokens (C5); `:35-40` cover and `h3` rules (C1, C2, C4); `:107-112` the single grid becomes month groups with the search box (G1 to G3) and the live id moves to the wrapper (D-08); `:145-212` the inline script gains the search under `{{if .Reports}}`; `:239-266` both card templates: `data-search`, `title` on the generated `h3`, text and placeholder covers, and `Design unavailable` removed (`:250`, `:264`).
- `commandruntime/command_runtime.go:95-103` (read only): text mode prints warning findings to stderr after exact stdout (D-02).

**Tests.**
- `report_gallery_test.go:20` `TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples` (`:54`, `:64` pin `<div class="gallery-grid">`; still true inside a month group), `:168` `TestAIReportGalleryPageLinksLatestRealReportsAndAssets` (`:257` pins `<h3>Old proposal</h3>`, gains the `title` attribute; `:207` pins stdout), `:396` `TestAIReportGalleryDiscoversGeneratedAndLegacyPreviews` (`:429` pins an image cover on the legacy `.md` card, which becomes a text cover; its missing preview would start a browser without D-03), `:444` `TestAIReportGalleryShowsWorkedReportsAndKeepsProjectSamples` (`:481` worked cover, `:449` worked names `project-reports` and `generated-designs`, order checks at `:494-499`).
- `report_gallery_preview_test.go:11` the existing heavy capture test and `report_judge_test.go:22-30` `requireJudgeBrowser`: the model for the two heavy tests.
- No `TestMain` exists in the package today.

**Prose.** `skills/do-work-toolbox/actions/ai-report.md:298` (backfill sentence) and `skills/do-work-toolbox/docs/ai-report-guide.md:115` ("Repository reports appear newest first."). `ai-report-guide.md:137` stays (D-01). No contract script in `_dev/tests/` covers the gallery.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go` (modify) — card kind, text preview, search value, month groups, shared kind labels
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml` (modify) — white light theme, clamped titles, text and placeholder covers, month groups, search box and script, no "Design unavailable"
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go` (modify) — discovery variable, shared selection without Markdown, missing-preview capture for regeneration, no text/plain branch
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go` (modify) — the no-argument command captures missing previews before the page write
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go` (modify) — TestMain browser stub, four new tests, updated markup pins
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go` (modify) — two heavy-only browser tests
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go` (modify, added during build by D-11 and accepted at integration by D-14) — one fixture line so the real-CLI gallery test never starts a browser
- `skills/do-work-toolbox/actions/ai-report.md` (modify) — backfill sentence
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify) — month groups, search, text previews

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_judge.go`, `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands.go`, `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_feedback.go`, historical CHANGELOG text, `VERSION` and changelogs (integrator).

**Acceptance criteria (restated from REQ):**
- [ ] A Markdown card shows its first paragraph as text in the same-size box and no image (C1).
- [ ] An HTML card without a PNG shows the same-size placeholder (C2).
- [ ] Regeneration with no Chromium writes the page, succeeds, and names the missing-preview count; with Chromium it captures only missing HTML previews (C3).
- [ ] Card titles clamp to three lines with the full title in `title`; no "Design unavailable" (C4).
- [ ] Light `--ground` is `#ffffff`; dark tokens unchanged (C5).
- [ ] One closed `<details class="report-month">` group per month, newest first, "Undated" last, each with its count (G1, G2).
- [ ] A hidden-by-default search box filters by title, path and kind with "N of M" counters and a status line; Escape and clearing restore the page (G3).
- [ ] `ai-report.md` and `ai-report-guide.md` no longer state the old backfill and "newest first" behavior.
- [ ] `go test ./internal/toolboxcommands/` passes without a browser.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `447e6519` (main HEAD, the REQ-797 to REQ-800 claim and join commits); only the claimed working files, `do-work/working/baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-145905/REQ-797-preflight-probe.sh`: 6 existing gallery tests, about 1s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (202s) at `166aaa2e` (REQ-796's merge, run by its integrator). Since that merge only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`), one board lesson (`skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`) and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (plan-and-build agent)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go` (modified, D-11)
- `skills/do-work-toolbox/actions/ai-report.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)

**What was done:** Every generated repository-report card now has a cover in the 1040/740 box: the preview screenshot of an HTML report, the opening text of a Markdown report (read at generation time, at most 4096 bytes, Markdown syntax stripped, about 600 characters, D-05; an old Markdown screenshot is ignored), or a quiet placeholder with the title and kind label (D-06). Card titles clamp to three lines and carry the full title in a title attribute; the "Design unavailable." line is gone from both card templates; the light ground is white and the dark tokens are unchanged. Repository reports sit in one closed details group per month in catalog order, newest first, with an "N reports" counter and an "Undated" group last; a search box, hidden until the script runs, filters cards by title, path and kind with "N of M" counters and a status line, and Escape or clearing restores the collapsed page (D-07, D-08). The gallery command with no arguments first captures only the HTML previews that are missing; without Chromium it raises one warning with the count and still writes the page, and do-work update's refresh never captures (D-01, D-02, D-04). Markdown entries are never captured, and the plain-text capture branch is gone. A package test hook stubs browser discovery so ordinary tests never start a browser (D-03), and one suiteinstall fixture writes its preview first (D-11). The two prose files describe the new gallery and drop the manual backfill advice. Builder commits d4b9539c (RED) and fde64eed (GREEN), merged as fc10725b. Review fixes by the integrator (D-15): month groups reset the report kit's details and summary styles, a restored search query is applied on load, and the missing-preview warning is singular for one; commit f2326eb1, re-merged as 4e2403a4.

## Discovered Tasks

*(from the builder hand-back)*

none

## Qualification

**Gate records:** `advance --diff-range 61b3ff28..fc10725b` returned qualify satisfied on the first call. Scope-drift first named the D-11 fixture file as undeclared; after D-14 declared it in Scope, scope-drift was satisfied (9 declared, 9 touched, +685/-64).

**Requirement trace against the diff:**
- C1 (Markdown text cover): the page builder reads the Markdown entry and fills a kicker and paragraphs instead of the screenshot link; the template draws them inside the 1040/740 text box with a "Markdown" badge. A stale Markdown screenshot is never linked. Test: the Markdown card test (first paragraph present, no image).
- C2 (placeholder): the template's last branch draws the same-size box with the title and kind label. Test: the HTML-without-preview test.
- C3 (capture on regeneration): the no-argument gallery command captures missing HTML previews before the page write; Markdown and existing previews are skipped; no browser gives one warning with the count and the page is still written; per-entry failures become warnings; the update refresh path is unchanged (D-01). Test: the no-browser regeneration test (count 1, page written, stdout unchanged); heavy test for a real capture.
- C4 (titles): the h3 rule matches the REQ's CSS, the generated h3 carries a title attribute, and both "Design unavailable." lines are gone.
- C5 (white): light tokens are white and #fbfbf9; dark tokens untouched.
- G1/G2 (month groups): one details group per month in catalog order, label "Month YYYY", counter "N reports" (singular for 1), "Undated" last, no open attribute. Test: the month-group test (3 groups, order, counts, no open).
- G3 (search): hidden box with UnclaimedID ids; per-card search values; the script filters with all words, opens matching groups, writes "N of M" and the status line, and Escape or an empty box restores closed groups and full counts. Heavy test for the behavior in a real browser.
- Prose: both sentences the REQ named are rewritten.

**Scope comparison:** the eight declared files plus the D-11 fixture line; no VERSION or changelog hunks; no debug artifacts.

## Testing

**Tests run:** the repository gate `bash _dev/tests/maintainer-verify.sh` at merge fc10725b (via the run's gate helper, stage reuse off, load 4.18 at start): exit 0, 188 s, first run; slowest Go file 28.47 s (report_second_opinion_test.go), none over the 30 s budget. Then `advance` with the gate exit status and `--probe-file do-work/runs/work-2026-12-04-145905/REQ-797-probe.sh`: green-gate recorded, probe passed (4 tests).

**Result:** ✓ All pass.

**Re-gate after the review fixes:** the gate ran again at re-merge 4e2403a4 (load 3.60): exit 0, 141 s, slowest Go file 22.43 s; the green record was written with `record-green-gate`.

**Red-green validation (tdd):** at RED d4b9539c the integrator re-ran the four probe tests from an exported copy of that commit: all four FAIL (Markdown text cover missing, placeholder missing, "month groups = 0; want 3", no missing-preview warning). At the merge the probe prints "REQ-797 GREEN probe: 4 tests passed".

**New/updated tests:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go`: package TestMain browser stub; four new tests (Markdown text cover, HTML placeholder, month groups with search markup and C4/C5 CSS, regeneration without a browser); three pins moved to the new markup.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go`: two heavy-only browser tests (real capture of a missing preview during regeneration; search filtering, "N of M", Escape).
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go`: one fixture line (D-11).

**Heavy verification plan** (`plan-heavy-verification`, range 61b3ff283699810791a66da8b18581960cc74e78..fc10725b5330336e964068c5c09ce9eff46a9d72, no uncovered paths):
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` (reason: changed files under the do-work-cli subtree; this lane runs the module with heavy tests on, including the two gallery browser tests)
- staged-skills: `... --heavy-lane staged-skills` (reason: changed files under skills/)
- updater: `... --heavy-lane updater` (reason: changed files under the do-work-cli subtree)
- installer: `... --heavy-lane installer` (reason: changed files under the do-work-cli subtree)

## Review

**Overall: 94%** | 2026-12-04T16:14:22Z | Reviewer: Gemini 4 Neon (high), delegated, read-only; full report in `do-work/runs/work-2026-12-04-145905/REQ-797-review.md` (range 61b3ff28..fc10725b).

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 88% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Approve. Named checks (a) cards, (b) months and search, (c) capture, (d) entry-path sweep (static regeneration, live viewer, do-work update refresh, single-entry and no-path capture, non-rendering subcommands), (e) anti-bloat (0 new files, flags or decorative tests) and (f) Restatement Sweep all passed.

**Important findings (each with its recorded impact token):**
- F1 `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:52-58` — month groups did not reset the report kit's bare details and summary rules (presentation.css:202-205), which the gallery links whenever the toolbox docs exist. Integrator verified in headless Chrome: 14px rounded 2px boxes, a dashed open line and weight 750 on the counter. — `impact-user-visible` → fixed by the integrator on the builder branch (f2326eb1, re-merged as 4e2403a4); after the fix the same probe shows 0px radius, no border, no dashed line, weight 400.

**Minor findings:**
- F2 `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go:48-57` — the no-argument command captures missing previews before the page write refuses a hand-made or linked gallery page. Verified; the PNGs land in the previews folder, not the page. — `impact-user-visible` → report only (D-16)
- F3 `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml:223-227` — a query restored by the browser on reload was not applied. — `impact-user-visible` → fixed in f2326eb1 (one line: filter on load when the box holds text)
- F4 `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go:164-170` — an impossible folder month such as 2026-13 sorts first and maps to a second Undated group. — `impact-negligible` → report only
- F5 `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go:89` — "1 report previews are missing". — `impact-negligible` → fixed in f2326eb1

**Integrator check (not a finding):** a worked report's # permalink now points into a closed month group. Headless Chrome opens the group on fragment navigation (checked with a scratch page); other browsers were not checked → report only.

**Acceptance:** Pass — see the acceptance results under Testing and the integration report.
**Restatement sweep:** `skills/do-work-toolbox/actions/ai-report.md:298` and `skills/do-work-toolbox/docs/ai-report-guide.md:115` are fixed; no other shipped prose in skills/, docs/ or _dev/primes/ describes a cream page, a flat newest-first grid, manual preview backfill or Markdown screenshots (reviewer and integrator grep).
**Follow-ups created:** None (F2 and F4 report only; F1, F3, F5 fixed at integration).

*Reviewed by review-work action*

## Heavy Verification Plan

- **Base:** 61b3ff283699810791a66da8b18581960cc74e78
- **Target:** 4e2403a430ddda8a3cc919ef0b60998f3a846676 (the re-merge with the review fixes; the first merge fc10725b selected the same four lanes)
- **Uncovered paths:** none
- do-work-cli-integrations — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — changed files under the do-work-cli subtree
- staged-skills — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — changed files under skills/
- updater — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — changed files under the do-work-cli subtree
- installer — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — changed files under the do-work-cli subtree

## Heavy Verification Result

- **Target:** 4e2403a430ddda8a3cc919ef0b60998f3a846676; **execution revision:** 4e2403a430ddda8a3cc919ef0b60998f3a846676 (shared detached checkout, browser variable set)
- do-work-cli-integrations — executed, exit 0, 70 s
- staged-skills — executed, exit 0, 32 s
- updater — executed, exit 0, 70 s
- installer — executed, exit 0, 29 s
- The first drain at fc10725b also passed (executed, exit 0: 100 s, 41 s, 74 s, 31 s). No lane skipped.

## Lessons Learned

**What worked:** a package test hook that stubs browser discovery kept every ordinary gallery test browser-free, and heavy-only tests covered the real capture and the search script.

**What didn't:** the test hook did not cover a suiteinstall test that runs the real CLI through its launcher in another process; the builder found it by grepping (D-11). The month groups also inherited the report kit's bare details and summary rules, because the gallery links presentation.css and the new elements sat outside the card scope that already reset them (F1, fixed at integration).

**Worth knowing:**
- A test hook (TestMain stub) covers only tests in the same process. When a command gains a side effect such as starting a browser, grep every test that runs the command as a process. Lesson recorded in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (family guard-on-one-entry-path).
- The gallery page links `skills/do-work-toolbox/docs/ai-report-kit/presentation.css`, which styles bare elements. Any new details, summary or other bare element in the gallery template needs its own reset.

## Orientation

Report gallery (`skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go`, its gohtml template and `report_gallery_preview.go`): the no-argument gallery command now captures missing HTML previews before the shared page render; cards are grouped per month in the page data.

## Timing

Observed 2026-12-04T15:25:27Z to 2026-12-04T16:20:04Z: 54m 37s total, 1h 20m 04s attributed across 9 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 48m 28s | 2 |
| verification-gate | 17m 40s | 4 |
| review | 9m 53s | 1 |
| planning | 3m 55s | 1 |
| handback-merge | 8s | 1 |

Slowest stage: builder-work / builder worktree build, 38m 18s, outcome success.
Slowest command: verification-gate / repository gate (re-merge), 5m 59s, exit 0, .
