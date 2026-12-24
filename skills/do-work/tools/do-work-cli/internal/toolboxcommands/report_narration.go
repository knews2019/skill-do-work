package toolboxcommands

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const narrationSkippedCode = "AI-REPORT-NARRATION-SKIPPED"

// Reports, revisions, gallery candidates and second opinions are always 2x.
const reportNarrationSpeed = 2

func handleAIReportNarrate(execution commandruntime.ExecutionContext, args []string) resultmodel.CommandResult {
	if len(args) != 1 || args[0] == "" {
		return usageResult(CommandAIReportNarrate, "Usage: ai-report-narrate <bundle-dir> with reviewed speech on stdin")
	}
	speech := readNarrationScript()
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
	page, position := cleanNarrationControls(before)
	page, changes, skip := narratePage(ctx, repository, bundle, "index.html", speech, page, position)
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

func narratePage(ctx context.Context, repository, bundle, pageName string, speech, page []byte, position int) ([]byte, []resultmodel.RecordedChange, error) {
	relative, absolute, err := repositoryPath(repository, bundle)
	if err != nil || relative == "." {
		return page, nil, errors.New("the bundle must be inside the repository")
	}
	owned, err := os.Lstat(absolute)
	if err != nil || !owned.IsDir() {
		return page, nil, errors.New("the bundle must be an existing directory")
	}
	if index, err := os.Lstat(filepath.Join(absolute, "index.html")); err != nil || !index.Mode().IsRegular() || index.Size() == 0 {
		return page, nil, errors.New("the bundle must contain a regular index.html")
	}
	voice, err := chooseNarrationVoice(reportNarrationSpeed)
	if err != nil {
		return page, nil, err
	}
	audioName := reportAudioName(relative, pageName, voice)
	scriptName := narrationSpeechPath(audioName)
	for _, name := range []string{audioName, scriptName} {
		if _, err := os.Lstat(filepath.Join(absolute, name)); !os.IsNotExist(err) {
			return page, nil, errors.New("the audio or speech target is already occupied or inaccessible")
		}
	}

	bounded, cancel := context.WithTimeout(ctx, narrationTimeout)
	defer cancel()
	recording, err := findNarrationRenderer().recordSpeech(bounded, speech, voice, fastVoicePace(reportNarrationSpeed))
	if err != nil {
		return page, nil, err
	}
	player := recordedPlayer(audioName, "", recording.data, speech)
	candidate := slices.Concat(page[:position], player, page[position:])
	if err := checkRecordingPlayback(candidate, audioName, recording.data); err != nil {
		return page, nil, err
	}
	if bounded.Err() != nil {
		return page, nil, bounded.Err()
	}
	ignore, err := ensureAudioIgnore(repository, path.Join(relative, ".gitignore"), "/*-narration.mp3")
	if err != nil {
		return page, nil, err
	}
	if rootedPublishInOwnedDirectory(repository, relative, owned, scriptName, speech, 0644) != nil {
		return page, ignore, errors.New("could not safely save narration speech")
	}
	changes := append([]resultmodel.RecordedChange{narrationSpeechChange(path.Join(relative, scriptName))}, ignore...)
	if rootedPublishInOwnedDirectory(repository, relative, owned, audioName, recording.data, 0644) != nil {
		return page, changes, errors.New("could not safely publish a new recording")
	}
	return candidate, append([]resultmodel.RecordedChange{recording.change(path.Join(relative, audioName))}, changes...), nil
}

var unsafeAudioLabel = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func reportAudioName(bundle, page, voice string) string {
	label := filepath.Base(bundle)
	if page != "index.html" {
		label = strings.TrimSuffix(strings.TrimPrefix(page, "index-"), ".html") + "-" + label
	}
	label = strings.Trim(unsafeAudioLabel.ReplaceAllString(label, "-"), ".-")
	if label == "" {
		label = "report"
	}
	if voice == "" {
		return label[:min(len(label), 160)] + "-narration.mp3"
	}
	// Leave room for the Pages hash and exclusive publish's temporary suffix.
	return label[:min(len(label), 124)] + "-" + voice + "-narration.mp3"
}

// A later publish or gallery review must use the recorded voice, even
// after the user changes favorites. Older players have no voice metadata.
var recordedVoice = regexp.MustCompile(` data-narration-voice="([ab][fm]_[a-z]+)"`)
var audioVoiceSuffix = regexp.MustCompile(`-([ab][fm]_[a-z]+)-narration[.]mp3$`)

func recordedReportAudioName(bundle, page string, html []byte) string {
	if m := recordedVoice.FindSubmatch(html); m != nil {
		return reportAudioName(bundle, page, string(m[1]))
	}
	return reportAudioName(bundle, page, "")
}

func ensureAudioIgnore(root, file, pattern string) ([]resultmodel.RecordedChange, error) {
	before, err := rootedReadFile(root, file)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return nil, errors.New("cannot read the narration .gitignore safely")
	}
	if last := strings.TrimRight(string(before), "\r\n"); last == pattern || strings.HasSuffix(last, "\n"+pattern) {
		return nil, nil
	}
	next := bytes.Clone(before)
	if len(next) > 0 && next[len(next)-1] != '\n' {
		next = append(next, '\n')
	}
	next = append(next, pattern+"\n"...)
	err = rootedPublishFileChecked(root, file, next, 0644, exists, func(current []byte) error {
		if !bytes.Equal(current, before) {
			return errors.New("ignore rules changed")
		}
		return nil
	})
	if err != nil {
		return nil, errors.New("could not exclude narration MP3s from Git")
	}
	kind := "created"
	if exists {
		kind = "modified"
	}
	return []resultmodel.RecordedChange{{Path: file, Kind: kind, Detail: "keep narration MP3s out of Git"}}, nil
}

// Consume entire tags, including quoted attributes, so a literal example in
// a tooltip cannot become a player. Raw script and style bodies stay opaque.
const narrationOtherTag = `</?[a-z][\w:-]*` + reportGalleryTagAttrs + `>`

var (
	narrationAsset   = regexp.MustCompile(`(?i)(?:^|/|-)narration[.]mp3$`)
	narrationControl = regexp.MustCompile(`(?is)<(audio)\b` + reportGalleryTagAttrs + `>.*?</audio\s*>|<a\b(` + reportGalleryTagAttrs + `)>.*?</a\s*>|` + narrationOtherTag)
	narrationSource  = regexp.MustCompile(`(?is)<(?:audio|source)\b(` + reportGalleryTagAttrs + `)>|` + narrationOtherTag)
	narrationWrapper = regexp.MustCompile(`(?is)(<div\b` + reportGalleryTagAttrs + `>\s*(?:<strong>\s*Listen to the report\s*</strong>\s*)?<span>\s*AI narration(?: · [A-Za-z]+ \([ab][fm]_[a-z]+\))?\s*</span>\s*</div\s*>)|` + narrationToken.String())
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

// Bind the local pair to this page, including punctuation and whitespace. A later
// publishing pass must never upload a replacement file under an old approval.
func recordedPlayer(local, hosted string, audio, speech []byte) []byte {
	source := local
	attributes := fmt.Sprintf(` data-mp3-sha256="%x" data-speech-sha256="%x"`, sha256.Sum256(audio), sha256.Sum256(speech))
	caption := "AI narration"
	if match := audioVoiceSuffix.FindStringSubmatch(local); match != nil {
		attributes += ` data-narration-voice="` + match[1] + `"`
		caption += " · " + narrationVoiceLabel(match[1])
	}
	if hosted != "" {
		source = hosted
		attributes += fmt.Sprintf(` data-local="%s" onerror="this.onerror=null;this.src=this.dataset.local;this.nextElementSibling.href=this.dataset.local"`, html.EscapeString(local))
	}

	return []byte(fmt.Sprintf(`<!-- report-audio --><div style="display:flex;flex-wrap:wrap;align-items:center;gap:.75rem">
<audio controls preload="none" aria-label="AI narration of this report" src="%[1]s" style="max-width:100%%"%[2]s></audio>
<a href="%[1]s" download target="_blank" rel="noopener" title="If the MP3 opens, use Save As">Download MP3</a>
<span>%[3]s</span></div><!-- /report-audio -->`, html.EscapeString(source), attributes, caption))
}
