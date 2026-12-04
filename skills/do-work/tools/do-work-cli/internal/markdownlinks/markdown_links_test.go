package markdownlinks

import (
	"context"
	"os"
	"os/exec"
	"testing"
)

const fixtureBlobPrefix = "https://github.com/example-owner/example-repo/blob/main/"

// Pins the UR-201 and UR-202 closures that broke 6 lesson links (fixed by hand in
// a9c03529 and 7b8c388b): shipped satellites link archived records by first-party blob
// URL, which the relative-only rewriter left pointing at the old path.
func TestRewriteTargetsRepointsRelativeAndBlobLinks(t *testing.T) {
	moveMap := map[string]string{
		"do-work/archive/REQ-010-x.md": "do-work/archive/UR-001/REQ-010-x.md",
		"do-work/archive/REQ-011-y.md": "do-work/retired.md#req-011",
	}
	cases := []struct {
		name, documentPath, before, after string
		replacements                      int
	}{
		{"relative link keeps its fragment", "_dev/primes/lessons-x.md",
			"See [REQ-010](../../do-work/archive/REQ-010-x.md#lessons-learned \"title\").\n",
			"See [REQ-010](../../do-work/archive/UR-001/REQ-010-x.md#lessons-learned \"title\").\n", 1},
		{"blob link stays a blob link with its fragment", "skills/x/lessons-x.md",
			"See [REQ-010](" + fixtureBlobPrefix + "do-work/archive/REQ-010-x.md#lessons-learned).\n",
			"See [REQ-010](" + fixtureBlobPrefix + "do-work/archive/UR-001/REQ-010-x.md#lessons-learned).\n", 1},
		{"destination fragment replaces the link fragment", "docs/a.md",
			"[r](../do-work/archive/REQ-011-y.md#old) [b](" + fixtureBlobPrefix + "do-work/archive/REQ-011-y.md#old)\n",
			"[r](../do-work/retired.md#req-011) [b](" + fixtureBlobPrefix + "do-work/retired.md#req-011)\n", 2},
		{"foreign host, other slug, bare filename and prose stay", "docs/a.md",
			"[f](https://example.com/example-owner/example-repo/blob/main/do-work/archive/REQ-010-x.md) " +
				"[o](https://github.com/other-owner/other-repo/blob/main/do-work/archive/REQ-010-x.md) " +
				"[bare](REQ-010-x.md) and do-work/archive/REQ-010-x.md in prose\n",
			"[f](https://example.com/example-owner/example-repo/blob/main/do-work/archive/REQ-010-x.md) " +
				"[o](https://github.com/other-owner/other-repo/blob/main/do-work/archive/REQ-010-x.md) " +
				"[bare](REQ-010-x.md) and do-work/archive/REQ-010-x.md in prose\n", 0},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			updated, replacements := RewriteTargets([]byte(testCase.before), testCase.documentPath, moveMap, fixtureBlobPrefix)
			if string(updated) != testCase.after || replacements != testCase.replacements {
				t.Fatalf("rewrite = %q (%d replacements), want %q (%d)", updated, replacements, testCase.after, testCase.replacements)
			}
		})
	}
	// Without a first-party prefix only relative links are rewritten.
	blobOnly := "[b](" + fixtureBlobPrefix + "do-work/archive/REQ-010-x.md)\n"
	if updated, replacements := RewriteTargets([]byte(blobOnly), "docs/a.md", moveMap, ""); string(updated) != blobOnly || replacements != 0 {
		t.Fatalf("empty prefix rewrote a blob URL: %q", updated)
	}
}

// Pins D-02: the first-party slug comes from the origin remote, so a consumer project's
// links to the upstream skill repository are never mistaken for its own archive.
func TestBlobPrefixFromOriginRemote(t *testing.T) {
	for remote, want := range map[string]string{
		"https://github.com/example-owner/example-repo.git": fixtureBlobPrefix,
		"https://github.com/example-owner/example-repo":     fixtureBlobPrefix,
		"git@github.com:example-owner/example-repo.git":     fixtureBlobPrefix,
		"git@github.com:example-owner/example-repo":         fixtureBlobPrefix,
		"https://gitlab.com/example-owner/example-repo.git": "",
		"/srv/git/example-repo.git":                         "",
	} {
		repositoryRoot := t.TempDir()
		runGit(t, repositoryRoot, "init", "-q")
		runGit(t, repositoryRoot, "remote", "add", "origin", remote)
		if got := BlobPrefixFromOrigin(context.Background(), repositoryRoot); got != want {
			t.Errorf("origin %q gave prefix %q, want %q", remote, got, want)
		}
	}
	withoutOrigin := t.TempDir()
	runGit(t, withoutOrigin, "init", "-q")
	if got := BlobPrefixFromOrigin(context.Background(), withoutOrigin); got != "" {
		t.Errorf("repository without origin gave prefix %q", got)
	}
}

func runGit(t *testing.T, repositoryRoot string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repositoryRoot}, arguments...)...)
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}
