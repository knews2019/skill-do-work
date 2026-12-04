package toolboxcommands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const (
	reportGalleryPreviewWidth  = 1040
	reportGalleryPreviewHeight = 740
)

// Retain the entire catalog entry, including its extension and optional month
// folder, so different bundles or entry files never share a preview.
func reportGalleryPreviewPath(entry string) string {
	return reportGalleryFolder + "/previews/" + entry + ".png"
}

// reportGalleryBrowserDiscovery finds the Chromium used for previews. Tests
// replace it so an ordinary go test never starts a browser.
var reportGalleryBrowserDiscovery = discoverJudgeBrowser

func captureReportGalleryPreviews(repositoryRoot string, repository *os.Root, args []string) resultmodel.CommandResult {
	only := ""
	if len(args) == 1 {
		only = args[0]
	}
	entries, err := reportGalleryCaptureEntries(repositoryRoot, repository, only, false)
	if err != nil {
		return reportGalleryFailure(reportsFolder, err)
	}
	if len(entries) == 0 {
		if only != "" {
			return reportGalleryFailure(only, fmt.Errorf("no non-curated HTML report has primary entry %q", only))
		}
		return exactOutputResult("", nil)
	}
	browser := reportGalleryBrowserDiscovery()
	if browser == "" {
		return reportGalleryFailure(reportGalleryFolder, errors.New("no Chromium browser was found for gallery preview capture"))
	}
	changes, findings, err := captureReportGalleryEntries(repositoryRoot, repository, browser, entries)
	if err != nil {
		return reportGalleryFailure(reportGalleryFolder, err)
	}
	var output strings.Builder
	for _, change := range changes {
		fmt.Fprintln(&output, change.Path)
	}
	result := exactOutputResult(output.String(), changes)
	if len(findings) > 0 {
		result.Outcome = resultmodel.OutcomeFailure
		result.Findings = findings
	}
	return result
}

// captureMissingReportGalleryPreviews runs before the no-argument gallery
// command writes its page. It captures only HTML entries that have no preview
// yet, and nothing here may stop the page write: every problem is a warning.
func captureMissingReportGalleryPreviews(repositoryRoot string) ([]resultmodel.RecordedChange, []resultmodel.CommandFinding) {
	warn := func(err error) []resultmodel.CommandFinding {
		finding := reportGalleryFailure(reportGalleryFolder, err).Findings[0]
		finding.Severity = resultmodel.SeverityWarning
		return []resultmodel.CommandFinding{finding}
	}
	repository, err := os.OpenRoot(repositoryRoot)
	if err != nil {
		return nil, warn(err)
	}
	defer repository.Close()
	entries, err := reportGalleryCaptureEntries(repositoryRoot, repository, "", true)
	if err != nil || len(entries) == 0 {
		return nil, nil // The page write reads the same catalog and reports its own error.
	}
	browser := reportGalleryBrowserDiscovery()
	if browser == "" {
		return nil, []resultmodel.CommandFinding{toolboxFinding(CommandAIReportGallery, "AI-REPORT-GALLERY-PREVIEWS-MISSING", resultmodel.SeverityWarning,
			[]string{reportGalleryFolder + "/previews"}, reportGalleryMissingPreviewsMessage(len(entries)),
			resultmodel.FixabilityManual, "install Chromium or a Chrome-family browser, then regenerate the gallery")}
	}
	changes, findings, err := captureReportGalleryEntries(repositoryRoot, repository, browser, entries)
	if err != nil {
		return changes, warn(err)
	}
	for index := range findings {
		findings[index].Severity = resultmodel.SeverityWarning
	}
	return changes, findings
}

// reportGalleryCaptureEntries selects non-curated HTML entries, or only the
// named one. Markdown entries get a text preview instead of a screenshot.
// With onlyMissing, an entry whose preview file already exists is skipped.
func reportGalleryCaptureEntries(repositoryRoot string, repository *os.Root, only string, onlyMissing bool) ([]string, error) {
	bundles, _, err := reportIndexWalk(repositoryRoot)
	if err != nil {
		return nil, err
	}
	worked, err := readWorkedReports(repository)
	if err != nil {
		return nil, err
	}
	curated := make(map[string]bool, len(worked))
	for _, card := range worked {
		curated[card.ReportPath] = true
	}
	var entries []string
	for _, source := range reportGalleryGeneratedSources(repository, bundles) {
		entry := source.bundle.Entry
		if curated[entry] || reportGalleryMarkdownEntry(entry) || (only != "" && entry != only) ||
			(onlyMissing && reportGalleryFileLink(repository, reportGalleryPreviewPath(entry)) != "") {
			continue
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func reportGalleryMarkdownEntry(entry string) bool {
	return strings.EqualFold(path.Ext(entry), ".md")
}

// captureReportGalleryEntries screenshots each entry; a failed entry becomes
// an error finding and the loop continues. The returned error is a setup failure.
func captureReportGalleryEntries(repositoryRoot string, repository *os.Root, browser string, entries []string) ([]resultmodel.RecordedChange, []resultmodel.CommandFinding, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	server := &http.Server{Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		serveReportGalleryAsset(writer, request, repositoryRoot, repository, "")
	})}
	defer server.Close()
	go func() { _ = server.Serve(listener) }()
	origin := "http://" + listener.Addr().String()

	session, err := startJudgeBrowser(browser)
	if err != nil {
		return nil, nil, err
	}
	defer session.stop()
	if err := session.attachToPage(); err != nil {
		return nil, nil, err
	}
	var changes []resultmodel.RecordedChange
	var findings []resultmodel.CommandFinding
	for _, entry := range entries {
		pageURL := origin + (&url.URL{Path: "/" + entry}).EscapedPath()
		change, err := session.captureReportGalleryPreview(repositoryRoot, repository, entry, pageURL)
		if err != nil {
			findings = append(findings, reportGalleryFailure(entry, fmt.Errorf("capture preview of %s: %w", entry, err)).Findings...)
			continue
		}
		changes = append(changes, change)
	}
	return changes, findings, nil
}

func (session *judgeBrowserSession) captureReportGalleryPreview(repositoryRoot string, repository *os.Root, entry, pageURL string) (resultmodel.RecordedChange, error) {
	var change resultmodel.RecordedChange
	if err := session.loadCapturePage(pageURL, reportGalleryPreviewWidth, reportGalleryPreviewHeight, "light", true); err != nil {
		return change, err
	}
	pageJSON, err := session.evaluate(`(async () => {
		await document.fonts.ready;
		window.scrollTo({top: 0, left: 0, behavior: 'instant'});
		await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
		return {
			url: location.href,
			scrollY: window.scrollY,
			status: performance.getEntriesByType('navigation')[0]?.responseStatus
		};
	})()`)
	if err != nil {
		return change, err
	}
	var rendered struct {
		URL     string  `json:"url"`
		ScrollY float64 `json:"scrollY"`
		Status  int     `json:"status"`
	}
	if err := json.Unmarshal(pageJSON, &rendered); err != nil {
		return change, fmt.Errorf("decode the preview page: %w", err)
	}
	if rendered.URL != pageURL || rendered.ScrollY != 0 {
		return change, fmt.Errorf("expected the top of %s, got %s at scroll offset %g", pageURL, rendered.URL, rendered.ScrollY)
	}
	if rendered.Status >= http.StatusBadRequest {
		return change, fmt.Errorf("load %s: HTTP %d", pageURL, rendered.Status)
	}
	image, err := session.capturePagePNG(reportGalleryPreviewWidth, reportGalleryPreviewHeight)
	if err != nil {
		return change, err
	}
	preview := reportGalleryPreviewPath(entry)
	if err := rootedMkdirAll(repositoryRoot, path.Dir(preview), 0o755); err != nil {
		return change, err
	}
	_, err = repository.Lstat(preview)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return change, err
	}
	if err := rootedPublishFile(repositoryRoot, preview, image, 0o644, exists); err != nil {
		return change, err
	}
	kind := "created"
	if exists {
		kind = "modified"
	}
	return resultmodel.RecordedChange{Path: preview, Kind: kind, Detail: "browser screenshot of " + entry}, nil
}

func reportGalleryMissingPreviewsMessage(count int) string {
	subject := fmt.Sprintf("%d report previews are", count)
	if count == 1 {
		subject = "1 report preview is"
	}
	return subject + " missing and no Chromium browser was found; their cards show a placeholder until a later regeneration finds one"
}
