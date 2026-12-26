package knowledgecommands

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/gittransaction"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// The scaffold files are embedded in the program. "all:" keeps the files whose
// names start with "_". The knowledge base schema is stored as schema.md, so no
// agent that works on these sources loads it as its own instructions.
//
//go:embed all:scaffold
var scaffoldTemplates embed.FS

type scaffoldFile struct{ path, content string }

var scaffoldFiles = loadScaffoldFiles()

// Every scaffold folder, each parent before its children.
var scaffoldDirectories = []string{
	".", "agents",
	"raw", "raw/inbox", "raw/processed", "raw/capture",
	"raw/capture/web", "raw/capture/papers", "raw/capture/repos", "raw/capture/images", "raw/capture/notes", "raw/capture/audio", "raw/capture/video",
	"wiki", "wiki/topics", "wiki/concepts", "wiki/entities", "wiki/sources", "wiki/comparisons", "wiki/daily", "wiki/monthly",
}

func loadScaffoldFiles() []scaffoldFile {
	files := []scaffoldFile{}
	err := fs.WalkDir(scaffoldTemplates, "scaffold", func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil || entry.IsDir() {
			return walkError
		}
		content, err := scaffoldTemplates.ReadFile(path)
		name := strings.TrimPrefix(path, "scaffold/")
		if name == "schema.md" {
			name = "CLAUDE.md"
		}
		// A checkout with CRLF line ends must not change the files a project gets.
		files = append(files, scaffoldFile{name, strings.ReplaceAll(string(content), "\r\n", "\n")})
		return err
	})
	if err != nil {
		panic(err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files
}

func renderScaffold(content, today string) string {
	return strings.ReplaceAll(content, "{today}", today)
}

func handleBKBInit(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	options, err := parseBKBOptions(arguments, true)
	if err != nil {
		return usageResult(CommandBKBInit, err)
	}
	location := resolveKnowledgeBaseLocation(executionContext.RepositoryRoot, options.target)
	options.target = location.relative
	result := initializeKnowledgeBase(executionContext, options)
	result.Findings = append(result.Findings, location.notices(CommandBKBInit)...)
	return result
}

func initializeKnowledgeBase(executionContext commandruntime.ExecutionContext, options bkbOptions) resultmodel.CommandResult {
	targetPath, err := ensureSafeTarget(executionContext.RepositoryRoot, options.target)
	if err != nil {
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: []resultmodel.CommandFinding{knowledgeFinding(CommandBKBInit, "BKB-INIT-UNSAFE-TARGET", resultmodel.SeverityError, []string{options.target}, err.Error(), resultmodel.FixabilityRefused, "a symlink or unsafe target component prevents confined publication")}}
	}
	// Opened before any check, so a folder that turns into a link later cannot move it.
	anchor, prefix, anchorError := openAnchor(executionContext.RepositoryRoot, targetPath)
	if anchorError == nil {
		defer anchor.Close()
	}
	if err := validateScaffoldTarget(targetPath); err != nil {
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: []resultmodel.CommandFinding{knowledgeFinding(CommandBKBInit, "BKB-INIT-UNSAFE-COLLISION", resultmodel.SeverityError, []string{options.target}, err.Error(), resultmodel.FixabilityRefused, "a scaffold path has an unsafe type and cannot be preserved as a file or directory")}}
	}
	if !options.fillGaps && isKnowledgeBase(targetPath) {
		finding := knowledgeFinding(CommandBKBInit, "BKB-INIT-EXISTS", resultmodel.SeverityWarning, []string{options.target}, "knowledge base already contains raw/ and wiki/", resultmodel.FixabilityAutomatic, "existing content is never overwritten; use --fill-gaps")
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: []resultmodel.CommandFinding{withFillGapsCommands(finding, options.target)}}
	}

	// Result paths are relative to the Git repository that holds the target, if one does.
	display := options.target
	gitRoot, gitError := enclosingGitRoot(existingDirectory(targetPath))
	if relative, relativeError := filepath.Rel(gitRoot, targetPath); gitError == nil && relativeError == nil && filepath.IsLocal(relative) {
		display = relative
	} else {
		gitRoot = ""
	}
	result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, RepositoryRoot: gitRoot, Rollback: resultmodel.RollbackResult{Status: resultmodel.RollbackNotNeeded}}
	missing, missingPaths := []scaffoldFile{}, []string{}
	for _, file := range scaffoldFiles {
		path := filepath.ToSlash(filepath.Join(display, file.path))
		if _, err := os.Lstat(filepath.Join(targetPath, filepath.FromSlash(file.path))); os.IsNotExist(err) {
			missing, missingPaths = append(missing, file), append(missingPaths, path)
		} else {
			result.SkippedWork = append(result.SkippedWork, resultmodel.SkippedWork{Code: "BKB-INIT-PRESERVE-EXISTING", Reason: path})
		}
	}
	if len(missing) == 0 {
		return result
	}
	// A tracked file that was deleted and not committed is the user's change. Do not undo it.
	if gitRoot != "" {
		preflight := gittransaction.PreflightTargets(context.Background(), gitRoot, missingPaths, false)
		if preflight.Failure != nil {
			outcome := resultmodel.OutcomeFailure
			if preflight.Failure.Kind == gittransaction.FailureDirtyTarget {
				outcome = resultmodel.OutcomeRefused
			}
			return gittransaction.BuildCommandResult(CommandBKBInit, gittransaction.TransactionResult{Outcome: outcome, RepositoryRoot: preflight.RepositoryRoot, Failure: preflight.Failure, Rollback: resultmodel.RollbackResult{Status: resultmodel.RollbackNotNeeded}})
		}
	}

	kind, written := "planned_create", len(missing)
	var writeError error
	if !options.dryRun {
		kind, written, writeError = "created", 0, anchorError
		if anchorError == nil {
			written, writeError = writeScaffold(anchor, prefix, missing, nowUTC().Format("2006-01-02"))
		}
	}
	for _, path := range missingPaths[:written] {
		result.Changes = append(result.Changes, resultmodel.RecordedChange{Path: path, Kind: kind, Detail: "canonical BKB scaffold file"})
	}
	if writeError != nil {
		finding := knowledgeFinding(CommandBKBInit, "BKB-INIT-FAILED", resultmodel.SeverityError, []string{options.target}, writeError.Error(), resultmodel.FixabilityManual, "initialization stopped part way; fix the cause, then run again with --fill-gaps")
		result.Outcome = resultmodel.OutcomeFailure
		result.Findings = []resultmodel.CommandFinding{withFillGapsCommands(finding, options.target)}
	}
	return result
}

func withFillGapsCommands(finding resultmodel.CommandFinding, target string) resultmodel.CommandFinding {
	finding.NextArgv = []string{"do-work-cli", CommandBKBInit, "--kb", target, "--fill-gaps"}
	finding.NextJustRecipe = CommandBKBInit + " " + quoteRecipeArgument(target) + " --fill-gaps"
	finding.VerificationArgv = []string{"do-work-cli", "--format", "json", CommandBKBInit, "--kb", target, "--fill-gaps", "--dry-run"}
	return finding
}

// openAnchor opens the folder that scaffold writes start from and returns the
// way from there to the target. That is the project when the target is inside
// it, else the nearest existing folder above the target.
func openAnchor(projectRoot, targetPath string) (*os.Root, string, error) {
	anchorPath := existingDirectory(filepath.Dir(targetPath))
	if project, err := ensureSafeTarget(projectRoot, "."); err == nil {
		if relative, err := filepath.Rel(project, targetPath); err == nil && filepath.IsLocal(relative) {
			anchorPath = project
		}
	}
	prefix, err := filepath.Rel(anchorPath, targetPath)
	if err != nil {
		return nil, "", err
	}
	anchor, err := os.OpenRoot(anchorPath)
	return anchor, prefix, err
}

// openFolder opens the folder name in parent and creates it when it is missing.
// It refuses a link, also one that stays inside parent, which os.Root follows.
func openFolder(parent *os.Root, name string) (*os.Root, error) {
	if err := parent.Mkdir(name, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	found, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	refusal := fmt.Errorf("scaffold folder %q is a link or not a folder", name)
	if !found.IsDir() {
		return nil, refusal
	}
	folder, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	if opened, err := folder.Stat("."); err != nil || !os.SameFile(found, opened) {
		folder.Close()
		return nil, refusal
	}
	return folder, nil
}

// writeScaffold creates the scaffold folders and the given files in prefix below
// anchor. All folders are opened, one step at a time, before the first file is
// written, and O_EXCL never overwrites a file. It returns how many files it
// wrote, also when it stops early.
func writeScaffold(anchor *os.Root, prefix string, files []scaffoldFile, today string) (int, error) {
	opened := []*os.Root{}
	defer func() {
		for _, folder := range opened {
			folder.Close()
		}
	}()
	open := func(parent *os.Root, name string) (*os.Root, error) {
		folder, err := openFolder(parent, name)
		if err == nil {
			opened = append(opened, folder)
		}
		return folder, err
	}
	target := anchor
	for _, name := range strings.Split(prefix, string(filepath.Separator)) {
		if name == "." {
			continue
		}
		folder, err := open(target, name)
		if err != nil {
			return 0, err
		}
		target = folder
	}
	folders := map[string]*os.Root{".": target}
	for _, directory := range scaffoldDirectories[1:] {
		path := filepath.FromSlash(directory)
		folder, err := open(folders[filepath.Dir(path)], filepath.Base(path))
		if err != nil {
			return 0, err
		}
		folders[path] = folder
	}
	for index, file := range files {
		path := filepath.FromSlash(file.path)
		folder, name := folders[filepath.Dir(path)], filepath.Base(path)
		handle, err := folder.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return index, err
		}
		_, writeError := handle.WriteString(renderScaffold(file.content, today))
		if err := errors.Join(writeError, handle.Close()); err != nil {
			// --fill-gaps keeps existing files, so a half-written one must not stay.
			_ = folder.Remove(name)
			return index, err
		}
	}
	return len(files), nil
}

// existingDirectory returns path, or its nearest parent that is a directory.
func existingDirectory(path string) string {
	for {
		info, err := os.Stat(path)
		if (err == nil && info.IsDir()) || filepath.Dir(path) == path {
			return path
		}
		path = filepath.Dir(path)
	}
}

func enclosingGitRoot(root string) (string, error) {
	output, err := exec.Command("git", "-C", root, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", err
	}
	return filepath.Clean(strings.TrimSpace(string(output))), nil
}

func isKnowledgeBase(path string) bool {
	raw, rawErr := os.Stat(filepath.Join(path, "raw"))
	wiki, wikiErr := os.Stat(filepath.Join(path, "wiki"))
	return rawErr == nil && wikiErr == nil && raw.IsDir() && wiki.IsDir()
}

// validateScaffoldTarget refuses a link or a wrong file type on any scaffold path.
func validateScaffoldTarget(targetPath string) error {
	for _, directory := range scaffoldDirectories {
		path := filepath.Join(targetPath, filepath.FromSlash(directory))
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("directory scaffold path %q is not a real directory", path)
		}
	}
	for _, file := range scaffoldFiles {
		path := filepath.Join(targetPath, filepath.FromSlash(file.path))
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("file scaffold path %q is not a regular file", path)
		}
	}
	return nil
}
