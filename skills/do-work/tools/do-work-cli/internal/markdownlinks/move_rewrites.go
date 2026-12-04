package markdownlinks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// LinkRewriteBlockedCode is the finding code every move-link refusal carries, whichever
// command planned the move.
const LinkRewriteBlockedCode = "LINK-REWRITE-BLOCKED"

// LessonsIndexPath is the lessons index whose Tokens cells follow rewritten satellites.
const LessonsIndexPath = "do-work/lessons-index.md"

// DocumentRewrite is a planned rewrite of a tracked file the plan does not move: a
// document whose links name a moved file, or the lessons-index row of such a document.
// ExpectedBytes are the bytes the plan read; the write refuses if they changed.
type DocumentRewrite struct {
	Path          string
	ExpectedBytes []byte
	Bytes         []byte
}

// RewriteRefusal says why the move-link plan cannot proceed; Paths names each document
// that blocks it (none when the tracked documents cannot be listed).
type RewriteRefusal struct {
	Reason string
	Paths  []string
}

// PlanMoveRewrites is the one move-link planner: every code path that moves a tracked
// record plans through it, so a move and the links that name it land in one commit. For
// each move in moveMap (source to destination, repository-relative slash paths) it
// repoints links in every tracked Markdown file outside do-work/ (record bodies are never
// edited) and refreshes the lessons-index Tokens cell of each rewritten satellite.
//
// commandName is the command the caller runs (answer, defer-gate, complete, finalize); a
// dirty-document refusal names it as the retry. blockingDirtyPaths receives the paths the
// plan would rewrite and returns the ones that must refuse: dirty and not accepted by the
// caller. Acceptance differs per caller (a finalization resume accepts journal-proven
// bytes), so the caller owns it and names its command; the planner owns the scan, the
// rewrite, the index refresh and the refusal wording.
func PlanMoveRewrites(repositoryRoot string, commandName string, moveMap map[string]string, blockingDirtyPaths func(paths []string) []string) ([]DocumentRewrite, *RewriteRefusal) {
	if len(moveMap) == 0 {
		return nil, nil
	}
	output, err := exec.Command("git", "-C", repositoryRoot, "ls-files", "-z", "--", "*.md", ":(exclude)do-work/**").Output()
	if err != nil {
		// A folder that is not a Git work tree tracks no documents, so nothing links there.
		if exec.Command("git", "-C", repositoryRoot, "rev-parse", "--is-inside-work-tree").Run() != nil {
			return nil, nil
		}
		return nil, &RewriteRefusal{Reason: "cannot list tracked Markdown to repoint links to moved files: " + err.Error()}
	}
	blobPrefix := BlobPrefixFromOrigin(context.Background(), repositoryRoot)
	var rewrites []DocumentRewrite
	for _, documentPath := range strings.Split(string(output), "\x00") {
		if documentPath == "" {
			continue
		}
		absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(documentPath))
		info, statError := os.Lstat(absolutePath)
		if os.IsNotExist(statError) {
			continue // a tracked file deleted in the checkout links nothing
		}
		if statError == nil && !info.Mode().IsRegular() {
			continue // a symlink's target is rewritten under its own tracked path, if any
		}
		contents, readError := os.ReadFile(absolutePath)
		if statError != nil || readError != nil {
			return nil, &RewriteRefusal{Reason: fmt.Sprintf("cannot read %s to repoint links to moved files: %v", documentPath, errors.Join(statError, readError)), Paths: []string{documentPath}}
		}
		if updated, replacements := RewriteTargets(contents, documentPath, moveMap, blobPrefix); replacements > 0 {
			rewrites = append(rewrites, DocumentRewrite{Path: documentPath, ExpectedBytes: contents, Bytes: updated})
		}
	}
	if len(rewrites) == 0 {
		return nil, nil
	}
	indexRewrite, indexRefusal := RefreshLessonsIndexTokens(repositoryRoot, rewrites)
	if indexRefusal != nil {
		return nil, indexRefusal
	}
	if indexRewrite != nil {
		rewrites = append(rewrites, *indexRewrite)
	}
	rewritePaths := make([]string, 0, len(rewrites))
	for _, rewrite := range rewrites {
		rewritePaths = append(rewritePaths, rewrite.Path)
	}
	if blocked := blockingDirtyPaths(rewritePaths); len(blocked) > 0 {
		return nil, &RewriteRefusal{Reason: fmt.Sprintf("the %s command moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the %s command again", commandName, commandName), Paths: blocked}
	}
	return rewrites, nil
}

// RefreshLessonsIndexTokens plans the do-work/lessons-index.md rewrite that keeps each
// rewritten satellite's Tokens cell at ceil(bytes / 4). Every command that rewrites a lesson
// satellite calls it (PlanMoveRewrites and retire), so the rule and the table parsing have
// one copy. Only Path and Bytes of each rewrite are read. No index, no Tokens header or no
// row for a rewritten document means nothing to refresh. A matching row whose cells do not
// line up with the header refuses, because the row cannot be updated safely.
func RefreshLessonsIndexTokens(repositoryRoot string, rewrites []DocumentRewrite) (*DocumentRewrite, *RewriteRefusal) {
	indexBytes, readError := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(LessonsIndexPath)))
	if os.IsNotExist(readError) {
		return nil, nil
	}
	if readError != nil {
		return nil, &RewriteRefusal{Reason: "cannot read the lessons index to refresh tokens: " + readError.Error(), Paths: []string{LessonsIndexPath}}
	}
	newTokens := map[string]string{}
	for _, rewrite := range rewrites {
		newTokens[rewrite.Path] = strconv.Itoa((len(rewrite.Bytes) + 3) / 4)
	}
	lines := strings.Split(string(indexBytes), "\n")
	tokensColumn, headerCells := -1, 0
	for lineIndex, line := range lines {
		cells := strings.Split(line, "|")
		if tokensColumn < 0 {
			for cellIndex, cell := range cells {
				if strings.EqualFold(strings.TrimSpace(cell), "Tokens") {
					tokensColumn, headerCells = cellIndex, len(cells)
				}
			}
			continue
		}
		if len(cells) < 3 || strings.TrimSpace(cells[0]) != "" {
			continue
		}
		tokens, rewritten := newTokens[strings.Trim(strings.TrimSpace(cells[1]), "`")]
		if !rewritten {
			continue
		}
		if len(cells) != headerCells {
			return nil, &RewriteRefusal{Reason: "the lessons-index row of a rewritten satellite does not match the table header, so its tokens cannot be refreshed", Paths: []string{LessonsIndexPath}}
		}
		cells[tokensColumn] = " " + tokens + " "
		lines[lineIndex] = strings.Join(cells, "|")
	}
	updated := []byte(strings.Join(lines, "\n"))
	if bytes.Equal(updated, indexBytes) {
		return nil, nil
	}
	return &DocumentRewrite{Path: LessonsIndexPath, ExpectedBytes: indexBytes, Bytes: updated}, nil
}
