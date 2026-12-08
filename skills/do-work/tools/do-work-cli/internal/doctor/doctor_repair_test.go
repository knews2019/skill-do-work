package doctor

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
)

func TestRepairTimestampsPreservesUnrelatedBytesCommentsCRLFAndMode(t *testing.T) {
	repositoryRoot := t.TempDir()
	initDoctorGit(t, repositoryRoot)
	relativePath := "do-work/archive/REQ-030-time.md"
	original := []byte("\xef\xbb\xbf---\r\nid: REQ-030\r\ncreated_at: 2099-01-01 00:00:00 # preserve\r\nunknown: 'keep me'\r\n---\r\nBody\r\n")
	writeDoctorFixture(t, repositoryRoot, relativePath, string(original))
	absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(relativePath))
	if err := os.Chmod(absolutePath, 0o640); err != nil {
		t.Fatal(err)
	}
	commitDoctorFixture(t, repositoryRoot, "fixture")
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plans, findings := BuildTimestampPlan(context.Background(), snapshot, time.Date(2026, 8, 30, 20, 0, 0, 0, time.UTC))
	if len(plans) != 1 || len(findings) != 1 || findings[0].Code != "TIMESTAMP-FUTURE" {
		t.Fatalf("plan=%#v findings=%#v", plans, findings)
	}
	result := ApplyTimestampPlan(context.Background(), snapshot, plans, RepairOptions{})
	if result.Outcome != "success" {
		t.Fatalf("repair result = %#v", result)
	}
	updated, err := os.ReadFile(absolutePath)
	if err != nil {
		t.Fatal(err)
	}
	want := bytes.Replace(original, []byte("2099-01-01 00:00:00"), []byte("2026-08-30T19:00:00Z"), 1)
	if !bytes.Equal(updated, want) {
		t.Fatalf("updated bytes = %q, want %q", updated, want)
	}
	info, err := os.Stat(absolutePath)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %v, err=%v", info.Mode().Perm(), err)
	}
}

func TestUncommittedTimestampApplyAcceptsDirtyPreimageAndRefusesRace(t *testing.T) {
	root := t.TempDir()
	relative := "do-work/queue/REQ-099.md"
	absolute := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	before := []byte("before\n")
	after := []byte("after\n")
	if err := os.WriteFile(absolute, before, 0o640); err != nil {
		t.Fatal(err)
	}
	snapshot := &repositorymodel.RepositorySnapshot{RepositoryRoot: root}
	plan := TimestampRepairPlan{RelativePath: relative, ExpectedBytes: before, UpdatedBytes: after, Changes: []TimestampFieldChange{{FieldName: "created_at", LineNumber: 2, OldValue: "old", NewValue: "new", Source: "file mtime"}}}
	result := ApplyUncommittedTimestampPlans(snapshot, []TimestampRepairPlan{plan})
	if result.Outcome != "success" || string(readDoctorFixture(t, absolute)) != "after\n" {
		t.Fatalf("result=%#v", result)
	}
	if err := os.WriteFile(absolute, []byte("raced\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	result = ApplyUncommittedTimestampPlans(snapshot, []TimestampRepairPlan{plan})
	if result.Outcome != "findings" || string(readDoctorFixture(t, absolute)) != "raced\n" {
		t.Fatalf("race result=%#v", result)
	}
}

func TestUncommittedTimestampPlanGuardCountsOnlyPlanDelta(t *testing.T) {
	root := t.TempDir()
	relative := "do-work/queue/REQ-100.md"
	absolute := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	before := []byte("created_at: old\npreexisting dirty line\n")
	after := []byte("created_at: new\npreexisting dirty line\n")
	if err := os.WriteFile(absolute, before, 0o640); err != nil {
		t.Fatal(err)
	}
	plan := TimestampRepairPlan{RelativePath: relative, ExpectedBytes: before, UpdatedBytes: after, Changes: []TimestampFieldChange{{FieldName: "created_at"}}}
	result := ApplyUncommittedTimestampPlans(&repositorymodel.RepositorySnapshot{RepositoryRoot: root}, []TimestampRepairPlan{plan})
	if result.Outcome != "success" || !bytes.Equal(readDoctorFixture(t, absolute), after) {
		t.Fatalf("dirty preimage was miscounted: %#v", result)
	}

	oversized := TimestampRepairPlan{
		RelativePath:  relative,
		ExpectedBytes: after,
		UpdatedBytes:  []byte("created_at: newest\nunrelated rewrite\n"),
		Changes:       []TimestampFieldChange{{FieldName: "created_at"}},
	}
	result = ApplyUncommittedTimestampPlans(&repositorymodel.RepositorySnapshot{RepositoryRoot: root}, []TimestampRepairPlan{oversized})
	if result.Outcome != "findings" || len(result.Findings) != 1 || result.Findings[0].Code != "TIMESTAMP-PLAN-GUARD-TRIPPED" {
		t.Fatalf("oversized plan was accepted: %#v", result)
	}
	if !bytes.Equal(readDoctorFixture(t, absolute), after) {
		t.Fatal("oversized plan changed the request")
	}
	if !timestampPlanTooLarge([]byte("one\ntwo\n"), []byte("one\n"), 1) {
		t.Fatal("truncating plan passed the line guard")
	}
}

func readDoctorFixture(t *testing.T, path string) []byte {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return contents
}

func TestRepairTimestampsRefusesDirtyTarget(t *testing.T) {
	repositoryRoot := t.TempDir()
	initDoctorGit(t, repositoryRoot)
	writeDoctorFixture(t, repositoryRoot, "do-work/queue/REQ-031-time.md", doctorRequest("REQ-031", "pending", "created_at: 2099-01-01T00:00:00Z\n", "Body"))
	commitDoctorFixture(t, repositoryRoot, "fixture")
	requestPath := filepath.Join(repositoryRoot, "do-work/queue/REQ-031-time.md")
	requestBytes, err := os.ReadFile(requestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(requestPath, append(requestBytes, []byte("dirty\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := repositorymodel.DiscoverRepository(repositoryRoot)
	plans, _ := BuildTimestampPlan(context.Background(), snapshot, time.Date(2026, 8, 30, 20, 0, 0, 0, time.UTC))
	result := ApplyTimestampPlan(context.Background(), snapshot, plans, RepairOptions{})
	if result.Outcome != "refused" && result.Outcome != "findings" {
		t.Fatalf("dirty target result = %#v", result)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("dirty target findings = %#v", result.Findings)
	}
	dirtyTargetFinding := result.Findings[0]
	if dirtyTargetFinding.Code != "GIT-DIRTY-TARGET" ||
		!reflect.DeepEqual(dirtyTargetFinding.NextArgv, []string{"git", "status", "--short", "--", "do-work/queue/REQ-031-time.md"}) ||
		!reflect.DeepEqual(dirtyTargetFinding.VerificationArgv, []string{"git", "diff", "--quiet", "--exit-code", "--", "do-work/queue/REQ-031-time.md"}) {
		t.Fatalf("dirty target remediation = %#v", dirtyTargetFinding)
	}
	if got := readDoctorFixture(t, requestPath); !bytes.Equal(got, append(requestBytes, []byte("dirty\n")...)) {
		t.Fatalf("dirty target changed during refusal: %q", got)
	}
}

func TestRepairTimestampsDryRunAndCommitTouchOnlyTheExactTarget(t *testing.T) {
	repositoryRoot := t.TempDir()
	initDoctorGit(t, repositoryRoot)
	relativePath := "do-work/queue/REQ-032-time.md"
	writeDoctorFixture(t, repositoryRoot, relativePath, doctorRequest("REQ-032", "pending", "created_at: 2099-01-01T00:00:00Z\n", "Body"))
	writeDoctorFixture(t, repositoryRoot, "unrelated.txt", "keep\n")
	commitDoctorFixture(t, repositoryRoot, "fixture")
	original, err := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(relativePath)))
	if err != nil {
		t.Fatal(err)
	}
	snapshot, _ := repositorymodel.DiscoverRepository(repositoryRoot)
	plans, _ := BuildTimestampPlan(context.Background(), snapshot, time.Date(2026, 8, 30, 20, 0, 0, 0, time.UTC))
	dryRunResult := ApplyTimestampPlan(context.Background(), snapshot, plans, RepairOptions{DryRun: true})
	afterDryRun, _ := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(relativePath)))
	if dryRunResult.Outcome != "success" || !bytes.Equal(original, afterDryRun) || len(dryRunResult.Changes) != 1 {
		t.Fatalf("dry run result=%#v changed=%t", dryRunResult, !bytes.Equal(original, afterDryRun))
	}
	writeDoctorFixture(t, repositoryRoot, "unrelated.txt", "staged work\n")
	if output, err := exec.Command("git", "-C", repositoryRoot, "add", "unrelated.txt").CombinedOutput(); err != nil {
		t.Fatalf("stage: %v: %s", err, output)
	}
	commitResult := ApplyTimestampPlan(context.Background(), snapshot, plans, RepairOptions{Commit: true})
	if commitResult.Outcome != "success" {
		t.Fatalf("commit result = %#v", commitResult)
	}
	command := exec.Command("git", "-C", repositoryRoot, "diff-tree", "--root", "--no-commit-id", "--name-only", "-r", "HEAD")
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	if staged, err := exec.Command("git", "-C", repositoryRoot, "diff", "--cached", "--name-only").Output(); err != nil || string(staged) != "unrelated.txt\n" {
		t.Fatalf("staged paths = %q, err = %v", staged, err)
	}
	if string(output) != relativePath+"\n" {
		t.Fatalf("committed paths = %q", output)
	}
}
