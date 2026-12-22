package toolboxcommands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const maxNarrationScript = 1 << 20
const narrationSkippedCode = "AI-REPORT-NARRATION-SKIPPED"

type narrationRecording struct {
	OutputPath      string  `json:"outputPath"`
	SpeechSpeed     float64 `json:"speechSpeed"`
	DurationSeconds float64 `json:"durationSeconds"`
}

func handleAIReportNarrate(execution commandruntime.ExecutionContext, args []string) resultmodel.CommandResult {
	if len(args) != 1 || args[0] == "" {
		return usageResult(CommandAIReportNarrate, "Usage: ai-report-narrate <bundle-dir> with reviewed speech on stdin")
	}
	speech, err := io.ReadAll(io.LimitReader(os.Stdin, maxNarrationScript+1))
	if err != nil {
		speech = nil
	}
	ctx, stop, interrupted := mutationSignalContext()
	defer stop()
	changes, err := narratePrimaryPage(ctx, execution.RepositoryRoot, args[0], speech)
	result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Changes: changes}
	if err != nil {
		result.Outcome = resultmodel.OutcomeFindings
		result.ExitCodeOverride = interrupted()
		result.Findings = []resultmodel.CommandFinding{narrationSkipped(CommandAIReportNarrate, "", err)}
	}
	return result
}

func narratePrimaryPage(ctx context.Context, repository, bundle string, speech []byte) ([]resultmodel.RecordedChange, error) {
	relative, _, err := repositoryPath(repository, bundle)
	if err != nil || relative == "." {
		return nil, errors.New("the bundle must be inside the repository")
	}
	index := filepath.ToSlash(filepath.Join(relative, "index.html"))
	info, err := os.Lstat(filepath.Join(repository, index))
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("the bundle must contain a regular index.html")
	}
	before, err := rootedReadFile(repository, index)
	if err != nil || len(before) == 0 {
		return nil, errors.New("could not read the report page")
	}
	// An occupied recording may have been copied with the page. Never
	// overwrite it or attach it to the new story.
	const asset = "narration.mp3"
	page, position := cleanNarrationControls(before)
	page, change, skip := narratePage(ctx, repository, bundle, asset, speech, page, position)
	var changes []resultmodel.RecordedChange
	if skip == nil {
		changes = append(changes, change)
	}
	if !bytes.Equal(before, page) {
		err = rootedPublishFileChecked(repository, index, page, info.Mode().Perm(), true, func(current []byte) error {
			now, err := os.Lstat(filepath.Join(repository, index))
			if err != nil || !os.SameFile(info, now) || info.Mode() != now.Mode() || !bytes.Equal(before, current) {
				return errors.New("the page changed during narration")
			}
			return nil
		})
		if err != nil {
			return changes, errors.New("could not safely update the narration controls")
		}
		changes = append(changes, resultmodel.RecordedChange{Path: index, Kind: "modified", Detail: "report narration controls"})
	}
	return changes, skip
}

// Editors provide speech. Only a new recording can put controls on the cleaned page.
func narratePage(ctx context.Context, repository, bundle, asset string, speech, page []byte, position int) ([]byte, resultmodel.RecordedChange, error) {
	candidate := slices.Concat(page[:position], narrationPlayer(asset), page[position:])
	change, err := publishReportNarration(ctx, repository, bundle, asset, speech, candidate)
	if err != nil {
		return page, change, err
	}
	return candidate, change, nil
}

func narrationSkipped(command, page string, reason error) resultmodel.CommandFinding {
	var paths []string
	message := "Audio skipped"
	if page != "" {
		paths = []string{page}
		message += " for " + page
	}
	warning := toolboxFinding(command, narrationSkippedCode, resultmodel.SeverityWarning, paths,
		message+" ("+reason.Error()+")", resultmodel.FixabilityManual, "the report remains available as text")
	// Replaying a bare command cannot recover the reviewed script and might launch another editor.
	warning.NextArgv, warning.VerificationArgv = nil, nil
	return warning
}

func publishReportNarration(ctx context.Context, repository, bundle, audioName string, speech, candidate []byte) (resultmodel.RecordedChange, error) {
	var change resultmodel.RecordedChange
	if len(speech) > maxNarrationScript || len(bytes.TrimSpace(speech)) == 0 || !utf8.Valid(speech) ||
		bytes.ContainsAny(speech, "<>\x00") || bytes.Contains(speech, []byte("://")) || bytes.Contains(bytes.ToLower(speech), []byte("www.")) {
		return change, errors.New("provide plain speech without markup or links")
	}
	for line := range bytes.Lines(speech) {
		if utf8.RuneCount(bytes.TrimRight(line, "\r\n")) >= 240 {
			return change, errors.New("keep each sentence under 240 characters")
		}
	}

	relative, absolute, err := repositoryPath(repository, bundle)
	if err != nil || relative == "." {
		return change, errors.New("the bundle must be inside the repository")
	}
	owned, err := os.Lstat(absolute)
	if err != nil || !owned.IsDir() {
		return change, errors.New("the bundle must be an existing directory")
	}
	if index, err := os.Lstat(filepath.Join(absolute, "index.html")); err != nil || !index.Mode().IsRegular() || index.Size() == 0 {
		return change, errors.New("the bundle must contain a regular index.html")
	}
	if _, err := os.Lstat(filepath.Join(absolute, audioName)); !os.IsNotExist(err) {
		return change, errors.New("the audio target is already occupied or inaccessible")
	}

	renderer, err := exec.LookPath("kokoro-say")
	if err != nil {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil || !filepath.IsAbs(home) {
			return change, errors.New("kokoro-say is unavailable")
		}
		renderer, err = exec.LookPath(filepath.Join(home, ".local", "bin", "kokoro-say"))
		if err != nil {
			return change, errors.New("kokoro-say was not found on PATH or in ~/.local/bin")
		}
	}
	bounded, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	var metadata narrationMetadata
	run := runOwnedProcessIO(bounded, "", bytes.NewReader(speech), &metadata, renderer, "--voice", "af_heart", "--speed", "1.25", "--format", "mp3")
	if run.Err != nil {
		return change, errors.New("kokoro-say failed or was interrupted")
	}
	var recording narrationRecording
	if json.Unmarshal(metadata, &recording) != nil || recording.SpeechSpeed != 1.25 || recording.DurationSeconds <= 0 ||
		!filepath.IsAbs(recording.OutputPath) || !strings.EqualFold(filepath.Ext(recording.OutputPath), ".mp3") {
		return change, errors.New("kokoro-say returned invalid recording metadata")
	}
	data, err := readNarrationMP3(recording.OutputPath)
	if err != nil {
		return change, err
	}
	if err := checkRecordingPlayback(candidate, audioName, data); err != nil {
		return change, err
	}
	if bounded.Err() != nil || rootedPublishInOwnedDirectory(repository, relative, owned, audioName, data, 0644) != nil {
		return change, errors.New("could not safely publish a new recording")
	}
	return resultmodel.RecordedChange{
		Path: filepath.ToSlash(filepath.Join(relative, audioName)), Kind: "created",
		Detail: fmt.Sprintf("AI narration, %.2f seconds at %.2fx", recording.DurationSeconds, recording.SpeechSpeed),
	}, nil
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

// Consume entire tags, including quoted attributes, so a literal example in
// a tooltip cannot become a player. Raw script and style bodies stay opaque.
const narrationOtherTag = `</?[a-z][\w:-]*` + reportGalleryTagAttrs + `>`

var (
	narrationAsset   = regexp.MustCompile(`(?i)(?:^|/|-)narration[.]mp3$`)
	narrationControl = regexp.MustCompile(`(?is)<(audio)\b` + reportGalleryTagAttrs + `>.*?</audio\s*>|<a\b(` + reportGalleryTagAttrs + `)>.*?</a\s*>|` + narrationOtherTag)
	narrationSource  = regexp.MustCompile(`(?is)<(?:audio|source)\b(` + reportGalleryTagAttrs + `)>|` + narrationOtherTag)
	narrationWrapper = regexp.MustCompile(`(?is)(<div\b` + reportGalleryTagAttrs + `>\s*(?:<strong>\s*Listen to the report\s*</strong>\s*)?<span>\s*AI narration\s*</span>\s*</div\s*>)|` + narrationToken.String())
	narrationMarker  = regexp.MustCompile(`(?i)^<!--\s*/?\s*report-audio\s*-->$`)
	narrationToken   = regexp.MustCompile(`(?is)` + secondOpinionHiddenHTML.String() + `|` + narrationOtherTag)
)

func narrationURL(raw string) string {
	target, err := url.Parse(raw)
	if err != nil || raw == "" {
		return ""
	}
	// Match ./old.mp3 and old.mp3 and ignore playback fragments.
	target.Fragment = ""
	target.Path = path.Clean(target.Path)
	return target.String()
}

// Match downloads by the publisher's file names or a player's actual source,
// never by the download attribute alone. A report can cite an MP3 as evidence.
func cleanNarrationControls(page []byte) ([]byte, int) {
	visible := secondOpinionVisibleHTML(page)
	controls := narrationControl.FindAllSubmatchIndex(visible, -1)
	sources := make(map[string]bool)
	for _, match := range controls {
		if match[2] < 0 {
			continue
		}
		for _, tag := range narrationSource.FindAllSubmatch(visible[match[0]:match[1]], -1) {
			if source := narrationURL(galleryVisualAttrs(string(tag[1]))["src"]); source != "" {
				sources[source] = true
			}
		}
	}
	var clean []byte
	start := 0
	for _, match := range controls {
		if match[4] >= 0 {
			attrs := galleryVisualAttrs(string(page[match[4]:match[5]]))
			href := attrs["href"]
			target, _ := url.Parse(href)
			if !sources[narrationURL(href)] && (target == nil || !narrationAsset.MatchString(target.Path)) {
				continue
			}
		} else if match[2] < 0 {
			continue
		}
		clean = append(clean, page[start:match[0]]...)
		start = match[1]
	}
	page = append(clean, page[start:]...)
	if start > 0 {
		// The kit and launcher used two slightly different caption wrappers.
		for _, span := range slices.Backward(narrationWrapper.FindAllSubmatchIndex(page, -1)) {
			if span[2] >= 0 {
				page = slices.Delete(page, span[0], span[1])
			}
		}
	}
	position := -1
	clean, start = nil, 0
	for _, span := range narrationToken.FindAllIndex(page, -1) {
		token := page[span[0]:span[1]]
		slot := string(token) == "<!-- report-audio-slot -->"
		if !slot && !narrationMarker.Match(token) {
			continue
		}
		clean = append(clean, page[start:span[0]]...)
		start = span[1]
		if slot && position < 0 {
			position = len(clean)
		}
	}
	clean = append(clean, page[start:]...)
	if position < 0 {
		position = len(clean)
		if body := secondOpinionBodyTag.FindIndex(secondOpinionVisibleHTML(clean)); body != nil {
			position = body[1]
		}
	}
	return clean, position
}

// Strip scripts even on a skip. Only a single real comment after the backlink can authorize narration.
func extractSecondOpinionNarration(page []byte) (clean, speech []byte, position int) {
	var count, start int
	for _, span := range secondOpinionHiddenHTML.FindAllIndex(page, -1) {
		comment := page[span[0]:span[1]]
		if !bytes.HasPrefix(comment, []byte("<!-- report-narration")) {
			continue
		}
		count++
		clean = append(clean, page[start:span[0]]...)
		start = span[1]
		position = len(clean)
		if count == 1 && secondOpinionBacklink(clean) == nil {
			comment = bytes.ReplaceAll(comment, []byte("\r\n"), []byte("\n"))
			body, ok := bytes.CutPrefix(comment, []byte("<!-- report-narration\n"))
			if ok && bytes.HasSuffix(body, []byte("\n-->")) {
				speech = bytes.TrimSuffix(body, []byte("-->"))
			}
		}
	}
	if count == 0 {
		return page, nil, 0
	}
	if count > 1 {
		speech = nil
	}
	return append(clean, page[start:]...), speech, position
}

func narrationPlayer(assetName string) []byte {
	return []byte(fmt.Sprintf(`<!-- report-audio --><div style="display:flex;flex-wrap:wrap;align-items:center;gap:.75rem">
<audio controls preload="none" aria-label="AI narration of this report" src="%[1]s" style="max-width:100%%"></audio>
<a href="%[1]s" download target="_blank" rel="noopener" title="If the MP3 opens, use Save As">Download MP3</a>
<span>AI narration</span></div><!-- /report-audio -->`, html.EscapeString(assetName)))
}
