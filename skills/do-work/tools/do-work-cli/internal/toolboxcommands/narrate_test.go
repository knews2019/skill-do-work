package toolboxcommands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// Explicit 1x writes the wrapper's MP3 directly and never creates a report.
func TestNarrateReturnsEachNewMP3WithoutCreatingAReport(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin)
	home := filepath.Dir(fakeNarrationRenderer(t, bin))
	source := filepath.Join(root, "notes.md")
	const notes = "# The bridge opens Monday\nThe east gate stays closed.\n## Construction history"
	secondOpinionWriteTestFile(t, source, notes)
	const summary = "The bridge opens Monday.\nThe east gate stays closed.\n"
	for i, script := range []string{summary, "The sign reads $(echo literal).\n"} {
		target := filepath.Join(home, fmt.Sprintf("recording %d.mp3", i))
		t.Setenv("RENDER_TARGET", target)
		result := invokeNarration(t, root, "narrate", script, "--speed", "1")
		if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != 2 || result.Changes[0].Path != filepath.Join(home, fmt.Sprintf("recording %d-af_heart.mp3", i)) || result.Changes[0].Voice != "af_heart" || !strings.Contains(result.Changes[0].Detail, "Heart (af_heart)") || result.Changes[0].Kind != "created" || !strings.Contains(result.Changes[0].Detail, "6.15 seconds at 1.00x") {
			t.Fatalf("no standalone MP3: %+v", result)
		}
		transcript := filepath.Join(home, fmt.Sprintf("recording %d-af_heart.speech.txt", i))
		if result.Changes[1].Path != transcript {
			t.Fatalf("missing speech path: %+v", result.Changes)
		}
		for path, want := range map[string]string{
			transcript:                    script,
			filepath.Join(home, "args"):   "--voice\naf_heart\n--speed\n1\n--format\nmp3\n",
			filepath.Join(home, "speech"): script,
			source:                        notes,
			result.Changes[0].Path:        narrationMP3,
			filepath.Join(home, "recording 0-af_heart.mp3"): narrationMP3,
		} {
			if got, err := os.ReadFile(path); err != nil || string(got) != want {
				t.Errorf("wrong contents at %s: %v", path, err)
			}
		}
		if files, err := os.ReadDir(root); err != nil || len(files) != 1 || files[0].Name() != "notes.md" {
			t.Fatalf("unexpected project changes: %v %v", files, err)
		}
	}
}

func TestNarrateNeverLinksFailedOrStaleAudio(t *testing.T) {
	for scenario, reason := range map[string]string{
		"missing": "not found", "failed": "failed", "blank": "plain speech", "bad audio": "readable MP3", "stale": "stale", "argument": "stdin",
		"wrong speed": "invalid recording metadata",
	} {
		t.Run(scenario, func(t *testing.T) {
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			output := fakeNarrationRenderer(t, bin)
			script := "Private speech."
			args := []string{"--speed", "1"}
			switch scenario {
			case "missing":
				t.Setenv("PATH", t.TempDir())
			case "failed":
				t.Setenv("RENDER_STATUS", "1")
			case "wrong speed":
				setNarrationMetadata(t, output, 1.25)
			case "blank":
				script = " \n"
			case "bad audio":
				secondOpinionWriteTestFile(t, output, "Private speech.")
			case "stale":
				old := time.Now().Add(-time.Hour)
				if err := os.Chtimes(output, old, old); err != nil {
					t.Fatal(err)
				}
			case "argument":
				args = []string{script}
			}
			result := invokeNarration(t, t.TempDir(), "narrate", script, args...)
			if result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 0 || len(result.Findings) != 1 || strings.Contains(strings.ToLower(fmt.Sprint(result)), "private") {
				t.Fatalf("reported success, exposed speech or leaked diagnostics: %+v", result)
			}
			finding := result.Findings[0]
			if !strings.Contains(strings.Join(finding.Evidence, " "), reason) || len(finding.NextArgv)+len(finding.VerificationArgv) != 0 {
				t.Fatalf("expected %q without a bare replay: %+v", reason, finding)
			}
		})
	}
}

func TestNarrationReportsTheSpeechFailureWithoutPrivateDiagnostics(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	writeReportIndexFiles(t, root, map[string]string{"story/index.html": "Text"})
	t.Setenv("PATH", bin)
	fakeNarrationRenderer(t, bin)
	const failingTool = `#!/bin/sh
/bin/cat >&2
printf '%100000s\n' 'library source' >&2
printf '%s\n' "$DIAGNOSTIC" >&2
exit 1
`
	if err := os.WriteFile(filepath.Join(bin, "kokoro-say"), []byte(failingTool), 0755); err != nil {
		t.Fatal(err)
	}
	const speech = "The bridge opens Monday.\n"
	for _, diagnostic := range []string{
		"Voice not found.", "Split sentence 2 into shorter sentences.",
		"Voice not found. /Users/alice/keys", "Error: TOKEN=abc123", "The bridge opens Monday.",
	} {
		t.Setenv("DIAGNOSTIC", diagnostic)
		for _, result := range []resultmodel.CommandResult{
			invokeNarration(t, root, CommandNarrate, speech),
			invokeReportNarration(t, root, "ai-reports/story", speech),
		} {
			if len(result.Findings) != 1 || len(result.Changes) != 0 {
				t.Fatalf("expected one failure and no audio: %+v", result)
			}
			evidence := strings.Join(result.Findings[0].Evidence, " ")
			if diagnostic == "Voice not found." || strings.HasPrefix(diagnostic, "Split sentence") {
				if !strings.Contains(evidence, diagnostic) {
					t.Errorf("missing cause %q in %q", diagnostic, evidence)
				}
			}
			for _, private := range []string{"bridge", "library source", "alice", "abc123"} {
				if strings.Contains(fmt.Sprint(result), private) {
					t.Errorf("exposed %q in result", private)
				}
			}
		}
	}
}

func TestNarrateNeverOverwritesAnExistingSpeechFile(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	output := fakeNarrationRenderer(t, bin)
	tagged := strings.TrimSuffix(output, ".mp3") + "-af_heart.mp3"
	script := narrationSpeechPath(tagged)
	secondOpinionWriteTestFile(t, script, "Original")
	result := invokeNarration(t, t.TempDir(), "narrate", "Replacement", "--speed", "1")
	if result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 1 || result.Changes[0].Path != tagged {
		t.Fatalf("expected a partial recording without overwriting the script: %+v", result)
	}
	if kept, err := os.ReadFile(script); err != nil || string(kept) != "Original" {
		t.Fatalf("existing speech changed: %q %v", kept, err)
	}
}

func TestNarrateListAndChoiceRespectVoiceAllowlist(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin)
	home := filepath.Dir(fakeNarrationRenderer(t, bin))
	t.Setenv("DO_WORK_NARRATION_VOICES", "")
	listed := invokeNarration(t, root, CommandNarrate, "", "--list-voices")
	if listed.Outcome != resultmodel.OutcomeSuccess || len(listed.NarrationVoices) != 54 || len(listed.Changes) != 0 {
		t.Fatalf("incomplete voice catalog: %+v", listed)
	}
	if _, err := os.Stat(filepath.Join(home, "args")); !os.IsNotExist(err) {
		t.Fatal("listing voices invoked speech generation")
	}
	allowed := map[string]bool{}
	for _, v := range listed.NarrationVoices {
		if v.Active {
			if !v.Allowed || !v.Available || v.Language != "American English" && v.Language != "British English" {
				t.Fatalf("invalid voice: %+v", v)
			}
			allowed[v.ID] = true
		}
	}
	if !allowed["af_heart"] || !allowed["am_michael"] {
		t.Fatal("missing clear US examples")
	}
	for _, v := range []string{"af_heart", "am_michael"} {
		t.Setenv("DO_WORK_NARRATION_VOICES", v)
		t.Setenv("RENDER_TARGET", filepath.Join(home, "sample-"+v+".mp3"))
		result := invokeNarration(t, root, CommandNarrate, "Hello!\n", "--speed", "1")
		args, _ := os.ReadFile(filepath.Join(home, "args"))
		if result.Outcome != resultmodel.OutcomeSuccess || string(args) != "--voice\n"+v+"\n--speed\n1\n--format\nmp3\n" || result.Changes[0].Voice != v || !strings.HasSuffix(result.Changes[0].Path, "-"+v+".mp3") || !strings.HasSuffix(result.Changes[1].Path, "-"+v+".speech.txt") {
			t.Fatalf("inconsistent voice: %q %+v", args, result)
		}
	}
	for _, invalid := range []string{"hf_alpha", "af_heart,unknown", ",,"} {
		t.Setenv("DO_WORK_NARRATION_VOICES", invalid)
		if result := invokeNarration(t, root, CommandNarrate, "Hello!"); result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 0 {
			t.Fatalf("accepted %q: %+v", invalid, result)
		}
	}
}

func TestNarrateNeverOverwritesVoiceNamedMP3(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	source := fakeNarrationRenderer(t, bin)
	existing := strings.TrimSuffix(source, ".mp3") + "-af_heart.mp3"
	secondOpinionWriteTestFile(t, existing, "old audio")
	result := invokeNarration(t, t.TempDir(), CommandNarrate, "A new story.", "--speed", "1")
	kept, _ := os.ReadFile(existing)
	if result.Outcome != resultmodel.OutcomeFailure || string(kept) != "old audio" {
		t.Fatalf("collision: %+v", result)
	}
}

// Both ways to request 2x must double the tempo of normal speech. Asking
// Kokoro to speed up the voice can drop the first words of sentences.
func TestNarrateRaisesAChosenSpeedWithTheTempoStep(t *testing.T) {
	speech := "Last Thursday, the team checked sixty files.\n"
	for _, mix := range []struct {
		args                             []string
		speed, voiceSpeed, tempo, detail string
	}{
		{nil, "2", "1", "2.0000", "3.08 seconds at 2.00x"},
		{[]string{"--speed", "2"}, "2", "1", "2.0000", "3.08 seconds at 2.00x"},
		{[]string{"--speed", "1.5"}, "1.5", "1.25", "1.2712", "4.84 seconds at 1.50x"},
		{[]string{"--speed", "1.1"}, "1.1", "1", "1.1000", "5.59 seconds at 1.10x"},
	} {
		bin := t.TempDir()
		t.Setenv("PATH", bin)
		home := filepath.Dir(fakeNarrationRenderer(t, bin))
		music := filepath.Dir(narrationTestWAV())
		result := invokeNarration(t, t.TempDir(), CommandNarrate, speech, mix.args...)
		base := filepath.Join(music, "session-test-"+mix.speed+"x-af_heart")
		if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != 2 || result.Changes[0].Path != base+".mp3" || !strings.Contains(result.Changes[0].Detail, mix.detail) {
			t.Fatalf("narrate %v: %+v", mix.args, result)
		}
		if tempo, err := os.ReadFile(filepath.Join(home, "encoder-args")); err != nil || !strings.Contains(string(tempo), "-af\natempo="+mix.tempo+"\n") {
			t.Errorf("speed %s: wrong tempo step: %q, %v", mix.speed, tempo, err)
		}
		for file, want := range map[string]string{
			filepath.Join(home, "args"):          "--voice\naf_heart\n--speed\n" + mix.voiceSpeed + "\n--format\nwav\n",
			filepath.Join(home, "encoder-input"): speech,
			base + ".mp3":                        narrationMP3,
			base + ".speech.txt":                 speech,
		} {
			if got, err := os.ReadFile(file); err != nil || string(got) != want {
				t.Errorf("speed %s: wrong contents at %s: %v", mix.speed, file, err)
			}
		}
		if leftovers, _ := filepath.Glob(filepath.Join(music, "*.wav")); len(leftovers) != 0 {
			t.Errorf("speed %s: left a temporary WAV: %v", mix.speed, leftovers)
		}
	}
}

// Pins: a bad speed reached the voice tool, whose own refusal came back only as
// "kokoro-say failed" without the allowed values.
func TestNarrateRefusesAnInvalidSpeedBeforeSpeaking(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	home := filepath.Dir(fakeNarrationRenderer(t, bin))
	for _, args := range [][]string{{"--speed", "3"}, {"--speed", "0.9"}, {"--speed", "fast"}, {"--speed", ""}, {"--speed", "NaN"}, {"--speed"}, {"--speed", "2", "extra"}} {
		result := invokeNarration(t, t.TempDir(), CommandNarrate, "Hello.", args...)
		if result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 0 || len(result.Findings) != 1 || !strings.Contains(strings.Join(result.Findings[0].Evidence, " "), "from 1 to 2") {
			t.Errorf("%q must be refused with the allowed values: %+v", args, result)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "args")); !os.IsNotExist(err) {
		t.Fatal("an invalid speed reached the voice tool")
	}
}

// A different wrapper used to refuse both requests. Only reports require 2x.
func TestNarrationFallsBackOnlyForStandaloneOnAnotherWrapper(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	writeReportIndexFiles(t, root, map[string]string{"story/index.html": "Text"})
	t.Setenv("PATH", bin)
	home := filepath.Dir(fakeNarrationRenderer(t, bin))
	// The same voice tool as a file of its own is no longer the shared install.
	tool := filepath.Join(bin, "kokoro-say")
	script, err := os.ReadFile(tool)
	if err != nil || os.Remove(tool) != nil || os.WriteFile(tool, script, 0755) != nil {
		t.Fatal("could not replace the voice tool", err)
	}
	if err := os.Symlink(filepath.Join(home, ".local", "share", "kokoro", "bin", "ffmpeg"), filepath.Join(bin, "ffmpeg")); err != nil {
		t.Fatal(err)
	}
	report := invokeReportNarration(t, root, "ai-reports/story", "Hello.")
	if report.Outcome != resultmodel.OutcomeFindings || len(report.Changes) != 0 || len(report.Findings) != 1 ||
		report.Findings[0].Code != narrationSkippedCode || !strings.Contains(strings.Join(report.Findings[0].Evidence, " "), "shared Kokoro install") {
		t.Errorf("report must skip audio and explain why: %+v", report)
	}
	if asked, err := os.ReadFile(filepath.Join(home, "args")); !os.IsNotExist(err) {
		t.Fatalf("the voice tool was started for a faster recording: %q", asked)
	}
	t.Setenv("RENDER_TARGET", filepath.Join(home, "normal.mp3"))
	result := invokeNarration(t, root, CommandNarrate, "Hello.", "--speed", "1")
	asked, _ := os.ReadFile(filepath.Join(home, "args"))
	if result.Outcome != resultmodel.OutcomeSuccess || string(asked) != "--voice\naf_heart\n--speed\n1\n--format\nmp3\n" || !strings.HasSuffix(result.Changes[0].Detail, "at 1.00x") {
		t.Fatalf("a 1x recording needs no encoder: %q %+v", asked, result)
	}

	const speech = "Hello.\nA second line!\n"
	for _, sample := range []struct{ speed, voice, suffix string }{
		{"", "am_puck", "-am_puck-1x"},
		{"2", "af_heart", ""},
		{"1.5", "am_puck", "-am_puck"},
		{"1.1", "af_heart", "-1x"},
		{"1.5", "am_puck", "-1.5x-am_puck"},
		{"2", "af_heart", "-af_heart-1x"},
		{"2", "af_heart", "-1x-af_heart"},
	} {
		t.Run("story"+sample.suffix, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("RENDER_TARGET", filepath.Join(dir, "story"+sample.suffix+".mp3"))
			t.Setenv("DO_WORK_NARRATION_VOICES", sample.voice)
			var args []string
			requested := "2"
			if sample.speed != "" {
				args = []string{"--speed", sample.speed}
				requested = sample.speed
			}
			result := invokeNarration(t, root, CommandNarrate, speech, args...)
			base := filepath.Join(dir, "story-1x-"+sample.voice)
			if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != 2 || result.Changes[0].Voice != sample.voice ||
				result.Changes[0].Path != base+".mp3" || result.Changes[1].Path != base+".speech.txt" {
				t.Fatalf("expected a 1x recording and its script: %+v %+v", result.Changes, result.Findings)
			}
			detail := result.Changes[0].Detail
			for _, want := range []string{"6.15 seconds at 1.00x", requested + "x", "shared Kokoro install", "FFmpeg"} {
				if !strings.Contains(detail, want) {
					t.Errorf("missing %q in fallback explanation %q", want, detail)
				}
			}
			for path, want := range map[string]string{
				filepath.Join(home, "args"): "--voice\n" + sample.voice + "\n--speed\n1\n--format\nmp3\n",
				base + ".mp3":               narrationMP3,
				base + ".speech.txt":        speech,
			} {
				if got, err := os.ReadFile(path); err != nil || string(got) != want {
					t.Errorf("wrong contents at %s: %v", path, err)
				}
			}
			if files, err := os.ReadDir(dir); err != nil || len(files) != 2 {
				t.Errorf("expected only the MP3 and script: %v %v", files, err)
			}
		})
	}

	existing := filepath.Join(home, "story-1x-af_heart.mp3")
	secondOpinionWriteTestFile(t, existing, "old audio")
	t.Setenv("RENDER_TARGET", filepath.Join(home, "story.mp3"))
	result = invokeNarration(t, root, CommandNarrate, speech, "--speed", "2")
	if kept, _ := os.ReadFile(existing); result.Outcome != resultmodel.OutcomeFailure || string(kept) != "old audio" {
		t.Fatalf("fallback ignored an occupied target: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(home, "encoder-args")); !os.IsNotExist(err) {
		t.Fatal("another wrapper used FFmpeg")
	}
}

func TestNarrateDoesNotFallBackWhenSharedEncoderIsMissing(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	home := filepath.Dir(fakeNarrationRenderer(t, bin))
	encoder := filepath.Join(home, ".local", "share", "kokoro", "bin", "ffmpeg")
	if err := os.Rename(encoder, filepath.Join(bin, "ffmpeg")); err != nil {
		t.Fatal(err)
	}
	result := invokeNarration(t, t.TempDir(), CommandNarrate, "Hello.", "--speed", "1.5")
	if result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 0 || len(result.Findings) != 1 ||
		!strings.Contains(strings.Join(result.Findings[0].Evidence, " "), "bundled FFmpeg") {
		t.Fatalf("a missing shared encoder must stop the recording: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(home, "args")); !os.IsNotExist(err) {
		t.Fatal("started the shared renderer without its encoder")
	}
}

// Pins: every recording picked from all ten voices, so a report could get Kore, Puck
// or Sarah, which lose the first words of sentences at voice speed 1.25.
func TestNarrationKeepsWeakVoicesOutOfFasterRecordings(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	writeReportIndexFiles(t, root, map[string]string{"story/index.html": "Text"})
	t.Setenv("PATH", bin)
	home := filepath.Dir(fakeNarrationRenderer(t, bin))
	const faster = "af_alloy, af_heart, am_echo, am_michael, am_onyx, bf_isabella, bm_fable"

	listVoices := func() (resultmodel.CommandResult, string) {
		t.Helper()
		listed := invokeNarration(t, root, CommandNarrate, "", "--list-voices")
		if listed.ExactTextOutput == nil {
			t.Fatalf("no voice listing: %+v", listed)
		}
		return listed, *listed.ExactTextOutput
	}
	t.Setenv("DO_WORK_NARRATION_VOICES", "")
	listed, listing := listVoices()
	if !strings.Contains(listing, "at 1x from af_alloy, af_heart, af_kore, af_sarah, ") || !strings.Contains(listing, "faster than 1x, reports included, from "+faster+"\n") {
		t.Fatalf("the listing hides which voices a faster recording can get:\n%s", listing)
	}
	var catalog []struct {
		ID     string `json:"id"`
		Faster *bool  `json:"faster_recordings"`
	}
	if encoded, err := json.Marshal(listed.NarrationVoices); err != nil || json.Unmarshal(encoded, &catalog) != nil || len(catalog) != 54 {
		t.Fatalf("unreadable JSON listing: %v", err)
	}
	for _, voice := range catalog {
		if voice.Faster == nil || *voice.Faster != slices.Contains(strings.Split(faster, ", "), voice.ID) {
			t.Errorf("%s: wrong faster_recordings in the JSON listing", voice.ID)
		}
	}

	t.Setenv("DO_WORK_NARRATION_VOICES", "am_puck")
	if _, listing = listVoices(); !strings.Contains(listing, "Add one of "+faster+"\n") {
		t.Errorf("the listing must say that no active voice narrates a faster recording:\n%s", listing)
	}
	for name, result := range map[string]resultmodel.CommandResult{
		"standalone": invokeNarration(t, root, CommandNarrate, "Hello.", "--speed", "2"),
		"report":     invokeReportNarration(t, root, "ai-reports/story", "Hello."),
	} {
		if result.Outcome == resultmodel.OutcomeSuccess || len(result.Changes) != 0 || len(result.Findings) != 1 || !strings.Contains(strings.Join(result.Findings[0].Evidence, " "), faster) {
			t.Errorf("%s: Puck must not narrate a faster recording, and the refusal must name the voices that can: %+v", name, result)
		}
	}
	if asked, err := os.ReadFile(filepath.Join(home, "args")); !os.IsNotExist(err) {
		t.Fatalf("the voice tool was started with a voice it must not get: %q", asked)
	}
	t.Setenv("RENDER_TARGET", filepath.Join(home, "normal.mp3"))
	if result := invokeNarration(t, root, CommandNarrate, "Hello.", "--speed", "1"); result.Outcome != resultmodel.OutcomeSuccess || result.Changes[0].Voice != "am_puck" {
		t.Fatalf("a 1x recording can still get any of the ten voices: %+v", result)
	}
}

func TestNarrationVoiceChoicesNeverIncludeExcludedFiles(t *testing.T) {
	t.Setenv("DO_WORK_NARRATION_VOICES", "af_heart, am_michael, af_heart")
	_, pool, err := narrationCatalog()
	if err != nil || strings.Join(pool, ",") != "af_heart,am_michael" {
		t.Fatalf("favorites: %v %v", pool, err)
	}
	t.Setenv("DO_WORK_NARRATION_VOICES", "")
	catalog, pool, err := narrationCatalog()
	if err != nil || len(pool) != len(allowedNarrationVoices) {
		t.Fatalf("unreachable allowed voice: %v %v", pool, err)
	}
	seen := map[string]bool{}
	for _, v := range catalog {
		if seen[v.ID] || allowedNarrationVoices[v.ID] != v.Active {
			t.Fatalf("invalid catalog entry: %+v", v)
		}
		seen[v.ID] = true
	}
	for range 100 {
		id, err := chooseNarrationVoice(1)
		if err != nil || !allowedNarrationVoices[id] {
			t.Fatalf("unexpected selection %q %v", id, err)
		}
		if id, err = chooseNarrationVoice(defaultNarrationSpeed); err != nil || !allowedNarrationVoices[id] || normalSpeedOnlyVoices[id] {
			t.Fatalf("unexpected selection for a report %q %v", id, err)
		}
	}
}
