package toolboxcommands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// Silent 128 kbps, 44.1 kHz MPEG-1 Layer III frames with zeroed side information.
var narrationMP3 = strings.Repeat("\xff\xfb\x90\x64"+strings.Repeat("\x00", 413), 18)

// fakeNarrationRenderer installs a fake shared Kokoro install under a fresh HOME:
// the voice tool, its bundled encoder and a kokoro-say link in bin. It returns the
// file whose bytes become the recording. At 1x the voice tool names that MP3 as its
// own output. For a faster recording the voice tool writes a WAV, and the
// encoder answers with the bytes of the returned file.
func fakeNarrationRenderer(t *testing.T, bin string) string {
	t.Helper()
	apps := aiReportJudgeBrowserAppPaths
	aiReportJudgeBrowserAppPaths = nil
	t.Cleanup(func() { aiReportJudgeBrowserAppPaths = apps })
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("DO_WORK_NARRATION_VOICES", "af_heart")
	t.Setenv("NARRATION_TEST_HOME", home)
	t.Setenv("EDIT_INDEX", "")
	t.Setenv("RENDER_TARGET", "")
	t.Setenv("RENDER_JSON", "")
	t.Setenv("RENDER_STATUS", "0")
	if bin == "" {
		bin = filepath.Join(home, ".local", "bin")
	}
	install := filepath.Join(home, ".local", "share", "kokoro", "bin")
	for _, dir := range []string{bin, install, filepath.Dir(narrationTestWAV())} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	// RENDER_JSON replaces the metadata a test wants to be wrong.
	for name, script := range map[string]string{
		"narrate.mjs": `#!/bin/sh
if test -n "$EDIT_INDEX"; then printf 'Newer story' > "$EDIT_INDEX"; fi
printf '%s\n' "$@" > "$NARRATION_TEST_HOME/args"
/bin/cat > "$NARRATION_TEST_HOME/speech"
file="$NARRATION_TEST_HOME/speech with spaces.mp3"
if test "$6" = wav; then
  file="$NARRATION_TEST_HOME/Music/Kokoro/session-test-${4}x.wav"
  /bin/cat "$NARRATION_TEST_HOME/speech" > "$file" || exit 1
elif test -n "$RENDER_TARGET"; then
  /bin/cat "$file" > "$RENDER_TARGET" || exit 1
  file=$RENDER_TARGET
fi
printf '%s\n' 'private backend diagnostics' >&2
if test -n "$RENDER_JSON"; then
  printf '%s\n' "$RENDER_JSON"
else
  printf '{"outputPath":"%s","speechSpeed":%s,"durationSeconds":6.15}\n' "$file" "$4"
fi
exit "$RENDER_STATUS"
`,
		"ffmpeg": `#!/bin/sh
printf '%s\n' "$@" > "$NARRATION_TEST_HOME/encoder-args"
/bin/cat > "$NARRATION_TEST_HOME/encoder-input"
exec /bin/cat "$NARRATION_TEST_HOME/speech with spaces.mp3"
`,
	} {
		if err := os.WriteFile(filepath.Join(install, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(install, "narrate.mjs"), filepath.Join(bin, "kokoro-say")); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(home, "speech with spaces.mp3")
	secondOpinionWriteTestFile(t, output, narrationMP3)
	return output
}

// The fake voice tool names the report WAV after the synthesis speed.
func narrationTestWAV() string {
	return filepath.Join(os.Getenv("NARRATION_TEST_HOME"), "Music", "Kokoro", "session-test-1x.wav")
}

func setNarrationMetadata(t *testing.T, output string, speed float64) {
	t.Helper()
	t.Setenv("RENDER_JSON", fmt.Sprintf(`{"outputPath":%q,"speechSpeed":%g,"durationSeconds":6.15}`, output, speed))
}

func invokeReportNarration(t *testing.T, root, bundle, script string) resultmodel.CommandResult {
	t.Helper()
	return invokeNarration(t, root, "ai-report-narrate", script, bundle)
}

func invokeNarration(t *testing.T, root, command, script string, args ...string) resultmodel.CommandResult {
	t.Helper()
	handler := Handlers()[command]
	if handler == nil {
		t.Fatalf("%s is not registered", command)
	}
	input := filepath.Join(t.TempDir(), "script")
	secondOpinionWriteTestFile(t, input, script)
	file, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	previous := os.Stdin
	os.Stdin = file
	defer func() { os.Stdin = previous }()
	return handler(commandruntime.ExecutionContext{RepositoryRoot: root}, args)
}

// Reports must double normal speech in FFmpeg and never reuse an occupied recording.
func TestReportNarrationPublishesOnlyTheCurrentRecording(t *testing.T) {
	for _, location := range []string{"PATH", "home"} {
		t.Run(location, func(t *testing.T) {
			root := t.TempDir()
			writeReportIndexFiles(t, root, map[string]string{"new report/index.html": "Text"})
			const bundle = "ai-reports/new report"
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			if location == "home" {
				bin = ""
			}
			source := fakeNarrationRenderer(t, bin)
			const script = "The figure rose by ten percent.\nThe label reads $(echo literal).\n"
			result := invokeReportNarration(t, root, bundle, script)
			if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != 4 || result.Changes[0].Path != bundle+"/new-report-af_heart-narration.mp3" || result.Changes[1].Path != bundle+"/new-report-af_heart-narration.speech.txt" || result.Changes[3].Path != bundle+"/index.html" {
				t.Fatalf("no current narration: %+v", result)
			}
			if !strings.Contains(result.Changes[0].Detail, "3.08 seconds at 2.00x") {
				t.Errorf("a report is no longer 2x: %s", result.Changes[0].Detail)
			}
			if tempo, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), "encoder-args")); err != nil || !strings.Contains(string(tempo), "-af\natempo=2.0000\n") {
				t.Errorf("wrong tempo step: %q, %v", tempo, err)
			}
			if _, err := os.Lstat(narrationTestWAV()); !os.IsNotExist(err) {
				t.Fatal("temporary report WAV was not removed")
			}
			target := filepath.Join(root, result.Changes[0].Path)
			index := filepath.Join(root, bundle, "index.html")
			if got, err := os.ReadFile(index); err != nil || string(got) != "Text"+string(recordedPlayer("new-report-af_heart-narration.mp3", "", []byte(narrationMP3), []byte(script))) {
				t.Fatal("primary player missing")
			}
			secondOpinionWriteTestFile(t, source, narrationMP3+"second")
			retry := invokeReportNarration(t, root, bundle, script)
			if len(retry.Changes) != 1 || retry.Changes[0].Path != bundle+"/index.html" || len(retry.Findings) == 0 || retry.Outcome == resultmodel.OutcomeSuccess {
				t.Fatalf("existing audio claimed as current: %+v", retry)
			}
			for path, want := range map[string]string{
				target: narrationMP3,
				filepath.Join(root, bundle, "new-report-af_heart-narration.speech.txt"): script,
				filepath.Join(root, bundle, ".gitignore"):                               "/*-narration.mp3\n",
				index:                                    "Text",
				filepath.Join(os.Getenv("HOME"), "args"): "--voice\naf_heart\n--speed\n1\n--format\nwav\n",
				filepath.Join(os.Getenv("HOME"), "speech"): script,
			} {
				if data, err := os.ReadFile(path); err != nil || string(data) != want {
					t.Errorf("%s = %q, %v, want %q", path, data, err, want)
				}
			}
		})
	}
}

func TestReportNarrationRejectsFailedOrInvalidOutputWithoutExposingSpeech(t *testing.T) {
	for _, failure := range []string{"absent", "exit", "bad JSON", "wrong speed", "no duration", "missing", "empty", "wrong content", "truncated", "symlink", "linked index", "long line", "markup", "raw link", "blank"} {
		t.Run(failure, func(t *testing.T) {
			root := t.TempDir()
			writeReportIndexFiles(t, root, map[string]string{"story/index.html": "Text"})
			bundle := filepath.Join(root, "ai-reports", "story")
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			output := fakeNarrationRenderer(t, bin)
			speech := "Private speech."
			switch failure {
			case "absent":
				t.Setenv("PATH", t.TempDir())
			case "exit":
				t.Setenv("RENDER_STATUS", "7")
			case "bad JSON":
				setNarrationMetadata(t, narrationTestWAV(), 1)
				t.Setenv("RENDER_JSON", os.Getenv("RENDER_JSON")+" Private speech.")
			case "wrong speed":
				// The speed a voice tool reports when it is asked for 2x directly.
				setNarrationMetadata(t, narrationTestWAV(), 2)
			case "no duration":
				setNarrationMetadata(t, narrationTestWAV(), 1)
				t.Setenv("RENDER_JSON", strings.Replace(os.Getenv("RENDER_JSON"), "6.15", "0", 1))
			case "symlink":
				// The voice tool writes through the link, and the tempo step must not follow it.
				if err := os.Symlink(narrationTestWAV()+".original", narrationTestWAV()); err != nil {
					t.Fatal(err)
				}
			case "missing", "linked index":
				if failure == "linked index" {
					output = filepath.Join(bundle, "index.html")
				}
				if err := os.Rename(output, output+".original"); err != nil {
					t.Fatal(err)
				}
				if failure != "missing" {
					if err := os.Symlink(output+".original", output); err != nil {
						t.Fatal(err)
					}
				}
			case "empty":
				secondOpinionWriteTestFile(t, output, "")
			case "truncated":
				secondOpinionWriteTestFile(t, output, narrationMP3[:4])
			case "wrong content":
				secondOpinionWriteTestFile(t, output, "Private speech.")
			case "long line":
				speech = strings.Repeat("x", 240)
			case "markup":
				speech = "<p>Private speech.</p>"
			case "raw link":
				speech = "https://example.test/"
			case "blank":
				speech = " \n"
			}
			result := invokeReportNarration(t, root, bundle, speech)
			if result.Outcome != resultmodel.OutcomeFindings || len(result.Changes) != 0 || len(result.Findings) != 1 || result.Findings[0].Code != "AI-REPORT-NARRATION-SKIPPED" {
				t.Fatalf("no skip finding: %+v", result)
			}
			if !strings.Contains(strings.Join(result.Findings[0].Evidence, " "), "Audio skipped") || strings.Contains(strings.ToLower(fmt.Sprint(result)), "private") {
				t.Fatalf("missing reason or leaked speech: %+v", result)
			}
			checkNarrationSkip(t, result.Findings[0])
			if _, err := os.Lstat(filepath.Join(bundle, "story-af_heart-narration.mp3")); !os.IsNotExist(err) {
				t.Fatal("unexpected audio file")
			}
			if data, err := os.ReadFile(filepath.Join(bundle, "index.html")); err != nil || string(data) != "Text" {
				t.Fatal("text report lost")
			}
		})
	}
}

func checkNarrationSkip(t *testing.T, warning resultmodel.CommandFinding) {
	t.Helper()
	if len(warning.NextArgv) != 0 || len(warning.VerificationArgv) != 0 {
		t.Errorf("a narration skip cannot be retried without the original script: %+v", warning)
	}
}

func TestReportNarrationSessionJudgesFreshAudioOrPlainText(t *testing.T) {
	root, bundle := secondOpinionFixture(t)
	fakeNarrationRenderer(t, os.Getenv("PATH"))
	previousJudge := secondOpinionJudge
	t.Cleanup(func() { secondOpinionJudge = previousJudge })
	var judged string
	secondOpinionJudge = func(_ string, page []byte) (string, []resultmodel.AIReportSecondOpinionFinding) {
		judged = string(page)
		return "pass", nil
	}

	const opening = `<html><body><p>Original report: <a href="index.html">index.html</a></p><h1>New story</h1>`
	const copied = `<!-- report-audio --><audio src="narration.mp3"></audio><a href="narration.mp3">Old</a><!-- /report-audio -->`
	lastAudio := ""
	for _, story := range []string{"First version.", "New evidence.", "Renderer failed.", ""} {
		prepared := secondOpinionInvoke(t, root, "--prepare", "--backend", "claude", "--model", "session-model")
		stage := prepared.AIReportSecondOpinion.BackendRuns[0]
		marker := ""
		if story != "" {
			marker = "<!-- report-narration\n" + story + "\n-->"
		}
		if story == "New evidence." {
			marker = strings.ReplaceAll(marker, "\n", "\r\n")
		}
		if story == "Renderer failed." {
			t.Setenv("RENDER_STATUS", "1")
		}
		secondOpinionWriteTestFile(t, stage.StagingPage, opening+copied+marker+"</body></html>")
		secondOpinionWriteTestFile(t, stage.StagingReply, "New story.")
		result := secondOpinionInvoke(t, root, "--finalize", stage.StagingPage)
		row := result.AIReportSecondOpinion.BackendRuns[0]
		page, err := os.ReadFile(filepath.Join(root, row.PagePath))
		if result.Outcome != resultmodel.OutcomeSuccess || row.JudgeVerdict != "pass" || err != nil || string(page) != judged || !strings.Contains(judged, "New story") {
			t.Fatalf("published text differs from judged page: %v, %+v", err, result)
		}
		if strings.Contains(judged, "report-narration") || strings.Contains(judged, `"narration.mp3"`) || strings.Contains(judged, "autoplay") {
			t.Fatalf("published a script or stale controls: %s", judged)
		}
		speech := filepath.Join(os.Getenv("HOME"), "speech")
		data, err := os.ReadFile(speech)
		if story == "" {
			if !os.IsNotExist(err) {
				t.Fatal("rendered without a script")
			}
		} else if err != nil || strings.TrimSpace(string(data)) != story {
			t.Fatalf("wrong script: %q, %v", data, err)
		} else if err := os.Remove(speech); err != nil {
			t.Fatal(err)
		}
		audio := ""
		for _, change := range result.Changes {
			if strings.HasSuffix(change.Path, ".mp3") {
				audio = filepath.Base(change.Path)
				if !strings.Contains(change.Detail, "at 2.00x") {
					t.Errorf("unexpected second opinion speed: %s", change.Detail)
				}
			}
		}
		if story == "" || story == "Renderer failed." {
			if audio != "" || strings.Contains(judged, ".mp3") || len(result.Findings) != 1 || !strings.Contains(strings.Join(result.Findings[0].Evidence, " "), row.PagePath) {
				t.Fatalf("skip lost page identity or retained audio: %s %+v", judged, result)
			}
			checkNarrationSkip(t, result.Findings[0])
			if result.ExactTextOutput == nil || !strings.Contains(*result.ExactTextOutput, result.Findings[0].Evidence[0]) {
				t.Errorf("text summary omitted narration skip reason for %s", row.PagePath)
			}
			continue
		}
		if script, err := os.ReadFile(filepath.Join(bundle, strings.TrimSuffix(audio, ".mp3")+".speech.txt")); err != nil || string(script) != story+"\n" {
			t.Fatalf("missing second opinion speech: %q, %v", script, err)
		}
		if !strings.HasPrefix(audio, stage.AssetPrefix) || audio == lastAudio || !strings.HasSuffix(audio, "-af_heart-narration.mp3") || !strings.Contains(judged, "Heart (af_heart)") {
			t.Fatalf("no page-specific recording: %s, %s", audio, lastAudio)
		}
		if result.ExactTextOutput == nil || !strings.Contains(*result.ExactTextOutput, filepath.ToSlash(filepath.Join(filepath.Dir(row.PagePath), audio))) {
			t.Errorf("text summary omitted recording for %s", row.PagePath)
		}
		for _, fragment := range []string{`<audio controls preload="none"`, `aria-label="AI narration of this report"`, `src="` + audio + `"`, `href="` + audio + `"`, `download target="_blank" rel="noopener"`, "Download MP3"} {
			if !strings.Contains(judged, fragment) {
				t.Fatalf("missing %q in %s", fragment, judged)
			}
		}
		if data, err := os.ReadFile(filepath.Join(bundle, audio)); err != nil || string(data) != narrationMP3 {
			t.Fatalf("missing recording: %q, %v", data, err)
		}
		lastAudio = audio
	}
}

func TestReportNarrationNativeOpinionUsesItsOwnScript(t *testing.T) {
	root, _ := secondOpinionFixture(t)
	fakeNarrationRenderer(t, os.Getenv("PATH"))
	secondOpinionFakeCodex(t, `printf '<html><body><p>Original report: <a href="index.html">index.html</a></p><h1>Next</h1><!-- report-narration\nNative page.\n--></body></html>' > "$output"`)
	result := secondOpinionInvoke(t, root, "--backend", "codex")
	row := result.AIReportSecondOpinion.BackendRuns[0]
	page, err := os.ReadFile(filepath.Join(root, row.PagePath))
	if err != nil || !strings.Contains(string(page), `src="codex-actual-model-1-`) || strings.Contains(string(page), "Native page.") {
		t.Fatalf("native page audio missing: %s %v %+v", page, err, row)
	}
}

func TestReportNarrationRewrite(t *testing.T) {
	const inherited = `<div class="jump"><strong>Listen to the report</strong>
<audio controls src='narration.mp3'></audio>
<a href=narration.mp3 download>Old</a><span>AI narration</span></div>`
	for _, markers := range []string{"compact", "absent"} {
		for _, mode := range []string{"success", "missing", "failed", "no script"} {
			t.Run(markers+"/"+mode, func(t *testing.T) {
				root, bundle := secondOpinionFixture(t)
				secondOpinionWriteTestFile(t, filepath.Join(bundle, "narration.mp3"), "original")
				if mode != "missing" {
					fakeNarrationRenderer(t, os.Getenv("PATH"))
				} else {
					t.Setenv("HOME", t.TempDir())
				}
				if mode == "failed" {
					t.Setenv("RENDER_STATUS", "1")
				}
				previous := secondOpinionJudge
				secondOpinionJudge = func(_ string, _ []byte) (string, []resultmodel.AIReportSecondOpinionFinding) { return "pass", nil }
				t.Cleanup(func() { secondOpinionJudge = previous })
				stage := secondOpinionInvoke(t, root, "--prepare", "--backend", "claude", "--model", "session-model").AIReportSecondOpinion.BackendRuns[0]
				block := inherited
				if markers == "compact" {
					block = "<!--report-audio-->" + block + "<!--/report-audio-->"
				}
				const story = `<p>Original report: <a href="index.html">index.html</a></p><h1>New story</h1><a href="data.csv" download>Data</a>`
				script := "<!-- report-narration\nNew evidence.\n-->"
				if mode == "no script" {
					script = ""
				}
				secondOpinionWriteTestFile(t, stage.StagingPage, "<html><body>"+story+block+script+"</body></html>")
				secondOpinionWriteTestFile(t, stage.StagingReply, "New story.")
				res := secondOpinionInvoke(t, root, "--finalize", stage.StagingPage)
				row := res.AIReportSecondOpinion.BackendRuns[0]
				data, err := os.ReadFile(filepath.Join(root, row.PagePath))
				page := string(data)
				if err != nil || !strings.Contains(page, story) || strings.Contains(page, "'narration.mp3'") || strings.Contains(page, "Old</a>") || strings.Contains(page, "Listen to the report") {
					t.Fatalf("lost story or kept inherited controls: %v %s %+v", err, page, row)
				}
				if mode == "success" {
					if strings.Count(page, "<audio") != 1 || strings.Count(page, ".mp3") != 2 || strings.Count(page, stage.AssetPrefix) != 2 {
						t.Fatalf("expected one fresh pair: %s", page)
					}
				} else if strings.Contains(page, "<audio") || strings.Contains(page, ".mp3") || strings.Contains(page, "AI narration") || len(res.Findings) != 1 || res.Findings[0].Code != narrationSkippedCode {
					t.Fatalf("expected plain text and a skip: %s %+v", page, res.Findings)
				}
				if old, err := os.ReadFile(filepath.Join(bundle, "narration.mp3")); err != nil || string(old) != "original" {
					t.Fatal("original recording changed")
				}
			})
		}
	}
}

func TestReportNarrationPrimaryReplacesCopiedControls(t *testing.T) {
	for _, speech := range []string{"New report.", ""} {
		root := t.TempDir()
		bin := t.TempDir()
		t.Setenv("PATH", bin)
		fakeNarrationRenderer(t, bin)
		const start = `<!doctype html><body><h1>Updated story</h1><a href="data.csv" download>Data</a>`
		const end = `<p>Keep this.</p><script>let example='<audio></audio>'</script></body>`
		writeReportIndexFiles(t, root, map[string]string{"new/index.html": start + `<audio><source src="../old/narration.mp3"></audio><a download href="../old/narration.mp3">Old</a><!-- report-audio-slot -->` + end})
		res := invokeReportNarration(t, root, "ai-reports/new", speech)
		got, err := os.ReadFile(filepath.Join(root, "ai-reports", "new", "index.html"))
		want := start + end
		if speech != "" {
			want = start + string(recordedPlayer("new-af_heart-narration.mp3", "", []byte(narrationMP3), []byte(speech))) + end
		}
		if err != nil || string(got) != want || (speech == "") != (len(res.Findings) == 1) {
			t.Fatalf("wrong page on speech %q: %v %s %+v", speech, err, got, res)
		}
	}
}

func TestReportNarrationPreservesConcurrentEdits(t *testing.T) {
	root := t.TempDir()
	writeReportIndexFiles(t, root, map[string]string{"new/index.html": "Original story"})
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	fakeNarrationRenderer(t, bin)
	index := filepath.Join(root, "ai-reports/new/index.html")
	t.Setenv("EDIT_INDEX", index)
	res := invokeReportNarration(t, root, "ai-reports/new", "An earlier story.")
	got, err := os.ReadFile(index)
	if err != nil || string(got) != "Newer story" || len(res.Findings) != 1 || res.Findings[0].Code != narrationSkippedCode {
		t.Fatalf("concurrent edit lost: %v %s %+v", err, got, res)
	}
}

func TestReportNarrationPreservesEvidenceAndExamples(t *testing.T) {
	const story = `<body><p title='<audio controls src="narration.mp3"></audio>'>Here is the <a href="interview.mp3" download>original interview</a> in Mandarin.</p>`
	for _, block := range []string{
		`<audio src="old.mp3"></audio><a href="old.mp3">Download MP3</a>`,
		`<a href="old.mp3">Old recording</a><audio controls><source src="./old.mp3"></audio>`,
		`<a href="prior-narration.mp3">Listen</a>`,
		string(recordedPlayer("narration.mp3", "", []byte(narrationMP3), nil)),
	} {
		clean, _ := cleanNarrationControls([]byte(story + block + "</body>"))
		if string(clean) != story+"</body>" {
			t.Errorf("changed evidence or left stale audio: %s", clean)
		}
	}
}

func TestReportNarrationKeepsExactSpeechInGitAndAudioOut(t *testing.T) {
	root, bundle := secondOpinionFixture(t)
	fakeNarrationRenderer(t, os.Getenv("PATH"))
	ignore := filepath.Join(bundle, ".gitignore")
	secondOpinionWriteTestFile(t, ignore, "old.log")
	speech := "Wait... really?\nYes — right now!\n"
	result := invokeReportNarration(t, root, bundle, speech)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("%+v", result)
	}
	toolboxTestGit(t, root, "add", "--", "ai-reports")
	files := toolboxTestGit(t, root, "ls-files", "--", "ai-reports")
	if strings.Contains(files, ".mp3") || !strings.Contains(files, "2026-10-15_1200-example-af_heart-narration.speech.txt") || !strings.Contains(files, ".gitignore") {
		t.Fatalf("wrong staged files: %s", files)
	}
	if data, err := os.ReadFile(ignore); err != nil || string(data) != "old.log\n/*-narration.mp3\n" {
		t.Fatalf("lost existing ignores: %s %v", data, err)
	}
	if got := toolboxTestGit(t, root, "show", ":"+result.Changes[1].Path); got != speech {
		t.Fatalf("speech changed: %q", got)
	}
}

func TestReportNarrationGalleryReviewSurvivesFreshCheckout(t *testing.T) {
	root := t.TempDir()
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	fakeNarrationRenderer(t, bin)
	writeReportIndexFiles(t, root, map[string]string{"news/index.html": "Story"})
	res := invokeReportNarration(t, root, "ai-reports/news", "This is the news.")
	if res.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("%+v", res)
	}
	repo, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	digest := func() string {
		h, err := reportGenerationDigest(repo, "ai-reports/news/index.html")
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	before := digest()
	name := filepath.Join(root, res.Changes[0].Path)
	secondOpinionWriteTestFile(t, name, "someone else's audio")
	if digest() == before {
		t.Fatal("changed audio was ignored")
	}
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	if digest() != before {
		t.Fatal("missing ignored audio invalidated the review")
	}
	secondOpinionWriteTestFile(t, filepath.Join(root, res.Changes[1].Path), "changed")
	if digest() == before {
		t.Fatal("changed speech was ignored")
	}
}
