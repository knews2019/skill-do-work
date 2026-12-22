package toolboxcommands

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// requireJudgeBrowser gates the browser-launching cases like the other heavy
// do-work-cli tests and skips when discovery finds no engine on this machine.
func requireJudgeBrowser(t *testing.T) {
	t.Helper()
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("ai-report-judge browser cases are heavy-only")
	}
	if discoverJudgeBrowser() == "" {
		t.Skip("no browser engine found for ai-report-judge")
	}
}

// runJudgeOnBundle writes index.html (plus extra files) into a fresh bundle, runs
// the verb through its handler with an output directory outside the bundle, and
// returns the result, the decoded judge.json, the bundle and the output directory.
func runJudgeOnBundle(t *testing.T, indexHTML string, extraFiles map[string][]byte) (resultmodel.CommandResult, judgeReport, string, string) {
	t.Helper()
	repository := t.TempDir()
	bundle := filepath.Join(repository, "bundle")
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"index.html": []byte(indexHTML)}
	for name, content := range extraFiles {
		files[name] = content
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(bundle, name), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	output := filepath.Join(t.TempDir(), "judge-output")
	result := handleAIReportJudge(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"bundle", "--out", output})
	var report judgeReport
	judgeBytes, err := os.ReadFile(filepath.Join(output, "judge.json"))
	if err != nil {
		t.Fatalf("judge.json was not written: %v (result %+v)", err, result)
	}
	if err := json.Unmarshal(judgeBytes, &report); err != nil {
		t.Fatalf("judge.json is not valid JSON: %v\n%s", err, judgeBytes)
	}
	return result, report, bundle, output
}

// Pins the main failure the verb exists for: a report that fits a desktop but
// scrolls sideways on a phone must fail, and judge.json must name the width.
func TestAIReportJudgeFailsOnPhoneWidthOverflow(t *testing.T) {
	requireJudgeBrowser(t)
	result, report, _, _ := runJudgeOnBundle(t, `<!doctype html><html><head><meta charset="utf-8"><style>body{margin:0}</style></head>`+
		`<body><div style="width:600px">wide content</div></body></html>`, nil)
	if resultmodel.ExitCode(result.Outcome) == 0 || report.Verdict != "fail" {
		t.Fatalf("overflowing bundle: outcome %s verdict %q findings %+v", result.Outcome, report.Verdict, report.Findings)
	}
	phoneOverflow := false
	for _, finding := range report.Findings {
		if finding.Kind != judgeCodeOverflow {
			continue
		}
		if finding.Viewport == "wide" {
			t.Fatalf("600px content was reported as overflowing at 1440: %+v", finding)
		}
		if finding.Viewport == "phone" && finding.ScrollWidth >= 600 && finding.InnerWidth == 390 {
			phoneOverflow = true
		}
	}
	if !phoneOverflow {
		t.Fatalf("no phone overflow finding with scroll width >= 600 and inner width 390: %+v", report.Findings)
	}
}

// Pins the broken relative asset: a missing image must fail with the target and
// the HTTP status, not pass because the page still rendered.
func TestAIReportJudgeFailsOnBrokenRelativeImage(t *testing.T) {
	requireJudgeBrowser(t)
	result, report, _, _ := runJudgeOnBundle(t, `<!doctype html><html><head><meta charset="utf-8"></head>`+
		`<body><p>report</p><img src="missing.png" alt=""></body></html>`, nil)
	if resultmodel.ExitCode(result.Outcome) == 0 || report.Verdict != "fail" {
		t.Fatalf("broken image bundle: outcome %s verdict %q findings %+v", result.Outcome, report.Verdict, report.Findings)
	}
	for _, finding := range report.Findings {
		if finding.Kind == judgeCodeBrokenLink && finding.Target == "missing.png" && finding.Status == 404 {
			return
		}
	}
	t.Fatalf("no broken-link finding for missing.png with status 404: %+v", report.Findings)
}

// Pins the clean path: exit 0 with four real captures, the bundle left byte for
// byte as it was, the external link never fetched, and the server gone after return.
func TestAIReportJudgePassesCleanBundleAndStopsServer(t *testing.T) {
	requireJudgeBrowser(t)
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	indexHTML := `<!doctype html><html><head><meta charset="utf-8"><style>body{margin:0}</style></head><body>` +
		`<p><a href="#details">details</a> <a href="https://example.invalid/">external</a></p>` +
		`<img src="pixel.png" alt="pixel"><h2 id="details">Details</h2></body></html>`
	result, report, bundle, output := runJudgeOnBundle(t, indexHTML, map[string][]byte{"pixel.png": pngBytes.Bytes()})
	if resultmodel.ExitCode(result.Outcome) != 0 || report.Verdict != "pass" || len(report.Findings) != 0 {
		t.Fatalf("clean bundle: outcome %s verdict %q findings %+v", result.Outcome, report.Verdict, report.Findings)
	}
	for _, capture := range []string{"wide-light.png", "wide-dark.png", "phone-light.png", "phone-dark.png"} {
		info, err := os.Stat(filepath.Join(output, capture))
		if err != nil || info.Size() == 0 {
			t.Fatalf("capture %s missing or empty: %v", capture, err)
		}
	}
	bundleFiles := map[string]string{}
	_ = filepath.WalkDir(bundle, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			content, _ := os.ReadFile(path)
			bundleFiles[path] = string(content)
		}
		return nil
	})
	if len(bundleFiles) != 2 || bundleFiles[filepath.Join(bundle, "index.html")] != indexHTML ||
		bundleFiles[filepath.Join(bundle, "pixel.png")] != pngBytes.String() {
		t.Fatalf("the bundle changed during the judge run: %v", len(bundleFiles))
	}
	served, err := url.Parse(report.ServedURL)
	if err != nil || served.Host == "" {
		t.Fatalf("judge.json served_url %q is not a URL: %v", report.ServedURL, err)
	}
	if connection, dialError := net.DialTimeout("tcp", served.Host, 2*time.Second); dialError == nil {
		connection.Close()
		t.Fatalf("the bundle server at %s still accepts connections after the run", served.Host)
	}
}

// Pins "a skip is not a pass": with no engine found the run must say skipped,
// still write judge.json, and exit non-zero. It never launches a browser.
func TestAIReportJudgeReportsSkippedWithoutBrowser(t *testing.T) {
	savedNames, savedAppPaths := aiReportJudgeBrowserNames, aiReportJudgeBrowserAppPaths
	aiReportJudgeBrowserNames, aiReportJudgeBrowserAppPaths = nil, nil
	t.Cleanup(func() { aiReportJudgeBrowserNames, aiReportJudgeBrowserAppPaths = savedNames, savedAppPaths })
	t.Setenv("PATH", t.TempDir())
	result, report, _, _ := runJudgeOnBundle(t, `<!doctype html><title>report</title>`, nil)
	if resultmodel.ExitCode(result.Outcome) == 0 || report.Verdict != "skipped" {
		t.Fatalf("no-browser run: outcome %s verdict %q", result.Outcome, report.Verdict)
	}
	for _, finding := range result.Findings {
		if finding.Code == judgeCodeSkipped {
			return
		}
	}
	t.Fatalf("no %s finding in %+v", judgeCodeSkipped, result.Findings)
}

// judgeBundleDigest lists every path under the bundle with its bytes (a symlink
// by its target), so a test can prove the judge wrote nothing inside the bundle.
func judgeBundleDigest(t *testing.T, bundle string) map[string]string {
	t.Helper()
	digest := map[string]string{}
	err := filepath.WalkDir(bundle, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case entry.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			digest[path] = "link:" + target
			return err
		case !entry.IsDir():
			content, err := os.ReadFile(path)
			digest[path] = string(content)
			return err
		}
		digest[path] = "dir"
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return digest
}

func sameJudgeDigest(before, after map[string]string) bool {
	if len(before) != len(after) {
		return false
	}
	for path, content := range before {
		if after[path] != content {
			return false
		}
	}
	return true
}

// Pins the copy-and-swap workaround: to check a second-opinion page an agent had
// to copy the bundle and write the page over the copy's index.html. --page must
// render the named page in place: served_url names it (as the checked, cleaned path,
// so "./x.html" or a Windows "sub\x.html" never reaches the server raw), the phone
// overflow that only that page has is found (index.html alone passes), and the
// bundle is unchanged.
func TestAIReportJudgeRendersNamedPageInPlace(t *testing.T) {
	requireJudgeBrowser(t)
	repository := t.TempDir()
	bundle := filepath.Join(repository, "bundle")
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{
		"index.html": `<!doctype html><html><head><meta charset="utf-8"><style>body{margin:0}</style></head><body><p>clean</p></body></html>`,
		"index-v1c01-x.html": `<!doctype html><html><head><meta charset="utf-8"><style>body{margin:0}</style></head>` +
			`<body><div style="width:600px">wide second opinion</div></body></html>`,
	}
	for name, content := range pages {
		if err := os.WriteFile(filepath.Join(bundle, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := judgeBundleDigest(t, bundle)
	output := filepath.Join(t.TempDir(), "judge-output")
	result := handleAIReportJudge(commandruntime.ExecutionContext{RepositoryRoot: repository},
		[]string{"bundle", "--page", "./index-v1c01-x.html", "--out", output})
	judgeBytes, err := os.ReadFile(filepath.Join(output, "judge.json"))
	if err != nil {
		t.Fatalf("judge.json was not written: %v (result %+v)", err, result)
	}
	var report judgeReport
	if err := json.Unmarshal(judgeBytes, &report); err != nil {
		t.Fatalf("judge.json is not valid JSON: %v\n%s", err, judgeBytes)
	}
	if served, err := url.Parse(report.ServedURL); err != nil || served.Path != "/index-v1c01-x.html" {
		t.Fatalf("served_url %q does not name the cleaned page path", report.ServedURL)
	}
	if resultmodel.ExitCode(result.Outcome) == 0 || report.Verdict != "fail" {
		t.Fatalf("overflowing page: outcome %s verdict %q findings %+v", result.Outcome, report.Verdict, report.Findings)
	}
	phoneOverflow := false
	for _, finding := range report.Findings {
		if finding.Kind == judgeCodeOverflow && finding.Viewport == "phone" && finding.ScrollWidth >= 600 {
			phoneOverflow = true
		}
	}
	if !phoneOverflow {
		t.Fatalf("no phone overflow finding, so the captures did not show the named page: %+v", report.Findings)
	}
	for _, capture := range []string{"wide-light.png", "wide-dark.png", "phone-light.png", "phone-dark.png"} {
		if info, err := os.Stat(filepath.Join(output, capture)); err != nil || info.Size() == 0 {
			t.Fatalf("capture %s missing or empty: %v", capture, err)
		}
	}
	if !sameJudgeDigest(before, judgeBundleDigest(t, bundle)) {
		t.Fatal("the bundle changed during the --page run")
	}
}

// Pins the containment guard: --page must never render a file that is missing or
// that sits outside the bundle (by "..", an absolute path or a symlink). Each is
// refused with AI-REPORT-JUDGE-PAGE before any browser or judge.json.
func TestAIReportJudgeRefusesMissingOrOutsidePage(t *testing.T) {
	repository := t.TempDir()
	bundle := filepath.Join(repository, "bundle")
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(repository, "outside.html")
	for path, content := range map[string]string{filepath.Join(bundle, "index.html"): "<!doctype html><title>report</title>",
		outside: "<!doctype html><title>outside</title>"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(bundle, "linked.html")); err != nil {
		t.Fatal(err)
	}
	before := judgeBundleDigest(t, bundle)
	for _, testCase := range []struct{ name, page string }{
		{"missing", "index-v1c01-missing.html"},
		{"dot-dot escape", "../outside.html"},
		{"absolute path", outside},
		{"symlink outside", "linked.html"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "judge-output")
			result := handleAIReportJudge(commandruntime.ExecutionContext{RepositoryRoot: repository},
				[]string{"bundle", "--page", testCase.page, "--out", output})
			if result.Outcome != resultmodel.OutcomeFailure {
				t.Fatalf("page %q: outcome %s, want failure (%+v)", testCase.page, result.Outcome, result.Findings)
			}
			typed := false
			for _, finding := range result.Findings {
				typed = typed || finding.Code == "AI-REPORT-JUDGE-PAGE"
			}
			if !typed {
				t.Fatalf("page %q: no AI-REPORT-JUDGE-PAGE finding in %+v", testCase.page, result.Findings)
			}
			if _, err := os.Stat(filepath.Join(output, "judge.json")); err == nil {
				t.Fatalf("page %q: a refusal wrote judge.json", testCase.page)
			}
			if !sameJudgeDigest(before, judgeBundleDigest(t, bundle)) {
				t.Fatalf("page %q: the bundle changed", testCase.page)
			}
		})
	}
}

func TestReportNarrationJudgeRequiresPlayableMP3(t *testing.T) {
	requireJudgeBrowser(t)
	const name = "narration.mp3"
	page := "<!doctype html><body>" + string(recordedPlayer(name, "", []byte(narrationMP3), nil)) + "</body>"
	for _, test := range []struct{ name, html, data string }{
		{"truncated", page, narrationMP3[:4]},
		{"duplicate", page + string(recordedPlayer(name, "", []byte(narrationMP3), nil)), narrationMP3},
		{"mismatch", strings.Replace(page, `href="narration.mp3"`, `href="other.mp3"`, 1), narrationMP3},
		{"autoplay", strings.Replace(page, "audio controls", "audio controls autoplay", 1), narrationMP3},
		{"wrong host", string(recordedPlayer("test-narration.mp3", "https://example.invalid/test-narration.mp3", []byte(narrationMP3), nil)), narrationMP3},
		{"wrong digest", string(recordedPlayer("test-narration.mp3", reportAudioBase+strings.Repeat("0", 64)+"-test-narration.mp3", []byte(narrationMP3), nil)), narrationMP3},
		{"stalled", page + `<script>document.querySelector("audio").play=async()=>{}</script>`, narrationMP3},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, report, _, _ := runJudgeOnBundle(t, test.html, map[string][]byte{name: []byte(test.data), "other.mp3": []byte(narrationMP3)})
			if report.Verdict != "fail" || len(report.Findings) != 1 || report.Findings[0].Kind != "AI-REPORT-JUDGE-NARRATION" || report.Findings[0].Detail == "" {
				t.Fatalf("expected one narration finding: %+v", report)
			}
		})
	}
}

func TestReportNarrationMovesOfflineAndRejectsBadRecording(t *testing.T) {
	requireJudgeBrowser(t)
	browser := discoverJudgeBrowser()
	root := t.TempDir()
	const story = `<!doctype html><body>New story <a href="interview.mp3" download>Source interview</a>`
	writeReportIndexFiles(t, root, map[string]string{"new/index.html": story + "<!-- report-audio-slot --></body>", "new/interview.mp3": narrationMP3})
	bin := t.TempDir()
	// HOME stays the renderer's empty folder: without --use-mock-keychain, macOS
	// answers that with a keychain dialog and the browser stops replying.
	output := fakeNarrationRenderer(t, bin)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	aiReportJudgeBrowserAppPaths = []string{browser}
	secondOpinionWriteTestFile(t, output, narrationMP3[:5]+strings.Repeat("x", 100))
	res := invokeReportNarration(t, root, "ai-reports/new", "An invalid recording.")
	page, err := os.ReadFile(filepath.Join(root, "ai-reports/new/index.html"))
	if err != nil || len(res.Findings) != 1 || res.Findings[0].Code != narrationSkippedCode || string(page) != story+"</body>" {
		t.Fatalf("unplayable output needs text and a skip: %v %s %+v", err, page, res)
	}
	secondOpinionWriteTestFile(t, output, narrationMP3)
	if res := invokeReportNarration(t, root, "ai-reports/new", "The current story."); res.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("narrate: %+v", res)
	}
	moved := filepath.Join(root, "moved report")
	if err := os.Rename(filepath.Join(root, "ai-reports/new"), moved); err != nil {
		t.Fatal(err)
	}
	session, err := startJudgeBrowser(browser)
	if err != nil {
		t.Fatal(err)
	}
	defer session.stop()
	if err := session.attachToPage(); err != nil {
		t.Fatal(err)
	}
	location := (&url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(moved, "index.html"))}).String()
	if err := session.loadCapturePage(location, 390, 844, "light", false); err != nil {
		t.Fatal(err)
	}
	if state, err := session.evaluate(`document.querySelectorAll("audio").length`); err != nil || string(state) != "1" {
		t.Fatalf("missing player: %s %v", state, err)
	}
	if detail, err := session.checkNarration("new-af_heart-narration.mp3"); err != nil || detail != "" {
		t.Fatalf("offline playback: %s %v", detail, err)
	}
}

func TestReportAudioOfflineFallbackDoesNotMaskFailedHostedPlayback(t *testing.T) {
	requireJudgeBrowser(t)
	const name = "news-narration.mp3"
	audio := []byte(narrationMP3)
	hosted := fmt.Sprintf("%s%x-%s", reportAudioBase, sha256.Sum256(audio), name)
	// Block all remote media in Chromium. A local copy can rescue a reader
	// but should never make the judge report a passing hosted recording.
	page := `<!doctype html><meta http-equiv="Content-Security-Policy" content="media-src 'self'"><body>` + string(recordedPlayer(name, hosted, audio, []byte("News.")))
	root := t.TempDir()
	secondOpinionWriteTestFile(t, filepath.Join(root, "index.html"), page)
	secondOpinionWriteTestFile(t, filepath.Join(root, name), narrationMP3)
	session, err := startJudgeBrowser(discoverJudgeBrowser())
	if err != nil {
		t.Fatal(err)
	}
	defer session.stop()
	if err := session.attachToPage(); err != nil {
		t.Fatal(err)
	}
	location := (&url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(root, "index.html"))}).String()
	if err := session.loadCapturePage(location, 390, 844, "light", false); err != nil {
		t.Fatal(err)
	}
	if detail, err := session.checkNarration(""); err != nil || detail == "" || strings.Contains(detail, "Expected") {
		t.Fatalf("expected a hosted playback failure: %s %v", detail, err)
	}
	if detail, err := session.checkNarration(name); err != nil || detail != "" {
		t.Fatalf("offline playback: %s %v", detail, err)
	}
}
