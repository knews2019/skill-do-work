package toolboxcommands

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const galleryFixturePage = "docs/report-gallery/index.html"

// TestMain keeps every ordinary test away from a real browser: regenerating a
// gallery captures missing previews, and discovery finds any installed
// Chromium. The heavy-only browser tests put the real discovery back.
func TestMain(m *testing.M) {
	reportGalleryBrowserDiscovery = func() string { return "" }
	os.Exit(m.Run())
}

func TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples(t *testing.T) {
	root := t.TempDir()
	writeGalleryFixture(t, root, "skills/do-work-toolbox/docs/report-gallery/two-measures/sample.md",
		galleryFixtureSample("Two measures", "Compare a rate and a level.", "shipped", "", "2026-11-18"))
	writeGalleryFixture(t, root, "skills/do-work-toolbox/docs/report-gallery/two-measures/example.html",
		"<title>Shipped sample</title>")

	checkPage := func(wantOrder ...string) string {
		t.Helper()
		if result := runGalleryFixture(t, root); result.Outcome != resultmodel.OutcomeSuccess {
			t.Fatalf("generation failed: %+v", result)
		}
		page, err := os.ReadFile(filepath.Join(root, galleryFixturePage))
		if err != nil {
			t.Fatal(err)
		}
		remaining := string(page)
		for _, fragment := range wantOrder {
			_, rest, found := strings.Cut(remaining, fragment)
			if !found {
				t.Fatalf("gallery missing or out of order: %s", fragment)
			}
			remaining = rest
		}
		return string(page)
	}

	const newer = "ai-reports/2026-11-20_0900_new-report/index.html"
	const older = "ai-reports/2026-11-19_0900_old-report/index.html"
	writeGalleryFixture(t, root, older, "<title>Older repository report</title>")
	writeGalleryFixture(t, root, "ai-reports/2026-11-19_0900_old-report/gallery-design.md",
		galleryFixtureSample("Older repository design", "Compare outcomes.", older, "", "2026-11-19"))
	writeGalleryFixture(t, root, newer, "<title>Newer repository report</title>")
	checkPage(
		`<div class="gallery-grid">`,
		`class="report-link" href="../../`+newer+`"`,
		`class="report-link" href="../../`+older+`"`,
		`<section id="report-kinds"`,
		`<h2 id="samples-title">Sample designs</h2>`,
		`id="sample-two-measures"`,
	)
	if err := os.RemoveAll(filepath.Join(root, "ai-reports")); err != nil {
		t.Fatal(err)
	}
	page := checkPage(`<h2 id="samples-title">Sample designs</h2>`, `<div class="gallery-grid">`, `id="sample-two-measures"`)
	if strings.Contains(page, `id="generated-designs"`) {
		t.Fatal("gallery without reports has a repository report section")
	}
}

// The sample grid is one group styled like a month row: closed after the
// repository reports, open when the page has none, and absent without samples.
// The search script must not treat it as a month, and in-page links must be
// able to open it.
func TestAIReportGallerySampleDesignsCollapseLikeMonthGroups(t *testing.T) {
	root := t.TempDir()
	writeGalleryFixture(t, root, "ai-reports/2026-11-20_0900_report/index.html", "<title>Repository report</title>")
	_, page := generateGalleryFixturePage(t, root)
	if strings.Contains(page, `class="report-month sample-group"`) || !strings.Contains(page, "<p>No samples yet.</p>") {
		t.Error("a gallery without samples should keep the plain section and no sample group")
	}

	writeGalleryFixture(t, root, "skills/do-work-toolbox/docs/report-gallery/two-measures/sample.md",
		galleryFixtureSample("Two measures", "Compare a rate and a level.", "shipped", "", "2026-11-18"))
	_, page = generateGalleryFixturePage(t, root)
	closed := `<details class="report-month sample-group"><summary><h2 id="samples-title">Sample designs</h2> <span class="month-count">· 1 design</span></summary>`
	_, afterGroup, found := strings.Cut(page, closed)
	if !found || !strings.Contains(afterGroup, `id="sample-two-measures"`) {
		t.Errorf("with repository reports the samples should sit in one closed group reading \"Sample designs · 1 design\"")
	}
	for _, want := range []string{
		`document.querySelectorAll('.report-month[data-month]')`,
		`addEventListener('hashchange'`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("gallery script is missing %q", want)
		}
	}
	if strings.Contains(page, `querySelectorAll('.report-month')`) {
		t.Error("the search must select month groups only, never the sample group")
	}

	writeGalleryFixture(t, root, "skills/do-work-toolbox/docs/report-gallery/three-levels/sample.md",
		galleryFixtureSample("Three levels", "Compare three levels.", "shipped", "", "2026-11-19"))
	if err := os.RemoveAll(filepath.Join(root, "ai-reports")); err != nil {
		t.Fatal(err)
	}
	_, page = generateGalleryFixturePage(t, root)
	for _, want := range []string{
		`<details class="report-month sample-group" open><summary><h2 id="samples-title">Sample designs</h2> <span class="month-count">· 2 designs</span></summary>`,
		// Without the reset the kit's bare details style frames the open group.
		`.report-month { background: none; border: 0;`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("gallery without repository reports is missing %q", want)
		}
	}
}

func TestUnusableInstalledLayoutPreservesGeneratedGallery(t *testing.T) {
	const templateFolder = ".claude/skills/do-work/tools/do-work-cli/internal/toolboxcommands"
	const filename = "report_gallery_page.gohtml"
	for _, tc := range []struct{ problem, evidence string }{
		{"missing", filename}, {"syntax error", "unclosed action"},
		{"incompatible field", "Unknown"}, {"empty", "empty page"},
		{"linked folder", "symbolic link"}, {"nonregular file", "regular file"},
	} {
		t.Run(tc.problem, func(t *testing.T) {
			root := t.TempDir()
			const previousPage = reportGalleryPageHeader + "<title>Previous gallery</title>"
			writeGalleryFixture(t, root, galleryFixturePage, previousPage)
			switch tc.problem {
			case "missing":
				if err := os.MkdirAll(filepath.Join(root, templateFolder), 0o755); err != nil {
					t.Fatal(err)
				}
			case "syntax error":
				writeGalleryFixture(t, root, templateFolder+"/"+filename, "{{")
			case "incompatible field":
				writeGalleryFixture(t, root, templateFolder+"/"+filename, "{{.Unknown}}")
			case "empty":
				writeGalleryFixture(t, root, templateFolder+"/"+filename, "")
			case "linked folder":
				writeGalleryFixture(t, root, "other/"+filename, "<title>Outside installed skill</title>")
				folder := filepath.Join(root, templateFolder)
				if err := os.MkdirAll(filepath.Dir(folder), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(root, "other"), folder); err != nil {
					t.Fatal(err)
				}
			case "nonregular file":
				if err := os.MkdirAll(filepath.Join(root, templateFolder, filename), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			result := RefreshReportGallery(root, true)
			if result.Outcome != resultmodel.OutcomeFailure || len(result.Findings) != 1 ||
				!strings.Contains(strings.Join(result.Findings[0].Evidence, " "), tc.evidence) {
				t.Fatalf("expected layout failure containing %q, got %+v", tc.evidence, result)
			}
			page, err := os.ReadFile(filepath.Join(root, galleryFixturePage))
			if err != nil || string(page) != previousPage {
				t.Fatalf("previous gallery changed: %v", err)
			}
		})
	}
}

func TestAIReportGalleryListUsesProjectOverrideAndSkipsBrokenRecords(t *testing.T) {
	for _, toolbox := range []string{"skills/do-work-toolbox", ".claude/skills/do-work-toolbox"} {
		t.Run(toolbox, func(t *testing.T) {
			root := t.TempDir()
			shipped := toolbox + "/docs/report-gallery/"
			project := "docs/report-gallery/"
			writeGalleryFixture(t, root, shipped+"two-measures/sample.md", galleryFixtureSample("Two measures", "Compare a rate and a level.", "shipped", "", "2026-11-18"))
			writeGalleryFixture(t, root, shipped+"verdict-checks/sample.md", galleryFixtureSample("Verdict checks", "Show why the judgment holds.", "shipped", "", "2026-11-18"))
			writeGalleryFixture(t, root, project+"two-measures/sample.md", galleryFixtureSample("Local comparison", "Compare two project measures.", "https://example.test/report", "", "2026-11-18"))
			writeGalleryFixture(t, root, project+"added-sample/sample.md", "\ufeff"+strings.ReplaceAll(galleryFixtureSample("'An example: project evidence'", `"Does it look the same? Check the #details."`, "evidence.html", "", "2026-11-18"), "\n", "\r\n"))
			writeGalleryFixture(t, root, project+"broken-record/sample.md", galleryFixtureSample("Broken", "Compare numbers.", "shipped", "", "2026-02-30"))
			writeGalleryFixture(t, root, project+"broken-borrow/sample.md", strings.Replace(galleryFixtureSample("Broken", "Use for compare.", "shipped", "", "2026-11-18"), "- Name the unit.\n", "", 1))
			writeGalleryFixture(t, root, project+"broken-scalar/sample.md", galleryFixtureSample("Broken", `"Missing a closing quote.`, "shipped", "", "2026-11-18"))
			writeGalleryFixture(t, root, project+"verdict-checks/sample.md", "---\ntitle: Incomplete project override\n")
			writeGalleryFixture(t, root, project+"missing-record/notes.md", "No sample record.")
			writeGalleryFixture(t, root, project+"tmp/notes.md", "One-word directory.")
			writeGalleryFixture(t, root, "ai-reports", "Listing must not read the catalog.")
			writeGalleryFixture(t, root, galleryFixturePage, "A hand-made page must not affect listing.")
			before := snapshotReportTree(t, root)

			result := runGalleryFixture(t, root, "--list")
			want := "added-sample\tDoes it look the same? Check the #details.\tdocs/report-gallery/added-sample/sample.md\n" +
				"two-measures\tCompare two project measures.\tdocs/report-gallery/two-measures/sample.md\n" +
				"verdict-checks\tShow why the judgment holds.\t" + shipped + "verdict-checks/sample.md\n"
			if result.Outcome != resultmodel.OutcomeSuccess || result.ExactTextOutput == nil || *result.ExactTextOutput != want {
				if result.ExactTextOutput == nil {
					t.Fatalf("missing list output: %+v", result)
				}
				t.Fatalf("want %q, got %q (%s, %v)", want, *result.ExactTextOutput, result.Outcome, result.Findings)
			}
			var records []string
			for _, finding := range result.Findings {
				if finding.Severity != resultmodel.SeverityWarning || len(finding.AffectedPaths) != 1 {
					t.Fatalf("expected a warning naming one sample, got %+v", finding)
				}
				records = append(records, finding.AffectedPaths[0])
			}
			wantWarnings := []string{project + "broken-borrow/sample.md", project + "broken-record/sample.md", project + "broken-scalar/sample.md", project + "missing-record/sample.md", project + "verdict-checks/sample.md"}
			if !reflect.DeepEqual(records, wantWarnings) {
				t.Errorf("warning records = %v, want %v", records, wantWarnings)
			}
			if after := snapshotReportTree(t, root); !reflect.DeepEqual(before, after) {
				t.Fatal("--list changed fixture files")
			}
		})
	}
}

func TestAIReportGalleryPageLinksLatestRealReportsAndAssets(t *testing.T) {
	root := t.TempDir()
	const toolbox = ".claude/skills/do-work-toolbox/docs/"
	const project = "docs/report-gallery/"
	writeGalleryFixture(t, root, toolbox+"ai-report-kit/presentation.css", ".band { display: block; }\n")
	writeGalleryFixture(t, root, toolbox+"second-opinion-presets/first-principles.md", "Work from the underlying constraints.\n")
	writeGalleryFixture(t, root, toolbox+"second-opinion-presets/not-a-preset.txt", "Ignore extra formats.")
	writeGalleryFixture(t, root, toolbox+"report-gallery/verdict-checks/sample.md", galleryFixtureSample("Verdict checks", "Show why the judgment holds.", "shipped", "", "2026-11-18"))
	writeGalleryFixture(t, root, toolbox+"report-gallery/verdict-checks/example.html", "<title>Fixture worked example</title>")
	writeGalleryFixture(t, root, toolbox+"report-gallery/verdict-checks/preview.svg", "<svg/>")
	writeGalleryFixture(t, root, toolbox+"report-gallery/verdict-checks/preview.png", "full report screenshot")
	writeGalleryFixture(t, root, toolbox+"report-gallery/two-measures/sample.md", galleryFixtureSample("Replaced shipped sample", "Compare a rate and a level.", "shipped", "", "2026-11-18"))
	writeGalleryFixture(t, root, project+"two-measures/sample.md", galleryFixtureSample(`"<script>alert(1)</script> & evidence"`, "Compare two project measures.", "shipped", `"images/rate #1.png"`, "2026-11-18"))
	writeGalleryFixture(t, root, project+"two-measures/images/rate #1.png", "fixture image")
	writeGalleryFixture(t, root, project+"linked-example/sample.md", galleryFixtureSample("External reference", "Answer what changed.", "https://example.test/view?a=1&b=2", "", "2026-11-18"))
	writeGalleryFixture(t, root, project+"local-example/sample.md", galleryFixtureSample("Local reference", "Answer what to keep.", `"notes/local #1.html"`, "", "2026-11-18"))
	writeGalleryFixture(t, root, "notes/local #1.html", "<title>Fixture local reference</title>")
	external := t.TempDir()
	writeGalleryFixture(t, external, "other reference.html", "<title>Fixture reference outside the project</title>")
	externalFile := filepath.Join(external, "other reference.html")
	externalRelative, err := filepath.Rel(filepath.Join(root, filepath.Dir(galleryFixturePage)), externalFile)
	if err != nil {
		t.Fatal(err)
	}
	externalLink := (&url.URL{Path: filepath.ToSlash(externalRelative)}).String()
	writeGalleryFixture(t, root, project+"absolute-example/sample.md", galleryFixtureSample("Absolute reference", "See the original report.", fmt.Sprintf("%q", externalFile), "", "2026-11-18"))
	writeGalleryFixture(t, root, project+"unsafe-source/sample.md", galleryFixtureSample("Unsafe reference", "Demonstrate the text fallback.", `"javascript:alert(1)"`, "", "2026-11-18"))
	writeGalleryFixture(t, root, project+"unsafe-image/sample.md", galleryFixtureSample("Unsafe image", "Demonstrate exclusion.", "shipped", "../two-measures/images/rate #1.png", "2026-11-18"))

	writeGalleryFixture(t, root, "ai-reports/catalog.json", "stale and hand-made")
	writeGalleryFixture(t, root, "ai-reports/2026-11-16_0900_old-proposal/index.html", `<title>Old proposal</title><meta name="ai-report-kind" content="proposal">`)
	writeGalleryFixture(t, root, "ai-reports/2026-11_1-report/2026-11-17_0900_new proposal/report #1.html", `<title>Newest &amp; best proposal</title><meta name="ai-report-kind" content="proposal">`)
	writeGalleryFixture(t, root, "ai-reports/2026-11-18_0900_empty-proposal/attachment.png", "no report")
	writeGalleryFixture(t, root, "ai-reports/2026-11-17_1000_REQ-201-completed/index.html", "<title>Completed work report</title>")
	writeGalleryFixture(t, root, "ai-reports/2026-11-17_1100_architecture-report/index.html", "<title>Architecture map</title>")
	writeGalleryFixture(t, root, "ai-reports/2026-11-17_1200_custom/index.html", `<title>Custom example</title><meta name="ai-report-kind" content="custom-view">`)
	before := snapshotReportTree(t, root)

	result := runGalleryFixture(t, root)
	if result.Outcome != resultmodel.OutcomeSuccess || result.ExactTextOutput == nil || *result.ExactTextOutput != galleryFixturePage+"\n" {
		t.Fatalf("generation failed: %s (%v)", result.Outcome, result.Findings)
	}
	if len(result.Changes) != 1 || result.Changes[0].Path != galleryFixturePage || result.Changes[0].Kind != "created" {
		t.Errorf("expected only a gallery page creation, got %+v", result.Changes)
	}
	after := snapshotReportTree(t, root)
	page := after[filepath.Join(root, filepath.FromSlash(galleryFixturePage))]
	delete(after, filepath.Join(root, filepath.FromSlash(galleryFixturePage)))
	if !reflect.DeepEqual(before, after) {
		t.Fatal("generation wrote outside the gallery index")
	}
	for _, want := range []string{
		`name="generator" content="do-work-cli ai-report-gallery"`,
		`href="../../.claude/skills/do-work-toolbox/docs/ai-report-kit/presentation.css"`,
		`href="../../.claude/skills/do-work-toolbox/docs/report-gallery/verdict-checks/example.html"`,
		`href="two-measures/images/rate%20%231.png"`,
		`src="two-measures/images/rate%20%231.png"`,
		`src="../../.claude/skills/do-work-toolbox/docs/report-gallery/verdict-checks/preview.png"`,
		`href="../../.claude/skills/do-work-toolbox/docs/report-gallery/verdict-checks/preview.svg"`,
		`id="name-verdict-checks">Verdict checks</span>`, `data-copy="name-verdict-checks"`,
		`id="prompt-verdict-checks">do-work-toolbox ai-report --design &#34;Verdict checks&#34;</code>`,
		`href="#sample-verdict-checks"`, `<details><summary>Use this design</summary>`,
		`href="https://example.test/view?a=1&amp;b=2"`,
		`href="../../notes/local%20%231.html"`,
		`href="` + externalLink + `"`,
		`href="../../ai-reports/2026-11_1-report/2026-11-17_0900_new%20proposal/report%20%231.html"`,
		`href="../../ai-reports/2026-11-17_1000_REQ-201-completed/index.html"`,
		`href="../../ai-reports/2026-11-17_1100_architecture-report/index.html"`,
		`href="../../ai-reports/2026-11-17_1200_custom/index.html"`,
		`href="../../.claude/skills/do-work-toolbox/docs/second-opinion-presets/first-principles.md"`,
		"Newest &amp; best proposal", "Compare two project measures.", "Borrow", "Name the unit.",
		"ai-report --kind root-cause", "ai-report gallery add", "Copy", "clipboard.writeText", "execCommand('copy')",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page missing %q", want)
		}
	}
	for _, absent := range []string{"empty-proposal", "Replaced shipped sample", "not-a-preset", "<script>alert(1)", "href=\"javascript:", "Unsafe image"} {
		if strings.Contains(page, absent) {
			t.Errorf("page unexpectedly contains %q", absent)
		}
	}
	_, kinds, hasKinds := strings.Cut(page, `<section id="report-kinds"`)
	kinds, _, _ = strings.Cut(kinds, "</section>")
	if !hasKinds || !strings.Contains(kinds, "Newest &amp; best proposal") || strings.Contains(kinds, "Old proposal") {
		t.Error("report kinds must keep only the latest proposal")
	}
	_, reports, hasReports := strings.Cut(page, `<section class="samples" id="generated-designs"`)
	reports, _, _ = strings.Cut(reports, "</section>")
	if !hasReports || !strings.Contains(reports, `<h3 title="Old proposal">Old proposal</h3>`) {
		t.Error("older reports should be shown in the repository report grid")
	}
	for _, match := range regexp.MustCompile(`href="([^"#]+)"`).FindAllStringSubmatch(page, -1) {
		link, err := url.Parse(match[1])
		if err != nil {
			t.Fatal(err)
		}
		if link.IsAbs() {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.Dir(galleryFixturePage), filepath.FromSlash(link.Path))); err != nil {
			t.Errorf("unresolved generated link %q: %v", match[1], err)
		}
	}

	changed := runGalleryFixture(t, root)
	if changed.Outcome != resultmodel.OutcomeSuccess || len(changed.Changes) != 1 || changed.Changes[0].Kind != "modified" {
		t.Fatalf("repeat generation did not accept its own marker: %+v", changed)
	}
	if got := snapshotReportTree(t, root)[filepath.Join(root, filepath.FromSlash(galleryFixturePage))]; got != page {
		t.Error("same inputs produced different page bytes")
	}
}

func TestAIReportGalleryEmptyListWritesNothingAndSourceCanCreatePage(t *testing.T) {
	root := t.TempDir()
	writeGalleryFixture(t, root, "skills/do-work-toolbox/docs/ai-report-kit/presentation.css", "")
	writeGalleryFixture(t, root, "skills/do-work-toolbox/docs/second-opinion-presets/feynman.md", "Explain it simply.")
	var output bytes.Buffer
	runtime := commandruntime.NewRuntime(&output, Handlers())
	if code := runtime.Run([]string{"--repo-root", root, "ai-report-gallery", "--list"}); code != 0 || output.Len() != 0 {
		t.Fatalf("empty list: exit %d, stdout %q", code, output.String())
	}
	if _, err := os.Stat(filepath.Join(root, "docs")); !os.IsNotExist(err) {
		t.Fatalf("--list created the output directory: %v", err)
	}
	if code := runtime.Run([]string{"--repo-root", root, "--format", "text", "ai-report-gallery"}); code != 0 || output.String() != galleryFixturePage+"\n" {
		t.Fatalf("updater invocation: exit %d, stdout %q", code, output.String())
	}
	page, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(galleryFixturePage)))
	if err != nil || !bytes.Contains(page, []byte(`href="../../skills/do-work-toolbox/docs/second-opinion-presets/feynman.md"`)) {
		t.Fatalf("source layout preset link missing: %v\n%s", err, page)
	}
}

func TestAIReportGalleryRefusesHandMadeOrLinkedOutput(t *testing.T) {
	for _, shape := range []string{"hand-made", "marker in comment", "linked file", "linked parent", "directory as page"} {
		t.Run(shape, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, filepath.FromSlash(galleryFixturePage))
			outside := t.TempDir()
			writeGalleryFixture(t, outside, "index.html", `<meta name="generator" content="do-work-cli ai-report-gallery">`)
			switch shape {
			case "hand-made":
				writeGalleryFixture(t, root, galleryFixturePage, "Hand-made page")
			case "marker in comment":
				writeGalleryFixture(t, root, galleryFixturePage, `<html><!-- <meta name="generator" content="do-work-cli ai-report-gallery"> --></html>`)
			case "directory as page":
				if err := os.MkdirAll(target, 0o755); err != nil {
					t.Fatal(err)
				}
			case "linked file", "linked parent":
				destination := filepath.Join(outside, "index.html")
				if shape == "linked parent" {
					target, destination = filepath.Dir(target), outside
				}
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(destination, target); err != nil {
					t.Fatal(err)
				}
			}
			before, outsideBefore := snapshotReportTree(t, root), snapshotReportTree(t, outside)
			result := runGalleryFixture(t, root)
			if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || !strings.Contains(strings.Join(result.Findings[0].Evidence, " "), galleryFixturePage) {
				t.Fatalf("unsafe output was not refused with its path: %+v", result)
			}
			if !reflect.DeepEqual(before, snapshotReportTree(t, root)) || !reflect.DeepEqual(outsideBefore, snapshotReportTree(t, outside)) {
				t.Fatal("refused write changed files")
			}
		})
	}
}

func TestAIReportGalleryPublicationPreservesAnEditAfterOwnershipCheck(t *testing.T) {
	root := t.TempDir()
	if result := runGalleryFixture(t, root); result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("seed generated page: %+v", result)
	}
	const handMade = "Hand-made edit during regeneration."
	filename := filepath.Join(root, filepath.FromSlash(galleryFixturePage))
	err := rootedPublishFileChecked(root, galleryFixturePage, []byte("replacement"), 0o644, true, func(original []byte) error {
		if !bytes.Contains(original, []byte(`name="generator" content="do-work-cli ai-report-gallery"`)) {
			t.Fatal("ownership check did not receive the original generated page")
		}
		return os.WriteFile(filename, []byte(handMade), 0o644)
	})
	if err == nil || !strings.Contains(err.Error(), "target changed") {
		t.Fatalf("expected a target-change refusal, got %v", err)
	}
	if content, err := os.ReadFile(filename); err != nil || string(content) != handMade {
		t.Fatalf("concurrent edit was lost: %q (%v)", content, err)
	}
	entries, err := os.ReadDir(filepath.Dir(filename))
	if err != nil || len(entries) != 1 {
		t.Fatalf("publication left a staged file: %v (%v)", entries, err)
	}
}

func galleryFixtureSample(title, useWhen, source, image, added string) string {
	fields := fmt.Sprintf("---\ntitle: %s\nuse_when: %s\nsource: %s\nadded: %s\n", title, useWhen, source, added)
	if image != "" {
		fields += "image: " + image + "\n"
	}
	return fields + "---\n\n## Borrow\n\n- State the finding.\n- Name the unit.\n"
}

func writeGalleryFixture(t *testing.T, root, relative, content string) {
	t.Helper()
	filename := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runGalleryFixture(t *testing.T, root string, arguments ...string) resultmodel.CommandResult {
	t.Helper()
	handler := Handlers()["ai-report-gallery"]
	if handler == nil {
		t.Fatal("ai-report-gallery is not registered")
	}
	return handler(commandruntime.ExecutionContext{RepositoryRoot: root, Format: resultmodel.FormatText}, arguments)
}

func TestAIReportGalleryDiscoversGeneratedAndLegacyPreviews(t *testing.T) {
	root := t.TempDir()
	const generated = "ai-reports/shared name/index.html"
	const legacy = "ai-reports/2026-11_1-report/shared name/report.md"
	const missing = "ai-reports/no-preview/index.html"
	writeGalleryFixture(t, root, generated, `<title>Generated report</title>`)
	writeGalleryFixture(t, root, "ai-reports/shared name/gallery-design.md",
		galleryFixtureSample("Generated design", "Compare outcomes.", generated, "", "2026-11-19"))
	writeGalleryFixture(t, root, legacy, "# Legacy report\n\nThe legacy finding in plain words.\n")
	writeGalleryFixture(t, root, missing, `<title>Without a preview</title>`)
	for _, report := range []string{generated, legacy} {
		writeGalleryFixture(t, root, "docs/report-gallery/previews/"+report+".png", "screenshot fixture")
	}

	result := runGalleryFixture(t, root)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("generation failed: %+v", result)
	}
	page, err := os.ReadFile(filepath.Join(root, galleryFixturePage))
	if err != nil {
		t.Fatal(err)
	}
	_, reports, hasReports := strings.Cut(string(page), `<section class="samples" id="generated-designs"`)
	reports, _, _ = strings.Cut(reports, "</section>")
	if !hasReports || strings.Count(reports, `<article class="gallery-card generated-design" `) != 3 {
		t.Fatal("expected the generated report and both legacy reports in the repository report grid")
	}
	for _, report := range []string{"ai-reports/shared%20name/index.html"} {
		href := "../../" + report
		for _, fragment := range []string{
			`class="sample-cover" href="` + href + `"`,
			`src="previews/` + report + `.png" loading="lazy"`,
			`class="report-link" href="` + href + `"`,
		} {
			if !strings.Contains(reports, fragment) {
				t.Errorf("card for %s is missing %s", report, fragment)
			}
		}
	}
	// A Markdown card shows its own text; the older backfill's PNG is ignored.
	const legacyHref = "../../ai-reports/2026-11_1-report/shared%20name/report.md"
	if !strings.Contains(reports, `class="sample-cover text-cover" href="`+legacyHref+`"`) ||
		!strings.Contains(reports, "The legacy finding in plain words.") ||
		strings.Contains(reports, `src="previews/ai-reports/2026-11_1-report/shared%20name/report.md.png"`) {
		t.Error("the legacy Markdown card should show a text preview instead of its old screenshot")
	}
	if !strings.Contains(reports, `href="../../`+missing+`"`) ||
		strings.Contains(reports, `src="previews/`+missing+`.png"`) {
		t.Fatal("a report without a capture should keep its report link without a broken image")
	}
}

func TestAIReportGalleryShowsWorkedReportsAndKeepsProjectSamples(t *testing.T) {
	root := t.TempDir()
	const firstReport = "ai-reports/2026-11-20_0900_report-one/index.html"
	const middleReport = "ai-reports/2026-11-19_0900_regular-report/index.html"
	const nestedReport = "ai-reports/2026-11_1-report/nested/2026-11-21_0900_latest/index.html"
	workedNames := strings.Fields("report-one report-two project-reports sample-local-design preview-size report-six report-seven report-eight report-nine generated-designs")
	var cards []string
	kinds := []string{"Completed work", "Proposal", "Root cause", "Architecture"}
	for index, name := range workedNames {
		report := "ai-reports/" + name + "/index.html"
		switch name {
		case "report-one":
			report = firstReport
		case "generated-designs":
			report = nestedReport
		}
		image := "docs/report-gallery/previews/" + name + ".png"
		writeGalleryFixture(t, root, report, `<title>Real report</title><figure id="visual"><figcaption>Actual evidence visual</figcaption></figure>`)
		writeGalleryFixture(t, root, image, "screenshot fixture")
		cards = append(cards, fmt.Sprintf(`{"name":%q,"kind":%q,"subject":"Actual evidence","report":%q,"image":%q}`, name, kinds[index%len(kinds)], report, image))
	}
	writeGalleryFixture(t, root, "docs/report-gallery/preview-manifest.json", `{"width":900,"height":560,"cards":[`+strings.Join(cards, ",")+`]}`)
	writeGalleryFixture(t, root, "docs/report-gallery/local-design/sample.md", galleryFixtureSample("Local design", "Compare options.", "https://example.test/report", "", "2026-11-18"))
	writeGalleryFixture(t, root, middleReport, "<title>Regular report</title>")
	result := runGalleryFixture(t, root)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("generation failed: %+v", result)
	}
	page, err := os.ReadFile(filepath.Join(root, galleryFixturePage))
	if err != nil {
		t.Fatal(err)
	}
	if got := bytes.Count(page, []byte(`class="gallery-card worked-report"`)); got != 10 {
		t.Fatalf("worked cards = %d; want 10", got)
	}
	for _, fragment := range []string{
		`id="report-one"`, `>report-one</span>`, `href="#report-one"`,
		`class="sample-cover" data-gallery-preview href="../../` + firstReport + `"`,
		`src="previews/report-one.png"`, `id="samples"`, `id="presets"`, `id="add-sample"`,
	} {
		if !bytes.Contains(page, []byte(fragment)) {
			t.Errorf("gallery is missing %s", fragment)
		}
	}
	if bytes.Contains(page, []byte("data-report-feedback")) {
		t.Fatal("static gallery should not include live feedback controls")
	}
	if !bytes.HasSuffix(page, []byte("</html>\n")) {
		t.Fatal("live-only templates should not append anything to the static gallery")
	}
	nestedFirst := bytes.Index(page, []byte(`data-gallery-card id="generated-designs"`))
	workedNext := bytes.Index(page, []byte(`data-gallery-card id="report-one"`))
	regularNext := bytes.Index(page, []byte(`class="report-link" href="../../`+middleReport+`"`))
	undatedLater := bytes.Index(page, []byte(`id="report-two"`))
	samplesLast := bytes.Index(page, []byte(`id="samples"`))
	if nestedFirst < 0 || workedNext <= nestedFirst || regularNext <= workedNext || undatedLater <= regularNext || samplesLast <= undatedLater {
		t.Error("the dated manifest-only report should come first, followed by the older dated reports, undated reports, and samples")
	}
	checkWorkedFragments := func(mode string, page []byte) {
		t.Helper()
		for _, name := range workedNames {
			id := ` id="` + name + `"`
			if count := bytes.Count(page, []byte(id)); count != 1 {
				t.Errorf("%s gallery has %d elements for worked fragment #%s, want one", mode, count, name)
			}
			if !bytes.Contains(page, []byte("data-gallery-card"+id)) || !bytes.Contains(page, []byte(`href="#`+name+`"`)) {
				t.Errorf("%s gallery does not link #%s to its worked report card", mode, name)
			}
		}
	}
	checkWorkedFragments("static", page)
	for _, fragment := range []string{
		`href="#gallery_generated-designs">Repository reports</a>`,
		`id="gallery_generated-designs" aria-labelledby="generated-designs-title"`,
		`id="gallery_sample-local-design"`,
		`href="#gallery_sample-local-design">Permalink</a>`,
		`id="gallery_preview-size" aria-pressed="false"`,
		`getElementById('gallery_preview-size')`,
	} {
		if !bytes.Contains(page, []byte(fragment)) {
			t.Errorf("gallery is missing the adjusted ID or reference %s", fragment)
		}
	}
	repository, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer repository.Close()
	bundles, _, err := reportIndexWalk(root)
	if err != nil {
		t.Fatal(err)
	}
	live := &reportGalleryLivePage{}
	livePage, err := renderReportGalleryPage(reportGalleryPageTemplate, root, repository, "", nil, bundles, live)
	if err != nil {
		t.Fatal(err)
	}
	checkWorkedFragments("live", livePage)
	if len(live.Targets) != 21 || bytes.Count(livePage, []byte(`data-target-kind="report"`)) != 11 ||
		!live.Targets[reportGalleryTarget{Kind: "figure", ReportPath: firstReport, FigureID: "visual"}] ||
		!live.Targets[reportGalleryTarget{Kind: "figure", ReportPath: nestedReport, FigureID: "visual"}] ||
		!bytes.Contains(livePage, []byte(`data-gallery-preview href="../../`+firstReport+`"`)) {
		t.Fatal("live gallery should augment each curated card once and preserve the preview destination")
	}
}

// A grouped card must keep its own identity in both gallery modes. A presentation
// choice must not turn a design variation into a formal revision.
func TestReportGalleryKeepsEarlierVersionsSearchableAndReviewable(t *testing.T) {
	root := t.TempDir()
	const (
		original = "ai-reports/2026-09_1-report/2026-09-10_original"
		next     = "ai-reports/2026-10-10_variation"
		latest   = "ai-reports/2026-11-10_revision"
	)
	writeGalleryFixture(t, root, original+"/index.html", `<title>Original</title>`)
	writeGalleryFixture(t, root, next+"/index.html", `<title>Variation</title>`)
	writeGalleryFixture(t, root, latest+"/index.html", `<title>Revision</title><meta name="ai-report-supersedes" content="`+next+`">`)
	writeGalleryFixture(t, root, reportVersionGroupsFile, `{"2026-09-10_original":"2026-10-10_variation"}`)
	_, page := generateGalleryFixturePage(t, root)
	if !strings.Contains(page, "1 report + 2 earlier versions") || strings.Count(page, `data-month="`) != 1 {
		t.Fatal("a chain should have one current card in its latest month")
	}
	current, earlier, found := strings.Cut(page, `<details class="earlier-versions">`)
	if !found || !strings.Contains(current, latest+"/index.html") || strings.Count(page, ` data-search="`) != 3 {
		t.Fatal("expected one closed history after the current card and three searchable reports")
	}
	for _, folder := range []string{next, original} {
		card := galleryReportCard(t, earlier, folder+"/index.html")
		if !strings.Contains(card, "report:"+filepath.Base(folder)) || !strings.Contains(card, folder+"/index.html") {
			t.Errorf("missing starter or link for %s", folder)
		}
	}
	if result := runReportIndex(t, root); result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatal(result.Findings)
	}
	reports := readReportCatalog(t, root).Bundles
	if len(reports) != 3 || reports[2].GroupedUnder != latest || reports[2].SupersededBy != "" ||
		reports[1].GroupedUnder != latest || reports[1].SupersededBy != latest || reports[0].GroupedUnder != "" {
		t.Fatalf("unexpected grouping or revision redirect: %+v", reports)
	}
	repository, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer repository.Close()
	live := &reportGalleryLivePage{}
	rendered, err := renderReportGalleryPage(reportGalleryPageTemplate, root, repository, "", nil, reports, live)
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{original, next, latest} {
		entry := folder + "/index.html"
		if !live.Targets[reportGalleryTarget{Kind: "report", ReportPath: entry}] ||
			!strings.Contains(galleryReportCard(t, string(rendered), entry), `data-report-path="`+entry+`"`) {
			t.Errorf("lost feedback target %s", entry)
		}
	}
}

// Missing or ambiguous destinations must leave the original card in the gallery.
func TestReportGalleryIgnoresUnresolvedVersionGroups(t *testing.T) {
	root := t.TempDir()
	for _, folder := range []string{"2026-09-01_first", "2026-09-02_second", "2026-10-11_update", "2026-10/2026-10-11_update"} {
		writeGalleryFixture(t, root, "ai-reports/"+folder+"/index.html", "<title>Report</title>")
	}
	writeGalleryFixture(t, root, reportVersionGroupsFile, `{"2026-09-01_first":"missing","2026-09-02_second":"2026-10-11_update"}`)
	_, page := generateGalleryFixturePage(t, root)
	if strings.Contains(page, `<details class="earlier-versions">`) || strings.Count(page, ` data-search="`) != 4 {
		t.Fatal("an unresolved link should never hide a report")
	}
}

// galleryReportCard returns the repository card whose report link opens entry.
func galleryReportCard(t *testing.T, page, entry string) string {
	t.Helper()
	link := strings.Index(page, `class="report-link" href="../../`+entry+`"`)
	if link < 0 {
		t.Fatalf("no repository card links %s", entry)
	}
	start := strings.LastIndex(page[:link], "<article")
	end := strings.Index(page[link:], "</article>")
	if start < 0 || end < 0 {
		t.Fatalf("card for %s is not one article element", entry)
	}
	return page[start : link+end]
}

func generateGalleryFixturePage(t *testing.T, root string) (resultmodel.CommandResult, string) {
	t.Helper()
	result := runGalleryFixture(t, root)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("generation failed: %+v", result)
	}
	page, err := os.ReadFile(filepath.Join(root, galleryFixturePage))
	if err != nil {
		t.Fatal(err)
	}
	return result, string(page)
}

// C1: a Markdown report reads as text at card size; its raw Markdown never
// reaches the card, and an old Markdown screenshot is ignored.
func TestAIReportGalleryMarkdownCardShowsTextPreview(t *testing.T) {
	root := t.TempDir()
	const entry = "ai-reports/2026-11-20_0900_markdown-notes/report.md"
	writeGalleryFixture(t, root, entry, "---\nstatus: draft\n---\n# Markdown notes\n\n"+
		"The **first** paragraph keeps [its link text](https://example.test/target) and `code`.\nIt wraps onto a second line.\n\n"+
		"| Column | Value |\n| --- | --- |\n| table-cell | row |\n\n- A list item\n\n```\nfenced-code\n```\n\n## Later heading\n")
	writeGalleryFixture(t, root, "docs/report-gallery/previews/"+entry+".png", "old Markdown screenshot")

	_, page := generateGalleryFixturePage(t, root)
	card := galleryReportCard(t, page, entry)
	for _, want := range []string{
		`class="sample-cover text-cover" href="../../` + entry + `"`,
		`<div class="sample-text">`,
		"The first paragraph keeps its link text and code. It wraps onto a second line.",
		"• A list item",
		"<span>Markdown</span>",
	} {
		if !strings.Contains(card, want) {
			t.Errorf("Markdown card is missing %q", want)
		}
	}
	for _, absent := range []string{"<img", "**", "https://example.test", "table-cell", "Column", "fenced-code", "Later heading", "status: draft"} {
		if strings.Contains(card, absent) {
			t.Errorf("Markdown card unexpectedly contains %q", absent)
		}
	}
}

// C2: an HTML report without a captured preview keeps a same-size cover
// holding its title and kind, so no card in the grid is imageless.
func TestAIReportGalleryHTMLCardWithoutPreviewShowsPlaceholder(t *testing.T) {
	root := t.TempDir()
	const entry = "ai-reports/2026-11-20_0900_no-preview/index.html"
	writeGalleryFixture(t, root, entry, `<title>Report without a preview</title><meta name="ai-report-kind" content="proposal">`)

	_, page := generateGalleryFixturePage(t, root)
	card := galleryReportCard(t, page, entry)
	for _, want := range []string{
		`class="sample-cover placeholder-cover" href="../../` + entry + `"`,
		`<div class="sample-placeholder"><strong>Report without a preview</strong><small>Proposal</small></div>`,
	} {
		if !strings.Contains(card, want) {
			t.Errorf("placeholder card is missing %q", want)
		}
	}
	if strings.Contains(card, "<img") {
		t.Error("a report without a preview must not render an image")
	}
}

// G1-G3 markup plus C4 and C5: closed month groups newest first with counts,
// undated last, a search box the script reveals, clamped titles, white page.
// Each dated card shows its date, so nobody has to open a report to learn when it was built.
func TestAIReportGalleryGroupsReportsByMonthNewestFirst(t *testing.T) {
	root := t.TempDir()
	const (
		decemberFirst  = "ai-reports/2026-12-02_0900_first-december/index.html"
		decemberSecond = "ai-reports/2026-12-01_0900_second-december/index.html"
		november       = "ai-reports/2026-11-15_0900_november-report/index.html"
		undated        = "ai-reports/notes-without-date/index.html"
	)
	writeGalleryFixture(t, root, decemberFirst, `<title>First December report</title>`)
	writeGalleryFixture(t, root, decemberSecond, `<title>Second December report</title><meta name="ai-report-kind" content="root-cause">`)
	writeGalleryFixture(t, root, november, `<title>November report</title>`)
	// An unreadable design record leaves the card without a starter prompt.
	writeGalleryFixture(t, root, "ai-reports/2026-11-15_0900_november-report/gallery-design.md", "---\ntitle: Incomplete design\n---\n")
	writeGalleryFixture(t, root, undated, `<title>Undated notes</title>`)

	_, page := generateGalleryFixturePage(t, root)
	groups := regexp.MustCompile(`<details class="report-month"[^>]*>`).FindAllString(page, -1)
	if len(groups) != 3 {
		t.Fatalf("month groups = %d; want 3: %q", len(groups), groups)
	}
	for _, group := range groups {
		if regexp.MustCompile(`\sopen\b`).MatchString(group) {
			t.Errorf("month group renders open: %s", group)
		}
	}
	remaining := page
	for _, fragment := range []string{
		`<details class="report-month" data-month="2026-12">`,
		`<h3>December 2026</h3> <span class="month-count" data-total="2">2 reports</span>`,
		`href="../../` + decemberFirst + `"`, `href="../../` + decemberSecond + `"`,
		`<details class="report-month" data-month="2026-11">`,
		`<h3>November 2026</h3> <span class="month-count" data-total="1">1 report</span>`,
		`href="../../` + november + `"`,
		`<details class="report-month" data-month="undated">`,
		`<h3>Undated</h3> <span class="month-count" data-total="1">1 report</span>`,
		`href="../../` + undated + `"`,
	} {
		_, rest, found := strings.Cut(remaining, fragment)
		if !found {
			t.Fatalf("gallery missing or out of order: %s", fragment)
		}
		remaining = rest
	}
	for _, want := range []string{
		`<div class="gallery-search" hidden>`,
		`<input type="search" id="report-search"`,
		`<p id="report-search-status" role="status"></p>`,
		`data-search="first december report ` + decemberFirst + ` completed work"`,
		`data-search="second december report ` + decemberSecond + ` root cause"`,
		`event.key === 'Escape'`,
		`<h3 title="First December report">First December report</h3>`,
		`<p class="report-date"><time datetime="2026-12-02T09:00">2 Dec 2026, 09:00</time></p>`,
		`-webkit-line-clamp: 3;`,
		`--ground: #ffffff; --panel: #fbfbf9;`,
		`--ground: #171c1a; --panel: #1e2522;`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("gallery is missing %q", want)
		}
	}
	if strings.Contains(page, "Design unavailable") {
		t.Error("a card without a starter should simply omit Use this design")
	}
	if got := strings.Count(page, `class="report-date"`); got != 3 {
		t.Errorf("dated cards = %d; want 3, and the undated card shows no date line", got)
	}
}

// C3 without a browser: the no-argument command still writes the page, keeps
// stdout to the page path, and names how many HTML previews are missing.
// Markdown and already-captured entries are not counted, and the
// update-time refresh never looks for previews at all.
func TestAIReportGalleryRegenerationReportsMissingPreviewsWithoutBrowser(t *testing.T) {
	root := t.TempDir()
	const captured = "ai-reports/2026-11-20_0900_captured/index.html"
	writeGalleryFixture(t, root, captured, `<title>Captured</title>`)
	writeGalleryFixture(t, root, "docs/report-gallery/previews/"+captured+".png", "existing screenshot")
	writeGalleryFixture(t, root, "ai-reports/2026-11-19_0900_missing-one/index.html", `<title>Missing one</title>`)
	writeGalleryFixture(t, root, "ai-reports/2026-11-18_0900_missing-two/index.html", `<title>Missing two</title>`)
	writeGalleryFixture(t, root, "ai-reports/2026-11-17_0900_markdown/report.md", "# Markdown\n\nText only.\n")
	before := snapshotReportTree(t, root)

	result, _ := generateGalleryFixturePage(t, root)
	if result.ExactTextOutput == nil || *result.ExactTextOutput != galleryFixturePage+"\n" || len(result.Changes) != 1 {
		t.Fatalf("stdout and changes must name only the page: %+v", result)
	}
	var missing []resultmodel.CommandFinding
	for _, finding := range result.Findings {
		if finding.Code == "AI-REPORT-GALLERY-PREVIEWS-MISSING" {
			missing = append(missing, finding)
		}
	}
	if len(missing) != 1 || missing[0].Severity != resultmodel.SeverityWarning ||
		!strings.HasPrefix(strings.Join(missing[0].Evidence, " "), "2 report previews are missing") {
		t.Fatalf("expected one warning counting 2 missing previews, got %+v", result.Findings)
	}
	after := snapshotReportTree(t, root)
	delete(after, filepath.Join(root, filepath.FromSlash(galleryFixturePage)))
	if !reflect.DeepEqual(before, after) {
		t.Error("regeneration without a browser wrote outside the gallery page")
	}

	refreshed := RefreshReportGallery(root, false)
	for _, finding := range refreshed.Findings {
		if finding.Code == "AI-REPORT-GALLERY-PREVIEWS-MISSING" {
			t.Error("the update-time refresh must not look for missing previews")
		}
	}
}
