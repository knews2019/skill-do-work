package cleanup

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestMetadataRepairLegacyCommandPreservesBodyAndPreviewsEvidence(t *testing.T) {
	root := cleanupRepository(t)
	source := "do-work/archive/legacy/REQ-834-member.md"
	original := "# Older request\r\n\r\nOriginal intent: retain every byte.\r\nCompleted for UR-228."
	writeCleanupFile(t, root, source, original)
	writeCleanupFile(t, root, "do-work/archive/UR-228/input.md", "---\nid: UR-228\n---\nOriginal input\n")
	writeCleanupFile(t, root, "history.md", "[member](do-work/archive/legacy/REQ-834-member.md)\n")
	commitCleanupFixture(t, root)
	input := writeMetadataInput(t, root, source, original, map[string]string{"id": "REQ-834", "status": "completed", "user_request": "UR-228", "completed_at": "2026-11-01"})
	indexBefore, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	preview := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--dry-run", "--metadata-repairs", input})
	if len(preview.Changes) == 0 || !strings.Contains(fmt.Sprint(preview), "completing commit") || !strings.Contains(fmt.Sprint(preview), "completed_at") {
		t.Fatalf("missing repair preview with fields and evidence: %#v", preview)
	}
	assertCleanupBytes(t, root, source, original)
	indexAfter, _ := os.ReadFile(filepath.Join(root, ".git", "index"))
	if string(indexAfter) != string(indexBefore) {
		t.Fatal("preview changed index")
	}
	applied := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--metadata-repairs", input, "--commit"})
	if applied.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("repair apply: %#v", applied)
	}
	target := "do-work/archive/UR-228/REQ-834-member.md"
	got, err := os.ReadFile(filepath.Join(root, target))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(got), original) || !strings.Contains(string(got), "completed_at: 2026-11-01\n") {
		t.Fatalf("repaired record lost original body or inferred date: %q", got)
	}
	if !strings.Contains(fmt.Sprint(applied), "completing commit") {
		t.Fatalf("apply lost evidence: %#v", applied)
	}
	assertCleanupBytes(t, root, "history.md", "[member](do-work/archive/UR-228/REQ-834-member.md)\n")
	if _, err := os.Stat(filepath.Join(root, source)); !os.IsNotExist(err) {
		t.Fatalf("source survived: %v", err)
	}
	if status := runCleanupGit(t, root, "status", "--porcelain"); status != "" {
		t.Fatalf("commit left dirt: %s", status)
	}
}

func writeMetadataInput(t *testing.T, root, path, original string, fields map[string]string) string {
	t.Helper()
	input := []map[string]any{{"path": path, "expected_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(original))), "fields": fields, "evidence": []string{"completing commit abc1234 on 2026-11-01; body identifies UR-228"}}}
	contents, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	inputPath := filepath.Join(t.TempDir(), "repair-input.json")
	if err := os.WriteFile(inputPath, contents, 0600); err != nil {
		t.Fatal(err)
	}
	return inputPath
}

func assertCleanupBytes(t *testing.T, root, path, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, path))
	if err != nil || string(got) != want {
		t.Fatalf("%s: bytes=%q error=%v; want %q", path, got, err, want)
	}
}

func TestMetadataRepairPreservesValidFieldsAndRejectsDamage(t *testing.T) {
	for _, test := range []struct {
		name, original string
		fields         map[string]string
		accepted       bool
	}{
		{"valid fields retained", "---\nid: REQ-834\nstatus: done # historical spelling\ncreated_at: '2020-01-02'\ncustom: keep\n---\nOriginal body\n", map[string]string{"completed_at": "2026-11-01"}, true},
		{"valid value conflict", cleanupRequest("REQ-834", "completed", ""), map[string]string{"status": "cancelled"}, false},
		{"valid date conflict", "---\nid: REQ-834\nstatus: completed\ncompleted_at: 2020-01-01\n---\nBody\n", map[string]string{"completed_at": "2026-11-01"}, false},
		{"blank file", " \n", map[string]string{"id": "REQ-834", "status": "completed"}, false},
		{"unclosed header", "---\nid: REQ-834\nBody\n", map[string]string{"completed_at": "2026-11-01"}, false},
		{"malformed header", "---\nid: REQ-834\nstatus: completed\nbroken line\n---\nBody\n", map[string]string{"completed_at": "2026-11-01"}, false},
		{"duplicate field", "---\nid: REQ-834\nstatus: pending\nstatus: completed\n---\nBody\n", map[string]string{"completed_at": "2026-11-01"}, false},
		{"header fragment", "id: REQ-834\nstatus: completed\n", map[string]string{"completed_at": "2026-11-01"}, false},
		{"blank body", "---\nid: REQ-834\nstatus: completed\n---\n", map[string]string{"completed_at": "2026-11-01"}, false},
		{"nonhistorical field", cleanupRequest("REQ-834", "completed", ""), map[string]string{"priority": "now"}, false},
		{"bad date", cleanupRequest("REQ-834", "completed", ""), map[string]string{"completed_at": "yesterday"}, false},
		{"noncanonical status", "# Original intent\n", map[string]string{"id": "REQ-834", "status": "done"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := cleanupRepository(t)
			source := "do-work/archive/legacy/REQ-834-member.md"
			writeCleanupFile(t, root, source, test.original)
			commitCleanupFixture(t, root)
			input := writeMetadataInput(t, root, source, test.original, test.fields)
			result := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--metadata-repairs", input})
			if !test.accepted {
				if len(result.Changes) > 0 || len(result.Findings) == 0 {
					t.Fatalf("unsafe repair accepted: %#v", result)
				}
				assertCleanupBytes(t, root, source, test.original)
				return
			}
			if result.Outcome != resultmodel.OutcomeSuccess {
				t.Fatalf("repair failed: %#v", result)
			}
			want := strings.Replace(test.original, "---\nOriginal body", "completed_at: 2026-11-01\n---\nOriginal body", 1)
			assertCleanupBytes(t, root, source, want)
		})
	}
}

func TestMetadataRepairOwnershipHoldsLeaveOriginalBytes(t *testing.T) {
	for _, condition := range []string{"held member", "held parent", "duplicate request alias", "duplicate parent alias", "request id mismatch", "parent id mismatch", "missing parent", "active parent", "destination collision", "dirty source", "dirty link", "stale input", "duplicate input", "escaping path"} {
		t.Run(condition, func(t *testing.T) {
			root := cleanupRepository(t)
			source := "do-work/archive/legacy/REQ-834-member.md"
			if condition == "held member" {
				source = "do-work/archive/hold/REQ-834-member.md"
			}
			original := cleanupRequest("REQ-834", "completed", "UR-228")
			parentPath := "do-work/archive/UR-228/input.md"
			if condition == "held parent" {
				parentPath = "do-work/archive/hold/UR-228/input.md"
			}
			if condition == "active parent" {
				parentPath = "do-work/user-requests/UR-228/input.md"
				writeCleanupFile(t, root, "do-work/queue/REQ-835-open.md", cleanupRequest("REQ-835", "pending", "UR-228"))
			}
			if condition != "missing parent" {
				writeCleanupFile(t, root, parentPath, "---\nid: UR-228\n---\nInput\n")
			}
			switch condition {
			case "duplicate request alias":
				writeCleanupFile(t, root, "do-work/archive/legacy/REQ-999-copy.md", cleanupRequest("REQ-0834", "completed", ""))
			case "duplicate parent alias":
				writeCleanupFile(t, root, "do-work/archive/UR-0228/input.md", "---\nid: UR-0228\n---\nDuplicate input\n")
			case "request id mismatch":
				original = cleanupRequest("REQ-999", "completed", "UR-228")
			case "parent id mismatch":
				writeCleanupFile(t, root, parentPath, "---\nid: UR-229\n---\nInput\n")
			case "destination collision":
				writeCleanupFile(t, root, "do-work/archive/UR-228/REQ-834-member.md", "occupied destination\n")
			}
			writeCleanupFile(t, root, source, original)
			writeCleanupFile(t, root, "history.md", "[member]("+source+")\n")
			commitCleanupFixture(t, root)
			input := writeMetadataInput(t, root, source, original, map[string]string{"completed_at": "2026-11-01"})
			if condition == "stale input" || condition == "dirty source" {
				original += "Changed body\n"
				writeCleanupFile(t, root, source, original)
				if condition == "stale input" {
					commitCleanupFixture(t, root)
				} else {
					input = writeMetadataInput(t, root, source, original, map[string]string{"completed_at": "2026-11-01"})
				}
			}
			if condition == "dirty link" {
				writeCleanupFile(t, root, "history.md", "changed [member]("+source+")\n")
			}
			if condition == "duplicate input" {
				contents, _ := os.ReadFile(input)
				var entries []any
				if err := json.Unmarshal(contents, &entries); err != nil {
					t.Fatal(err)
				}
				contents, _ = json.Marshal(append(entries, entries[0]))
				if err := os.WriteFile(input, contents, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if condition == "escaping path" {
				input = writeMetadataInput(t, root, "../outside.md", original, map[string]string{"completed_at": "2026-11-01"})
			}
			result := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--metadata-repairs", input})
			// Invalid paths cannot authorize edits anywhere. Other safe cleanup groups may still run.
			if condition == "escaping path" {
				if len(result.Findings) == 0 {
					t.Fatal("unsafe path was not reported")
				}
				return
			}
			assertCleanupBytes(t, root, source, original)
			if len(result.Changes) != 0 || len(result.Findings) == 0 {
				t.Fatalf("guard did not hold: %#v", result)
			}
		})
	}
}

func TestMetadataRepairArchivedInputPreservesVerbatimRequest(t *testing.T) {
	root := cleanupRepository(t)
	source := "do-work/archive/UR-228/input.md"
	original := "# Original user request\n\n> Keep this exactly.\n"
	writeCleanupFile(t, root, source, original)
	commitCleanupFixture(t, root)
	input := writeMetadataInput(t, root, source, original, map[string]string{"id": "UR-228", "created_at": "2026-10-01"})
	result := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--metadata-repairs", input})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("input repair: %#v", result)
	}
	got, _ := os.ReadFile(filepath.Join(root, source))
	if !strings.HasSuffix(string(got), original) {
		t.Fatalf("lost verbatim input: %q", got)
	}
}

func TestMetadataRepairRejectsMissingEvidenceAndInvalidInput(t *testing.T) {
	for _, condition := range []string{"no evidence", "empty evidence", "no fields", "unknown key", "trailing JSON", "missing input file", "empty input path", "restore combined"} {
		t.Run(condition, func(t *testing.T) {
			root := cleanupRepository(t)
			source := "do-work/archive/legacy/REQ-834-member.md"
			original := cleanupRequest("REQ-834", "completed", "")
			writeCleanupFile(t, root, source, original)
			commitCleanupFixture(t, root)
			input := writeMetadataInput(t, root, source, original, map[string]string{"completed_at": "2026-11-01"})
			contents, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}
			var entries []map[string]any
			if err := json.Unmarshal(contents, &entries); err != nil {
				t.Fatal(err)
			}
			switch condition {
			case "no evidence":
				delete(entries[0], "evidence")
			case "empty evidence":
				entries[0]["evidence"] = []string{" "}
			case "no fields":
				delete(entries[0], "fields")
			case "unknown key":
				entries[0]["automatic_guess"] = true
			}
			contents, err = json.Marshal(entries)
			if err != nil {
				t.Fatal(err)
			}
			if condition == "trailing JSON" {
				contents = append(contents, []byte(" []")...)
			}
			if err := os.WriteFile(input, contents, 0600); err != nil {
				t.Fatal(err)
			}
			if condition == "missing input file" {
				input += ".missing"
			}
			if condition == "empty input path" {
				input = ""
			}
			arguments := []string{"--metadata-repairs", input}
			if condition == "restore combined" {
				arguments = append(arguments, "--restore-blanked", source)
			}
			result := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, arguments)
			if len(result.Findings) == 0 || len(result.Changes) != 0 {
				t.Fatalf("invalid input accepted: %#v", result)
			}
			assertCleanupBytes(t, root, source, original)
		})
	}
}

func TestMetadataRepairMemberWaitsForParentRepair(t *testing.T) {
	root := cleanupRepository(t)
	memberPath := "do-work/archive/legacy/REQ-834-member.md"
	parentPath := "do-work/archive/UR-228/input.md"
	member := cleanupRequest("REQ-834", "completed", "UR-228")
	originalParent := "# Original parent\n\nExport request.\n"
	writeCleanupFile(t, root, memberPath, member)
	writeCleanupFile(t, root, parentPath, originalParent)
	commitCleanupFixture(t, root)
	changedParent := originalParent + "Uncommitted annotation\n"
	writeCleanupFile(t, root, parentPath, changedParent)
	input := writeMetadataInput(t, root, parentPath, changedParent, map[string]string{"id": "UR-228"})
	result := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--metadata-repairs", input})
	assertCleanupBytes(t, root, memberPath, member)
	assertCleanupBytes(t, root, parentPath, changedParent)
	if len(result.Changes) != 0 || len(result.Findings) == 0 {
		t.Fatalf("member moved without its required parent repair: %#v", result)
	}
}
