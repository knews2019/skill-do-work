package knowledgecommands

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func handleBKBUsageAudit(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	options, err := parseBKBOptions(arguments, false)
	if err != nil {
		return usageResult(CommandBKBUsageAudit, err)
	}
	severity, evidence := resultmodel.SeverityWarning, "bkb classification=Absent"
	kbAbsolute, kbRelative, locateError := locateKnowledgeBase(executionContext.RepositoryRoot, options.target)
	if locateError == nil {
		classification, probes := auditBKBUsage(executionContext.RepositoryRoot, kbAbsolute, kbRelative)
		severity, evidence = resultmodel.SeverityInfo, "bkb classification="+classification+" "+probes+"; missing pre-ledger events are not evidence of disuse"
	}
	finding := scanFinding(CommandBKBUsageAudit, kbRelative, "BKB-USAGE-AUDIT", severity, []string{kbRelative}, evidence, resultmodel.FixabilityManual, "the action owns the recommendation")
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: []resultmodel.CommandFinding{finding}}
}

func auditBKBUsage(repositoryRoot, kbAbsolute, kbRelative string) (string, string) {
	now := nowUTC()
	ledger := collectLedgerStats(filepath.Join(kbAbsolute, "usage-ledger.jsonl"), now)
	wikiPages := 0
	_ = filepath.WalkDir(filepath.Join(kbAbsolute, "wiki"), func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			wikiPages++
		}
		return nil
	})
	rawInbox := 0
	if entries, err := os.ReadDir(filepath.Join(kbAbsolute, "raw", "inbox")); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				rawInbox++
			}
		}
	}
	gitCount := 0
	gitNewest := time.Time{}
	command := exec.Command("git", "-C", repositoryRoot, "log", "--format=%cI", "--", kbRelative)
	if output, err := command.Output(); err == nil {
		lines := strings.Fields(string(output))
		gitCount = len(lines)
		if len(lines) > 0 {
			gitNewest, _ = time.Parse(time.RFC3339, lines[0])
		}
	}
	authors := []string{}
	if output, err := exec.Command("git", "-C", repositoryRoot, "log", "--format=%an", "--", kbRelative).Output(); err == nil {
		seen := map[string]bool{}
		for _, author := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			if author != "" && !seen[author] {
				seen[author] = true
				authors = append(authors, author)
			}
		}
		sort.Strings(authors)
	}
	logNewest := time.Time{}
	log30, log90 := 0, 0
	if logBytes, err := os.ReadFile(filepath.Join(kbAbsolute, "wiki", "log.md")); err == nil {
		for _, match := range datePattern.FindAllString(string(logBytes), -1) {
			if date, parseErr := time.Parse("2006-01-02", match); parseErr == nil {
				if date.After(logNewest) {
					logNewest = date
				}
				if !date.Before(now.AddDate(0, 0, -30)) {
					log30++
				}
				if !date.Before(now.AddDate(0, 0, -90)) {
					log90++
				}
			}
		}
	}
	inbound := countBKBInboundReferences(repositoryRoot, kbAbsolute)
	activityNewest := ledger.newest
	if gitNewest.After(activityNewest) {
		activityNewest = gitNewest
	}
	if logNewest.After(activityNewest) {
		activityNewest = logNewest
	}
	preLedgerRecent := !gitNewest.IsZero() && !gitNewest.Before(now.AddDate(0, 0, -14)) || !logNewest.IsZero() && !logNewest.Before(now.AddDate(0, 0, -14))
	classification := classifyUsage(activityNewest, ledger.events14, ledger.hitCited14, now, preLedgerRecent)
	rate := 0.0
	if ledger.retrievals28 > 0 {
		rate = float64(ledger.hitCited28) / float64(ledger.retrievals28)
	}
	return classification, fmt.Sprintf("wiki_pages=%d raw_inbox=%d git_commits=%d git_authors=%d authors=%s git_newest=%s log_30d=%d log_90d=%d log_newest=%s inbound_refs=%d weeks=%s retrievals_28d=%d hit_cited_28d=%d hit_cited_rate=%.2f non_automatic_14d=%d hit_cited_14d=%d ledger_first=%s ledger_newest=%s malformed_ledger=%d ledger_committed=true fairness=git_and_log_cover_pre_ledger",
		wikiPages, rawInbox, gitCount, len(authors), strings.Join(authors, ","), displayUsageTime(gitNewest), log30, log90, displayUsageTime(logNewest), inbound, formatLedgerWeeks(ledger.weeks), ledger.retrievals28, ledger.hitCited28, rate, ledger.events14, ledger.hitCited14, displayUsageTime(ledger.first), displayUsageTime(ledger.newest), ledger.malformed)
}

// ledgerStats summarizes the usage-ledger.jsonl that the bkb query and ingest
// steps append to (schema: the bkb action).
type ledgerStats struct {
	events14, hitCited14, retrievals28, hitCited28, malformed int
	first, newest                                             time.Time
	weeks                                                     [4]map[string]int
}

func collectLedgerStats(path string, now time.Time) ledgerStats {
	data, _ := os.ReadFile(path)
	stats := ledgerStats{}
	for index := range stats.weeks {
		stats.weeks[index] = map[string]int{}
	}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		var entry map[string]any
		if json.Unmarshal(scanner.Bytes(), &entry) != nil {
			stats.malformed++
			continue
		}
		stampText, _ := entry["ts"].(string)
		stamp, err := time.Parse(time.RFC3339, stampText)
		if err != nil {
			stats.malformed++
			continue
		}
		if stats.first.IsZero() || stamp.Before(stats.first) {
			stats.first = stamp
		}
		if stamp.After(stats.newest) {
			stats.newest = stamp
		}
		event, _ := entry["event"].(string)
		ageDays := int(now.Sub(stamp).Hours() / 24)
		if ageDays >= 0 && ageDays < 28 {
			bucketEvent := event
			if event != "query" && event != "ingest" && event != "hit_cited" {
				bucketEvent = "other"
			}
			stats.weeks[ageDays/7][bucketEvent]++
			if event == "query" {
				stats.retrievals28++
			}
			if event == "hit_cited" {
				stats.hitCited28++
			}
		}
		if !stamp.After(now) && !stamp.Before(now.AddDate(0, 0, -14)) {
			stats.events14++
			if event == "hit_cited" {
				stats.hitCited14++
			}
		}
	}
	return stats
}

func formatLedgerWeeks(weeks [4]map[string]int) string {
	parts := make([]string, 0, len(weeks))
	for index, bucket := range weeks {
		keys := make([]string, 0, len(bucket))
		for key := range bucket {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		values := make([]string, 0, len(keys))
		for _, key := range keys {
			values = append(values, fmt.Sprintf("%s:%d", key, bucket[key]))
		}
		parts = append(parts, fmt.Sprintf("w%d[%s]", index, strings.Join(values, ",")))
	}
	return strings.Join(parts, ";")
}

func classifyUsage(newest time.Time, events14, hitCited14 int, now time.Time, equivalentRecent bool) string {
	if newest.IsZero() || newest.Before(now.AddDate(0, 0, -30)) {
		return "Stale"
	}
	if events14 >= 3 && hitCited14 >= 1 || equivalentRecent {
		return "Active"
	}
	return "Idle"
}

func countBKBInboundReferences(repositoryRoot, kbRoot string) int {
	count := 0
	_ = filepath.WalkDir(repositoryRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if pathInside(kbRoot, path) || entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".md") {
			return nil
		}
		data, readError := os.ReadFile(path)
		if readError == nil && (strings.Contains(string(data), "wiki/") || strings.Contains(string(data), "[[")) {
			count++
		}
		return nil
	})
	return count
}

func pathInside(root, target string) bool {
	relative, err := filepath.Rel(root, target)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func displayUsageTime(value time.Time) string {
	if value.IsZero() {
		return "none"
	}
	return value.UTC().Format(time.RFC3339)
}
