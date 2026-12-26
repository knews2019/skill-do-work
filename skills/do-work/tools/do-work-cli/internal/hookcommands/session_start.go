package hookcommands

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/corehelpers"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/doctor"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// The agent tool sends the hook input at once. A terminal or an open pipe may never send any,
// so the hook stops waiting after this time.
const sessionInputDeadline = time.Second

const handoffCompactionThreshold = 3

var hookClock = func() time.Time { return time.Now().UTC() }

type sessionStartEvent struct {
	Source         string `json:"source"`
	TranscriptPath string `json:"transcript_path"`
}

func handleSessionStart(executionContext commandruntime.ExecutionContext, arguments []string, input io.Reader) resultmodel.CommandResult {
	skillRoot := ""
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		if argument == "--skill-root" && index+1 < len(arguments) {
			index++
			skillRoot = arguments[index]
			continue
		}
		if strings.HasPrefix(argument, "--skill-root=") && strings.TrimPrefix(argument, "--skill-root=") != "" {
			skillRoot = strings.TrimPrefix(argument, "--skill-root=")
			continue
		}
		return usageResult(CommandSessionStart, "session-start requires --skill-root <installed-core-root>")
	}
	if skillRoot == "" {
		return usageResult(CommandSessionStart, "session-start requires --skill-root <installed-core-root>")
	}

	var output strings.Builder
	fmt.Fprintf(&output, "do-work v%s loaded. %d pending REQ(s). Say 'do-work help' for commands.\n",
		installedVersion(skillRoot), directQueueCount(executionContext.RepositoryRoot))
	cleanup := corehelpers.CleanupReservations(executionContext.RepositoryRoot)
	operations := []resultmodel.CommandResult{cleanup}
	if len(cleanup.Changes) > 0 {
		fmt.Fprintf(&output, "do-work: removed %d stale REQ reservation marker(s) from do-work/.req-reservations/ — stage and commit the deletion(s).\n", len(cleanup.Changes))
	}

	snapshot, discoveryError := repositorymodel.DiscoverRepository(executionContext.RepositoryRoot)
	if discoveryError == nil {
		finalizationTailFindings := doctor.FinalizationTailFindings(context.Background(), snapshot)
		if len(finalizationTailFindings) > 0 {
			operations = append(operations, resultmodel.CommandResult{Outcome: resultmodel.OutcomeFindings, Findings: finalizationTailFindings})
			for _, finding := range finalizationTailFindings {
				if len(finding.AffectedIDs) == 0 {
					continue
				}
				requestID := finding.AffectedIDs[0]
				if finding.Code == "ARCHIVED-WITHOUT-COMMIT" {
					fmt.Fprintf(&output, "do-work: %s has no recorded commit. Check Git history and verify the hash manually.\n", requestID)
				} else {
					fmt.Fprintf(&output, "do-work: unfinished finalization for %s — 'do-work run' resumes it; 'do-work run-with-recovery' if this checkout is the only writer.\n", requestID)
				}
				break
			}
		}
		plans, planFindings := doctor.BuildTimestampPlanForScope(context.Background(), snapshot, hookClock(), doctor.TimestampScopeActive)
		operations = append(operations, resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: planFindings})
		repair := doctor.ApplyUncommittedTimestampPlans(snapshot, plans)
		operations = append(operations, repair)
		applied := map[string]int{}
		for _, change := range repair.Changes {
			applied[change.Path]++
		}
		repairCount := 0
		for _, plan := range plans {
			remaining := applied[plan.RelativePath]
			for _, change := range plan.Changes {
				if remaining == 0 {
					break
				}
				fmt.Fprintf(&output, "do-work: repaired %s %s: %s -> %s (%s)\n", plan.RelativePath, change.FieldName, change.OldValue, change.NewValue, change.Source)
				remaining--
				repairCount++
			}
		}
		for _, finding := range repair.Findings {
			if len(finding.AffectedPaths) > 0 && len(finding.Evidence) > 0 {
				fmt.Fprintf(&output, "do-work: FAILED to repair %s — %s\n", finding.AffectedPaths[0], finding.Evidence[0])
			}
		}
		if repairCount > 0 {
			fmt.Fprintf(&output, "do-work: repaired %d detectably wrong timestamp(s) — review and commit the correction(s) with the next housekeeping commit.\n", repairCount)
		}
	}
	output.WriteString(sessionHandoffLine(input))
	return protocolResult(output.String(), operations...)
}

// sessionHandoffLine addresses the agent, because the hook output reaches the agent and not the
// user. It returns "" unless the session just restarted after a compaction and its
// transcript gives a reliable count.
func sessionHandoffLine(input io.Reader) string {
	event := readSessionStartEvent(input)
	if event.Source != "compact" {
		return ""
	}
	recordCount, err := countCompactionRecords(event.TranscriptPath)
	if err != nil {
		return ""
	}

	// Claude Code writes the record of the newest compaction only after this hook: measured
	// with 2.1.358, the hook after compaction 3 found 2 records on disk.
	compactionCount := recordCount + 1
	if compactionCount < handoffCompactionThreshold {
		return ""
	}
	return fmt.Sprintf("do-work: tell the user in your next reply: the history of this session has been shortened %d times. To continue in a fresh session, the user can say 'session-handoff'.\n", compactionCount)
}

func readSessionStartEvent(input io.Reader) sessionStartEvent {
	receivedEvent := make(chan sessionStartEvent, 1)
	go func() {
		var event sessionStartEvent
		if json.NewDecoder(input).Decode(&event) != nil {
			event = sessionStartEvent{}
		}
		receivedEvent <- event
	}()

	select {
	case event := <-receivedEvent:
		return event
	case <-time.After(sessionInputDeadline):
		return sessionStartEvent{}
	}
}

func countCompactionRecords(transcriptPath string) (int, error) {
	transcript, err := os.Open(transcriptPath)
	if err != nil {
		return 0, err
	}
	defer transcript.Close()

	recordCount := 0
	scanner := bufio.NewScanner(transcript)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		// Transcripts reach 24 MB, so only lines with the marker text are parsed.
		if !bytes.Contains(scanner.Bytes(), []byte("compact_boundary")) {
			continue
		}
		var record struct {
			Type    string `json:"type"`
			Subtype string `json:"subtype"`
		}
		if json.Unmarshal(scanner.Bytes(), &record) == nil && record.Type == "system" && record.Subtype == "compact_boundary" {
			recordCount++
		}
	}
	return recordCount, scanner.Err()
}

func installedVersion(skillRoot string) string {
	contents, err := os.ReadFile(filepath.Join(skillRoot, "actions", "version.md"))
	if err != nil {
		return "unknown"
	}
	versions := []string{}
	for _, line := range strings.Split(string(contents), "\n") {
		const prefix = "**Current version**:"
		if strings.HasPrefix(line, prefix) {
			versions = append(versions, strings.TrimLeftFunc(line[len(prefix):], unicode.IsSpace))
		}
	}
	if len(versions) == 0 {
		return "unknown"
	}
	return strings.Join(versions, "\n")
}

func directQueueCount(repositoryRoot string) int {
	queueRoot := filepath.Join(repositoryRoot, "do-work", "queue")
	info, err := os.Lstat(queueRoot)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return 0
	}
	entries, err := os.ReadDir(queueRoot)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if matched, _ := filepath.Match("REQ-*.md", entry.Name()); matched {
			count++
		}
	}
	return count
}
