# REQ-864 review — gpt-6.2-sol (effort high), blind, 2026-12-10

Delegate thread: "Review REQ-864 · Sol · emit guard and fence scanner". Range reviewed: `19dd12c3..6f56e936`.

VERDICT: REQUEST-CHANGES — an outside symlink can create or overwrite a manifest inside the repository, and passing the repository root itself triggers writes before failing.

Findings (reviewer's ratings):
- F1 MUST-FIX impact-critical: the guard resolves only the parent of `--emit`. An outside `manifest.json` symlink to `do-work/working/manifest.json` returned FINALIZATION-MANIFEST-EMITTED and created (or overwrote) the in-repository file. Suggested fix: reject a symlink at the output filename, dangling or not, before creating the release folder. (`finalization_auto_manifest.go:351`, write at `:249`)
- F2 MUST-FIX impact-user-visible: with `--emit` equal to the absolute repository root, the walk starts one folder too high; the command creates a sibling release folder (outside the repository), runs the planner, then fails with FINALIZATION-EMIT "is a directory". Cleanup removed the folder. Suggested fix: reject an existing directory at the emit path before any write, naming the argument. (`:364`, planner temp dir `finalization_prepare.go:215`)
- F3 Minor impact-user-visible: insertion can land inside a fenced example in a consumer changelog whose fence comes before the first real release; the Changelog Entry Procedure (`work-reference.md:733`), a builder comment (`:286`) and the fence-scanner note in both changelogs (`CHANGELOG.md:69`) still describe the old behaviour.

Checks: focused tests passed (24.7 s); GREEN proof passed; RED reproduced with an overlay of the `19dd12c3` production file; a review probe reproduced F1 to F3; entry-path sweep (launcher → `finalize` → `handleAutoManifest` → the one release-builder call; heading scanner has two callers).

Reviewer's Review block: Overall 60%, Requirements 78%, Code Quality 72%, Test Adequacy 82%, Scope 100%, Risk Critical, Acceptance Partial.
