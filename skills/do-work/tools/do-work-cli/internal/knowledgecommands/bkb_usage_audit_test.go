package knowledgecommands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestBKBUsageAuditUsesExactFourteenAndThirtyDayBoundaries(t *testing.T) {
	root := t.TempDir()
	writeRepositoryFixture(t, root, "usage-ledger.jsonl", strings.Join([]string{
		`{"ts":"2026-08-18T12:00:00Z","event":"ingest"}`,
		`{"ts":"2026-08-18T12:00:00Z","event":"query"}`,
		`{"ts":"2026-08-18T12:00:00Z","event":"hit_cited"}`,
		`{"ts":"2026-08-18T11:59:59Z","event":"hit_cited"}`,
	}, "\n")+"\n")
	now := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	stats := collectLedgerStats(filepath.Join(root, "usage-ledger.jsonl"), now)
	if stats.events14 != 3 || stats.hitCited14 != 1 {
		t.Fatalf("14-day stats = events:%d cited:%d", stats.events14, stats.hitCited14)
	}
	if classification := classifyUsage(stats.newest, stats.events14, stats.hitCited14, now, false); classification != "Active" {
		t.Fatalf("classification = %s", classification)
	}
	if classification := classifyUsage(now.AddDate(0, 0, -30), 0, 0, now, false); classification != "Idle" {
		t.Fatalf("exact 30-day classification = %s", classification)
	}
	if classification := classifyUsage(now.AddDate(0, 0, -30).Add(-time.Second), 0, 0, now, false); classification != "Stale" {
		t.Fatalf("older than 30-day classification = %s", classification)
	}
}

func TestBKBUsageAuditCoversDiscoveryHistoryInboundLedgerAndReadOnlyParity(t *testing.T) {
	root := t.TempDir()
	runGitFixture(t, root, "init")
	runGitFixture(t, root, "config", "user.email", "fixture@example.com")
	runGitFixture(t, root, "config", "user.name", "BKB Fixture")
	writeRepositoryFixture(t, root, "kb/wiki/_master_index.md", "Total articles: 1 | Topic clusters: 0\n")
	writeRepositoryFixture(t, root, "kb/wiki/log.md", "2026-08-31 | garden | maintained\n")
	writeRepositoryFixture(t, root, "kb/wiki/concepts/alpha.md", "# Alpha\n")
	writeRepositoryFixture(t, root, "kb/raw/inbox/source.md", "raw\n")
	writeRepositoryFixture(t, root, "kb/usage-ledger.jsonl", strings.Join([]string{
		`{"ts":"2026-08-31T09:00:00Z","event":"query"}`,
		`{"ts":"2026-08-31T10:00:00Z","event":"query"}`,
		`{"ts":"2026-08-31T11:00:00Z","event":"hit_cited"}`,
		`not-json`,
	}, "\n")+"\n")
	writeRepositoryFixture(t, root, "docs/reference.md", "See kb/wiki/concepts/alpha.md and [[alpha]].\n")
	if err := os.MkdirAll(filepath.Join(root, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGitFixture(t, root, "add", ".")
	runGitFixture(t, root, "commit", "-m", "BKB history")
	previous := nowUTC
	nowUTC = func() time.Time { return time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { nowUTC = previous })
	before := treeDigest(t, filepath.Join(root, "kb"))
	classification, evidence := auditBKBUsage(root, filepath.Join(root, "kb"), "kb")
	if classification != "Active" {
		t.Fatalf("classification=%s evidence=%s", classification, evidence)
	}
	for _, required := range []string{"wiki_pages=3", "raw_inbox=1", "git_commits=1", "git_authors=1", "authors=BKB Fixture", "inbound_refs=1", "retrievals_28d=2", "hit_cited_28d=1", "malformed_ledger=1", "fairness=git_and_log_cover_pre_ledger"} {
		if !strings.Contains(evidence, required) {
			t.Fatalf("audit evidence missing %q: %s", required, evidence)
		}
	}
	contexts := []struct {
		root string
		args []string
	}{
		{root, nil},
		{root, []string{"--kb", "./kb"}},
		{root, []string{"--kb", filepath.Join(root, "kb")}},
		{filepath.Join(root, "subdir"), []string{"--kb", "../kb"}},
	}
	for _, fixture := range contexts {
		result := handleBKBUsageAudit(commandruntime.ExecutionContext{RepositoryRoot: fixture.root}, fixture.args)
		if result.Outcome != resultmodel.OutcomeSuccess || !resultHasFindingCode(result, "BKB-USAGE-AUDIT") {
			t.Fatalf("discovery root=%q args=%v result=%#v", fixture.root, fixture.args, result)
		}
		textOutput, _ := resultmodel.RenderResult(result, resultmodel.FormatText)
		jsonOutput, _ := resultmodel.RenderResult(result, resultmodel.FormatJSON)
		if !strings.Contains(string(textOutput), "classification=Active") || !strings.Contains(string(jsonOutput), "classification=Active") {
			t.Fatalf("text/json classification parity failed: text=%s json=%s", textOutput, jsonOutput)
		}
	}
	if after := treeDigest(t, filepath.Join(root, "kb")); after != before {
		t.Fatal("BKB usage audit changed bytes")
	}
}
