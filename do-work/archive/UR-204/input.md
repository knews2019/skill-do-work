---
id: UR-204
title: 'do-work-cli test binaries remove their temp folder'
created_at: 2026-12-04T01:16:09Z
requests: [REQ-783]
word_count: 92
---
## Summary

The maintainer accepted one validate-feedback finding (2026-12-04 triage, verdict Accept, no Discuss items): three do-work-cli test packages build the CLI binary into an `os.MkdirTemp` folder and never remove it, so each test run leaves 19 MB behind.

## Full Verbatim Input
> ```
> Finding 1, source: pasted text. Verbatim claim: "do-work-cli tests leak a 19 MB temp folder per run (advance-cli-test-*, do-work-cli-test-*)". Severity: none given. Evidence: lifecycleadvance/advance_commands_test.go:382, nextselection/next_commands_test.go:22 and finalization/finalization_req499_test.go:30 create a binary folder with os.MkdirTemp and never remove it. finalization's TestMain removes only its template folders. suiteinstall/suite_commands_test.go:625-631 (REQ-607) already removes its folder after m.Run(). 55 leftover folders, 1.0 GB, measured 2026-12-04. Surface-cost: N/A, direct fix. Remedy: when a test binary builds the CLI into its own temp folder, remove that folder when the test binary exits, pass or fail, in lifecycleadvance, nextselection and finalization.
> ```
