package cleanup

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// A kept entry never holds its owner. Decide shared ownership only after
// archive eligibility (including all archive link holds) is final.
func (plan *retirePlan) addDeliverables(entries []deliverableEntry, snapshot *repositorymodel.RepositorySnapshot, state retireGitState) {
	removing := map[string]bool{}
	for _, candidate := range plan.eligible {
		for _, member := range candidate.members {
			removing[repositorymodel.RequestIDFromText(retireRequestID(member))] = true
		}
	}
	for _, entry := range entries {
		if !slices.ContainsFunc(entry.requestIDs, func(id string) bool { return removing[id] }) {
			continue
		}
		for _, id := range entry.requestIDs {
			if entry.hold == "" && !removing[id] && !snapshot.IsRetiredID(id) {
				entry.hold = id + " is not being retired in this batch"
			}
		}
		if entry.hold == "" {
			entry.hold = entry.gitHold(state)
		}
		plan.deliverables = append(plan.deliverables, entry)
		if entry.hold != "" {
			continue
		}
		for _, item := range entry.inventory {
			if !item.isDirectory {
				plan.deletePaths = append(plan.deletePaths, item.relativePath)
				plan.deliverableFiles[item.relativePath] = item.info
			}
		}
	}
}

// Both directions matter: the walk sees ignored files, Git sees missing files.
func (entry deliverableEntry) gitHold(state retireGitState) string {
	files := map[string]bool{}
	for _, item := range entry.inventory {
		if item.isDirectory {
			continue
		}
		path := item.relativePath
		if !state.trackedPaths[path] || !state.headPaths[path] {
			return path + " is untracked, ignored or missing from HEAD"
		}
		files[path] = true
	}
	if len(files) == 0 {
		return "no tracked files to restore"
	}
	for _, path := range state.dirtyPaths {
		if files[path] {
			return path + " has local changes or hidden edits"
		}
	}
	for _, paths := range []map[string]bool{state.headPaths, state.trackedPaths} {
		for path := range paths {
			if (path == entry.path || strings.HasPrefix(path, entry.path+"/")) && !files[path] {
				return "the files on disk differ from the committed inventory"
			}
		}
	}
	return ""
}

var deliverableHref = regexp.MustCompile(`(?i)\b(?:href|src)\s*=\s*["']([^"']+)["']`)

// Decode one target at a time: an unrelated percent sign in prose must
// never hide a link. Also protect literal path references in tracked code.
func holdReferencedDeliverables(entries []deliverableEntry, document string, contents []byte, references []retireMarkdownReference) {
	if len(entries) == 0 || !bytes.Contains(contents, []byte("deliverables")) {
		return
	}
	targets := map[string]bool{}
	addTarget := func(raw string) {
		raw, _, _ = strings.Cut(raw, "?")
		raw, _, _ = strings.Cut(raw, "#")
		if decoded, err := url.PathUnescape(raw); err == nil {
			raw = decoded
		}
		resolved := strings.TrimPrefix(path.Clean(raw), "/")
		if strings.HasPrefix(resolved, "do-work/deliverables/") {
			name, _, _ := strings.Cut(strings.TrimPrefix(resolved, "do-work/deliverables/"), "/")
			targets["do-work/deliverables/"+name] = true
		}
	}
	for _, reference := range references {
		addTarget(reference.resolvedPath)
	}
	for _, attribute := range deliverableHref.FindAllSubmatch(contents, -1) {
		value := string(attribute[1])
		if strings.HasPrefix(value, "/") {
			addTarget(value)
		} else {
			addTarget(path.Join(path.Dir(document), value))
		}
	}
	text := strings.ReplaceAll(string(contents), `\`, "/")
	for i, entry := range entries {
		if entry.hold == "" && (targets[entry.path] || mentionsDeliverablePath(text, entry.path)) {
			entries[i].hold = document + " references " + entry.path
		}
	}
}

// A reference to REQ-001-review-old must not hold REQ-001-review.
func mentionsDeliverablePath(text, path string) bool {
	for {
		_, rest, found := strings.Cut(text, path)
		if !found {
			return false
		}
		if rest == "" || strings.ContainsRune("/?#\n\r\t \"'<>)]}`", rune(rest[0])) {
			return true
		}
		text = rest
	}
}

// An action's preview and commit are separate processes. Bind consent to
// this revision and exact deletion list, even if a hold clears between them.
func (plan *retirePlan) expectedPlan() string {
	if len(plan.deliverableFiles) == 0 {
		return "none"
	}
	digest := sha256.New()
	fmt.Fprintln(digest, plan.batchCommit)
	for _, path := range plan.deletePaths {
		fmt.Fprintf(digest, "%q\n", path)
		if info := plan.deliverableFiles[path]; info != nil {
			fmt.Fprintln(digest, info.Size(), info.ModTime().UnixNano(), info.Mode())
		}
	}
	return fmt.Sprintf("%x", digest.Sum(nil))
}

func (plan *retirePlan) reportDeliverables(result *resultmodel.CommandResult) int {
	count := 0
	for _, entry := range plan.deliverables {
		code, detail := "RETIRE-DELIVERABLE-HELD", entry.hold
		if entry.hold == "" {
			code, detail = "RETIRE-DELIVERABLE", fmt.Sprintf("%d bytes", entry.bytes)
			count++
		}
		result.Findings = append(result.Findings, resultmodel.CommandFinding{
			Code: code, Severity: resultmodel.SeverityInfo, AffectedPaths: []string{entry.path}, AffectedIDs: entry.requestIDs,
			Evidence: []string{detail}, Fixability: resultmodel.FixabilityManual, VerificationArgv: retireDryRunArgv,
		})
	}
	return count
}

// Remove only directories from the approved inventory, deepest first.
// Remove refuses a directory that gained any file during the commit.
func (plan *retirePlan) removeEmptyDeliverableDirectories() {
	root, err := os.OpenRoot(plan.repositoryRoot)
	if err != nil {
		return
	}
	defer root.Close()
	for _, entry := range plan.deliverables {
		if entry.hold != "" {
			continue
		}
		for _, item := range slices.Backward(entry.inventory) {
			if !item.isDirectory {
				continue
			}
			name := filepath.FromSlash(item.relativePath)
			if info, err := root.Lstat(name); err == nil && os.SameFile(info, item.info) {
				_ = root.Remove(name)
			}
		}
	}
}
