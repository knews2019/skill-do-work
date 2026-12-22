package toolboxcommands

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

type reportAudioTransport func(*http.Request) *http.Response

func (rt reportAudioTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return rt(req), nil
}

func reportAudioFixture(t *testing.T) (string, string, []string) {
	t.Helper()
	root, site, bin := t.TempDir(), t.TempDir(), t.TempDir()
	writeReportIndexFiles(t, root, map[string]string{"news/index.html": "Story<!-- report-audio-slot -->"})
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", bin)
	fakeNarrationRenderer(t, bin)
	const speech = "Really?\nYes, really!\n"
	res := invokeReportNarration(t, root, "ai-reports/news", speech)
	if res.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("render: %+v", res)
	}
	t.Setenv("PATH", oldPath)
	for _, dir := range []string{"cmd", "cp10-prime-docs"} {
		if err := os.Mkdir(filepath.Join(site, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	secondOpinionWriteTestFile(t, filepath.Join(site, reportAudioScript), `set -eu
printf '%s\n' "$@" >> deployed
test -n "$(ls report-audio/*.mp3)"
test -f report-audio.html
grep -Fx '/report-audio/*.mp3' .gitignore
`)
	secondOpinionWriteTestFile(t, filepath.Join(site, "cp10-prime-docs", "docs-index.html"), "Shared site")
	secondOpinionWriteTestFile(t, filepath.Join(site, reportAudioInventory), "Published URLs\n")
	return root, site, []string{"--pages-root", site, "ai-reports/news/index.html"}
}

func approvedReportAudio(t *testing.T, root string, args []string) []string {
	t.Helper()
	preview := invokeNarration(t, root, CommandPublishAudio, "", args...)
	if preview.Outcome != resultmodel.OutcomeSuccess || preview.ReportAudio.Deployed || preview.ReportAudio.ApprovalID == "" || len(preview.Changes) > 0 || !strings.Contains(*preview.ExactTextOutput, "entire") {
		t.Fatalf("expected read-only site preview: %+v", preview)
	}
	return append([]string{args[0], args[1], "--approve-site-deploy", preview.ReportAudio.ApprovalID}, args[2:]...)
}

func TestReportAudioApprovalBindsSiteRecordingAndPage(t *testing.T) {
	for _, change := range []string{"site", "page", "recording", "speech", "approval", "standalone", "other folder", "collision", "missing previous MP3"} {
		t.Run(change, func(t *testing.T) {
			root, site, args := reportAudioFixture(t)
			approved := approvedReportAudio(t, root, args)
			bundle := filepath.Join(root, "ai-reports/news")
			switch change {
			case "site":
				secondOpinionWriteTestFile(t, filepath.Join(site, "cp10-prime-docs", "docs-index.html"), "Unreviewed edit")
			case "page":
				page, _ := os.ReadFile(filepath.Join(root, args[2]))
				secondOpinionWriteTestFile(t, filepath.Join(root, args[2]), string(page)+"Changed")
			case "recording":
				secondOpinionWriteTestFile(t, filepath.Join(bundle, "news-af_heart-narration.mp3"), narrationMP3+"replacement")
			case "speech":
				secondOpinionWriteTestFile(t, filepath.Join(bundle, "news-af_heart-narration.speech.txt"), "Different!")
			case "approval":
				approved[3] = "yes"
			case "standalone":
				approved[4] = "notes.mp3"
			case "other folder":
				approved[4] = "other/index.html"
			case "collision":
				if err := os.Mkdir(filepath.Join(site, "report-audio"), 0755); err != nil {
					t.Fatal(err)
				}
				secondOpinionWriteTestFile(t, filepath.Join(site, "report-audio", "private.txt"), "private")
			case "missing previous MP3":
				secondOpinionWriteTestFile(t, filepath.Join(site, reportAudioInventory), "Previous "+reportAudioBase+"old.mp3\n")
			}
			result := publishReportAudio(t.Context(), root, approved, reportAudioTransport(func(*http.Request) *http.Response { t.Fatal("unapproved request"); return nil }))
			if result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 0 {
				t.Fatalf("invalid approval accepted: %+v", result)
			}
			for _, name := range []string{"deployed", ".gitignore", "report-audio.html"} {
				if _, err := os.Lstat(filepath.Join(site, name)); !os.IsNotExist(err) {
					t.Fatalf("site changed before approval: %s", name)
				}
			}
		})
	}
}

func TestReportAudioPublishesOnlyMP3sInOneVerifiedDeployment(t *testing.T) {
	root, site, args := reportAudioFixture(t)
	bundle := filepath.Join(root, "ai-reports/news")
	name := "index-review-model.html"
	local := reportAudioName(bundle, name, "am_michael")
	speech := []byte("Another reading!\n")
	secondOpinionWriteTestFile(t, filepath.Join(bundle, name), string(recordedPlayer(local, "", []byte(narrationMP3), speech)))
	secondOpinionWriteTestFile(t, filepath.Join(bundle, local), narrationMP3)
	secondOpinionWriteTestFile(t, filepath.Join(bundle, narrationSpeechPath(local)), string(speech))
	args = append(args, "ai-reports/news/"+name)
	t.Setenv("DO_WORK_NARRATION_VOICES", "am_puck") // Publishing must retain each original voice.
	approved := approvedReportAudio(t, root, args)
	count := 0
	result := publishReportAudio(t.Context(), root, approved, reportAudioTransport(func(req *http.Request) *http.Response {
		count++
		if !strings.HasPrefix(req.URL.String(), reportAudioBase) || req.Method != "GET" {
			t.Fatal(req.URL)
		}
		if count == 1 {
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}
		}
		file, err := os.Open(filepath.Join(site, req.URL.Path))
		if err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: 200, Body: file}
	}))
	if result.Outcome != resultmodel.OutcomeSuccess || !result.ReportAudio.Deployed || count != 3 || len(result.Changes) != 2 {
		t.Fatalf("publish: %+v", result)
	}
	deployed, _ := os.ReadFile(filepath.Join(site, "deployed"))
	if strings.Count(string(deployed), "--project\nai-reports-published\n--branch\nmain\n") != 1 || !strings.Contains(string(deployed), "--skip-upstream-sync\n--skip-create\n--output-dir\n") {
		t.Fatalf("unexpected deployment: %q", deployed)
	}
	files, err := os.ReadDir(filepath.Join(site, "report-audio"))
	if err != nil || len(files) != 2 {
		t.Fatalf("unexpected staged files: %v %v", files, err)
	}
	inventory, _ := os.ReadFile(filepath.Join(site, reportAudioInventory))
	for _, entry := range result.ReportAudio.Files {
		page, _ := os.ReadFile(filepath.Join(root, entry.Page))
		if !entry.Verified || !entry.Linked || strings.Count(string(page), entry.URL) != 2 || !strings.Contains(string(page), `data-local="`+filepath.Base(entry.MP3)+`"`) || !strings.Contains(string(inventory), entry.URL) || !strings.Contains(string(inventory), entry.MP3) {
			t.Fatalf("unpaired page: %s %s", page, inventory)
		}
		if _, err := os.Stat(filepath.Join(root, entry.MP3)); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkReportAudioDirectory(site, inventory); err != nil {
		t.Fatal(err)
	}
}

func TestReportAudioNeverLinksFailedOrUnverifiedDeployments(t *testing.T) {
	for _, mode := range []string{"deploy failed", "wrong bytes", "redirect", "page changed"} {
		t.Run(mode, func(t *testing.T) {
			root, site, args := reportAudioFixture(t)
			if mode == "deploy failed" {
				secondOpinionWriteTestFile(t, filepath.Join(site, reportAudioScript), "exit 1\n")
			}
			approved := approvedReportAudio(t, root, args)
			page := filepath.Join(root, args[2])
			before, _ := os.ReadFile(page)
			requests := 0
			result := publishReportAudio(context.Background(), root, approved, reportAudioTransport(func(req *http.Request) *http.Response {
				requests++
				resp := &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(narrationMP3))}
				switch mode {
				case "deploy failed":
					t.Fatal("unexpected GET")
				case "wrong bytes":
					resp.Body = io.NopCloser(strings.NewReader(narrationMP3 + "wrong"))
				case "redirect":
					resp.StatusCode = 302
					resp.Header = http.Header{"Location": []string{"https://example.invalid/"}}
				case "page changed":
					before = []byte("New story")
					secondOpinionWriteTestFile(t, page, string(before))
				}
				return resp
			}))
			after, _ := os.ReadFile(page)
			if result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 0 || string(after) != string(before) || requests > 1 || result.ReportAudio.Deployed != (mode != "deploy failed") {
				t.Fatalf("incorrect failure state: %+v", result)
			}
		})
	}
}

func TestReportAudioAcceptsEarlierPlayersWithoutVoiceNames(t *testing.T) {
	root := t.TempDir()
	const name = "news-narration.mp3"
	speech := "Earlier report.\n"
	page := string(recordedPlayer(name, "", []byte(narrationMP3), []byte(speech)))
	writeReportIndexFiles(t, root, map[string]string{"news/index.html": page, "news/" + name: narrationMP3, "news/news-narration.speech.txt": speech})
	file, _, err := readReportAudio(root, "ai-reports/news/index.html")
	if err != nil || filepath.Base(file.MP3) != name {
		t.Fatalf("earlier player: %+v %v", file, err)
	}
}
