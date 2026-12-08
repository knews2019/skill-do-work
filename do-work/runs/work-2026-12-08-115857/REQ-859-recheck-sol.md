VERDICT: NEW-MUST-FIX

C3 remains open because the fence scan can insert a release inside a code block or accept an entry with two real release headings.

### C1

Fixed. The refusal tests passed on `f414ab2e`. On `54704bfe`, a refused retry deleted the sentinel in the earlier emission’s payload directory, and a duplicate-title refusal left a newly created emit parent behind. The fix preserved the earlier payloads and sentinel, removed the refused run’s payload folder, and refused a missing parent without creating it.

The repeat-and-recover probe emitted twice to the same `--emit` path. Each success used a distinct folder, the output manifest pointed to the second folder, and both sets of payloads remained readable. Preparing the second manifest and running `recover-finalization` reached `cleanup_complete`. The existing test also passed through `finalize --manifest`.

### C2

Fixed. `TestReviewAutoManifestFailWithShippedChange` reproduced a successful release emission on the parent with `--transition fail` and valid supplied-commit provenance. The fix returned `FINALIZATION-AUTO-INPUT` before any payload was built. The guard applies only to `--changelog-entry`.

### C3

Not fixed. The two committed regression tests passed on the fix and failed on the parent. Additional probes passed for plain tilde fences, three-space-indented fences, and an unclosed fence that legitimately extends to EOF. Four-space indentation, mixed markers, shorter closing runs, and closing markers followed by text still produced incorrect results.

### C4

Fixed. The consumer workspace test failed on the parent with `maintainer_release: true` and passed on the fix with `packages/child/VERSION` project-owned. The suite fixture confirmed the exact partition. Root `VERSION` and `CHANGELOG.md` are project-owned. `skills/do-work/VERSION`, `skills/do-work/CHANGELOG.md`, and `skills/do-work/actions/version.md` are maintainer mirrors. The new helper and planner discovery both call `DeclaredMaintainerReleaseRoots` with tracked paths and the working-tree reader. [Helper](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go:80) · [Planner ownership](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/releaseownership/release_ownership.go:65)

### T1

Fixed, with a minor omission. The pinned references name the requested hand-built cases and direct `--emit` to scratch space outside the repository. [Changelog procedure](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/actions/work-reference.md:733) · [Finalization steps](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/actions/work-finalization-reference.md:14)

### New findings

**MUST-FIX**

- `impact-user-visible` The fence scan toggles on any line starting with three backticks or tildes after stripping spaces. A line containing `~~~` inside a backtick fence made the emitted payload insert the new release above an example heading inside that fence. A shorter closing run and a marker followed by text produced the same result. Four spaces before three backticks caused the CLI to refuse a changelog with a valid first heading. The same four-space line in an entry hid a second real release heading and let the manifest emit. The scan needs to track the opener’s marker and length and check indentation and closing-line syntax. [Fence scan](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:271)

**Minor (report-only)**

- `impact-user-visible` The scratch-path guidance omits that the `--emit` parent must already exist. The fix now refuses an otherwise valid emission when that directory is missing. [Procedure](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/actions/work-reference.md:733) · [Refusal](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:359)

### Checks I ran

- `go test -p 1 ./internal/finalization/ -run 'AutoManifest|Release'` — passed on the fix.
- `go test -p 1 ./internal/publication/` — passed on the fix.
- `go test -p 1 ./internal/finalization/ -run 'AutoManifest(RefusalLeaves|RefusesAMissing|RefusesAChangelogEntryOn|RefusesAnEntryWithTwo|InsertsAbove|KeepsAConsumer)'` — all six failed on the parent with the fix’s test file copied into that private export. The committed C2 test reaches the parent’s shipped-change guard, so I separately reproduced successful emission with supplied-commit provenance.
- `go test -p 1 ./internal/finalization/ -run '^TestReviewAutoManifest(FailWithShippedChange|LateRefusal)$' -v` — reproduced the failure-transition emission and leftover parent on `54704bfe`.
- `go test -p 1 ./internal/finalization/ -run '^TestReviewAutoManifest' -v` — the temporary probes confirmed both refusals, repeat emission, the suite ownership partition, and recovery on `f414ab2e`. The fence cases failed as described above.

I removed both private exports and their temporary probes.
