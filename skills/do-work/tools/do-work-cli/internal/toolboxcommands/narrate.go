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
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const maxNarrationScript = 1 << 20
const narrationTimeout = 10 * time.Minute
const defaultNarrationSpeed = 2.0

// At voice speed 1.25 the faster rotation actually speaks 1.15 to 1.19 times
// faster (median 1.18 in _dev/experiments/REQ-875/results.tsv).
const (
	fastVoiceSpeed     = 1.25
	fastVoiceRealSpeed = 1.18
)

type narrationRecording struct {
	Voice           string `json:"voice"`
	data            []byte
	OutputPath      string  `json:"outputPath"`
	SpeechSpeed     float64 `json:"speechSpeed"`
	DurationSeconds float64 `json:"durationSeconds"`
}

func handleNarrate(_ commandruntime.ExecutionContext, args []string) resultmodel.CommandResult {
	if len(args) == 1 && args[0] == "--list-voices" {
		return listNarrationVoices()
	}
	speed := defaultNarrationSpeed
	if len(args) == 2 && args[0] == "--speed" {
		chosen, err := parseNarrationSpeed(args[1])
		if err != nil {
			return narrationUsage(err.Error())
		}
		speed = chosen
	} else if len(args) != 0 {
		return narrationUsage("only --speed with one number from 1 to 2, or --list-voices, is accepted; the reviewed speech comes on stdin")
	}
	renderer := findNarrationRenderer()
	requested := speed
	fallback := speed > 1 && renderer.lookupErr == nil && renderer.sharedEncoder == ""
	if fallback {
		speed = 1
	}
	voice, err := chooseNarrationVoice(speed)
	if err != nil {
		return narrationFailure(err.Error())
	}
	speech := readNarrationScript()
	ctx, stop, interrupted := mutationSignalContext()
	defer stop()
	bounded, cancel := context.WithTimeout(ctx, narrationTimeout)
	defer cancel()

	// Some filesystems record modification times only to the second.
	started := time.Now().Truncate(time.Second)
	pace := narrationPaceForSpeed(speed)
	recording, err := renderer.recordSpeech(bounded, speech, voice, pace)
	if err != nil {
		result := narrationFailure(err.Error())
		result.ExitCodeOverride = interrupted()
		return result
	}

	path, err := recording.saveStandalone(started, fallback, pace.voice)
	if err != nil {
		return narrationFailure(err.Error())
	}
	audio := recording.change(path)
	if fallback {
		audio.Detail += fmt.Sprintf(". This kokoro-say recorded at 1x because the requested %sx requires the shared Kokoro install with its bundled FFmpeg.", formatNarrationSpeed(requested))
	}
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

// narrationUsage names no bare replay: without its speech on stdin that call would wait.
func narrationUsage(reason string) resultmodel.CommandResult {
	result := narrationFailure(reason)
	result.Findings[0].Code = "TOOLBOX-USAGE"
	return result
}

func narrationFailure(reason string) resultmodel.CommandResult {
	finding := toolboxFinding(CommandNarrate, "NARRATION-FAILED", resultmodel.SeverityError, nil,
		reason, resultmodel.FixabilityManual, "no standalone recording verified")
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFailure, Findings: []resultmodel.CommandFinding{finding}}
}

func (recording narrationRecording) change(path string) resultmodel.RecordedChange {
	return resultmodel.RecordedChange{
		Path: path, Kind: "created", Voice: recording.Voice,
		Detail: fmt.Sprintf("AI narration by %s, %.2f seconds at %.2fx", narrationVoiceLabel(recording.Voice), recording.DurationSeconds, recording.SpeechSpeed),
	}
}

// The value is never echoed: a misplaced argument can be the speech itself.
func parseNarrationSpeed(value string) (float64, error) {
	speed, err := strconv.ParseFloat(value, 64)
	// NaN fails both comparisons.
	if err != nil || !(speed >= 1 && speed <= 2) {
		return 0, errors.New("--speed takes a number from 1 to 2. Leave it out for 2x or use --speed 1 for normal speed")
	}
	return speed, nil
}

type narrationPace struct {
	output, voice, tempo float64
}

func narrationPaceForSpeed(speed float64) narrationPace {
	// Double normal speech in FFmpeg to preserve sentence openings. At low
	// speeds the faster voice would already exceed the requested pace.
	if speed == 2 || speed <= fastVoiceRealSpeed {
		return narrationPace{output: speed, voice: 1, tempo: speed}
	}
	return narrationPace{output: speed, voice: fastVoiceSpeed, tempo: speed / fastVoiceRealSpeed}
}

func formatNarrationSpeed(speed float64) string {
	return strconv.FormatFloat(speed, 'f', -1, 64)
}

// The shared voice tool ends each file name with the speed it was asked for.
func narrationWAVSuffix(voiceSpeed float64) string {
	return "-" + formatNarrationSpeed(voiceSpeed) + "x.wav"
}

func readNarrationScript() []byte {
	speech, err := io.ReadAll(io.LimitReader(os.Stdin, maxNarrationScript+1))
	if err != nil {
		return nil
	}
	return speech
}

type narrationRenderer struct {
	executable    string
	sharedEncoder string // Expected path for the shared install, even if FFmpeg is missing.
	lookupErr     error  // Report lookup failures after voice and speech validation.
}

func findNarrationRenderer() narrationRenderer {
	renderer, err := exec.LookPath("kokoro-say")
	if err != nil {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil || !filepath.IsAbs(home) {
			return narrationRenderer{lookupErr: errors.New("kokoro-say is unavailable")}
		}
		renderer, err = exec.LookPath(filepath.Join(home, ".local", "bin", "kokoro-say"))
		if err != nil {
			return narrationRenderer{lookupErr: errors.New("kokoro-say was not found on PATH or in ~/.local/bin")}
		}
	}
	return narrationRenderer{executable: renderer, sharedEncoder: kokoroEncoderPath(renderer)}
}

func (renderer narrationRenderer) recordSpeech(ctx context.Context, speech []byte, voice string, pace narrationPace) (narrationRecording, error) {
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
	if renderer.lookupErr != nil {
		return recording, renderer.lookupErr
	}

	// A 1x recording needs no encoder: the voice tool writes the MP3 itself.
	encoder, format := "", "mp3"
	if pace.tempo != 1 {
		if renderer.sharedEncoder != "" {
			encoder, _ = exec.LookPath(renderer.sharedEncoder)
		}
		if encoder == "" {
			return recording, errors.New("a recording faster than 1x needs the shared Kokoro install with its bundled FFmpeg under ~/.local/share/kokoro. This kokoro-say can record at 1x only")
		}
		format = "wav"
	}
	started := time.Now().Truncate(time.Second)
	var metadata narrationMetadata
	var diagnostics narrationDiagnostics
	run := runOwnedProcessIO(ctx, "", bytes.NewReader(speech), &metadata, &diagnostics, renderer.executable, "--voice", voice, "--speed", formatNarrationSpeed(pace.voice), "--format", format)
	if run.Err != nil {
		if cause := diagnostics.safeCause(); !run.Interrupted && cause != "" {
			return recording, fmt.Errorf("kokoro-say failed using %s: %s", voice, cause)
		}
		return recording, fmt.Errorf("kokoro-say failed or was interrupted using %s", voice)
	}
	if json.Unmarshal(metadata, &recording) != nil || recording.SpeechSpeed != pace.voice || recording.DurationSeconds <= 0 ||
		recording.Voice != "" && recording.Voice != voice || !filepath.IsAbs(recording.OutputPath) || !strings.EqualFold(filepath.Ext(recording.OutputPath), "."+format) {
		return recording, errors.New("kokoro-say returned invalid recording metadata")
	}
	recording.Voice = voice
	if encoder == "" {
		var err error
		recording.data, err = readNarrationMP3(recording.OutputPath)
		return recording, err
	}
	return recording, recording.raiseTempo(ctx, encoder, pace, started)
}

func kokoroEncoderPath(renderer string) string {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return ""
	}
	bin := filepath.Join(home, ".local", "share", "kokoro", "bin")
	installed, err := os.Stat(filepath.Join(bin, "narrate.mjs"))
	actual, statErr := os.Stat(renderer)
	if err != nil || statErr != nil || !os.SameFile(installed, actual) {
		return ""
	}
	return filepath.Join(bin, "ffmpeg")
}

// Consume only a fresh WAV created by the shared wrapper. The encoded MP3
// goes straight to its destination, leaving no extra recording in Music.
func (r *narrationRecording) raiseTempo(ctx context.Context, encoder string, pace narrationPace, started time.Time) error {
	source := r.OutputPath
	home, err := os.UserHomeDir()
	info, statErr := os.Lstat(source)
	if err != nil || filepath.Dir(source) != filepath.Join(home, "Music", "Kokoro") ||
		!strings.HasPrefix(filepath.Base(source), "session-") || !strings.HasSuffix(source, narrationWAVSuffix(pace.voice)) ||
		statErr != nil || !info.Mode().IsRegular() || info.ModTime().Before(started) {
		return errors.New("kokoro-say returned a missing or stale WAV")
	}
	wav, err := os.Open(source)
	if err != nil {
		return errors.New("cannot open the Kokoro WAV")
	}
	defer wav.Close()
	if opened, err := wav.Stat(); err != nil || !os.SameFile(info, opened) {
		return errors.New("the Kokoro WAV changed")
	}
	defer func() {
		if now, err := os.Lstat(source); err == nil && os.SameFile(info, now) {
			_ = os.Remove(source)
		}
	}()
	var encoded bytes.Buffer
	run := runOwnedProcessIO(ctx, "", wav, &encoded, nil, encoder, "-v", "error", "-xerror", "-i", "pipe:0", "-af", "atempo="+strconv.FormatFloat(pace.tempo, 'f', 4, 64), "-c:a", "libmp3lame", "-b:a", "128k", "-f", "mp3", "pipe:1")
	if run.Err != nil || encoded.Len() > 128<<20 || !hasMP3Frame(encoded.Bytes()) {
		return fmt.Errorf("could not encode the narration at %sx", formatNarrationSpeed(pace.output))
	}
	r.data = encoded.Bytes()
	r.SpeechSpeed = pace.output
	r.DurationSeconds /= pace.tempo
	return nil
}

var narrationSpeedTag = regexp.MustCompile(`-[0-9]+(\.[0-9]+)?x$`)

func (r narrationRecording) saveStandalone(started time.Time, fallback bool, voiceSpeed float64) (string, error) {
	dir := filepath.Dir(r.OutputPath)
	base := filepath.Base(r.OutputPath)
	if stem, consumed := strings.CutSuffix(base, narrationWAVSuffix(voiceSpeed)); consumed {
		name := stem + "-" + formatNarrationSpeed(r.SpeechSpeed) + "x-" + r.Voice + ".mp3"
		if err := rootedPublishFile(dir, name, r.data, 0600, false); err != nil {
			return "", errors.New("could not safely save the voice-named MP3")
		}
		return filepath.Join(dir, name), nil
	}
	info, err := os.Lstat(r.OutputPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(r.data)) || info.ModTime().Before(started) {
		return "", errors.New("kokoro-say returned a missing or stale recording")
	}
	// Generic wrappers choose the original filename. Link exclusively before
	// removing that name, so a collision never replaces an existing recording.
	stem := strings.TrimSuffix(r.OutputPath, filepath.Ext(r.OutputPath))
	voiceSuffix := "-" + r.Voice
	targetStem := strings.TrimSuffix(stem, voiceSuffix)
	if fallback {
		// The wrapper can put its speed on either side of the voice ID.
		targetStem = narrationSpeedTag.ReplaceAllString(targetStem, "")
		targetStem = strings.TrimSuffix(targetStem, voiceSuffix) + "-1x"
	}
	targetStem += voiceSuffix
	if targetStem == stem {
		return r.OutputPath, nil
	}
	target := targetStem + ".mp3"
	if err := os.Link(r.OutputPath, target); err != nil {
		return "", errors.New("could not safely name the MP3 with its voice")
	}
	if current, err := os.Lstat(r.OutputPath); err == nil && os.SameFile(info, current) {
		_ = os.Remove(r.OutputPath)
	}
	return target, nil
}

// Drain stderr even when a library prints its entire source before the cause.
type narrationDiagnostics []byte

func (tail *narrationDiagnostics) Write(data []byte) (int, error) {
	const limit = 512
	n := len(data)
	data = data[max(0, n-limit):]
	keep := min(len(*tail), limit-len(data))
	copy(*tail, (*tail)[len(*tail)-keep:])
	*tail = append((*tail)[:keep], data...)
	return n, nil
}

var narrationSentenceError = regexp.MustCompile(`^(Split sentence [1-9][0-9]{0,6} into shorter sentences\.|No speech in sentence [1-9][0-9]{0,6})$`)

// Any executable on PATH can echo stdin or credentials. Only pass known public
// messages through, never a free-form suffix or the preceding debug output.
func (tail narrationDiagnostics) safeCause() string {
	line := strings.TrimSpace(string(tail))
	line = line[strings.LastIndexByte(line, '\n')+1:]
	line = strings.TrimPrefix(line, "Error: ")
	switch line {
	case "Voice not found", "Voice not found.", "Invalid voice", "Unexpected Kokoro sample rate.",
		"Could not read the spoken script.", "The spoken script is empty.", "Choose auto, mlx or cpu.",
		"Could not load the Kokoro speech library.", "Could not load the Kokoro voice model.",
		"Kokoro could not generate speech.", "Could not create the recording folder.",
		"FFmpeg could not encode the recording.", "FFmpeg could not verify the recording.",
		"MLX is not installed. Run the Kokoro installer again or use KOKORO_BACKEND=auto.",
		"MLX failed. Metal is unavailable", "MLX failed. Invalid phoneme count",
		"MLX failed. Invalid MLX audio", "MLX failed. Invalid voice",
		"MLX failed. Check the MLX model and Python environment.":
		return line
	}
	if narrationSentenceError.MatchString(line) {
		return line
	}
	return ""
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
