Reviewer: gpt-6.3-astra, effort high. VERDICT: REQUEST-CHANGES.
BLOCKING:
- F1 (impact-rule-change) `queue-kanban/atomic_write_test.go:52,78`: the proofs that a version file is swapped in whole and that a linked file is refused stayed with the board writer. The command that stays, `do-work-cli release`, has no such test. The request says to move these proofs to the direct command. Coordinator: checked and accepted. `release_test.go` stops at the plan, and no test in the package covers a linked target of a replace.
NOT BLOCKING: `lessons-do-kanban.md:64` still tells the core to pass `--version-file` to the removed board command.
Everything else met: the four commands answer "unknown subcommand" with exit 2, both modules build, the board package and `internal/publication` pass, and the installed-project archive test passes. RISK: Medium. ACCEPTANCE: Fail, because of F1.
