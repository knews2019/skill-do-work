package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// currentVersionLinePrefix marks the version line `verify` compares with the changelog.
// do-work keeps its version inside an action file rather than a dedicated data file.
const currentVersionLinePrefix = "**Current version**: "

// defaultVersionFileRelativePath is where a checkout from before the four-skill split
// keeps its version line.
const defaultVersionFileRelativePath = "actions/version.md"

// suiteVersionFileRelativePath is where the same line lives since the split: the core
// package became a subdirectory while the release CHANGELOG.md stayed at the root.
const suiteVersionFileRelativePath = "skills/do-work/actions/version.md"

// semanticVersionPattern matches a bare X.Y.Z. Pre-release and build metadata are
// deliberately unsupported: do-work versions are plain triples, and quietly
// accepting 1.2.3-rc1 would mean quietly deciding how to bump it.
var semanticVersionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

// changelogEntryHeadingPattern matches the house entry key:
//
//	## X.Y.Z — Short Descriptive Title (YYYY-MM-DD)
//
// The em dash is the house separator; a hyphen is accepted too so an entry typed
// with the wrong dash is still read rather than silently ignored (ignoring it
// would make the newest-entry probe compare against the wrong entry).
var changelogEntryHeadingPattern = regexp.MustCompile(`^##\s+(\d+\.\d+\.\d+)\s*[—-]\s*(.+?)\s*\((\d{4}-\d{2}-\d{2})\)\s*$`)

// ChangelogEntry is one parsed house-format changelog heading, newest first in
// the slice readChangelogEntries returns.
type ChangelogEntry struct {
	Version string
	Title   string
	Date    string
}

// resolveReleaseProbeVersionFilePath finds the version file the READ-ONLY release probes
// should compare against, and reports whether this repo root is a suite checkout at all.
//
// Two known locations, tried in order — the pre-split root path first so nothing that
// already worked changes, then the modular suite path. Existence is the whole test: the
// REQ's constraint is that detecting "not a suite checkout" must not become its own
// inference engine, and it does not need to be, because these are the only two layouts the
// suite has ever had.
//
// Neither present means this root is not a suite checkout — a consumer install, where the
// root CHANGELOG.md belongs to the consumer and the release ritual being probed is not
// theirs. That is reported as NOT APPLICABLE rather than skipped: a skipped probe is an
// unverified invariant someone should act on, and there is nothing here to act on.
// Deliberately NOT a walk up to a vendored suite root — see the REQ-282 constraint and
// docs/decisions/records/adr-019-four-skill-suite-contract.md, which already assigns install
// integrity to the updater.
func resolveReleaseProbeVersionFilePath(repoRoot string) (versionFilePath string, isSuiteCheckout bool) {
	for _, relativePath := range []string{defaultVersionFileRelativePath, suiteVersionFileRelativePath} {
		candidatePath := filepath.Join(repoRoot, relativePath)
		if fileInfo, statError := os.Stat(candidatePath); statError == nil && !fileInfo.IsDir() {
			return candidatePath, true
		}
	}
	return "", false
}

// readCurrentVersion returns the X.Y.Z on the file's `**Current version**: `
// line. A missing file, or a file with no such line, is an error, never a
// guessed-at default.
func readCurrentVersion(versionFilePath string) (string, error) {
	fileBytes, readError := os.ReadFile(versionFilePath)
	if readError != nil {
		return "", fmt.Errorf("no version file readable at %s: %w", versionFilePath, readError)
	}
	for _, line := range strings.Split(string(fileBytes), "\n") {
		trimmedLine := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmedLine, currentVersionLinePrefix) {
			continue
		}
		versionText := strings.TrimSpace(strings.TrimPrefix(trimmedLine, currentVersionLinePrefix))
		if !semanticVersionPattern.MatchString(versionText) {
			return "", fmt.Errorf("%s carries a %q line but %q is not an X.Y.Z version",
				versionFilePath, strings.TrimSuffix(currentVersionLinePrefix, " "), versionText)
		}
		return versionText, nil
	}
	return "", fmt.Errorf("%s has no %q line",
		versionFilePath, strings.TrimSuffix(currentVersionLinePrefix, " "))
}

// readChangelogEntries parses every house-format entry heading in a CHANGELOG.md,
// in file order (newest first, per the house convention). A repo whose changelog
// follows a different convention yields no entries and no error — the caller
// decides what to do with that, which is how the release probes skip instead of
// inventing findings (actions/work-reference.md → Changelog Entry Procedure's
// precedence check: match the existing format, never impose the house one).
func readChangelogEntries(changelogPath string) ([]ChangelogEntry, error) {
	fileBytes, readError := os.ReadFile(changelogPath)
	if readError != nil {
		return nil, readError
	}
	var entries []ChangelogEntry
	for _, line := range strings.Split(string(fileBytes), "\n") {
		match := changelogEntryHeadingPattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		entries = append(entries, ChangelogEntry{
			Version: match[1],
			Title:   strings.TrimSpace(match[2]),
			Date:    match[3],
		})
	}
	return entries, nil
}

// compareSemanticVersions returns 1, 0, or -1 for left >, ==, or < right,
// comparing component by component as numbers. String comparison would order
// 0.100.0 below 0.99.0, which is the mistake this exists to avoid.
func compareSemanticVersions(leftVersion string, rightVersion string) (int, error) {
	leftMatch := semanticVersionPattern.FindStringSubmatch(strings.TrimSpace(leftVersion))
	rightMatch := semanticVersionPattern.FindStringSubmatch(strings.TrimSpace(rightVersion))
	if leftMatch == nil {
		return 0, fmt.Errorf("%q is not an X.Y.Z version", leftVersion)
	}
	if rightMatch == nil {
		return 0, fmt.Errorf("%q is not an X.Y.Z version", rightVersion)
	}
	for componentIndex := 1; componentIndex <= 3; componentIndex++ {
		leftComponent, _ := strconv.Atoi(leftMatch[componentIndex])
		rightComponent, _ := strconv.Atoi(rightMatch[componentIndex])
		if leftComponent > rightComponent {
			return 1, nil
		}
		if leftComponent < rightComponent {
			return -1, nil
		}
	}
	return 0, nil
}
