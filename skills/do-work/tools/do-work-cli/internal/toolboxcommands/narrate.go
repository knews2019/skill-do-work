package toolboxcommands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const maxNarrationScript = 1 << 20
const narrationTimeout = 10 * time.Minute
const narrationSpeed = 2

type narrationRecording struct {
	data            []byte
	OutputPath      string  `json:"outputPath"`
	SpeechSpeed     float64 `json:"speechSpeed"`
	DurationSeconds float64 `json:"durationSeconds"`
}

func handleNarrate(_ commandruntime.ExecutionContext, args []string) resultmodel.CommandResult {
	if len(args) != 0 {
		return narrationFailure("Usage: narrate with reviewed speech on stdin")
	}
	speech := readNarrationScript()
	ctx, stop, interrupted := mutationSignalContext()
	defer stop()
	bounded, cancel := context.WithTimeout(ctx, narrationTimeout)
	defer cancel()

	// Some filesystems record modification times only to the second.
	started := time.Now().Truncate(time.Second)
	recording, err := renderNarration(bounded, speech)
	if err != nil {
		result := narrationFailure(err.Error())
		result.ExitCodeOverride = interrupted()
		return result
	}

	// A standalone link names Kokoro's own output. Do not hand back a previous run's file.
	info, err := os.Lstat(recording.OutputPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(recording.data)) || info.ModTime().Before(started) {
		return narrationFailure("kokoro-say returned a missing or stale recording")
	}
	audio := recording.change(recording.OutputPath)
	script := narrationSpeechPath(audio.Path)
	if err := rootedPublishFile(filepath.Dir(script), filepath.Base(script), speech, 0600, false); err != nil {
		result := narrationFailure("recording saved, but could not safely create its speech file")
		result.Changes = []resultmodel.RecordedChange{audio}
		return result
	}
	return resultmodel.CommandResult{
		Outcome: resultmodel.OutcomeSuccess,
		Changes: []resultmodel.RecordedChange{audio, narrationSpeechChange(script)},
	}
}

func narrationSpeechPath(audio string) string {
	return strings.TrimSuffix(audio, filepath.Ext(audio)) + ".speech.txt"
}

func narrationSpeechChange(script string) resultmodel.RecordedChange {
	return resultmodel.RecordedChange{Path: script, Kind: "created", Detail: "exact speech sent to Kokoro"}
}

func narrationFailure(reason string) resultmodel.CommandResult {
	finding := toolboxFinding(CommandNarrate, "NARRATION-FAILED", resultmodel.SeverityError, nil,
		reason, resultmodel.FixabilityManual, "no standalone recording verified")
	finding.NextArgv, finding.VerificationArgv = nil, nil
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFailure, Findings: []resultmodel.CommandFinding{finding}}
}

func (recording narrationRecording) change(path string) resultmodel.RecordedChange {
	return resultmodel.RecordedChange{
		Path: path, Kind: "created",
		Detail: fmt.Sprintf("AI narration, %.2f seconds at %.2fx", recording.DurationSeconds, recording.SpeechSpeed),
	}
}

func readNarrationScript() []byte {
	speech, err := io.ReadAll(io.LimitReader(os.Stdin, maxNarrationScript+1))
	if err != nil {
		return nil
	}
	return speech
}

func renderNarration(ctx context.Context, speech []byte) (narrationRecording, error) {
	var recording narrationRecording
	if len(speech) > maxNarrationScript || len(bytes.TrimSpace(speech)) == 0 || !utf8.Valid(speech) ||
		bytes.ContainsAny(speech, "<>\x00") || bytes.Contains(speech, []byte("://")) || bytes.Contains(bytes.ToLower(speech), []byte("www.")) {
		return recording, errors.New("provide plain speech without markup or links")
	}
	for line := range bytes.Lines(speech) {
		if utf8.RuneCount(bytes.TrimRight(line, "\r\n")) >= 240 {
			return recording, errors.New("keep each sentence under 240 characters")
		}
	}

	renderer, err := exec.LookPath("kokoro-say")
	if err != nil {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil || !filepath.IsAbs(home) {
			return recording, errors.New("kokoro-say is unavailable")
		}
		renderer, err = exec.LookPath(filepath.Join(home, ".local", "bin", "kokoro-say"))
		if err != nil {
			return recording, errors.New("kokoro-say was not found on PATH or in ~/.local/bin")
		}
	}
	var metadata narrationMetadata
	run := runOwnedProcessIO(ctx, "", bytes.NewReader(speech), &metadata, renderer, "--voice", "af_heart", "--speed", fmt.Sprint(narrationSpeed), "--format", "mp3")
	if run.Err != nil {
		return recording, errors.New("kokoro-say failed or was interrupted")
	}
	if json.Unmarshal(metadata, &recording) != nil || recording.SpeechSpeed != narrationSpeed || recording.DurationSeconds <= 0 ||
		!filepath.IsAbs(recording.OutputPath) || !strings.EqualFold(filepath.Ext(recording.OutputPath), ".mp3") {
		return recording, errors.New("kokoro-say returned invalid recording metadata")
	}
	recording.data, err = readNarrationMP3(recording.OutputPath)
	return recording, err
}

type narrationMetadata []byte

func (output *narrationMetadata) Write(data []byte) (int, error) {
	if len(*output)+len(data) > 64*1024 {
		return 0, io.ErrShortWrite
	}
	*output = append(*output, data...)
	return len(data), nil
}

func readNarrationMP3(path string) ([]byte, error) {
	invalid := errors.New("kokoro-say did not produce a readable MP3")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 128<<20 {
		return nil, invalid
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, invalid
	}
	defer file.Close()
	if opened, err := file.Stat(); err != nil || !os.SameFile(info, opened) {
		return nil, invalid
	}
	data, err := io.ReadAll(io.LimitReader(file, info.Size()+1))
	if err != nil || int64(len(data)) != info.Size() || !hasMP3Frame(data) {
		return nil, invalid
	}
	return data, nil
}

// Kokoro verifies decoding. Check the Layer III signature after any ID3v2 tag before copying its output.
func hasMP3Frame(data []byte) bool {
	offset := 0
	if len(data) >= 10 && bytes.HasPrefix(data, []byte("ID3")) {
		for _, sizeByte := range data[6:10] {
			if sizeByte > 127 {
				return false
			}
			offset = offset*128 + int(sizeByte)
		}
		offset += 10
	}
	return len(data) > offset+4 && data[offset] == 0xff && data[offset+1]&0xe6 == 0xe2
}
