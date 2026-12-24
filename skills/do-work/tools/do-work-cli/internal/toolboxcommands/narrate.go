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

// A recording faster than 1x is spoken at fastVoiceSpeed and then raised to the chosen
// speed by the encoder's tempo filter. Asking the voice tool for the full speed drops
// the first words of sentences. Asked for 1.25, the voices that narrate faster
// recordings really speak 1.15 to 1.19 times faster, median 1.18
// (_dev/experiments/REQ-875/results.tsv), so one fixed factor keeps a file within
// about 3% of the speed in its name without a second synthesis to measure it.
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
	speed := 1.0
	if len(args) == 2 && args[0] == "--speed" {
		chosen, err := parseNarrationSpeed(args[1])
		if err != nil {
			return narrationFailure(err.Error())
		}
		speed = chosen
	} else if len(args) != 0 {
		return narrationFailure("Usage: narrate [--speed <number from 1 to 2>] with reviewed speech on stdin, or narrate --list-voices")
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
	recording, err := renderer.recordSpeech(bounded, speech, voice, speed)
	if err != nil {
		result := narrationFailure(err.Error())
		result.ExitCodeOverride = interrupted()
		return result
	}

	path, err := recording.saveStandalone(started, fallback)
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

func narrationFailure(reason string) resultmodel.CommandResult {
	finding := toolboxFinding(CommandNarrate, "NARRATION-FAILED", resultmodel.SeverityError, nil,
		reason, resultmodel.FixabilityManual, "no standalone recording verified")
	finding.NextArgv, finding.VerificationArgv = nil, nil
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
		return 0, errors.New("--speed takes a number from 1 to 2, for example --speed 1.5. Leave it out for a 1x recording")
	}
	return speed, nil
}

// narrationSpeedMix splits a chosen speed into the speed asked of the voice tool and
// the tempo factor applied afterwards. Below the real pace of fastVoiceSpeed the voice
// stays at 1x, so the tempo step only ever raises the speed.
func narrationSpeedMix(speed float64) (voiceSpeed, tempo float64) {
	if speed <= fastVoiceRealSpeed {
		return 1, speed
	}
	return fastVoiceSpeed, speed / fastVoiceRealSpeed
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

// Reports and second opinions require the chosen speed.
func renderNarration(ctx context.Context, speech []byte, voice string, speed float64) (narrationRecording, error) {
	return findNarrationRenderer().recordSpeech(ctx, speech, voice, speed)
}

func (renderer narrationRenderer) recordSpeech(ctx context.Context, speech []byte, voice string, speed float64) (narrationRecording, error) {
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
	voiceSpeed, tempo := narrationSpeedMix(speed)
	encoder, format := "", "mp3"
	if tempo != 1 {
		// The tempo factor is measured on the shared voice tool, and only its encoder is known.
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
	run := runOwnedProcessIO(ctx, "", bytes.NewReader(speech), &metadata, renderer.executable, "--voice", voice, "--speed", formatNarrationSpeed(voiceSpeed), "--format", format)
	if run.Err != nil {
		return recording, fmt.Errorf("kokoro-say failed or was interrupted using %s", voice)
	}
	if json.Unmarshal(metadata, &recording) != nil || recording.SpeechSpeed != voiceSpeed || recording.DurationSeconds <= 0 ||
		recording.Voice != "" && recording.Voice != voice || !filepath.IsAbs(recording.OutputPath) || !strings.EqualFold(filepath.Ext(recording.OutputPath), "."+format) {
		return recording, errors.New("kokoro-say returned invalid recording metadata")
	}
	recording.Voice = voice
	if encoder == "" {
		var err error
		recording.data, err = readNarrationMP3(recording.OutputPath)
		return recording, err
	}
	return recording, recording.raiseTempo(ctx, encoder, speed, started)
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
func (r *narrationRecording) raiseTempo(ctx context.Context, encoder string, speed float64, started time.Time) error {
	voiceSpeed, tempo := narrationSpeedMix(speed)
	source := r.OutputPath
	home, err := os.UserHomeDir()
	info, statErr := os.Lstat(source)
	if err != nil || filepath.Dir(source) != filepath.Join(home, "Music", "Kokoro") ||
		!strings.HasPrefix(filepath.Base(source), "session-") || !strings.HasSuffix(source, narrationWAVSuffix(voiceSpeed)) ||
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
	run := runOwnedProcessIO(ctx, "", wav, &encoded, encoder, "-v", "error", "-xerror", "-i", "pipe:0", "-af", "atempo="+strconv.FormatFloat(tempo, 'f', 4, 64), "-c:a", "libmp3lame", "-b:a", "128k", "-f", "mp3", "pipe:1")
	if run.Err != nil || encoded.Len() > 128<<20 || !hasMP3Frame(encoded.Bytes()) {
		return fmt.Errorf("could not encode the narration at %sx", formatNarrationSpeed(speed))
	}
	r.data = encoded.Bytes()
	r.SpeechSpeed = speed
	r.DurationSeconds /= tempo
	return nil
}

var narrationSpeedTag = regexp.MustCompile(`-[0-9]+(\.[0-9]+)?x$`)

func (r narrationRecording) saveStandalone(started time.Time, fallback bool) (string, error) {
	dir := filepath.Dir(r.OutputPath)
	base := filepath.Base(r.OutputPath)
	voiceSpeed, _ := narrationSpeedMix(r.SpeechSpeed)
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
