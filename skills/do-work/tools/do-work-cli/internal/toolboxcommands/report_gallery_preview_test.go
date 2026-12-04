package toolboxcommands

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestAIReportGalleryPreviewRejectsHTTPErrorPage(t *testing.T) {
	requireJudgeBrowser(t)
	const entry = "ai-reports/moved/index.html"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Security-Policy", "sandbox allow-scripts")
		http.NotFound(writer, request)
	}))
	t.Cleanup(server.Close)

	root := t.TempDir()
	repository, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { repository.Close() })
	session, err := startJudgeBrowser(discoverJudgeBrowser())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(session.stop)
	if err := session.attachToPage(); err != nil {
		t.Fatal(err)
	}

	_, err = session.captureReportGalleryPreview(root, repository, entry, server.URL+"/"+entry)
	if err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("expected a 404 diagnostic, got %v", err)
	}
	if _, err := repository.Stat(reportGalleryPreviewPath(entry)); !os.IsNotExist(err) {
		t.Fatalf("a failed capture must not write a preview, got %v", err)
	}
}

// useRealGalleryBrowser undoes TestMain's browser stub for one heavy test.
func useRealGalleryBrowser(t *testing.T) {
	t.Helper()
	requireJudgeBrowser(t)
	reportGalleryBrowserDiscovery = discoverJudgeBrowser
	t.Cleanup(func() { reportGalleryBrowserDiscovery = func() string { return "" } })
}

// C3 with a browser: regeneration screenshots only the HTML report that has no
// preview yet; an existing preview and a Markdown report are left alone.
func TestAIReportGalleryRegenerationCapturesMissingPreviews(t *testing.T) {
	useRealGalleryBrowser(t)
	root := t.TempDir()
	const missing = "ai-reports/2026-11-20_0900_missing/index.html"
	const captured = "ai-reports/2026-11-19_0900_captured/index.html"
	const markdown = "ai-reports/2026-11-18_0900_markdown/report.md"
	writeGalleryFixture(t, root, missing, `<!doctype html><title>Missing preview</title><h1>Missing preview</h1>`)
	writeGalleryFixture(t, root, captured, `<!doctype html><title>Captured</title><h1>Captured</h1>`)
	writeGalleryFixture(t, root, "docs/report-gallery/previews/"+captured+".png", "existing screenshot")
	writeGalleryFixture(t, root, markdown, "# Markdown\n\nText only.\n")

	result := runGalleryFixture(t, root)
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.Findings) != 0 {
		t.Fatalf("regeneration failed: %+v", result)
	}
	image, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(reportGalleryPreviewPath(missing))))
	if err != nil || !bytes.HasPrefix(image, []byte("\x89PNG")) {
		t.Fatalf("the missing preview was not captured as a PNG: %v", err)
	}
	if existing, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(reportGalleryPreviewPath(captured)))); err != nil || string(existing) != "existing screenshot" {
		t.Errorf("regeneration must not recapture an existing preview: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(reportGalleryPreviewPath(markdown)))); !os.IsNotExist(err) {
		t.Errorf("a Markdown report must not be captured, got %v", err)
	}
	page, err := os.ReadFile(filepath.Join(root, galleryFixturePage))
	if err != nil || !bytes.Contains(page, []byte(`src="previews/`+missing+`.png"`)) {
		t.Fatalf("the page written after the capture should show the new preview: %v", err)
	}
}

// G3 in a browser: the script reveals the search box, a match opens its month
// with "N of M", other months hide, and Escape restores the closed page.
func TestAIReportGallerySearchFiltersMonthGroups(t *testing.T) {
	requireJudgeBrowser(t)
	root := t.TempDir()
	writeGalleryFixture(t, root, "ai-reports/2026-12-02_0900_first-december/index.html", `<title>First December report</title>`)
	writeGalleryFixture(t, root, "ai-reports/2026-12-01_0900_second-december/index.html", `<title>Second December report</title>`)
	writeGalleryFixture(t, root, "ai-reports/2026-11-15_0900_autumn/index.html", `<title>November report</title>`)
	if result := runGalleryFixture(t, root); result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("generation failed: %+v", result)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(root)))
	t.Cleanup(server.Close)
	session, err := startJudgeBrowser(discoverJudgeBrowser())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(session.stop)
	if err := session.attachToPage(); err != nil {
		t.Fatal(err)
	}
	if err := session.loadCapturePage(server.URL+"/"+galleryFixturePage, 1280, 900, "light", true); err != nil {
		t.Fatal(err)
	}
	raw, err := session.evaluate(`(() => {
		const search = document.getElementById('report-search');
		const state = () => ({
			visible: !search.parentElement.hidden,
			status: document.getElementById('report-search-status').textContent,
			months: [...document.querySelectorAll('.report-month')].map(month =>
				[month.dataset.month, month.open, month.hidden, month.querySelector('.month-count').textContent].join('|')),
		});
		const initial = state();
		search.value = 'NOVEMBER';
		search.dispatchEvent(new Event('input'));
		const typed = state();
		search.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape'}));
		return {initial, typed, cleared: state()};
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	type searchState struct {
		Visible bool
		Status  string
		Months  []string
	}
	var states struct{ Initial, Typed, Cleared searchState }
	if err := json.Unmarshal(raw, &states); err != nil {
		t.Fatal(err)
	}
	closed := searchState{Visible: true, Months: []string{"2026-12|false|false|2 reports", "2026-11|false|false|1 report"}}
	if !reflect.DeepEqual(states.Initial, closed) || !reflect.DeepEqual(states.Cleared, closed) {
		t.Errorf("page before search and after Escape = %+v / %+v; want %+v", states.Initial, states.Cleared, closed)
	}
	filtered := searchState{Visible: true, Status: "1 report matches", Months: []string{"2026-12|false|true|0 of 2", "2026-11|true|false|1 of 1"}}
	if !reflect.DeepEqual(states.Typed, filtered) {
		t.Errorf("page while searching = %+v; want %+v", states.Typed, filtered)
	}
}
