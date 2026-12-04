// Package markdownlinks is the one Markdown link model shared by cleanup, retire and the
// lifecycle transitions: it finds link destinations, resolves them to repository paths,
// and rewrites the ones whose target moved. Callers share it so that "the scan calls this
// link rewritable" and "the rewriter rewrites it" stay one predicate.
package markdownlinks

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"strings"
)

// LinkForm says how a link names its target; a rewrite keeps the form.
type LinkForm int

const (
	// FormRelative is a path relative to the linking document's folder.
	FormRelative LinkForm = iota + 1
	// FormBlob is a first-party GitHub blob URL: the blob prefix plus a repository path.
	FormBlob
)

// LinkTarget is one resolved link destination.
type LinkTarget struct {
	RepositoryPath string // slash-separated, cleaned, relative to the repository root
	Fragment       string // "#..." or ""
	Form           LinkForm
}

// Link is one rewritable destination found at `](`…`)`. Start and End are the byte
// offsets of the path and fragment, before any whitespace-separated title.
type Link struct {
	Start, End int
	LinkTarget
}

// ResolveTarget turns the raw text between `](` and `)` into a repository path. The title
// is cut at the first space or tab and the fragment is kept apart. A target that starts
// with blobPrefix (when blobPrefix is not empty) resolves in blob form; any other target
// containing "/" resolves relative to documentPath's folder. A bare filename never
// resolves, so the rewriter never touches it.
func ResolveTarget(rawTarget, documentPath, blobPrefix string) (LinkTarget, bool) {
	pathToken := rawTarget
	if whitespace := strings.IndexAny(pathToken, " \t"); whitespace >= 0 {
		pathToken = pathToken[:whitespace]
	}
	fragment := ""
	if hash := strings.Index(pathToken, "#"); hash >= 0 {
		pathToken, fragment = pathToken[:hash], pathToken[hash:]
	}
	if blobPrefix != "" && strings.HasPrefix(pathToken, blobPrefix) {
		repositoryPath := strings.TrimPrefix(pathToken, blobPrefix)
		if repositoryPath == "" {
			return LinkTarget{}, false
		}
		return LinkTarget{RepositoryPath: filepath.ToSlash(filepath.Clean(filepath.FromSlash(repositoryPath))), Fragment: fragment, Form: FormBlob}, true
	}
	if pathToken == "" || !strings.Contains(pathToken, "/") {
		return LinkTarget{}, false
	}
	resolved := filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(filepath.FromSlash(documentPath)), filepath.FromSlash(pathToken))))
	return LinkTarget{RepositoryPath: resolved, Fragment: fragment, Form: FormRelative}, true
}

// ScanLinks lists every resolvable link destination in contents, in byte order.
func ScanLinks(contents []byte, documentPath, blobPrefix string) []Link {
	var links []Link
	searchOffset := 0
	for {
		openingRelative := bytes.Index(contents[searchOffset:], []byte("]("))
		if openingRelative < 0 {
			break
		}
		targetStart := searchOffset + openingRelative + 2
		closingRelative := bytes.IndexByte(contents[targetStart:], ')')
		if closingRelative < 0 {
			break
		}
		rawTarget := string(contents[targetStart : targetStart+closingRelative])
		if target, resolved := ResolveTarget(rawTarget, documentPath, blobPrefix); resolved {
			tokenLength := len(rawTarget)
			if whitespace := strings.IndexAny(rawTarget, " \t"); whitespace >= 0 {
				tokenLength = whitespace
			}
			links = append(links, Link{Start: targetStart, End: targetStart + tokenLength, LinkTarget: target})
		}
		searchOffset = targetStart + closingRelative + 1
	}
	return links
}

// RewriteTargets repoints every link whose repository path is a key of moveMap and
// returns the new bytes with the number of links rewritten. A link keeps its form: a
// relative link is recomputed from documentPath's folder, a blob link keeps blobPrefix.
// A destination with its own "#fragment" (retire's lookup anchors) replaces the link's
// fragment; otherwise the link keeps its own.
func RewriteTargets(contents []byte, documentPath string, moveMap map[string]string, blobPrefix string) ([]byte, int) {
	var updated []byte
	copiedUpTo, replacements := 0, 0
	for _, link := range ScanLinks(contents, documentPath, blobPrefix) {
		destination, moved := moveMap[link.RepositoryPath]
		if !moved {
			continue
		}
		destinationPath, destinationFragment, hasFragment := strings.Cut(destination, "#")
		fragment := link.Fragment
		if hasFragment {
			fragment = "#" + destinationFragment
		}
		replacement := blobPrefix + destinationPath
		if link.Form == FormRelative {
			relativeDestination, err := filepath.Rel(filepath.Dir(filepath.FromSlash(documentPath)), filepath.FromSlash(destinationPath))
			if err != nil {
				continue
			}
			replacement = filepath.ToSlash(relativeDestination)
		}
		updated = append(append(append(updated, contents[copiedUpTo:link.Start]...), replacement...), fragment...)
		copiedUpTo = link.End
		replacements++
	}
	if replacements == 0 {
		return append([]byte(nil), contents...), 0
	}
	return append(updated, contents[copiedUpTo:]...), replacements
}

// BlobPrefixFromOrigin returns "https://github.com/<owner>/<repo>/blob/main/" for a
// repository whose origin remote is a GitHub URL, in https or ssh form with or without
// ".git". No origin, or any other host, gives "": only relative links are first-party
// then, so a consumer project never rewrites links that name the upstream repository.
func BlobPrefixFromOrigin(ctx context.Context, repositoryRoot string) string {
	output, err := exec.CommandContext(ctx, "git", "-C", repositoryRoot, "remote", "get-url", "origin").Output()
	if err != nil {
		return ""
	}
	remote := strings.TrimSpace(string(output))
	var slug string
	switch {
	case strings.HasPrefix(remote, "https://github.com/"):
		slug = strings.TrimPrefix(remote, "https://github.com/")
	case strings.HasPrefix(remote, "git@github.com:"):
		slug = strings.TrimPrefix(remote, "git@github.com:")
	default:
		return ""
	}
	slug = strings.TrimSuffix(strings.TrimSuffix(slug, "/"), ".git")
	owner, repository, found := strings.Cut(slug, "/")
	if !found || owner == "" || repository == "" || strings.Contains(repository, "/") {
		return ""
	}
	return "https://github.com/" + owner + "/" + repository + "/blob/main/"
}
