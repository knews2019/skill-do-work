package toolboxcommands

import (
	"bytes"
	"encoding/json"
	"fmt"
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
			months: [...document.querySelectorAll('.report-month[data-month]')].map(month =>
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

// In a browser, an in-page link opens the closed group that holds its target:
// the nav link to #samples, a sample permalink and a worked report permalink.
// Headless Chrome opens a closed details on a real fragment navigation by
// itself, so the hashes change with history.replaceState and a dispatched
// hashchange, and the #samples case is a click on a link whose hash is
// already current (no hashchange fires). The search and Escape leave the
// sample group alone.
func TestAIReportGalleryInPageLinksOpenTheirGroup(t *testing.T) {
	requireJudgeBrowser(t)
	root := t.TempDir()
	// A preview manifest needs ten worked reports in a spread of kinds;
	// #worked-one is the target.
	kinds := []string{"Completed work", "Proposal", "Root cause", "Architecture"}
	var cards []string
	for index, number := range strings.Fields("one two three four five six seven eight nine ten") {
		name := "worked-" + number
		report := fmt.Sprintf("ai-reports/2026-11-%02d_0900_%s/index.html", index+1, name)
		image := "docs/report-gallery/previews/" + name + ".png"
		writeGalleryFixture(t, root, report, `<title>Worked report</title>`)
		writeGalleryFixture(t, root, image, "screenshot fixture")
		cards = append(cards, fmt.Sprintf(`{"name":%q,"kind":%q,"subject":"Worked","report":%q,"image":%q}`, name, kinds[index%len(kinds)], report, image))
	}
	writeGalleryFixture(t, root, "docs/report-gallery/preview-manifest.json", `{"width":900,"height":560,"cards":[`+strings.Join(cards, ",")+`]}`)
	writeGalleryFixture(t, root, "skills/do-work-toolbox/docs/report-gallery/two-measures/sample.md",
		galleryFixtureSample("Two measures", "Compare a rate and a level.", "shipped", "", "2026-11-18"))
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
		const samples = document.querySelector('.sample-group');
		const month = document.getElementById('worked-one').closest('details');
		const state = () => [samples.open, samples.hidden, month.open].join('|');
		const closeAll = () => { samples.open = false; month.open = false; };
		const viaHashChange = hash => {
			closeAll();
			history.replaceState(null, '', hash);
			window.dispatchEvent(new HashChangeEvent('hashchange'));
			return state();
		};
		const initial = state();
		closeAll();
		history.replaceState(null, '', '#samples');
		document.querySelector('.gallery-nav a[href="#samples"]').click();
		const navSameHash = state();
		const sample = viaHashChange('#sample-two-measures');
		const report = viaHashChange('#worked-one');
		closeAll();
		samples.open = true;
		const search = document.getElementById('report-search');
		search.value = 'no such report';
		search.dispatchEvent(new Event('input'));
		const typed = state();
		search.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape'}));
		return [initial, navSameHash, sample, report, typed, state()];
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	var states []string
	if err := json.Unmarshal(raw, &states); err != nil {
		t.Fatal(err)
	}
	// Each state is "sample group open|sample group hidden|month open".
	want := []string{
		"false|false|false", // page load: every group closed
		"true|false|false",  // nav link to #samples on the current hash
		"true|false|false",  // #sample-two-measures
		"false|false|true",  // #worked-one inside its closed month
		"true|false|false",  // search typed: the open sample group stays
		"true|false|false",  // Escape: the open sample group stays
	}
	if !reflect.DeepEqual(states, want) {
		t.Errorf("group states = %q; want %q", states, want)
	}

	// A malformed percent escape in the hash must not stop the page script at
	// load: decodeURIComponent throws on it, and the search would stay hidden.
	if err := session.loadCapturePage(server.URL+"/"+galleryFixturePage+"#%E0%A4%A", 1280, 900, "light", true); err != nil {
		t.Fatal(err)
	}
	raw, err = session.evaluate(`!document.getElementById('report-search').parentElement.hidden`)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "true" {
		t.Errorf("search visible after loading a malformed hash = %s; want true", raw)
	}
}
