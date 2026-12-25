package toolboxcommands

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const (
	reportAudioBase      = "https://ai-reports-published.pages.dev/report-audio/"
	reportAudioScript    = "cmd/deploy-cloudflare-pages.sh"
	reportAudioInventory = "PUBLISHED-URLS.md"
	// The site's deploy script copies a companion directory only for a root HTML file.
	reportAudioMarker = "<!doctype html><meta charset=utf-8><title>Report audio</title><p>Open the report to listen.</p>\n"
)

type reportAudioInput struct {
	page, audio, localPlayer, publicPlayer []byte
	mode                                   os.FileMode
}

func handlePublishAudio(execution commandruntime.ExecutionContext, args []string) resultmodel.CommandResult {
	ctx, stop, interrupted := mutationSignalContext()
	defer stop()
	bounded, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	result := publishReportAudio(bounded, execution.RepositoryRoot, args, http.DefaultTransport)
	result.ExitCodeOverride = interrupted()
	return result
}

func publishReportAudio(ctx context.Context, repo string, args []string, transport http.RoundTripper) resultmodel.CommandResult {
	if len(args) < 3 || args[0] != "--pages-root" || !filepath.IsAbs(args[1]) {
		return usageResult(CommandPublishAudio, "--pages-root must come first with an absolute path, and at least one report page is required")
	}
	site, err := filepath.EvalSymlinks(args[1])
	args = args[2:]
	approval := ""
	if args[0] == "--approve-site-deploy" {
		if len(args) < 3 || args[1] == "" {
			return usageResult(CommandPublishAudio, "--approve-site-deploy needs an approval id, and at least one report page is required")
		}
		approval, args = args[1], args[2:]
	}
	plan := &resultmodel.ReportAudioPublication{PagesRoot: site}
	result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, ReportAudio: plan}
	fail := func(reason error) resultmodel.CommandResult {
		finding := toolboxFinding(CommandPublishAudio, "AI-REPORT-AUDIO-PUBLICATION", resultmodel.SeverityError, nil, reason.Error(), resultmodel.FixabilityManual, "check the site and preview again before requesting a new deployment")
		finding.NextArgv, finding.VerificationArgv = nil, nil
		result.Outcome = resultmodel.OutcomeFailure
		result.Findings = []resultmodel.CommandFinding{finding}
		return result
	}
	project, rootErr := filepath.EvalSymlinks(repo)
	relative, _ := filepath.Rel(project, site)
	if err != nil || rootErr != nil || filepath.IsLocal(relative) {
		return fail(errors.New("specify the trusted ai-reports-published checkout outside the report repository"))
	}
	inputs := make([]reportAudioInput, len(args))
	seen := map[string]bool{}
	for i, arg := range args {
		entry, input, err := readReportAudio(repo, arg)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", arg, err))
		}
		if seen[entry.Page] {
			return fail(errors.New("duplicate report page"))
		}
		seen[entry.Page] = true
		plan.Files = append(plan.Files, entry)
		inputs[i] = input
	}
	inventory, err := rootedReadFile(site, reportAudioInventory)
	if err != nil {
		return fail(errors.New("cannot read the Pages site's PUBLISHED-URLS.md"))
	}
	if err = checkReportAudioDirectory(site, inventory); err != nil {
		return fail(err)
	}
	plan.ApprovalID, err = reportAudioApproval(ctx, project, plan, inputs)
	if err != nil {
		return fail(err)
	}
	if approval == "" {
		var preview strings.Builder
		fmt.Fprintf(&preview, "Preview only. Deploying republishes the entire ai-reports-published Pages site, including unrelated changes in %s. Anyone with a URL can listen.\n", site)
		for _, entry := range plan.Files {
			fmt.Fprintf(&preview, "%s (%d bytes) -> %s\n", entry.MP3, entry.Bytes, entry.URL)
		}
		fmt.Fprintf(&preview, "Ask before deploying. Approval ID %s\n", plan.ApprovalID)
		message := preview.String()
		result.ExactTextOutput = &message
		return result
	}
	if approval != plan.ApprovalID {
		return fail(errors.New("site or report inputs differ from the approved preview"))
	}
	if err := deployReportAudio(ctx, plan, inputs); err != nil {
		return fail(err)
	}
	plan.Deployed = true
	client := &http.Client{Transport: transport, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for i, entry := range plan.Files {
		if err := verifyReportAudio(ctx, client, entry.URL, inputs[i].audio); err != nil {
			return fail(fmt.Errorf("site deployed but %s could not be verified: %w", entry.URL, err))
		}
		plan.Files[i].Verified = true
	}
	if err := recordPublishedAudio(site, project, inventory, plan.Files); err != nil {
		return fail(fmt.Errorf("site deployed but could not update the URL inventory: %w", err))
	}
	for i, entry := range plan.Files {
		input := inputs[i]
		next := bytes.Replace(input.page, input.localPlayer, input.publicPlayer, 1)
		err := rootedPublishFileChecked(repo, entry.Page, next, input.mode, true, func(current []byte) error {
			if !bytes.Equal(current, input.page) {
				return errors.New("page changed during deployment")
			}
			return nil
		})
		if err != nil {
			return fail(fmt.Errorf("audio published but could not update %s: %w", entry.Page, err))
		}
		plan.Files[i].Linked = true
		result.Changes = append(result.Changes, resultmodel.RecordedChange{Path: entry.Page, Kind: "modified", Detail: "verified public narration at " + entry.URL})
	}
	return result
}

var reportAudioPage = regexp.MustCompile(`^index(-[A-Za-z0-9][A-Za-z0-9._-]*)?[.]html$`)

func readReportAudio(repo, arg string) (entry resultmodel.ReportAudioFile, input reportAudioInput, err error) {
	page, absolute, err := repositoryPath(repo, arg)
	bundle := path.Dir(page)
	parent := path.Dir(bundle)
	if err != nil || !reportAudioPage.MatchString(path.Base(page)) || strings.HasPrefix(path.Base(bundle), ".") ||
		!(parent == reportsFolder && !reportMonthFolder(path.Base(bundle)) || path.Dir(parent) == reportsFolder && reportMonthFolder(path.Base(parent))) {
		return entry, input, errors.New("only generated AI report pages can publish audio")
	}
	info, err := os.Lstat(absolute)
	if err != nil || !info.Mode().IsRegular() {
		return entry, input, errors.New("expected a regular report page")
	}
	input.mode = info.Mode().Perm()
	input.page, err = rootedReadFile(repo, page)
	if err != nil {
		return entry, input, err
	}
	name := recordedReportAudioName(bundle, path.Base(page), input.page)
	entry.Page, entry.MP3 = page, path.Join(bundle, name)
	info, err = os.Lstat(filepath.Join(repo, entry.MP3))
	if err != nil || !info.Mode().IsRegular() || info.Size() > 25<<20 {
		return entry, input, errors.New("expected a local narration MP3 up to 25 MiB")
	}
	input.audio, err = readNarrationMP3(filepath.Join(repo, entry.MP3))
	if err != nil || len(input.audio) > 25<<20 {
		return entry, input, errors.New("cannot read a valid narration MP3")
	}
	speech, err := rootedReadFile(repo, narrationSpeechPath(entry.MP3))
	if err != nil || len(speech) == 0 {
		return entry, input, errors.New("missing narration speech file")
	}
	input.localPlayer = recordedPlayer(name, "", input.audio, speech)
	if bytes.Count(input.page, input.localPlayer) != 1 || bytes.Count(secondOpinionVisibleHTML(input.page), []byte("<audio controls")) != 1 {
		return entry, input, errors.New("expected the original local player with its matching recording and speech")
	}
	entry.URL = fmt.Sprintf("%s%x-%s", reportAudioBase, sha256.Sum256(input.audio), name)
	entry.Bytes = len(input.audio)
	input.publicPlayer = recordedPlayer(name, entry.URL, input.audio, speech)
	return entry, input, nil
}

// Bind consent to both the selected recordings and the working files that the
// shared script can republish, including ignored assets outside Git's diff.
func reportAudioApproval(ctx context.Context, project string, plan *resultmodel.ReportAudioPublication, inputs []reportAudioInput) (string, error) {
	site := plan.PagesRoot
	digest := sha256.New()
	fmt.Fprintf(digest, "%q %q\n", project, site)
	for i, entry := range plan.Files {
		fmt.Fprintf(digest, "%q %x\n", entry.Page, sha256.Sum256(inputs[i].page))
	}
	roots := []string{reportAudioScript, "cp10-prime-docs"}
	entries, err := os.ReadDir(site)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".html") || name == "functions" || name == "lib" || name == "report-audio" {
			roots = append(roots, name)
		} else if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			if _, err := os.Lstat(filepath.Join(site, name+".html")); err == nil {
				roots = append(roots, name)
			}
		}
	}
	for _, root := range roots {
		if err := validateNoLinkedAncestors(site, root, true); err != nil {
			return "", err
		}
		err := filepath.WalkDir(filepath.Join(site, root), func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("unexpected linked or special site file %s", file)
			}
			f, err := os.Open(file)
			if err != nil {
				return err
			}
			defer f.Close()
			hash := sha256.New()
			if _, err = io.Copy(hash, f); err != nil {
				return err
			}
			fmt.Fprintf(digest, "%q %x\n", file, hash.Sum(nil))
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}

var publishedAudioName = regexp.MustCompile(`^[0-9a-f]{64}-[A-Za-z0-9._-]+-narration[.]mp3$`)

func checkReportAudioDirectory(site string, inventory []byte) error {
	marker, err := rootedReadFile(site, "report-audio.html")
	if !os.IsNotExist(err) && (err != nil || string(marker) != reportAudioMarker) {
		return errors.New("report-audio.html is occupied")
	}
	if err := validateNoLinkedAncestors(site, "report-audio", true); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(site, "report-audio"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	present := map[string]bool{}
	for _, entry := range entries {
		if entry.Name() == ".DS_Store" && entry.Type().IsRegular() {
			continue
		}
		if !entry.Type().IsRegular() || !publishedAudioName.MatchString(entry.Name()) {
			return fmt.Errorf("unexpected file in site audio directory: %s", entry.Name())
		}
		present[entry.Name()] = true
	}
	// A fresh Pages checkout lacks the ignored recordings. A full deployment
	// from there would silently remove older reports' audio.
	for _, line := range strings.Split(string(inventory), "\n") {
		if _, name, ok := strings.Cut(line, reportAudioBase); ok && !present[strings.TrimSpace(name)] {
			return errors.New("restore previously published MP3s listed in PUBLISHED-URLS.md before redeploying")
		}
	}
	return nil
}

func deployReportAudio(ctx context.Context, plan *resultmodel.ReportAudioPublication, inputs []reportAudioInput) error {
	site := plan.PagesRoot
	tmp, err := os.MkdirTemp("", "report-pages-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if _, err := ensureAudioIgnore(site, ".gitignore", "/report-audio/*.mp3"); err != nil {
		return err
	}
	if err := rootedMkdirAll(site, "report-audio", 0755); err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(site, "report-audio.html")); os.IsNotExist(err) {
		if err := rootedPublishFile(site, "report-audio.html", []byte(reportAudioMarker), 0644, false); err != nil {
			return err
		}
	}
	for i, entry := range plan.Files {
		target := path.Join("report-audio", path.Base(entry.URL))
		if current, err := rootedReadFile(site, target); os.IsNotExist(err) {
			if err := rootedPublishFile(site, target, inputs[i].audio, 0644, false); err != nil {
				return err
			}
		} else if err != nil || !bytes.Equal(current, inputs[i].audio) {
			return fmt.Errorf("site audio path %s is occupied", target)
		}
	}
	run := runOwnedProcess(ctx, site, "bash", filepath.Join(site, reportAudioScript), "--project", "ai-reports-published", "--branch", "main", "--content-dir", "cp10-prime-docs", "--skip-upstream-sync", "--skip-create", "--output-dir", filepath.Join(tmp, "upload"))
	if run.Err != nil {
		return fmt.Errorf("Pages deployment failed, check Wrangler and the staged site audio before retrying: %w", run.Err)
	}
	return nil
}

func verifyReportAudio(ctx context.Context, client *http.Client, url string, audio []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	// A just-deployed URL may briefly be absent. Retry only the read,
	// never the whole-site deployment or a redirect to another host.
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := client.Do(req)
	for delay := time.Second; err == nil && resp.StatusCode == http.StatusNotFound && delay <= 8*time.Second; delay *= 2 {
		resp.Body.Close()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		resp, err = client.Do(req)
	}
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(io.LimitReader(resp.Body, int64(len(audio))+1))
	if resp.StatusCode != http.StatusOK || err != nil || !bytes.Equal(got, audio) {
		return fmt.Errorf("expected the exact MP3 bytes, received HTTP %d", resp.StatusCode)
	}
	return nil
}

func recordPublishedAudio(site, repo string, before []byte, files []resultmodel.ReportAudioFile) error {
	next := bytes.NewBuffer(bytes.Clone(before))
	for _, entry := range files {
		if bytes.Contains(next.Bytes(), []byte(entry.URL+"\n")) {
			continue
		}
		source := filepath.Join(repo, entry.MP3)
		fmt.Fprintf(next, "\n- **AI report narration** — %s\n  Source: `%s`\n  Rebuild: `cp '%s' report-audio/%s`\n", entry.URL, source, strings.ReplaceAll(source, "'", "'\\''"), path.Base(entry.URL))
	}
	if bytes.Equal(next.Bytes(), before) {
		return nil
	}
	return rootedPublishFileChecked(site, reportAudioInventory, next.Bytes(), 0644, true, func(current []byte) error {
		if !bytes.Equal(current, before) {
			return errors.New("URL inventory changed during deployment")
		}
		return nil
	})
}
