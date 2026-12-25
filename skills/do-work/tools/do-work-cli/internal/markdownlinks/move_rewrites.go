package markdownlinks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// LinkRewriteBlockedCode is the finding code every move-link refusal carries, whichever
// command planned the move.
const LinkRewriteBlockedCode = "LINK-REWRITE-BLOCKED"

// DocumentRewrite is a planned rewrite of a tracked file the plan does not move: a
// document whose links name a moved file. ExpectedBytes are the bytes the plan read; the
// write refuses if they changed.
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
// edited).
//
// blockingDirtyPaths receives the paths the plan would rewrite and returns the ones that
// must refuse: dirty and not accepted by the caller. Acceptance differs per caller (a
// finalization resume accepts journal-proven bytes), so the caller owns it; the planner owns
// the scan, the rewrite and the refusal wording, which names no command.
func PlanMoveRewrites(repositoryRoot string, moveMap map[string]string, blockingDirtyPaths func(paths []string) []string) ([]DocumentRewrite, *RewriteRefusal) {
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
	if strings.Trim(string(output), "\x00") == "" {
		return nil, nil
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
	rewritePaths := make([]string, 0, len(rewrites))
	for _, rewrite := range rewrites {
		rewritePaths = append(rewritePaths, rewrite.Path)
	}
	if blocked := blockingDirtyPaths(rewritePaths); len(blocked) > 0 {
		return nil, &RewriteRefusal{Reason: "a move would rewrite links in documents that have uncommitted changes; commit or restore them, then run the same command again", Paths: blocked}
	}
	return rewrites, nil
}
