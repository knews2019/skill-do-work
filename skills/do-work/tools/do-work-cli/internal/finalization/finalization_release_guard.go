package finalization

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/releaseownership"
)

// A release is a change to shipped files, and the converse held four times in one run:
// 0.305.17, .21, .22 and .23 bumped the version for changes under _dev/tests alone.
// Nothing refused them because the finalizer checked the release payload and never the
// implementation. This is that check.
//
// What ships is keyed on the declaration, not on a list: every module source
// suite/modules.tsv names, whether or not that module carries its own VERSION (the
// board, knowledge and toolbox packages install by the same route as the core and
// ride its version), plus the declaration's own directory. A repository that declares
// no versioned module is a consumer project, whose releases are its own package's
// business, and is not guarded.
func releaseShippedChangeError(repositoryRoot string, manifest Manifest) error {
	tracked, err := enumerateTrackedReleasePaths(repositoryRoot)
	if err != nil {
		return fmt.Errorf("RELEASE-SHIPPED-CHANGE-UNVERIFIABLE: enumerate tracked paths: %w", err)
	}
	trackedSet := map[string]bool{}
	for _, path := range tracked {
		trackedSet[filepath.ToSlash(filepath.Clean(path))] = true
	}
	shippedSources, err := releaseownership.DeclaredModuleSources(trackedSet, headReleaseImage(repositoryRoot))
	if err != nil {
		return fmt.Errorf("RELEASE-SHIPPED-CHANGE-UNVERIFIABLE: %w", err)
	}
	if !slices.ContainsFunc(shippedSources, func(source string) bool { return trackedSet[source+"/VERSION"] }) {
		return nil
	}
	roots := shippedSources
	if !slices.Contains(roots, "suite") {
		roots = append(roots, "suite")
	}
	sort.Strings(roots)

	for _, implementation := range releaseJudgedImplementations(manifest) {
		implementationPaths, err := implementationPathsForRelease(repositoryRoot, implementation)
		if err != nil {
			return fmt.Errorf("RELEASE-SHIPPED-CHANGE-UNVERIFIABLE: %w", err)
		}
		for _, path := range implementationPaths {
			// The whole file counts, so a dependency-only edit in a shipped
			// package.json is metadata too.
			if releaseownership.IsReleaseMetadataPath(path) {
				continue
			}
			for _, root := range roots {
				if path == root || strings.HasPrefix(path, root+"/") {
					return nil
				}
			}
		}
	}
	return fmt.Errorf("RELEASE-WITHOUT-SHIPPED-CHANGE: the implementation changes no path under a shipped root (%s) other than release metadata; a maintainer-only change is not a release, so finalize without release_manifest_path; if the REQ reached main in more than one merge, name its earlier merges in earlier_merge_hashes", strings.Join(roots, ", "))
}

// releaseJudgedImplementations splits a supplied_commit manifest into one
// single-commit manifest per implementation commit: the REQ's earlier merges,
// oldest first, then the supplied hash. The guard reads each by its own
// first-parent diff, so other work that landed between the merges never counts,
// as a plain <first-base>..<last> range would count it. primary_commit provenance
// has only its pending change.
func releaseJudgedImplementations(manifest Manifest) []Manifest {
	judged := []Manifest{}
	if manifest.ProvenanceMode == ProvenanceSuppliedCommit {
		for _, hash := range manifest.EarlierMergeHashes {
			earlier := manifest
			earlier.ImplementationHash = hash
			earlier.EarlierMergeHashes = nil
			judged = append(judged, earlier)
		}
	}
	last := manifest
	last.EarlierMergeHashes = nil
	return append(judged, last)
}

// implementationPathsForRelease lists what one implementation changed; the guard
// calls it once per manifest from releaseJudgedImplementations, and it never reads
// earlier_merge_hashes itself. Under supplied_commit provenance that is
// implementation_hash's first-parent diff: for a merge, what the merge brought in;
// for a plain commit, its own change. Under primary_commit provenance the
// finalization commit is the implementation, and its pending changes must also
// belong to the manifest's commit_paths allowlist.
func implementationPathsForRelease(repositoryRoot string, manifest Manifest) ([]string, error) {
	if manifest.ProvenanceMode != ProvenanceSuppliedCommit {
		allowed := map[string]bool{}
		for _, path := range manifest.CommitPaths {
			allowed[filepath.ToSlash(filepath.Clean(path))] = true
		}
		paths := []string{}
		for _, arguments := range [][]string{
			{"diff", "--name-only", "--no-renames", "-z", "HEAD", "--"},
			{"ls-files", "--others", "--exclude-standard", "-z", "--"},
		} {
			output, err := exec.Command("git", append([]string{"-C", repositoryRoot}, arguments...)...).Output()
			if err != nil {
				return nil, fmt.Errorf("list pending implementation changes: %w", err)
			}
			for _, path := range strings.Split(string(output), "\x00") {
				if allowed[path] {
					paths = append(paths, path)
				}
			}
		}
		return paths, nil
	}
	hash := manifest.ImplementationHash
	arguments := []string{"-C", repositoryRoot, "diff-tree", "--no-commit-id", "--name-only", "-z", "-r", "--root"}
	if err := exec.Command("git", "-C", repositoryRoot, "rev-parse", "--verify", "--quiet", hash+"^1").Run(); err == nil {
		arguments = append(arguments, hash+"^1", hash)
	} else {
		arguments = append(arguments, hash)
	}
	output, err := exec.Command("git", arguments...).Output()
	if err != nil {
		return nil, fmt.Errorf("list implementation paths of %s: %w", hash, err)
	}
	paths := []string{}
	for _, path := range strings.Split(string(output), "\x00") {
		if path != "" {
			paths = append(paths, path)
		}
	}
	return paths, nil
}
