VERDICT: REQUEST-CHANGES

The normal release path passed, but a refused retry can destroy existing payloads, and the CLI can publish a release for a failed request or accept a changelog entry whose contents bypass the version check.

### Findings

**MUST-FIX**

1. **F1 · impact-critical** — The builder recursively deletes `<emit>.release` before planner validation. In a scratch repo, a duplicate-title retry deleted an unrelated sentinel and all payloads from the previous successful run, leaving its manifest pointing at missing files. A refused run with a new parent also left directories behind. Create a fresh, exclusively owned sibling directory per emission under an existing parent, publish the outer manifest only after validation, and clean up only the directory this invocation created. Propagate directory preparation errors from the correct `err` scope. [finalization_auto_manifest.go:213](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:213) · [finalization_auto_manifest.go:324](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:324)
2. **F2 · impact-critical** — `--transition fail --changelog-entry` emitted a manifest that finalized to `cleanup_complete` and bumped `VERSION` from `1.0.0` to `1.0.1`. The release procedure explicitly excludes failed requests. Reject the new flag on a failure transition before building payloads. The shared validator’s omission also affects the pre-existing hand-built path. [finalization_auto_manifest.go:88](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:88) · [finalization_journal.go:56](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go:56) · [work-reference.md:727](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/actions/work-reference.md:727)
3. **F3 · impact-critical** — The builder checks only the first entry-file line and treats any matching changelog line as a release heading. A file headed `1.0.1` with a second heading for `9.0.0` passed and put both entries in the payload. A changelog with `## 9.9.9 Example` inside a fenced block before its real first entry also passed, with the new entry inserted inside that block. Find visible Markdown release headings, require exactly one in the input, and use the first visible release heading as the insertion point. [finalization_auto_manifest.go:262](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:262)
4. **F4 · impact-rule-change** — The builder uses the planner’s discovery but then classifies every nested path as a maintainer mirror. A consumer with a tracked npm workspace emitted `maintainer_release: true` and put `packages/child/VERSION` in `required_mirrors` without a suite declaration. Partition the discovered paths using the declared maintainer roots and classify consumer workspace paths as project-owned. [finalization_auto_manifest.go:371](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:371) · [release_ownership.go:62](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/releaseownership/release_ownership.go:62) · [suite-releases.md:29](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/docs/product-requirements/suite-releases.md:29) → report only
5. **F5 · impact-user-visible** — `--emit do-work/working/manifest.json` succeeds, but `recover` refuses with `FINALIZATION-DISCOVERY-AMBIGUOUS`. Removing the outer manifest still leaves five generated payload files that independently trigger the refusal. Direct finalization accepted the same placement in a separate run. Refuse destinations that recovery treats as shared state before writing, and document an external scratch path. [finalization_auto_manifest.go:324](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:324) · [finalization_discovery.go:1477](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go:1477) → report only

**Minor**

6. **F6 · impact-user-visible** — CRLF entry files can produce mixed line endings. On a CRLF `version.md`, the writer also strips the version line’s `\r` and trailing spaces while leaving neighboring CRLF lines intact. Preserve the mirror framing and use the changelog’s line endings for inserted text. [finalization_auto_manifest.go:287](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:287) · [release_mirrors.go:80](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go:80) → report only
7. **F7 · impact-user-visible** — Step 9 still tells the action to choose from tags or a changelog counter and match local heading conventions, then gives the entry-file command without routing those cases to the hand-built path. The builder requires a tracked root `VERSION` and `CHANGELOG.md` with an existing version heading. Route missing files, headingless changelogs, and alternate conventions explicitly to `--release-manifest`. [work-reference.md:725](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/actions/work-reference.md:725) → report only

**Nit:** None.

### Requirements checklist

- **CLI builds from one changelog-entry file — partly delivered.** The flag emits `release.json` and checksummed old/new payloads beside `--emit`. The happy path needs no hand-built JSON. F1–F5 cover failures in that path. `finalization_auto_manifest.go:219–245,274–392`.
- **VERSION bump and typed wrong-version refusal — delivered for the first heading.** For live `0.342.6`, `0.9.9`, and `1.0.0`, I verified the respective patch/minor pairs `0.342.7`/`0.343.0`, `0.9.10`/`0.10.0`, and `1.0.1`/`1.1.0`. Major, repeated, skipped, and nonzero-patch minor bumps refuse. Empty input, malformed headings, and missing dates refuse. CRLF and entries with or without a terminal newline work. Dates are shape-checked, so `2026-99-99` passes. A second release heading passes unchecked. `finalization_auto_manifest.go:262–301,398–405`.
- **Discover and update every mirror — partly delivered.** `DiscoverReleaseMirrors` delegates directly to `undeclaredReleaseMirrors`, which `BuildReleasePlan` also calls. For this suite the partition is correct. The root files are project-owned, and `skills/do-work` supplies the three mirrors. The other `suite/modules.tsv` rows have no module-root `VERSION`. A root-only consumer emits project-owned targets, while missing root `VERSION` gives a typed refusal. Consumer workspaces expose F4. `release_mirrors.go:38–74`, `release.go:116`, `suite/modules.tsv:2–5`.
- **Insert the entry and keep the changelog copies identical — partly delivered.** On the actual merge changelog, insertion is after the introduction and five archive links, immediately before the `0.342.6` heading at `CHANGELOG.md:13`. The copies start byte-identical and receive the same payload. The ordinary LF case has one blank line between entries. A changelog without an existing version heading refuses with `FINALIZATION-AUTO-RELEASE-ENTRY`. See F3 and F6. `finalization_auto_manifest.go:303–312,348–359`.
- **Use normal validation, preserve the manual path, and refuse both flags — delivered.** Both inputs go through `prepareManifestJournal`, which adopts and checksums payloads, runs `releaseShippedChangeError`, then calls `BuildReleasePlan`. Tampering with a generated payload caused a stale-digest refusal on finalization, and a maintainer-only implementation was refused at emission. The manual-only regression test still reaches `cleanup_complete`. Both flags together return `FINALIZATION-AUTO-INPUT` before writes. `finalization_prepare.go:215–240,405–449`, `finalization_auto_manifest.go:108,128`.
- **Update instructions and record the flag decision — partly verified.** Step 8 items 4–5 and Step 9 name the new flag and manual alternative. The release prime already points to Step 9. Step 8 implies the payloads are written after validation, but they are written before the first planner dry run. The blind brief excludes the builder’s Decisions, P-A-U, and RED evidence, so those records were unverified. `work-finalization-reference.md:14–15`, `work-reference.md:725–737`, `_dev/primes/prime-releases.md:3`.
- **GREEN proof — delivered on the supplied fixture.** The fixture contains two `VERSION` files, a `version.md` line, and two changelogs. The test checks exact path sets, bytes, and digests, then requires `cleanup_complete`. Skipping discovery would leave undeclared targets and fail both the planner and the test’s path assertions. The wrong-version tests require typed refusals. `finalization_auto_manifest_test.go:231–250,304–371`.

### Checks I ran

- `git diff --stat c58c4df3..3855b322`, `git log --oneline c58c4df3..3855b322`, `git diff c58c4df3..3855b322`, and `git diff --check c58c4df3..3855b322` — reviewed six changed files, with no diff whitespace errors. The five implementation, test, and prose changes address the request. The sixth changes the instruction-reading audit by exempting exactly the superseded baseline sentence, consistent with the existing allow-list pattern. The replay still checks every other baseline sentence.
- From the private `git archive 3855b322` export, inside the CLI module, `go build ./... && go vet ./internal/finalization/ ./internal/publication/` passed. `go test -p 1 ./internal/publication/` passed in 33.366s. `go test -p 1 ./internal/finalization/ -run 'AutoManifest|Release'` passed in 32.135s.
- `go build -o "$T/cli" ./cmd/do-work-cli` passed. In scratch Git repos, `"$T/cli" --repo-root "$repo" --format json finalize --auto-manifest REQ-760 --transition complete --terminal-status completed --message-file "$message" --provenance supplied_commit --implementation-hash "$head" --changelog-entry "$entry" --emit "$out"` succeeded with spaces in the paths and on a valid retry. `finalize --manifest "$out"` reached `cleanup_complete`. The input, retry, checksum, release-guard, topology, and recovery variants reproduced the results above. I removed the private export.
- `python3 _dev/tests/instruction-reading-volume.py` passed in the export after restoring the pinned export-ignored script there and making the baseline Git objects available read-only. It reported that all original non-checklist procedure lines were accounted for.
- **Entry-path sweep** — `git grep -n -E … 3855b322` covered the changed functions, flags, and finding strings, excluding the blind-review paths. Checked binary registration, `handleFinalize` auto/manual dispatch, `advance` through `FinalizeBound`, standalone `release` through `BuildReleasePlan`, journal replay and discovery through `recover-finalization`, and public `recover`. The missing output-placement guard affects discovery in F5. The standalone release command and bound finalize consume manifests through their existing routes.

## Review

**Overall: 60%** | <timestamp>

| Dimension | Score |
|-----------|-------|
| Requirements | 62% |
| Code Quality | 55% |
| Test Adequacy | 78% |
| Scope | 93% |
| Risk | Critical |
| Acceptance | Partial |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**

- F1 Refused builds can destroy existing payloads and leave an unusable manifest — impact-critical → coordinator-owned follow-up
- F2 The new flag can publish on a failure transition — impact-critical → coordinator-owned follow-up
- F3 The builder can insert an unchecked release or place the entry inside a code block — impact-critical → coordinator-owned follow-up
- F4 Consumer workspace files are classified as maintainer mirrors — impact-rule-change → report only
- F5 Generated payloads can stop recovery discovery — impact-user-visible → report only

**Minor findings:** F6 Line endings and mirror whitespace change — impact-user-visible → report only. F7 The procedure omits routing for unsupported entry-file cases — impact-user-visible → report only

**Acceptance:** Partial — local implementation and integration passed the named GREEN proof, with material failures reproduced in the built CLI.

**Restatement sweep:** redefined release payload authorship and `--auto-manifest` input and emission behavior. The stale or incomplete instructions are in `work-reference.md:725–733` and `work-finalization-reference.md:15`. The release prime already points to the procedure. The allow-list and historical changelogs describe baseline behavior.

**Suggested testing:** 3 items. Add regressions for F1–F5. Deployment unassessed, run the focused proof from the packaged CLI. Live acceptance unassessed, finalize a representative suite release in a disposable maintainer checkout.

**Follow-ups created:** None (caller-owned evidence-only review).

*Reviewed by review-work action*
