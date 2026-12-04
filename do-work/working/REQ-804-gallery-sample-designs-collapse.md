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
