package publication

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestBuildReleasePlanAcceptsParameterizedNonHouseChangelog(t *testing.T) {
	root := initializedGitRepository(t)
	writeFixture(t, root, "VERSION", []byte("1.2.3\n"), 0o644)
	writeFixture(t, root, "CHANGELOG.txt", []byte("History\n* old\n"), 0o644)
	writeFixture(t, root, "payload/version-old", []byte("1.2.3\n"), 0o644)
	writeFixture(t, root, "payload/version-new", []byte("1.2.4\n"), 0o644)
	writeFixture(t, root, "payload/log-old", []byte("History\n* old\n"), 0o644)
	writeFixture(t, root, "payload/log-new", []byte("History\nrelease-1.2.4 Fresh title\n* old\n"), 0o644)
	manifest := Manifest{Operation: OperationRelease, Release: &ReleaseManifest{
		ProjectOwnedTargets: []string{"VERSION", "CHANGELOG.txt"},
		Targets:             []ReleaseTarget{{Path: "VERSION", ExpectedPayload: PayloadFile{SourcePath: "payload/version-old"}, NewPayload: PayloadFile{SourcePath: "payload/version-new"}, OldVersion: "1.2.3", NewVersion: "1.2.4"}},
		Changelogs:          []ChangelogTarget{{Path: "CHANGELOG.txt", ExpectedPayload: PayloadFile{SourcePath: "payload/log-old"}, NewPayload: PayloadFile{SourcePath: "payload/log-new"}, InsertionAnchor: "History\n", EntryKey: "release-1.2.4", EntryTitle: "Fresh title"}},
	}}
	runGitFixture(t, root, "add", "-A")
	plan := BuildReleasePlan(root, manifest)
	if plan.Refusal != nil || len(plan.Mutations) != 2 {
		t.Fatalf("plan = %#v", plan)
	}
}

func TestBuildReleasePlanBootstrapsChangelogWithoutVersionFile(t *testing.T) {
	root := initializedGitRepository(t)
	writeFixture(t, root, "payload/log-new", []byte("History\nrelease-0.1.0 First release\n"), 0o644)
	manifest := Manifest{Operation: OperationRelease, Release: &ReleaseManifest{OldVersion: "0.0.0", NewVersion: "0.1.0", ProjectOwnedTargets: []string{"CHANGELOG.txt"}, Changelogs: []ChangelogTarget{{Path: "CHANGELOG.txt", Create: true, NewPayload: PayloadFile{SourcePath: "payload/log-new"}, InsertionAnchor: "History\n", EntryKey: "release-0.1.0", EntryTitle: "First release"}}}}
	runGitFixture(t, root, "add", "-A")
	plan := BuildReleasePlan(root, manifest)
	if plan.Refusal != nil || plan.Mutations[0].Kind != MutationCreate {
		t.Fatalf("plan = %#v", plan)
	}
}

func TestBuildReleasePlanRefusesNonMonotonicAndInstalledMetadata(t *testing.T) {
	root := t.TempDir()
	manifest := Manifest{Operation: OperationRelease, Release: &ReleaseManifest{Targets: []ReleaseTarget{{OldVersion: "2.0.0", NewVersion: "1.0.0"}}, Changelogs: []ChangelogTarget{{}}}}
	if plan := BuildReleasePlan(root, manifest); plan.Refusal == nil || plan.Refusal.Code != "RELEASE-VERSION-NOT-INCREASING" {
		t.Fatalf("refusal = %#v", plan.Refusal)
	}
}

func TestRemediationF7ReleaseRefusesInstalledTreesAndDivergentChangelogMirrors(t *testing.T) {
	for _, path := range []string{".codex/skills/do-work/VERSION", ".claude/skills/do-work/VERSION", "generated/skills/do-work/VERSION", "vendor/do-work/VERSION", "vendored/do-work/VERSION"} {
		t.Run(path, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, path, []byte("1.0.0\n"), 0o644)
			writeFixture(t, root, "payload/old", []byte("1.0.0\n"), 0o644)
			writeFixture(t, root, "payload/new", []byte("1.0.1\n"), 0o644)
			writeFixture(t, root, "payload/log", []byte("History\nrelease-1.0.1 Title\n"), 0o644)
			plan := BuildReleasePlan(root, Manifest{Operation: OperationRelease, Release: &ReleaseManifest{OldVersion: "1.0.0", NewVersion: "1.0.1",
				Targets:    []ReleaseTarget{{Path: path, ExpectedPayload: PayloadFile{SourcePath: "payload/old"}, NewPayload: PayloadFile{SourcePath: "payload/new"}, OldVersion: "1.0.0", NewVersion: "1.0.1"}},
				Changelogs: []ChangelogTarget{{Path: "CHANGELOG.md", Create: true, NewPayload: PayloadFile{SourcePath: "payload/log"}, InsertionAnchor: "History\n", EntryKey: "release-1.0.1", EntryTitle: "Title"}},
			}})
			if plan.Refusal == nil || plan.Refusal.Code != "RELEASE-OWNERSHIP-MISSING" {
				t.Fatalf("installed path accepted: %#v", plan.Refusal)
			}
		})
	}

	root := t.TempDir()
	writeFixture(t, root, "payload/root-log", []byte("History\nrelease-1.0.1 Root title\n"), 0o644)
	writeFixture(t, root, "payload/mirror-log", []byte("History\nrelease-1.0.1 Mirror title\n"), 0o644)
	plan := BuildReleasePlan(root, Manifest{Operation: OperationRelease, Release: &ReleaseManifest{MaintainerRelease: true, OldVersion: "1.0.0", NewVersion: "1.0.1", ProjectOwnedTargets: []string{"CHANGELOG.md"}, RequiredMirrors: []string{".codex/skills/do-work/CHANGELOG.md"}, Changelogs: []ChangelogTarget{
		{Path: "CHANGELOG.md", Create: true, NewPayload: PayloadFile{SourcePath: "payload/root-log"}, InsertionAnchor: "History\n", EntryKey: "release-1.0.1", EntryTitle: "Root title"},
		{Path: ".codex/skills/do-work/CHANGELOG.md", Create: true, NewPayload: PayloadFile{SourcePath: "payload/mirror-log"}, InsertionAnchor: "History\n", EntryKey: "release-1.0.1", EntryTitle: "Mirror title"},
	}}})
	if plan.Refusal == nil || plan.Refusal.Code != "RELEASE-CHANGELOG-MIRROR-DIVERGED" {
		t.Fatalf("divergent changelog mirrors accepted: %#v", plan.Refusal)
	}
}

func TestBuildReleasePlanRequiresExactOwnershipPartition(t *testing.T) {
	tests := []struct {
		name            string
		maintainer      bool
		projectOwned    []string
		requiredMirrors []string
		wantRefusalCode string
		wantRefusalPath string
	}{
		{name: "extra project declaration", projectOwned: []string{"VERSION", "CHANGELOG.md", "unused/VERSION"}, wantRefusalCode: "RELEASE-OWNERSHIP-EXTRA", wantRefusalPath: "unused/VERSION"},
		{name: "extra maintainer mirror", maintainer: true, projectOwned: []string{"VERSION", "CHANGELOG.md"}, requiredMirrors: []string{"unused/VERSION"}, wantRefusalCode: "RELEASE-OWNERSHIP-EXTRA", wantRefusalPath: "unused/VERSION"},
		{name: "normalized overlap", maintainer: true, projectOwned: []string{"VERSION", "CHANGELOG.md"}, requiredMirrors: []string{"nested/../VERSION"}, wantRefusalCode: "RELEASE-OWNERSHIP-OVERLAP", wantRefusalPath: "VERSION"},
		{name: "consumer mirror", projectOwned: []string{"CHANGELOG.md"}, requiredMirrors: []string{"VERSION"}, wantRefusalCode: "RELEASE-MIRROR-ILLEGAL", wantRefusalPath: "VERSION"},
		{name: "duplicate normalized declaration", projectOwned: []string{"VERSION", "nested/../VERSION", "CHANGELOG.md"}, wantRefusalCode: "RELEASE-OWNERSHIP-DUPLICATE", wantRefusalPath: "VERSION"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan := BuildReleasePlan(t.TempDir(), Manifest{Operation: OperationRelease, Release: &ReleaseManifest{
				MaintainerRelease: test.maintainer, OldVersion: "1.0.0", NewVersion: "1.0.1",
				ProjectOwnedTargets: test.projectOwned, RequiredMirrors: test.requiredMirrors,
				Targets: []ReleaseTarget{{Path: "VERSION", OldVersion: "1.0.0", NewVersion: "1.0.1"}}, Changelogs: []ChangelogTarget{{Path: "CHANGELOG.md"}},
			}})
			if plan.Refusal == nil || plan.Refusal.Code != test.wantRefusalCode || len(plan.Refusal.Paths) != 1 || plan.Refusal.Paths[0] != test.wantRefusalPath {
				t.Fatalf("partition refusal = %#v", plan.Refusal)
			}
		})
	}
}

func TestBuildReleasePlanAcceptsDeclaredMaintainerMirrors(t *testing.T) {
	root := initializedGitRepository(t)
	for _, path := range []string{"VERSION", "skills/do-work/VERSION"} {
		writeFixture(t, root, path, []byte("1.0.0\n"), 0o644)
	}
	for _, path := range []string{"CHANGELOG.md", "skills/do-work/CHANGELOG.md"} {
		writeFixture(t, root, path, []byte("History\n* old\n"), 0o644)
	}
	writeFixture(t, root, "payload/version-old", []byte("1.0.0\n"), 0o644)
	writeFixture(t, root, "payload/version-new", []byte("1.0.1\n"), 0o644)
	writeFixture(t, root, "payload/log-old", []byte("History\n* old\n"), 0o644)
	writeFixture(t, root, "payload/log-new", []byte("History\nrelease-1.0.1 Title\n* old\n"), 0o644)
	manifest := Manifest{Operation: OperationRelease, Release: &ReleaseManifest{
		MaintainerRelease: true, OldVersion: "1.0.0", NewVersion: "1.0.1",
		ProjectOwnedTargets: []string{"VERSION", "CHANGELOG.md"}, RequiredMirrors: []string{"skills/do-work/VERSION", "skills/do-work/CHANGELOG.md"},
		Targets: []ReleaseTarget{
			{Path: "VERSION", ExpectedPayload: PayloadFile{SourcePath: "payload/version-old"}, NewPayload: PayloadFile{SourcePath: "payload/version-new"}, OldVersion: "1.0.0", NewVersion: "1.0.1"},
			{Path: "skills/do-work/VERSION", ExpectedPayload: PayloadFile{SourcePath: "payload/version-old"}, NewPayload: PayloadFile{SourcePath: "payload/version-new"}, OldVersion: "1.0.0", NewVersion: "1.0.1"},
		},
		Changelogs: []ChangelogTarget{
			{Path: "CHANGELOG.md", ExpectedPayload: PayloadFile{SourcePath: "payload/log-old"}, NewPayload: PayloadFile{SourcePath: "payload/log-new"}, InsertionAnchor: "History\n", EntryKey: "release-1.0.1", EntryTitle: "Title"},
			{Path: "skills/do-work/CHANGELOG.md", ExpectedPayload: PayloadFile{SourcePath: "payload/log-old"}, NewPayload: PayloadFile{SourcePath: "payload/log-new"}, InsertionAnchor: "History\n", EntryKey: "release-1.0.1", EntryTitle: "Title"},
		},
	}}
	runGitFixture(t, root, "add", "-A")
	if plan := BuildReleasePlan(root, manifest); plan.Refusal != nil || len(plan.Mutations) != 4 {
		t.Fatalf("maintainer mirror plan = %#v", plan)
	}
}

func TestBuildReleasePlanRefusesTargetsWithoutAffirmativeOwnership(t *testing.T) {
	for _, path := range []string{"third_party/do-work/VERSION", "dist/skills/do-work/VERSION", "cache-tree-9f3a/rebuilt/VERSION"} {
		t.Run(path, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, path, []byte("1.0.0\n"), 0o644)
			writeFixture(t, root, "payload/old", []byte("1.0.0\n"), 0o644)
			writeFixture(t, root, "payload/new", []byte("1.0.1\n"), 0o644)
			writeFixture(t, root, "payload/log", []byte("History\nrelease-1.0.1 Title\n"), 0o644)
			plan := BuildReleasePlan(root, Manifest{Operation: OperationRelease, Release: &ReleaseManifest{OldVersion: "1.0.0", NewVersion: "1.0.1",
				Targets:    []ReleaseTarget{{Path: path, ExpectedPayload: PayloadFile{SourcePath: "payload/old"}, NewPayload: PayloadFile{SourcePath: "payload/new"}, OldVersion: "1.0.0", NewVersion: "1.0.1"}},
				Changelogs: []ChangelogTarget{{Path: "CHANGELOG.md", Create: true, NewPayload: PayloadFile{SourcePath: "payload/log"}, InsertionAnchor: "History\n", EntryKey: "release-1.0.1", EntryTitle: "Title"}},
			}})
			if plan.Refusal == nil || plan.Refusal.Code != "RELEASE-OWNERSHIP-MISSING" || len(plan.Refusal.Paths) != 1 || plan.Refusal.Paths[0] != path {
				t.Fatalf("unowned target refusal = %#v", plan.Refusal)
			}
		})
	}
}

func TestRemediationF10ReleaseReferenceHasNoActiveHandEditDirective(t *testing.T) {
	referencePath := filepath.Join("..", "..", "..", "..", "actions", "work-reference.md")
	contents, err := os.ReadFile(referencePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(contents), "constraints on the hand edit") {
		t.Fatal("active lockfile hand-edit directive remains")
	}
}

// commitVersionReleaseFixture commits a 1.2.3 version file and returns the
// manifest that releases 1.2.4. With versionLinkTarget set, VERSION is a
// symlink to that file.
func commitVersionReleaseFixture(t *testing.T, root, versionLinkTarget string) Manifest {
	t.Helper()
	versionFile := "VERSION"
	if versionLinkTarget != "" {
		versionFile = versionLinkTarget
		if err := os.Symlink(versionLinkTarget, filepath.Join(root, "VERSION")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	writeFixture(t, root, versionFile, []byte("1.2.3\n"), 0o600)
	writeFixture(t, root, "payload/version-old", []byte("1.2.3\n"), 0o644)
	writeFixture(t, root, "payload/version-new", []byte("1.2.4\n"), 0o644)
	writeFixture(t, root, "payload/log-new", []byte("History\nrelease-1.2.4 Fresh title\n"), 0o644)
	runGitFixture(t, root, "add", "-A")
	runGitFixture(t, root, "commit", "-qm", "seed")
	return Manifest{Operation: OperationRelease, Release: &ReleaseManifest{
		ProjectOwnedTargets: []string{"VERSION", "CHANGELOG.txt"},
		Targets:             []ReleaseTarget{{Path: "VERSION", ExpectedPayload: PayloadFile{SourcePath: "payload/version-old"}, NewPayload: PayloadFile{SourcePath: "payload/version-new"}, OldVersion: "1.2.3", NewVersion: "1.2.4"}},
		Changelogs:          []ChangelogTarget{{Path: "CHANGELOG.txt", Create: true, NewPayload: PayloadFile{SourcePath: "payload/log-new"}, InsertionAnchor: "History\n", EntryKey: "release-1.2.4", EntryTitle: "Fresh title"}},
	}}
}

func repositoryRootEntries(t *testing.T, root string) string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for index, entry := range entries {
		names[index] = entry.Name()
	}
	return strings.Join(names, " ")
}

// A release must swap in a finished version file, not truncate it in place: a
// crash mid-write would otherwise leave a broken version behind.
func TestReleaseReplacesVersionFileWhole(t *testing.T) {
	root := initializedGitRepository(t)
	manifest := commitVersionReleaseFixture(t, root, "")
	versionPath := filepath.Join(root, "VERSION")
	originalInfo, err := os.Stat(versionPath)
	if err != nil {
		t.Fatal(err)
	}

	plan := BuildReleasePlan(root, manifest)
	if plan.Refusal != nil {
		t.Fatalf("release refused: %#v", plan.Refusal)
	}
	if result := ApplyPlan(t.Context(), plan, false, false); result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("release failed: %#v", result)
	}

	contents, err := os.ReadFile(versionPath)
	if err != nil || string(contents) != "1.2.4\n" {
		t.Errorf("VERSION = %q, error = %v, want 1.2.4", contents, err)
	}
	replacedInfo, err := os.Stat(versionPath)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(originalInfo, replacedInfo) {
		t.Error("VERSION was rewritten in place, want an atomic replacement")
	}
	if replacedInfo.Mode() != originalInfo.Mode() {
		t.Errorf("VERSION mode = %v, want %v", replacedInfo.Mode(), originalInfo.Mode())
	}
	if entries := repositoryRootEntries(t, root); entries != ".git CHANGELOG.txt VERSION payload seed" {
		t.Errorf("repository entries = %s, want no temporary file", entries)
	}
}

// Following a linked version file would rewrite a file the release never named,
// or replace the link itself.
func TestReleaseRefusesSymlinkedVersionFile(t *testing.T) {
	root := initializedGitRepository(t)
	// A relative target inside the repository: a rooted open alone would follow it.
	manifest := commitVersionReleaseFixture(t, root, "actual-version")

	plan := BuildReleasePlan(root, manifest)
	if result := ApplyPlan(t.Context(), plan, false, false); result.Outcome == resultmodel.OutcomeSuccess {
		t.Errorf("release succeeded through a symlinked VERSION: %#v", result)
	}

	if linkTarget, err := os.Readlink(filepath.Join(root, "VERSION")); err != nil || linkTarget != "actual-version" {
		t.Errorf("VERSION link = %q, error = %v, want it unchanged", linkTarget, err)
	}
	contents, err := os.ReadFile(filepath.Join(root, "actual-version"))
	if err != nil || string(contents) != "1.2.3\n" {
		t.Errorf("linked file = %q, error = %v, want 1.2.3", contents, err)
	}
	if entries := repositoryRootEntries(t, root); entries != ".git VERSION actual-version payload seed" {
		t.Errorf("repository entries = %s, want nothing new", entries)
	}
}
