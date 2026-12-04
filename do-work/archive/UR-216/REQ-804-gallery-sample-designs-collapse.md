---
id: REQ-804
title: 'Addendum: report gallery sample designs collapse like the month groups'
status: completed
created_at: 2026-12-04T18:13:09Z
user_request: UR-216
addendum_to: REQ-797
domain: frontend
prime_files: [_dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go, skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go, skills/do-work-toolbox/docs/ai-report-guide.md]
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-04T18:18:55Z
  basis:
    - Route B
    - 4-file write set
    - 4 acceptance criteria
    - 1 subsystem
claimed_at: 2026-12-04T18:16:02Z
dispatch_at: 2026-12-04T18:16:27Z
builder_handback_at: 2026-12-04T19:49:35Z
integration_at: 2026-12-04T19:49:51Z
review_at: 2026-12-04T20:08:52Z
heavy_verified_at: 2026-12-04T20:08:52Z
heavy_verified_revision: 43fc6f45ee866c9ac29b8f8105ec3ff5af6b3e67
kb_status: pending
commit: 43fc6f45ee866c9ac29b8f8105ec3ff5af6b3e67
completed_at: 2026-12-04T20:09:17Z
release_at: 2026-12-04T20:09:17Z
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
- [x] **[PLAN]:** Route B, from the hand-back: wrap the sample grid in one details group reusing the month-row styles (D-01, D-02), keep the plain section without samples (D-03), emit the reset CSS whenever reports or samples exist (D-04), narrow the search to month groups (D-05), add one unguarded link handler (D-06); tests named in D-07.
- [x] **[APPLY]:** RED b5b5fb00 (two test files only), GREEN f7c16352: the four Scope files and no others (hand-back: Scope changes none).
- [x] **[UNIFY]:** Builder ran gofmt -l and go vet (clean), DO_WORK_HEAVY_TESTS=1 go test ./internal/toolboxcommands/... ok, go test ./internal/suiteinstall/... ok, and a headless Chrome screenshot of a scratch gallery; integrator re-read the full diff 8d6bd67d..f4e61ace: four files, no debug artifacts.
*Source: do-work/inbox/2026-12-04_do-work-upstream-suggestion-gallery-sample-designs-collapse.md ("sample designs are not collapsible, it should be right?")*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** One shipped template (`report_gallery_page.gohtml`: the `sample-designs` block, one CSS guard, the search selector and one small script block), its two test files and one prose line. The capture names every line and every trap; the reads needed are the template, the two test files and the browser test helpers. No Go logic changes, so no Planning step.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE, plan)** — The sample group's `summary` holds the section heading: `<summary><h2 id="samples-title">Sample designs</h2> <span class="month-count">· N designs</span></summary>`. The hint "Select a page to preview it. Click a design name to copy it." moves inside the group, above the grid, in its existing `section-note` wrapper. Value: the closed row reads "Sample designs · N designs" once, with no second "Sample designs" heading above it, and the existing `samples-title` id and `aria-labelledby` stay. Risk: the heading now has the month-row size (1.05rem) instead of the h2 size; that is what "styled like a month row" asks for. The `.gallery .report-month > summary h3` rule gains `h2`.
- **D-02 (DECIDE & STATE, plan)** — Open rule in one place: `{{if not .Reports}} open{{end}}` inside the `sample-designs` template. The call at `:136` runs only without reports and the call at `:153` only with reports, so the one condition gives both cases.
- **D-03 (DECIDE & STATE, plan)** — No samples, no group (the capture's recommendation): the section keeps its plain `section-note` heading and "No samples yet.".
- **D-04 (DECIDE & STATE, plan)** — The month-group CSS (`.report-month` reset, `.month-count`) moves out of `{{if .Reports}}` into its own `{{if or .Reports .Samples}}` block, so a page without reports still resets the kit's bare `details`/`summary` styles for the open sample group.
- **D-05 (DECIDE & STATE, plan)** — The search script and the heavy search test select month groups only with `.report-month[data-month]`. The sample group has no `data-month`.
- **D-06 (DECIDE & STATE, plan)** — One unguarded script block after the copy-button loop, `openLinkTarget()`: it finds the element the hash names, opens every closed `details` that holds it, opens a `.sample-group` inside it (the `#samples` section case), and scrolls to the target when it opened a group. It runs once at script time (before the browser's own fragment scroll), on `hashchange`, and on a click of an in-page `a[href^="#"]` whose hash already equals `location.hash` (no `hashchange` fires then). Unguarded because both the month groups and the sample group use it, and a page has at least the presets section.
- **D-07 (DECIDE & STATE, plan)** — Test names, fixed for the builder and the probe: `TestAIReportGallerySampleDesignsCollapseLikeMonthGroups` (new, no browser: closed group and "· 1 design" on a page with reports; `open` on a page without; "· 2 designs" plural; no group without samples; reset CSS on a page without reports; search selector `.report-month[data-month]`; handler present), and `TestAIReportGalleryInPageLinksOpenTheirGroup` (new, heavy browser: `#samples` via a nav-link click on the same hash, `#sample-<name>` and a worked report `#<name>` via `history.replaceState` plus a dispatched `HashChangeEvent`, each opening its closed group; search and Escape leave the sample group alone). `TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples` keeps its order checks unchanged.

- **D-08 (DECIDE & STATE, build)** — The RED test's no-samples check looked for the bare word `sample-group`, which the GREEN script also contains (`.sample-group` selector). The GREEN commit narrows it to `class="report-month sample-group"`; the check still fails without the change only for the markup, which is what it pins.
- **D-09 (DECIDE & STATE, build)** — The tracked `docs/report-gallery/index.html` is not regenerated, matching REQ-797, which changed the template without regenerating it.

<!-- D-XX counter: last used D-09. Next decision: D-10. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Checked at main HEAD `7906c9fb`; the template is unchanged since `f2326eb1` (REQ-797's review fix). Paths below are in `skills/do-work/tools/do-work-cli/internal/toolboxcommands/` unless named in full.

**Required lessons consult.** REQ-797's capture dropped `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` for budget; the family that applies is `silent-skip-reads-as-red`: the heavy browser test skips without `DO_WORK_HEAVY_TESTS=1` and a Chromium browser, and a skip is not a pass, so the hand-back records the heavy run with the variable set and the PASS line. `_dev/primes/prime-releases.md`: a shipped template change is a release; the integrator writes it.

**Template (`report_gallery_page.gohtml`).**
- `:41` `{{if .Reports}}` opens a CSS block that `:60` closes; `:52-59` the month-group reset and `.month-count` sit inside it (D-04 moves them to their own `{{if or .Reports .Samples}}`). `:56` the `summary h3` rule gains `h2` (D-01).
- `:120` nav link `#samples`; `:129` month group markup with `data-month`; `:136` and `:153` the two `sample-designs` calls (D-02).
- `:190-199` unconditional copy loop; `:200-230` the search block; `:205` `querySelectorAll('.report-month')` (D-05); `:218-220` hide, open and `.month-count` writes that would hit a sample group.
- `:274-291` the `sample-designs` block: `id="samples"` on the section `:274`, `section-note` with h2 and hint `:275-276`, grid `:277`, sample `Permalink` `#{{.AnchorID}}` `:287`, "No samples yet." `:290`.
- `:299` worked-report permalink `href="#{{.Name}}"`; `:294` its card `id="{{.Name}}"` inside a month group.

**Go and tests.**
- `report_gallery_page.go:82-87` `UnclaimedID`; `:175` sample anchors `sample-<name>`. No Go change needed.
- `report_gallery_test.go:28-76` `TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples` builds both pages (with and without reports) and checks `<h2 id="samples-title">Sample designs</h2>` before `<div class="gallery-grid">`: still true under D-01. `:660` month regex `<details class="report-month"[^>]*>` matches only the exact class, count 3 unchanged. `:376` `galleryFixtureSample`, `:384` `writeGalleryFixture`, `:577` `generateGalleryFixturePage`.
- `report_gallery_preview_test.go:93-149` the heavy search test; `:120` its `.report-month` selector (D-05). `report_judge_test.go:22-30` `requireJudgeBrowser`; `report_judge.go:520-522` `evaluate` awaits promises.
- `report_gallery_test.go:456-490` shows how a worked report enters a fixture (`docs/report-gallery/preview-manifest.json` plus a preview image), used by the heavy test for the `#<name>` case.

**Prose.** `skills/do-work-toolbox/docs/ai-report-guide.md:115` "**Sample designs** follows the reports and appears first in a repository without reports." gains the closed/open rule.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml` (modify) — sample group markup, CSS guard, search selector, link handler
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go` (modify) — new markup test `TestAIReportGallerySampleDesignsCollapseLikeMonthGroups`
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go` (modify) — new heavy test `TestAIReportGalleryInPageLinksOpenTheirGroup`; search test selector
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modify) — one sentence on the sample group

**Files I will NOT touch:** `report_gallery_page.go` and the other gallery Go files (no data change), the Kanban board, `VERSION` and changelogs (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] With reports and samples, the page shows one closed "Sample designs · N designs" row styled like a month row; opening it shows the usual grid.
- [ ] Without repository reports, the sample group renders open.
- [ ] The nav link, a `#sample-<name>` URL and a worked report `#<name>` URL each open their closed group.
- [ ] Sample cards, copy buttons, the preview dialog and the report search are unchanged.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `a0116a9d` (main HEAD); only the claimed working files, `do-work/working/baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-180923/REQ-804-preflight-probe.sh`: the 4 existing static gallery tests that render the sample section, the month groups and the search, about 1s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (141s) at `4e2403a4` (REQ-797's review-fix re-merge, the same gallery code). Since that revision only release files, one CLI lesson, `do-work/` records and four one-line action-prose edits (REQ-803 `5dad4f78`, REQ-797's release `ab4642e3`) changed; no code
**Dependencies:** ✓ None added

*Checked by work action (plan-and-build agent)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.gohtml` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview_test.go` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)

**What was done:** The gallery template wraps the sample grid in one `<details class="report-month sample-group">` with a "Sample designs · N designs" summary, closed after the repository reports and open without them; the month-group reset CSS now renders whenever reports or samples exist, the search selects `.report-month[data-month]` only, and a new unguarded `openLinkTarget` script block opens the group that holds an in-page link's target at load, on `hashchange` and on a click of a link to the current hash. A no-browser markup test and a heavy browser test pin it, and the report guide gains one sentence (from the builder hand-back).

## Discovered Tasks

(from the builder hand-back)
- None.

## Qualification

Passed. `advance REQ-804 --diff-range 8d6bd67d..f4e61ace`: the `qualify` and `scope-drift` gate records are both satisfied with no findings. The merge touches exactly the four `## Scope` files (+175 -10), no debug artifacts, and no `CHANGELOG.md` or `VERSION` hunks.

Requirement trace against `report_gallery_page.gohtml` at `f4e61ace`:
1. **One collapsible group:** the `sample-designs` template renders `<details class="report-month sample-group">` with `<summary><h2 id="samples-title">Sample designs</h2> <span class="month-count">· N design(s)</span></summary>`; N is `len .Samples`, singular for one. The `summary h2` joins the month-row heading rule (D-01).
2. **Open/closed rule:** `{{if not .Reports}} open{{end}}` in the template. The call without reports renders it open; the call after the reports renders it closed (D-02). Reports with no samples keep the plain "No samples yet." section (D-03).
3. **Links open their group:** the unguarded `openLinkTarget` block opens every closed `details` that holds the hash target and a `.sample-group` directly inside it (the `#samples` section), at load, on `hashchange`, and on a click of a link to the current hash (D-06). Covered by the heavy test `TestAIReportGalleryInPageLinksOpenTheirGroup`.
4. **Shipped prose:** `ai-report-guide.md` § Report Gallery gains the closed/open sentence and the link sentence.

Constraints: the sample card markup, copy-name buttons, preview dialog and "Use this design" starters are unchanged in the diff; the search changed only its selector to `.report-month[data-month]` (D-05); the month-group reset CSS now renders whenever reports or samples exist (D-04). Without JavaScript every group still opens by click. Scope: declared four files, touched the same four. The review-fix re-merge `43fc6f45` (cumulative range `8d6bd67d..43fc6f45`) touched only two of the same files: the template and the browser test.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at merge `f4e61ace` (run in the run's detached checkout); the GREEN probe `do-work/runs/work-2026-12-04-180923/REQ-804-probe.sh` through `advance` (runs the three gallery tests with `DO_WORK_HEAVY_TESTS=1` and requires a PASS line for each).
**Result:** ✓ Repository gate exit 0 (180 s, first run, load 3.3 at start); probe passed: 3 tests, the heavy browser test PASS, not SKIP.

**Re-merge after review fix F1:** merge 2 `43fc6f45` (cumulative range `8d6bd67d..43fc6f45`): repository gate exit 0 (187 s), green record re-written with `record-green-gate`, probe passed (3 tests, heavy test PASS). The F1 check (load `#%E0%A4%A`, require the search to be visible) failed on `f7c16352` before the fix and passes after.

**Red-green validation:** (integrator re-run on an export of RED `b5b5fb00`, `DO_WORK_HEAVY_TESTS=1`)
- `TestAIReportGallerySampleDesignsCollapseLikeMonthGroups` (`report_gallery_test.go`): ✗ at RED (no closed group, no `[data-month]` selector, no `hashchange` handler, no open group and no reset on the page without reports) → ✓ at GREEN
- `TestAIReportGalleryInPageLinksOpenTheirGroup` (`report_gallery_preview_test.go`): ✗ at RED (`TypeError` reading `.open` of null: no `.sample-group`) → ✓ at GREEN
- `TestAIReportGallerySearchFiltersMonthGroups`: ✓ at RED and GREEN (its selector change keeps it on month groups only)
- D-08: GREEN narrowed the RED no-samples check from the bare word `sample-group` to `class="report-month sample-group"`. It still fails at RED only on the markup, so it pins the same behaviour.

**New tests added:**
- `TestAIReportGallerySampleDesignsCollapseLikeMonthGroups` (no browser)
- `TestAIReportGalleryInPageLinksOpenTheirGroup` (heavy browser; `history.replaceState` plus a dispatched `HashChangeEvent`, and a same-hash nav-link click for `#samples`)

**Existing tests updated (cross-REQ impact):**
- `report_gallery_preview_test.go` (from REQ-797): `TestAIReportGallerySearchFiltersMonthGroups` selects `.report-month[data-month]`, so it keeps reading month groups only now that the sample group also carries `report-month`.

**Heavy verification plan:**
- Range: `8d6bd67d7a5082febeabbbd5bc9bbae2b97e89e0..f4e61ace56292f662b1b12d5f8c67ad4c0cffcbe` (re-planned for `..43fc6f45ee866c9ac29b8f8105ec3ff5af6b3e67`: the same four lanes)
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — gallery template and tests matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — all four paths matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Review

**Overall: 94%** | 2026-12-04T20:08:52Z | Approve. Reviewer: Gemini 4 Neon (high) through `delegate_task`, orchestrated mode, Route B standard review over `8d6bd67d..f4e61ace`; full report `do-work/runs/work-2026-12-04-180923/REQ-804-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 88% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:**
- F1 (`report_gallery_page.gohtml:205`): `decodeURIComponent(location.hash.slice(1))` ran unguarded at the top of the inline script, so a malformed percent escape in the URL hash (`#%E0%A4%A`) threw `URIError` at load and the search box and the preview dialog never initialised — impact-user-visible. The reviewer marked it report only; the integrator verified it in the code and fixed it, because this change adds the regression and the fix is two lines: commit `b4649faa` on the builder branch (the handler ignores a hash it cannot decode) plus a browser check in `TestAIReportGalleryInPageLinksOpenTheirGroup` that failed before the fix. Re-merged as `43fc6f45`; gate, probe and heavy lanes re-run green; the integrator re-reviewed the 17-line delta.

**Minor findings:** None
**Named checks:** (a) search filters month groups only — pass; (b) reset CSS on a samples-only page, nothing else changed with reports — pass; (c) link handler for `#samples`, `#sample-<name>`, report `#<name>`, unknown and empty hash — pass after F1; (d) closed/open/no-group rule — pass; (e) heavy test PASS, not SKIP, with `replaceState` plus a dispatched `hashchange` — pass.
**Entry-path sweep:** both `sample-designs` template calls, the three gallery render paths (static command, the installed-layout refresh in `do-work update`, `--serve`), every in-page `#` target and JavaScript-off `details` behaviour — clean.
**Anti-bloat:** 0 unrequested helpers, options, files or decorative tests.
**Acceptance:** Pass — `DO_WORK_HEAVY_TESTS=1 go test -run Gallery ./internal/toolboxcommands/` 23/23 PASS, `suiteinstall` PASS, `go vet` clean.
**Restatement sweep (UR-216, one member):** `git grep -n -i "sample design" skills/` at `f4e61ace` — no shipped prose says the samples are always open or not collapsible.
**Suggested testing (report only):** open a regenerated gallery in Firefox and Safari (the suite finds only Chromium).
**Follow-ups created:** None

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `8d6bd67d7a5082febeabbbd5bc9bbae2b97e89e0`
- Target: `43fc6f45ee866c9ac29b8f8105ec3ff5af6b3e67`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — gallery template and tests matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — all four paths matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `43fc6f45ee866c9ac29b8f8105ec3ff5af6b3e67`; execution revision `43fc6f45ee866c9ac29b8f8105ec3ff5af6b3e67` (the run's detached checkout, `QUEUE_KANBAN_BROWSER` set)
- `do-work-cli-integrations`: executed, exit 0, 95 s
- `staged-skills`: executed, exit 0, 40 s
- `updater`: executed, exit 0, 74 s
- `installer`: executed, exit 0, 35 s
- No lane skipped. The same four lanes also passed at merge 1 `f4e61ace` (99 s, 40 s, 85 s, 41 s).

## Lessons Learned

**What worked:** the capture named every trap (the search selector, the CSS guard, `#samples` outside the group, Chrome opening a closed `details` by itself), so the build matched the plan and the heavy test proved the handler with `history.replaceState` plus a dispatched `hashchange` instead of a plain fragment load.

**What didn't:** the first GREEN decoded the hash unguarded at the top of the page script; a malformed percent escape stopped the search and preview dialog at load. Script that runs at page load before other setup must not throw on URL input.

**Worth knowing:** an absence check that searches for a bare class word (`sample-group`) breaks as soon as a script names that class; search for the markup (`class="report-month sample-group"`). Added to the CLI lessons satellite.

## Orientation

The static report gallery is one Go template (`report_gallery_page.gohtml`) with one inline script; the sample designs now share the month groups' `details` styling, and one link handler serves every collapsible group.

## Timing

Observed 2026-12-04T18:16:27Z to 2026-12-04T20:08:52Z: 1h 52m 25s total, 2h 11m 04s attributed across 9 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1h 38m 52s | 2 |
| verification-gate | 15m 08s | 4 |
| review | 13m 59s | 1 |
| planning | 2m 51s | 1 |
| handback-merge | 14s | 1 |

Slowest stage: builder-work / builder worktree build, 1h 33m 09s, outcome success.
