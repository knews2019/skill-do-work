package knowledgecommands

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// baselineValueTally counts the REQs that carry one prime_files or domain value.
type baselineValueTally struct {
	requestCount  int
	archivedCount int
	requestIDs    []string
}

// handleBaselineAreas is the mechanical half of `do-work-knowledge baseline areas`:
// it tallies the prime_files and domain values of every REQ under do-work/queue,
// do-work/working and do-work/archive, says which prime names still exist on disk
// and which REQs name each one, and lists the REQs that name no prime. Deciding
// which values form one feature area, and writing docs/product-requirements/areas.md,
// stays with the action.
func handleBaselineAreas(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	if len(arguments) > 0 {
		return usageResult(CommandBaselineAreas, fmt.Errorf("%s takes no arguments, got %q", CommandBaselineAreas, arguments[0]))
	}
	snapshot, discoveryError := repositorymodel.DiscoverRepository(executionContext.RepositoryRoot)
	if discoveryError != nil {
		return scanFailure(CommandBaselineAreas, ".", discoveryError)
	}
	primeTallies, domainTallies := map[string]*baselineValueTally{}, map[string]*baselineValueTally{}
	requestsWithoutPrime := []string{}
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.ParsedDocument == nil {
			continue
		}
		archived := requestFile.TreeSection == "archive"
		requestLabel := baselineRequestLabel(requestFile)
		// A name listed twice in one REQ still counts that REQ once.
		primeNames := []string{}
		seenPrimeNames := map[string]bool{}
		for _, primeName := range requestFile.TypedRecord.FieldEvidenceByName["prime_files"].ListValues {
			if primeName = strings.TrimSpace(primeName); primeName != "" && !seenPrimeNames[primeName] {
				seenPrimeNames[primeName] = true
				primeNames = append(primeNames, primeName)
			}
		}
		if len(primeNames) == 0 {
			requestsWithoutPrime = append(requestsWithoutPrime, requestLabel)
		}
		for _, primeName := range primeNames {
			countBaselineValue(primeTallies, primeName, archived, requestLabel)
		}
		// The typed domain defaults to "general" when the field is absent; tally only a written value.
		if _, written := requestFile.TypedRecord.FieldEvidenceByName["domain"]; written {
			if domainName := strings.TrimSpace(requestFile.TypedRecord.DomainValue); domainName != "" {
				countBaselineValue(domainTallies, domainName, archived, "")
			}
		}
	}

	findings := []resultmodel.CommandFinding{}
	for _, primeName := range sortedBaselineKeys(primeTallies) {
		tally := primeTallies[primeName]
		code, fileState := "BASELINE-PRIME-PRESENT", "the file exists"
		if !baselinePrimeExists(snapshot.RepositoryRoot, primeName) {
			code, fileState = "BASELINE-PRIME-MISSING", "no file at this path"
		}
		sort.Strings(tally.requestIDs)
		findings = append(findings, baselineFinding(code, []string{primeName}, tally.requestIDs,
			fmt.Sprintf("prime_files value named by %d REQs (%d archived); %s", tally.requestCount, tally.archivedCount, fileState)))
	}
	for _, domainName := range sortedBaselineKeys(domainTallies) {
		tally := domainTallies[domainName]
		findings = append(findings, baselineFinding("BASELINE-DOMAIN", nil, nil,
			fmt.Sprintf("domain %s is set on %d REQs (%d archived)", domainName, tally.requestCount, tally.archivedCount)))
	}
	if len(requestsWithoutPrime) > 0 {
		sort.Strings(requestsWithoutPrime)
		findings = append(findings, baselineFinding("BASELINE-REQ-WITHOUT-PRIME", nil, requestsWithoutPrime,
			fmt.Sprintf("%d REQs name no prime_files value; assign each one an area in the areas.md Request | Area table", len(requestsWithoutPrime))))
	}
	for _, damagedRecord := range snapshot.DamagedRecords {
		if damagedRecord.RecordKind != "REQ" {
			continue
		}
		findings = append(findings, baselineFinding("BASELINE-REQ-UNREADABLE", []string{"do-work/" + damagedRecord.RelativePath}, nil,
			"frontmatter did not parse, so this REQ is not in the tally: "+damagedRecord.ParseFailure))
	}
	sortFindings(findings)
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: findings}
}

// countBaselineValue adds one REQ to a value's tally; an empty requestLabel keeps no id.
func countBaselineValue(tallies map[string]*baselineValueTally, value string, archived bool, requestLabel string) {
	tally := tallies[value]
	if tally == nil {
		tally = &baselineValueTally{}
		tallies[value] = tally
	}
	tally.requestCount++
	if requestLabel != "" {
		tally.requestIDs = append(tally.requestIDs, requestLabel)
	}
	if archived {
		tally.archivedCount++
	}
}

func sortedBaselineKeys(tallies map[string]*baselineValueTally) []string {
	keys := make([]string, 0, len(tallies))
	for key := range tallies {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// baselineRequestLabel prefers the frontmatter id and falls back to the filename id.
func baselineRequestLabel(requestFile *repositorymodel.RequestFile) string {
	if requestFile.TypedRecord.RequestID != "" {
		return requestFile.TypedRecord.RequestID
	}
	if requestFile.FilenameID != "" {
		return requestFile.FilenameID
	}
	return "do-work/" + requestFile.RelativePath
}

// baselinePrimeExists reports whether a prime_files value names a regular file
// inside the repository. A value that escapes the repository counts as missing.
func baselinePrimeExists(repositoryRoot, primeName string) bool {
	cleanName := filepath.Clean(filepath.FromSlash(primeName))
	if filepath.IsAbs(cleanName) || cleanName == ".." || strings.HasPrefix(cleanName, ".."+string(filepath.Separator)) {
		return false
	}
	fileInfo, statError := os.Stat(filepath.Join(repositoryRoot, cleanName))
	return statError == nil && fileInfo.Mode().IsRegular()
}

func baselineFinding(code string, paths, requestIDs []string, evidence string) resultmodel.CommandFinding {
	finding := knowledgeFinding(CommandBaselineAreas, code, resultmodel.SeverityInfo, nil, evidence, resultmodel.FixabilityManual, "grouping values into feature areas is the action's judgment")
	finding.AffectedPaths = append([]string(nil), paths...)
	finding.AffectedIDs = append([]string(nil), requestIDs...)
	finding.NextJustRecipe = ""
	return finding
}
