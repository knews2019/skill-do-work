VERDICT: APPROVE. The flag builds a release that passes the same planner, release guard and adoption checks as a hand-built one, it reuses the planner's own mirror discovery, and all focused tests pass; the findings below are Minor or Nit, none blocking.

### Findings
**MUST-FIX:** None.

**Minor**
- **F1 — An entry file with a second versioned heading is accepted** (impact-user-visible). `finalization_auto_manifest.go:287-312` checks only the first line, and the whole file is inserted. My probe used the entry `## 0.342.7 …` followed by `## 0.342.8 — Second Qqq …`. It finalized to `cleanup_complete` with VERSION at 0.342.7 and a 0.342.8 entry in both changelogs. The planner does not catch this, because `EntryKey` `## 0.342.7 ` still occurs once. Smallest fix: refuse when `changelogEntryAnchor` matches more than once in `entryText`.
- **F2 — Payload text is not normalized to the changelog's line endings** (impact-negligible). A CRLF entry inserted into the LF `CHANGELOG.md` produced mixed endings: the probe finalized with `hasCR=true`. `ReplaceMirrorVersion` (`release_mirrors.go:80-92`) also rewrites a CRLF `**Current version**:` line without its `\r`. This repository is LF, so it is not hit today.
- **F3 — The entry title is checked as a bare substring, which refuses valid entries that the old script accepted** (impact-user-visible). The bare title becomes `EntryTitle` (`:359`), and the planner refuses it if it occurs anywhere in the old changelog or twice in the new one. Two probes were refused with `RELEASE-CHANGELOG-ENTRY-DUPLICATE`: a body that repeats the title, and the title `Fixes`. The deleted `prep-payloads.py` used the full heading text, with the comment "entry_title must be unique in the new changelog, so use the heading". This is a refusal, not damage. It is a behaviour change worth one prose sentence or the heading form.
- **F4 — Ownership is classified by spelling** (impact-negligible). `strings.Contains(path, "/")` at `:372` marks every non-root file as a maintainer mirror. This is correct for this repository: the discovered set is VERSION, CHANGELOG.md, skills/do-work/{VERSION, CHANGELOG.md, actions/version.md}, which matches suite-releases.md "Account for every owned target exactly once". In a consumer workspace, a member's `packages/x/VERSION` on the same version becomes `required_mirrors` with `maintainer_release: true`. This passes, because only `release.go:181` reads the flag, but it mislabels the file, and `work-reference.md:731` says not to infer ownership from path spelling. Fix: classify with `releaseownership.DeclaredMaintainerReleaseRoots`.
- **F5 — Consumer cases outside the builder are not named in the prose** (impact-user-visible). The builder reads only the root `VERSION`, only the house heading, and needs an existing `## X.Y.Z` anchor. These cases are refused cleanly, which is safe:
  - no VERSION (refused with `FINALIZATION-AUTO-RELEASE-VERSION`)
  - a Keep-a-Changelog heading such as `## [1.2.3]`
  - a changelog with no entry yet (no bootstrap)

  One case passes silently: a `package.json` version is left on the old value, and neither the builder nor the planner demands it. `work-reference.md:733` lists only "a major bump or a lockfile payload" as hand-build cases.
- **F6 (pre-existing) — A failed REQ can carry a release** (impact-user-visible). A `fail` transition with `--changelog-entry` emitted a manifest, and finalization bumped VERSION to 0.342.7. `validateManifest` never refused a release on failure, so `--release-manifest` behaves the same way. `work-reference.md:727` says failed work carries no release. The new flag makes this a one-flag mistake.

**Nit**
- **F7** — The date is not validated: `(2026-13-45)` was accepted. Trailing spaces on the heading line are refused, with a message that does not say why.
- **F8** — After success, `<emit>.release/` stays behind. With `--emit` inside the repository I got 9 untracked files, including two full CHANGELOG copies. Finalize still settled `cleanup_complete` with no blocked paths. A second run that the planner refuses deletes the folder an earlier emitted manifest points at (`:329`, plus the deferred `RemoveAll`).

### Requirements checklist
- Build VERSION bump, every mirror, changelog insertion and checksums from one entry file — **Delivered** (`finalization_auto_manifest.go:274-392`; the real-changelog probe settled `cleanup_complete`).
- Nothing hardcoded: mirrors and anchor found by the CLI — **Delivered** (`DiscoverReleaseMirrors` wraps `undeclaredReleaseMirrors`, `release_mirrors.go:73`; anchor regex `:264`).
- Refuse a version that is not the next patch or minor, with a typed finding — **Delivered** (`:300`, `FINALIZATION-AUTO-RELEASE-VERSION`); see F1 for a second heading.
- Keep `--release-manifest` working — **Delivered** (existing `Release` tests pass); both flags together refused before any write (`:108`).
- Update work-finalization Step 8 item 5 and the Changelog Entry Procedure — **Delivered** (`work-finalization-reference.md:14-15`, `work-reference.md:733,737`). `prime-releases.md` does not name the procedure, so no change was needed there.
- RED/GREEN proof — **Delivered**. `TestFinalizeAutoManifestBuildsTheReleaseFromAChangelogEntry` has two VERSIONs, a version.md and two changelogs, checks payload checksums and settles `cleanup_complete`. The wrong-version cases are refused.

### Checks I ran
I exported 3855b322 with `git archive` to a scratchpad folder and deleted it afterwards.
- `go build ./... && go vet ./internal/finalization/ ./internal/publication/` — OK.
- `go test -p 1 ./internal/publication/` — ok (25.6s).
- `go test -p 1 ./internal/finalization/ -run 'AutoManifest|Release'` — ok (33.6s). The four new tests pass with `-v`.
- **Mutation check:** I forced `mirrors = []string{"CHANGELOG.md","VERSION"}`. The new test then FAILS with `RELEASE-MIRROR-UNDECLARED`, so the fixture really pins mirror discovery.
- **Probe test** on the real `CHANGELOG.md` and 0.342.6 layout:
  - Insertion lands at line 13, after the archive links and above `## 0.342.6`, with exactly one blank line on each side.
  - Both changelogs stay byte-identical, and version.md reads 0.342.7.
  - No trailing newline and several trailing newlines give the same result.
  - Refused: empty file, missing date, 1.0.0 (major), trailing space.
  - 0.343.0 is accepted.
  - `isNextPatchOrMinor`: 0.9.9→0.9.10 and 0.9.9→0.10.0 accepted; 0.9.9→1.0.0, 0.342.6→0.343.1 and the same version refused.
  - An emit path with spaces inside the repository, run twice, worked.
  - F1, F2, F3, F6 and F8 come from these probes.
- **Allow-list line** (`instruction-reading-volume.py:164-165`): it exempts exactly the one baseline step-4 line the change rewrote, the same pattern as the REQ-784 entry. It does not weaken the check.

## Review

**Overall: 86%** | <timestamp>

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 82% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Medium |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1: an entry file with a second `## X.Y.Z` heading is inserted whole, so the changelog gains an entry for a version not released — impact-user-visible → report only
- F3: bare-title `EntryTitle` refuses bodies that repeat the title and short titles found in old text; the old script used the full heading — impact-user-visible → report only
- F5: prose omits the consumer cases the builder cannot express (no VERSION, non-house heading, first entry); a `package.json` version is left on the old value silently — impact-user-visible → report only
- F6 (pre-existing): a failure transition accepts a release, and VERSION is bumped — impact-user-visible → report only

**Minor findings:** F2 CRLF entry and version.md line endings not normalized (impact-negligible → report only); F4 ownership by path spelling mislabels consumer workspace VERSION files as maintainer mirrors (impact-negligible → report only); F7 date not validated, trailing-space refusal unclear (impact-negligible → report only); F8 `.release` folder left after success, and a refused re-run deletes the folder an earlier manifest names (impact-negligible → report only)
**Acceptance:** Pass — build and vet, publication tests, finalization AutoManifest/Release tests, the mirror-discovery mutation check, and hand probes against the real changelog layout (local unit and integration stages only; no live release).
**Restatement sweep:** redefined `finalize --auto-manifest` release input (`--changelog-entry`) and who authors release payloads | checked `work-finalization-reference.md:14-15`, `work-reference.md:727-737`, `work-pipeline.md:147-151`, `suite-releases.md`, `prime-releases.md`, `core-checks.sh:775` ('exact payload bytes' still present), `lessons-do-work-cli.md`, CLI help (none). No stale sentence found; F5 is the one prose gap.
**Suggested testing:** 4 items. (1) An entry with two versioned headings is refused. (2) A CRLF entry or changelog keeps consistent endings. (3) An entry body that repeats the title. (4) A consumer fixture with a workspace-member VERSION, checking the ownership classification.
**Follow-ups created:** None (8 findings report only)

*Reviewed by review-work action*
