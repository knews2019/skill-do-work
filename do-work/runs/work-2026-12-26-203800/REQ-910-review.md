# Review of REQ-910

Reviewer: claude-opus-5-6 (high). Verdict: approve. No blocking finding.

The reviewer compared every replaced file call with the method of Go, for the order of checks, missing folders and links. The differences do no harm to today's callers. With path-based writes in a copy, all three swap tests failed, as they should. With a real Go 1.24.0, the launcher downloads the published ready-made program. When no program is published or the network is missing, it stops with the needed version and the address.

Not blocking:

- One rule in `core-cli.md` still promised a check that Go does not have. The coordinator corrected the sentence.
- Go 1.25.0 has two small faults that 1.25.3 repairs, and the release job took exactly the version of `go.mod`. The coordinator changed the job to the newest 1.25 version.
- The message for a version that is not published yet does not say that waiting a few minutes can help.
- `TestRootedMkdirRefusesEscapingPaths` is mostly stopped by the link check that runs before `os.Root`.

Risk: low. A computer with an old Go and without network cannot start the program after the update. The user accepted that.
