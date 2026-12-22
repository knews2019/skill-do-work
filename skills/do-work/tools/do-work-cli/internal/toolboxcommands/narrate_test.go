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
		if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != 2 || result.Changes[0].Path != target || result.Changes[0].Kind != "created" || !strings.Contains(result.Changes[0].Detail, "6.15 seconds at 2.00x") {
			t.Fatalf("no standalone MP3: %+v", result)
		}
		transcript := filepath.Join(home, fmt.Sprintf("recording %d.speech.txt", i))
		if result.Changes[1].Path != transcript {
			t.Fatalf("missing speech path: %+v", result.Changes)
		}
		for path, want := range map[string]string{
			transcript:                             script,
			filepath.Join(home, "args"):            "--voice\naf_heart\n--speed\n2\n--format\nmp3\n",
			filepath.Join(home, "speech"):          script,
			source:                                 notes,
			target:                                 narrationMP3,
			filepath.Join(home, "recording 0.mp3"): narrationMP3,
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
	script := narrationSpeechPath(output)
	secondOpinionWriteTestFile(t, script, "Original")
	result := invokeNarration(t, t.TempDir(), "narrate", "Replacement")
	if result.Outcome != resultmodel.OutcomeFailure || len(result.Changes) != 1 || result.Changes[0].Path != output {
		t.Fatalf("expected a partial recording without overwriting the script: %+v", result)
	}
	if kept, err := os.ReadFile(script); err != nil || string(kept) != "Original" {
		t.Fatalf("existing speech changed: %q %v", kept, err)
	}
}
