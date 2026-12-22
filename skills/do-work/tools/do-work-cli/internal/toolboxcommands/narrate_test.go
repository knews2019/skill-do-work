package toolboxcommands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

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
		setNarrationMetadata(t, target, 2)
		result := invokeNarration(t, root, "narrate", script)
		if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != 2 || result.Changes[0].Path != filepath.Join(home, fmt.Sprintf("recording %d-af_heart.mp3", i)) || result.Changes[0].Voice != "af_heart" || !strings.Contains(result.Changes[0].Detail, "Heart (af_heart)") || result.Changes[0].Kind != "created" || !strings.Contains(result.Changes[0].Detail, "6.15 seconds at 2.00x") {
			t.Fatalf("no standalone MP3: %+v", result)
		}
		transcript := filepath.Join(home, fmt.Sprintf("recording %d-af_heart.speech.txt", i))
		if result.Changes[1].Path != transcript {
			t.Fatalf("missing speech path: %+v", result.Changes)
		}
		for path, want := range map[string]string{
			transcript:                    script,
			filepath.Join(home, "args"):   "--voice\naf_heart\n--speed\n2\n--format\nmp3\n",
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
			var args []string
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

func TestNarrateNeverOverwritesAnExistingSpeechFile(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	output := fakeNarrationRenderer(t, bin)
	tagged := strings.TrimSuffix(output, ".mp3") + "-af_heart.mp3"
	script := narrationSpeechPath(tagged)
	secondOpinionWriteTestFile(t, script, "Original")
	result := invokeNarration(t, t.TempDir(), "narrate", "Replacement")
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
		source := filepath.Join(home, "sample-"+v+"-2x.mp3")
		t.Setenv("RENDER_TARGET", source)
		setNarrationMetadata(t, source, 2)
		result := invokeNarration(t, root, CommandNarrate, "Hello!\n")
		args, _ := os.ReadFile(filepath.Join(home, "args"))
		if result.Outcome != resultmodel.OutcomeSuccess || string(args) != "--voice\n"+v+"\n--speed\n2\n--format\nmp3\n" || result.Changes[0].Voice != v || !strings.HasSuffix(result.Changes[0].Path, "-"+v+".mp3") || !strings.HasSuffix(result.Changes[1].Path, "-"+v+".speech.txt") {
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
	result := invokeNarration(t, t.TempDir(), CommandNarrate, "A new story.")
	kept, _ := os.ReadFile(existing)
	if result.Outcome != resultmodel.OutcomeFailure || string(kept) != "old audio" {
		t.Fatalf("collision: %+v", result)
	}
}

func TestNarrateUsesBundledEncoderWithoutClippingSentenceStarts(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "share", "kokoro", "bin")
	for _, dir := range []string{bin, filepath.Join(home, "Music", "Kokoro")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	t.Setenv("DO_WORK_NARRATION_VOICES", "bf_isabella")
	for name, script := range map[string]string{
		"narrate.mjs": `#!/bin/sh
set -eu
test "$*" = "--voice bf_isabella --speed 1 --format wav"
f="$HOME/Music/Kokoro/session-test-1x.wav"
/bin/cat > "$f"
printf '{"outputPath":"%s","speechSpeed":1,"durationSeconds":10}' "$f"
`,
		"ffmpeg": `#!/bin/sh
set -eu
case " $* " in *" -af atempo=2 "*) ;; *) exit 1 ;; esac
/bin/cat > "$HOME/encoder-input"
/bin/cat "$HOME/encoded"
`,
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("narrate.mjs", filepath.Join(bin, "kokoro-say")); err != nil {
		t.Fatal(err)
	}
	secondOpinionWriteTestFile(t, filepath.Join(home, "encoded"), narrationMP3)
	speech := "Last Thursday, the team checked sixty files.\n"
	result := invokeNarration(t, t.TempDir(), CommandNarrate, speech)
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != 2 || !strings.Contains(result.Changes[0].Detail, "5.00 seconds at 2.00x") || result.Changes[0].Voice != "bf_isabella" {
		t.Fatalf("encoder: %+v", result)
	}
	base := filepath.Join(home, "Music", "Kokoro", "session-test-2x-bf_isabella")
	for file, want := range map[string]string{base + ".mp3": narrationMP3, base + ".speech.txt": speech, filepath.Join(home, "encoder-input"): speech} {
		if got, err := os.ReadFile(file); err != nil || string(got) != want {
			t.Fatalf("wrong contents at %s: %v", file, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "Music", "Kokoro", "session-test-1x.wav")); !os.IsNotExist(err) {
		t.Fatal("left a temporary WAV")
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
		id, err := chooseNarrationVoice()
		if err != nil || !allowedNarrationVoices[id] {
			t.Fatalf("unexpected selection %q %v", id, err)
		}
	}
}
